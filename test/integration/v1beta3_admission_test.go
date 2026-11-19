//go:build integration

/*
Copyright (c) 2026 Oracle and/or its affiliates.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package integration_test

import (
	"strings"
	"testing"
	"time"

	. "github.com/onsi/gomega"
	v3 "github.com/oracle/cluster-api-provider-oci/api/v1beta3"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func TestV1Beta3AdmissionAcrossServedVersions(t *testing.T) {
	g := NewWithT(t)
	c, err := client.New(testEnvironment.Config, client.Options{Scheme: testEnvironment.GetScheme()})
	g.Expect(err).NotTo(HaveOccurred())
	namespace := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{GenerateName: "v3-admission-"}}
	g.Expect(c.Create(testContext, namespace)).To(Succeed())
	for _, version := range []string{"v1beta1", "v1beta2", "v1beta3"} {
		for _, tc := range []struct {
			kind        string
			defaultPath []string
			wantDefault interface{}
			invalidPath []string
			invalid     string
		}{
			{"OCICluster", []string{"networkSpec", "apiServerLoadBalancer", "networkVisibility"}, "Inherited", []string{"compartmentId"}, "invalid"},
			{"OCIManagedCluster", []string{"networkSpec", "vcn", "cidr"}, v3.VcnDefaultCidr, []string{"compartmentId"}, "invalid"},
			{"OCIMachineTemplate", nil, nil, []string{"template", "spec", "shape"}, ""},
			{"OCIManagedControlPlane", []string{"clusterPodNetworkOptions"}, []interface{}{map[string]interface{}{"cniType": "OCI_VCN_IP_NATIVE"}}, nil, ""},
			{"OCIManagedMachinePool", []string{"nodePoolNodeConfig", "nodePoolPodNetworkOptionDetails", "cniType"}, "OCI_VCN_IP_NATIVE", []string{"version"}, "not-a-version"},
			{"OCIVirtualMachinePool", []string{"podConfiguration", "shape"}, "Pod.Standard.E4.Flex", nil, ""},
		} {
			t.Run(version+"/"+tc.kind, func(t *testing.T) {
				g := NewWithT(t)
				object := bridgeObject(tc.kind, version, namespace.Name, strings.ToLower(tc.kind)+"-"+version)
				g.Expect(c.Create(testContext, object)).To(Succeed())
				g.Expect(c.Get(testContext, client.ObjectKeyFromObject(object), object)).To(Succeed())
				if tc.defaultPath != nil {
					value, found, err := unstructured.NestedFieldNoCopy(object.Object, append([]string{"spec"}, tc.defaultPath...)...)
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(found).To(BeTrue())
					g.Expect(value).To(Equal(tc.wantDefault))
				}
				if tc.invalidPath != nil {
					invalid := bridgeObject(tc.kind, version, namespace.Name, object.GetName()+"-invalid")
					g.Expect(unstructured.SetNestedField(invalid.Object, tc.invalid, append([]string{"spec"}, tc.invalidPath...)...)).To(Succeed())
					g.Expect(apierrors.IsInvalid(c.Create(testContext, invalid))).To(BeTrue(), "create bypassed validation")
					g.Expect(unstructured.SetNestedField(object.Object, tc.invalid, append([]string{"spec"}, tc.invalidPath...)...)).To(Succeed())
					g.Expect(apierrors.IsInvalid(c.Update(testContext, object))).To(BeTrue(), "update bypassed validation")
				}
				if tc.kind == "OCIManagedControlPlane" || tc.kind == "OCIManagedMachinePool" {
					invalid := bridgeObject(tc.kind, version, namespace.Name, strings.Repeat("a", 32))
					g.Expect(apierrors.IsInvalid(c.Create(testContext, invalid))).To(BeTrue(), "create bypassed the existing name limit")
				}
				if tc.kind == "OCICluster" || tc.kind == "OCIManagedCluster" {
					g.Expect(c.Get(testContext, client.ObjectKeyFromObject(object), object)).To(Succeed())
					g.Expect(unstructured.SetNestedField(object.Object, "us-ashburn-1", "spec", "region")).To(Succeed())
					g.Expect(apierrors.IsInvalid(c.Update(testContext, object))).To(BeTrue(), "update bypassed region immutability")
				}
			})
		}
		if version != "v1beta3" {
			for _, initial := range []struct {
				name  string
				value *string
			}{
				{"missing", nil},
				{"unprefixed", ptr.To("1.34.1")},
				{"invalid", ptr.To("not-a-version")},
				{"empty", ptr.To("")},
			} {
				t.Run(version+"/existing-"+initial.name+"-control-plane-version", func(t *testing.T) {
					g := NewWithT(t)
					object := bridgeObject("OCIManagedControlPlane", version, namespace.Name, initial.name+"-"+version)
					if initial.value == nil {
						unstructured.RemoveNestedField(object.Object, "spec", "version")
					} else {
						g.Expect(unstructured.SetNestedField(object.Object, *initial.value, "spec", "version")).To(Succeed())
					}
					g.Expect(c.Create(testContext, object)).To(Succeed())
					object.SetLabels(map[string]string{"existing-client": "updated"})
					g.Expect(c.Update(testContext, object)).To(Succeed())

					// Native controllers must still be able to update objects created
					// through retained APIs which allowed these version values.
					key := client.ObjectKeyFromObject(object)
					native := &v3.OCIManagedControlPlane{}
					g.Expect(c.Get(testContext, key, native)).To(Succeed())
					g.Expect(native.Spec.Version).To(Equal(initial.value))
					native.Status.Ready = true
					g.Expect(c.Status().Update(testContext, native)).To(Succeed())
					g.Expect(c.Get(testContext, key, object)).To(Succeed())
					ready, _, err := unstructured.NestedBool(object.Object, "status", "ready")
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(ready).To(BeTrue())

					g.Expect(c.Get(testContext, key, native)).To(Succeed())
					before := native.DeepCopy()
					native.Finalizers = append(native.Finalizers, v3.ControlPlaneFinalizer)
					native.Spec.ControlPlaneEndpoint.Host = "198.51.100.20"
					native.Spec.ControlPlaneEndpoint.Port = 6443
					g.Expect(c.Patch(testContext, native, client.MergeFrom(before))).To(Succeed())
					g.Expect(c.Get(testContext, key, native)).To(Succeed())
					g.Expect(native.Finalizers).To(ContainElement(v3.ControlPlaneFinalizer))
					g.Expect(native.Spec.ControlPlaneEndpoint.Host).To(Equal("198.51.100.20"))
					g.Expect(native.Spec.Version).To(Equal(initial.value))

					// Existing values remain usable, but a changed value must be valid.
					native.Spec.Version = ptr.To("another-invalid-version")
					g.Expect(apierrors.IsInvalid(c.Update(testContext, native))).To(BeTrue())
					g.Expect(c.Get(testContext, key, native)).To(Succeed())
					if initial.value != nil {
						native.Spec.Version = nil
						g.Expect(apierrors.IsInvalid(c.Update(testContext, native))).To(BeTrue())
						g.Expect(c.Get(testContext, key, native)).To(Succeed())
					}
					native.Spec.Version = ptr.To("v1.34.1")
					g.Expect(c.Update(testContext, native)).To(Succeed())
					g.Expect(c.Get(testContext, key, native)).To(Succeed())
					native.Spec.Version = nil
					g.Expect(apierrors.IsInvalid(c.Update(testContext, native))).To(BeTrue())
					g.Expect(c.Get(testContext, key, native)).To(Succeed())
					before = native.DeepCopy()
					native.Finalizers = nil
					g.Expect(c.Patch(testContext, native, client.MergeFrom(before))).To(Succeed())
				})
			}
			t.Run(version+"/delete-with-legacy-version", func(t *testing.T) {
				g := NewWithT(t)
				object := bridgeObject("OCIManagedControlPlane", version, namespace.Name, "delete-"+version)
				g.Expect(unstructured.SetNestedField(object.Object, "1.34.1", "spec", "version")).To(Succeed())
				object.SetFinalizers([]string{v3.ControlPlaneFinalizer})
				g.Expect(c.Create(testContext, object)).To(Succeed())
				g.Expect(c.Delete(testContext, object)).To(Succeed())
				key := client.ObjectKeyFromObject(object)
				native := &v3.OCIManagedControlPlane{}
				g.Expect(c.Get(testContext, key, native)).To(Succeed())
				g.Expect(native.DeletionTimestamp).NotTo(BeNil())
				before := native.DeepCopy()
				native.Finalizers = nil
				g.Expect(c.Patch(testContext, native, client.MergeFrom(before))).To(Succeed())
				g.Eventually(func() bool {
					return apierrors.IsNotFound(c.Get(testContext, key, native))
				}).WithTimeout(5 * time.Second).WithPolling(50 * time.Millisecond).Should(BeTrue())
			})
		}
	}
}
