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
	"testing"
	"time"

	. "github.com/onsi/gomega"
	next "github.com/oracle/cluster-api-provider-oci/api/v1beta3"
	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apiextensionsclient "k8s.io/apiextensions-apiserver/pkg/client/clientset/clientset"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/discovery"
	"k8s.io/utils/ptr"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/controller-runtime/pkg/client"
	controllerenvtest "sigs.k8s.io/controller-runtime/pkg/envtest"
)

func TestV1Beta3StorageWithRetainedAPIs(t *testing.T) {
	g := NewWithT(t)
	// The native controller API is storage; retained APIs and contract labels stay available.
	g.Expect(testEnvironment.GetScheme().IsVersionRegistered(next.GroupVersion)).To(BeTrue())
	extensions, err := apiextensionsclient.NewForConfig(testEnvironment.Config)
	g.Expect(err).NotTo(HaveOccurred())
	names := []string{"ociclusters", "ocimanagedclusters", "ocimachines", "ocimanagedcontrolplanes", "ociclustertemplates", "ocimachinetemplates", "ocimanagedclustertemplates", "ocimanagedcontrolplanetemplates", "ocimachinepools", "ocimanagedmachinepools", "ocivirtualmachinepools", "ocimachinepoolmachines", "ocimanagedmachinepooltemplates"}
	for _, name := range names {
		crd, err := extensions.ApiextensionsV1().CustomResourceDefinitions().Get(testContext, name+"."+next.GroupVersion.Group, metav1.GetOptions{})
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(crd.Spec.Versions).To(HaveLen(3))
		g.Expect(crd.Labels["cluster.x-k8s.io/v1beta2"]).To(BeEmpty())
		g.Expect(crd.Status.StoredVersions).To(Equal([]string{"v1beta3"}))
		for _, version := range crd.Spec.Versions {
			switch version.Name {
			case "v1beta1":
				g.Expect(version.Served).To(BeTrue())
				g.Expect(version.Storage).To(BeFalse())
			case "v1beta2":
				g.Expect(version.Served).To(BeTrue())
				g.Expect(version.Storage).To(BeFalse())
			case "v1beta3":
				g.Expect(version.Served).To(BeTrue())
				g.Expect(version.Storage).To(BeTrue())
			default:
				t.Fatalf("unexpected version %s", version.Name)
			}
		}
	}
	identity, err := extensions.ApiextensionsV1().CustomResourceDefinitions().Get(testContext, "ociclusteridentities."+next.GroupVersion.Group, metav1.GetOptions{})
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(identity.Spec.Versions).To(HaveLen(2))
	g.Expect(identity.Status.StoredVersions).To(Equal([]string{"v1beta2"}))
	d, err := discovery.NewDiscoveryClientForConfig(testEnvironment.Config)
	g.Expect(err).NotTo(HaveOccurred())
	resources, err := d.ServerResourcesForGroupVersion(next.GroupVersion.String())
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(resources.APIResources).NotTo(BeEmpty())
}

func TestV1Beta3SchemaValidationInIsolatedAPIServer(t *testing.T) {
	g := NewWithT(t)
	extensions, err := apiextensionsclient.NewForConfig(testEnvironment.Config)
	g.Expect(err).NotTo(HaveOccurred())
	var crds []*apiextensionsv1.CustomResourceDefinition
	for _, name := range []string{"ociclusters", "ocimanagedcontrolplanes", "ocimanagedcontrolplanetemplates"} {
		original, err := extensions.ApiextensionsV1().CustomResourceDefinitions().Get(testContext, name+"."+next.GroupVersion.Group, metav1.GetOptions{})
		g.Expect(err).NotTo(HaveOccurred())
		copy := original.DeepCopy()
		copy.ObjectMeta = metav1.ObjectMeta{Name: original.Name}
		copy.Status = apiextensionsv1.CustomResourceDefinitionStatus{}
		for _, version := range copy.Spec.Versions {
			if version.Name == "v1beta3" {
				version.Served = true
				version.Storage = true
				copy.Spec.Versions = []apiextensionsv1.CustomResourceDefinitionVersion{version}
				break
			}
		}
		copy.Spec.Conversion = &apiextensionsv1.CustomResourceConversion{Strategy: apiextensionsv1.NoneConverter}
		crds = append(crds, copy)
	}
	// These single-version copies isolate schema validation from conversion/admission.
	// The management harness serves all three versions with native v3 controllers and storage.
	scheme := runtime.NewScheme()
	g.Expect(corev1.AddToScheme(scheme)).To(Succeed())
	g.Expect(next.AddToScheme(scheme)).To(Succeed())
	isolated := &controllerenvtest.Environment{Scheme: scheme, CRDInstallOptions: controllerenvtest.CRDInstallOptions{CRDs: crds}}
	config, err := isolated.Start()
	g.Expect(err).NotTo(HaveOccurred())
	t.Cleanup(func() { g.Expect(isolated.Stop()).To(Succeed()) })
	c, err := client.New(config, client.Options{Scheme: scheme})
	g.Expect(err).NotTo(HaveOccurred())
	namespace := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "v3-validation"}}
	g.Expect(c.Create(testContext, namespace)).To(Succeed())
	for i, version := range []*string{nil, ptr.To(""), ptr.To("1.34.1"), ptr.To("v01.34.1"), ptr.To("v1.34.1-")} {
		object := &next.OCIManagedControlPlane{ObjectMeta: metav1.ObjectMeta{GenerateName: "invalid-version-", Namespace: namespace.Name}, Spec: next.OCIManagedControlPlaneSpec{Version: version}}
		err := c.Create(testContext, object)
		g.Expect(apierrors.IsInvalid(err)).To(BeTrue(), "case %d accepted invalid version, err=%v", i, err)
	}
	for _, version := range []string{"v1.34.1", "v1.35.0-alpha.1+build.2"} {
		object := &next.OCIManagedControlPlane{ObjectMeta: metav1.ObjectMeta{GenerateName: "valid-version-", Namespace: namespace.Name}, Spec: next.OCIManagedControlPlaneSpec{Version: ptr.To(version)}}
		g.Expect(c.Create(testContext, object)).To(Succeed())
	}
	for _, version := range []*string{nil, ptr.To("")} {
		template := &next.OCIManagedControlPlaneTemplate{ObjectMeta: metav1.ObjectMeta{GenerateName: "template-", Namespace: namespace.Name}, Spec: next.OCIManagedControlPlaneTemplateSpec{Template: next.OCIManagedControlPlaneTemplateResource{ObjectMeta: clusterv1.ObjectMeta{Labels: map[string]string{"intent": "kept"}}, Spec: next.OCIManagedControlPlaneSpec{Version: version}}}}
		g.Expect(c.Create(testContext, template)).To(Succeed())
	}
	cluster := &next.OCICluster{ObjectMeta: metav1.ObjectMeta{Name: "cluster", Namespace: namespace.Name}, Spec: next.OCIClusterSpec{CompartmentId: "compartment"}, Status: next.OCIClusterStatus{Ready: true, Initialization: next.OCIClusterInitializationStatus{Provisioned: ptr.To(true)}}}
	g.Expect(c.Create(testContext, cluster)).To(Succeed())
	g.Expect(cluster.Status.Initialization.Provisioned).To(BeNil(), "Create must discard status")
	cluster.Status = next.OCIClusterStatus{Ready: true, Initialization: next.OCIClusterInitializationStatus{Provisioned: ptr.To(true)}, FailureDomains: []clusterv1.FailureDomain{{Name: "ad", Attributes: map[string]string{"oci-ad": "AD-1"}}}, Conditions: []metav1.Condition{{Type: "Ready", Status: metav1.ConditionTrue, Reason: "Ready", ObservedGeneration: cluster.Generation, LastTransitionTime: metav1.NewTime(time.Now())}}}
	g.Expect(c.Status().Update(testContext, cluster)).To(Succeed())
	stored := &next.OCICluster{}
	g.Expect(c.Get(testContext, client.ObjectKeyFromObject(cluster), stored)).To(Succeed())
	g.Expect(stored.Status.Initialization.Provisioned).To(Equal(ptr.To(true)))
	g.Expect(stored.Status.Conditions).To(HaveLen(1))
	stored.Status.FailureDomains = append(stored.Status.FailureDomains, stored.Status.FailureDomains[0])
	g.Expect(apierrors.IsInvalid(c.Status().Update(testContext, stored))).To(BeTrue(), "duplicate named failure domains were accepted")
}
