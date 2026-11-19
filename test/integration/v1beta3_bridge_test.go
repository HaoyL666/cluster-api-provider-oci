//go:build integration

/*
Copyright (c) 2026 Oracle and/or its affiliates.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    https://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	. "github.com/onsi/gomega"
	v1 "github.com/oracle/cluster-api-provider-oci/api/v1beta1"
	v2 "github.com/oracle/cluster-api-provider-oci/api/v1beta2"
	v3 "github.com/oracle/cluster-api-provider-oci/api/v1beta3"
	exp1 "github.com/oracle/cluster-api-provider-oci/exp/api/v1beta1"
	exp2 "github.com/oracle/cluster-api-provider-oci/exp/api/v1beta2"
	exp3 "github.com/oracle/cluster-api-provider-oci/exp/api/v1beta3"
	testenv "github.com/oracle/cluster-api-provider-oci/internal/test/envtest"
	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	yamlutil "k8s.io/apimachinery/pkg/util/yaml"
	utilconversion "sigs.k8s.io/cluster-api/util/conversion"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	crconversion "sigs.k8s.io/controller-runtime/pkg/webhook/conversion"
)

// The isolated copies serve v3 solely to qualify the future serving/storage path.
// Production manifests keep v3 unserved, v2 storage, and v2 admission handlers.
func TestV1Beta3ConversionBridge(t *testing.T) {
	g := NewWithT(t)
	repositoryRoot, err := filepath.Abs(filepath.Join("..", ".."))
	g.Expect(err).NotTo(HaveOccurred())
	command := exec.Command(filepath.Join(repositoryRoot, "hack", "tools", "bin", "kustomize"), "build", filepath.Join(repositoryRoot, "config", "default"))
	rendered, err := command.Output()
	g.Expect(err).NotTo(HaveOccurred(), "run make kustomize before integration tests")
	decoder := yamlutil.NewYAMLOrJSONDecoder(bytes.NewReader(rendered), 4096)
	directory := t.TempDir()
	kinds := []string{}
	definitions := 0
	for {
		crd := &apiextensionsv1.CustomResourceDefinition{}
		err := decoder.Decode(crd)
		if err == io.EOF {
			break
		}
		g.Expect(err).NotTo(HaveOccurred())
		if crd.Kind != "CustomResourceDefinition" {
			continue
		}
		definitions++
		// Envtest auto-wires conversion; assert the real rendered configuration first.
		g.Expect(crd.Spec.Conversion).NotTo(BeNil(), crd.Name)
		g.Expect(crd.Spec.Conversion.Strategy).To(Equal(apiextensionsv1.WebhookConverter), crd.Name)
		g.Expect(crd.Spec.Conversion.Webhook.ClientConfig.Service.Path).To(HaveValue(Equal("/convert")))
		g.Expect(crd.Annotations["cert-manager.io/inject-ca-from"]).NotTo(BeEmpty(), crd.Name)
		g.Expect(crd.Labels["cluster.x-k8s.io/v1beta2"]).To(BeEmpty())
		storage := []string{}
		for i := range crd.Spec.Versions {
			version := &crd.Spec.Versions[i]
			if version.Storage {
				storage = append(storage, version.Name)
			}
			if version.Name == "v1beta3" {
				g.Expect(version.Served).To(BeFalse(), crd.Name)
				g.Expect(version.Storage).To(BeFalse(), crd.Name)
				version.Served = true
				kinds = append(kinds, crd.Spec.Names.Kind)
			}
		}
		g.Expect(storage).To(Equal([]string{"v1beta2"}), crd.Name)
		raw, err := json.Marshal(crd)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(os.WriteFile(filepath.Join(directory, crd.Name+".json"), raw, 0600)).To(Succeed())
	}
	g.Expect(definitions).To(Equal(14))
	g.Expect(kinds).To(HaveLen(13))
	scheme := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, v1.AddToScheme, v2.AddToScheme, v3.AddToScheme, exp1.AddToScheme, exp2.AddToScheme, exp3.AddToScheme} {
		g.Expect(add(scheme)).To(Succeed())
	}
	isolated, err := testenv.Start(testContext, testenv.Options{Scheme: scheme, CRDDirectoryPaths: []string{directory}, SetupManager: func(ctx context.Context, mgr manager.Manager) error {
		mgr.GetWebhookServer().Register("/convert", crconversion.NewWebhookHandler(mgr.GetScheme(), mgr.GetConverterRegistry()))
		return nil
	}})
	g.Expect(err).NotTo(HaveOccurred())
	t.Cleanup(func() { g.Expect(isolated.Stop()).To(Succeed()) })
	g.Eventually(func() error { return isolated.GetWebhookServer().StartedChecker()(&http.Request{}) }, 10*time.Second, 50*time.Millisecond).Should(Succeed())
	apiClient, err := client.New(isolated.Config, client.Options{Scheme: scheme})
	g.Expect(err).NotTo(HaveOccurred())
	namespace := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{GenerateName: "conversion-bridge-"}}
	g.Expect(apiClient.Create(testContext, namespace)).To(Succeed())
	for index, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			g := NewWithT(t)
			name := fmt.Sprintf("object-%d", index)
			source := bridgeObject(kind, "v1beta3", namespace.Name, name)
			source.Object["status"] = bridgeStatus(kind, true, "Forged")
			g.Expect(apiClient.Create(testContext, source)).To(Succeed())
			key := client.ObjectKeyFromObject(source)
			uid := source.GetUID()
			current := bridgeObject(kind, "v1beta3", namespace.Name, name)
			g.Expect(apiClient.Get(testContext, key, current)).To(Succeed())
			if strings.HasSuffix(kind, "Template") {
				originalGeneration := current.GetGeneration()
				g.Expect(unstructured.SetNestedStringMap(current.Object, map[string]string{"team": "platform", "edited": "true"}, "spec", "template", "metadata", "labels")).To(Succeed())
				g.Expect(unstructured.SetNestedStringMap(current.Object, map[string]string{"change": "metadata-only"}, "spec", "template", "metadata", "annotations")).To(Succeed())
				g.Expect(apiClient.Update(testContext, current)).To(Succeed())
				g.Expect(apiClient.Get(testContext, key, current)).To(Succeed())
				g.Expect(current.GetGeneration()).To(Equal(originalGeneration + 1))
				for _, version := range []string{"v1beta1", "v1beta2"} {
					oldView := bridgeObject(kind, version, namespace.Name, name)
					g.Expect(apiClient.Get(testContext, key, oldView)).To(Succeed())
					oldView.SetAnnotations(map[string]string{utilconversion.DataAnnotation: oldView.GetAnnotations()[utilconversion.DataAnnotation], "ordinary": "updated"})
					g.Expect(apiClient.Update(testContext, oldView)).To(Succeed())
					g.Expect(apiClient.Get(testContext, key, current)).To(Succeed())
					team, _, err := unstructured.NestedString(current.Object, "spec", "template", "metadata", "labels", "team")
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(team).To(Equal("platform"))
					if kind == "OCIMachineTemplate" {
						value, _, err := unstructured.NestedString(current.Object, "spec", "template", "spec", "metadata", "provider-boot")
						g.Expect(err).NotTo(HaveOccurred())
						g.Expect(value).To(Equal("retained"))
					}

					g.Expect(current.GetUID()).To(Equal(uid))
					beforeClear := current.GetGeneration()
					g.Expect(apiClient.Get(testContext, key, oldView)).To(Succeed())
					unstructured.RemoveNestedField(oldView.Object, "spec", "template", "metadata", "annotations")
					g.Expect(apiClient.Update(testContext, oldView)).To(Succeed())
					g.Expect(apiClient.Get(testContext, key, current)).To(Succeed())
					annotations, _, err := unstructured.NestedStringMap(current.Object, "spec", "template", "metadata", "annotations")
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(annotations).To(BeEmpty())
					// The first clearing changes spec; the second is already empty.
					if version == "v1beta1" {
						g.Expect(current.GetGeneration()).To(Equal(beforeClear + 1))
					}
				}
			} else {
				expectBridgeMilestone(g, current, kind, false)
				for _, version := range []string{"v1beta1", "v1beta2"} {
					view := bridgeObject(kind, version, namespace.Name, name)
					g.Expect(apiClient.Get(testContext, key, view)).To(Succeed())
					fake := bridgeObject(kind, "v1beta3", namespace.Name, name)
					fake.Object["status"] = bridgeStatus(kind, true, "Forged")
					raw, err := json.Marshal(fake.Object)
					g.Expect(err).NotTo(HaveOccurred())
					view.SetAnnotations(map[string]string{utilconversion.DataAnnotation: string(raw)})
					g.Expect(apiClient.Update(testContext, view)).To(Succeed())
					g.Expect(apiClient.Get(testContext, key, current)).To(Succeed())
					expectBridgeMilestone(g, current, kind, false)
					addon, _, err := unstructured.NestedMap(current.Object, "status", "addonStatus")
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(addon).To(BeEmpty())
				}
				// /status discards this metadata write. Initialization and addon state must
				// therefore survive in typed v2 status rather than the stale snapshot.
				current.Object["status"] = bridgeStatus(kind, true, "Observed")
				annotations := current.GetAnnotations()
				if annotations == nil {
					annotations = map[string]string{}
				}
				annotations["status-only"] = "discarded"
				current.SetAnnotations(annotations)
				g.Expect(apiClient.Status().Update(testContext, current)).To(Succeed())
				g.Expect(apiClient.Get(testContext, key, current)).To(Succeed())
				expectBridgeMilestone(g, current, kind, true)
				g.Expect(current.GetAnnotations()["status-only"]).To(BeEmpty())
				for _, version := range []string{"v1beta1", "v1beta2"} {
					oldView := bridgeObject(kind, version, namespace.Name, name)
					g.Expect(apiClient.Get(testContext, key, oldView)).To(Succeed())
					forged := bridgeObject(kind, "v1beta3", namespace.Name, name)
					forged.Object["status"] = bridgeStatus(kind, false, "Forged")
					raw, err := json.Marshal(forged.Object)
					g.Expect(err).NotTo(HaveOccurred())
					oldView.SetAnnotations(map[string]string{utilconversion.DataAnnotation: string(raw), "ordinary": "updated"})
					g.Expect(apiClient.Update(testContext, oldView)).To(Succeed())
					g.Expect(apiClient.Get(testContext, key, current)).To(Succeed())
					expectBridgeMilestone(g, current, kind, true)
					conditions, _, err := unstructured.NestedSlice(current.Object, "status", "conditions")
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(conditions).To(HaveLen(1))
					g.Expect(conditions[0].(map[string]interface{})["reason"]).To(Equal("Observed"))
					if kind == "OCIManagedControlPlane" {
						version, _, err := unstructured.NestedString(current.Object, "status", "addonStatus", "cni", "currentlyInstalledVersion")
						g.Expect(err).NotTo(HaveOccurred())
						g.Expect(version).To(Equal("Observed"))
					}
					g.Expect(current.GetUID()).To(Equal(uid))
					// Typed old /status updates retain history even while Ready remains false.
					g.Expect(apiClient.Get(testContext, key, oldView)).To(Succeed())
					if kind == "OCICluster" || kind == "OCIManagedCluster" {
						g.Expect(unstructured.SetNestedStringMap(oldView.Object, map[string]string{"placement": "edited"}, "status", "failureDomains", "ad-1", "attributes")).To(Succeed())
					}
					g.Expect(apiClient.Status().Update(testContext, oldView)).To(Succeed())
					g.Expect(apiClient.Get(testContext, key, current)).To(Succeed())
					expectBridgeMilestone(g, current, kind, true)
					if kind == "OCICluster" || kind == "OCIManagedCluster" {
						domains, _, err := unstructured.NestedSlice(current.Object, "status", "failureDomains")
						g.Expect(err).NotTo(HaveOccurred())
						g.Expect(domains).To(HaveLen(1))
						g.Expect(domains[0].(map[string]interface{})["attributes"]).To(Equal(map[string]interface{}{"placement": "edited"}))
					}
					// Create through each old API also strips supplied status and ignores
					// the snapshot's status when rendering the new view.
					draft := bridgeObject(kind, version, namespace.Name, name+"-"+version)
					draft.Object["status"] = map[string]interface{}{"ready": true, "initialized": true, "v1beta2": map[string]interface{}{"initialization": map[string]interface{}{"provisioned": true, "controlPlaneInitialized": true}}}
					forged.Object["status"] = bridgeStatus(kind, true, "Forged")
					raw, err = json.Marshal(forged.Object)
					g.Expect(err).NotTo(HaveOccurred())
					draft.SetAnnotations(map[string]string{utilconversion.DataAnnotation: string(raw)})
					g.Expect(apiClient.Create(testContext, draft)).To(Succeed())
					created := bridgeObject(kind, "v1beta3", namespace.Name, draft.GetName())
					g.Expect(apiClient.Get(testContext, client.ObjectKeyFromObject(draft), created)).To(Succeed())
					expectBridgeMilestone(g, created, kind, false)
					addonStatus, _, err := unstructured.NestedMap(created.Object, "status", "addonStatus")
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(addonStatus).To(BeEmpty())
				}
			}
			for _, version := range []string{"v1beta1", "v1beta2", "v1beta3"} {
				list := &unstructured.UnstructuredList{}
				list.SetGroupVersionKind(schema.GroupVersionKind{Group: v3.GroupVersion.Group, Version: version, Kind: kind + "List"})
				g.Expect(apiClient.List(testContext, list, client.InNamespace(namespace.Name))).To(Succeed())
				g.Expect(list.Items).NotTo(BeEmpty())
			}
		})
	}
}

func bridgeObject(kind, version, namespace, name string) *unstructured.Unstructured {
	resource := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": v3.GroupVersion.Group + "/" + version, "kind": kind, "metadata": map[string]interface{}{"name": name, "namespace": namespace}}}
	spec := map[string]interface{}{}
	baseKind := strings.TrimSuffix(kind, "Template")
	if baseKind == "OCICluster" || baseKind == "OCIManagedCluster" {
		spec["compartmentId"] = "ocid1.compartment.oc1..conversion-test"
	}
	if baseKind == "OCIMachine" {
		spec["metadata"] = map[string]interface{}{"provider-boot": "retained"}
	}
	if baseKind == "OCIManagedControlPlane" || baseKind == "OCIManagedMachinePool" {
		spec["version"] = "v1.34.0"
	}
	if strings.HasSuffix(kind, "Template") {
		spec = map[string]interface{}{"template": map[string]interface{}{"metadata": map[string]interface{}{"labels": map[string]interface{}{"team": "platform"}}, "spec": spec}}
	}
	resource.Object["spec"] = spec
	return resource
}

func bridgeStatus(kind string, milestone bool, reason string) map[string]interface{} {
	field := "provisioned"
	if kind == "OCIManagedControlPlane" {
		field = "controlPlaneInitialized"
	}
	status := map[string]interface{}{"ready": false, "initialization": map[string]interface{}{field: milestone}, "conditions": []interface{}{map[string]interface{}{"type": "Ready", "status": "False", "reason": reason, "message": "Current observation", "lastTransitionTime": "2026-11-16T00:00:00Z"}}}
	if kind == "OCICluster" || kind == "OCIManagedCluster" {
		status["failureDomains"] = []interface{}{map[string]interface{}{"name": "ad-1", "controlPlane": true, "attributes": map[string]interface{}{"placement": "retained"}}}
	}
	if kind == "OCIManagedControlPlane" {
		status["initialized"] = false
		status["addonStatus"] = map[string]interface{}{"cni": map[string]interface{}{"currentlyInstalledVersion": reason}}
	}
	return status
}

func expectBridgeMilestone(g Gomega, object *unstructured.Unstructured, kind string, want bool) {
	field := "provisioned"
	if kind == "OCIManagedControlPlane" {
		field = "controlPlaneInitialized"
	}
	actual, found, err := unstructured.NestedBool(object.Object, "status", "initialization", field)
	g.Expect(err).NotTo(HaveOccurred())
	if want {
		g.Expect(found).To(BeTrue())
		g.Expect(actual).To(BeTrue())
	} else {
		g.Expect(actual).To(BeFalse())
	}
}
