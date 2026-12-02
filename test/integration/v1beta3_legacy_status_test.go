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
	"strings"
	"testing"

	. "github.com/onsi/gomega"
	legacy "github.com/oracle/cluster-api-provider-oci/api/v1beta1"
	v3 "github.com/oracle/cluster-api-provider-oci/api/v1beta3"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	utilconversion "sigs.k8s.io/cluster-api/util/conversion"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Stage 1 clients knew only conditions in status.v1beta2. Round-trip that
// part through its original Go shape before sending a full PUT to /status.
func updateStatusAsStage1(t *testing.T, c client.Client, view *unstructured.Unstructured) {
	t.Helper()
	g := NewWithT(t)
	bridge, found, err := unstructured.NestedMap(view.Object, "status", "v1beta2")
	g.Expect(err).NotTo(HaveOccurred())
	if found {
		var stage1 struct {
			Conditions []metav1.Condition `json:"conditions,omitempty"`
		}
		g.Expect(runtime.DefaultUnstructuredConverter.FromUnstructured(bridge, &stage1)).To(Succeed())
		if len(stage1.Conditions) != 0 {
			stage1.Conditions[0].Reason = "OldClientUpdate"
		}
		encoded, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&stage1)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(unstructured.SetNestedMap(view.Object, encoded, "status", "v1beta2")).To(Succeed())
	}
	g.Expect(unstructured.SetNestedField(view.Object, false, "status", "ready")).To(Succeed())
	if view.GetKind() == "OCIManagedControlPlane" {
		g.Expect(unstructured.SetNestedField(view.Object, false, "status", "initialized")).To(Succeed())
	}
	g.Expect(c.Status().Update(testContext, view)).To(Succeed())
}

func TestV1Beta3Stage1StatusWriters(t *testing.T) {
	g := NewWithT(t)
	c, err := client.New(testEnvironment.Config, client.Options{Scheme: testEnvironment.GetScheme()})
	g.Expect(err).NotTo(HaveOccurred())
	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{GenerateName: "stage1-status-"}}
	g.Expect(c.Create(testContext, ns)).To(Succeed())
	t.Cleanup(func() { deleteAndIgnoreNotFound(t, ns) })
	for _, kind := range []string{"OCIMachine", "OCICluster", "OCIManagedCluster", "OCIManagedControlPlane", "OCIMachinePool", "OCIManagedMachinePool", "OCIVirtualMachinePool", "OCIMachinePoolMachine"} {
		for _, version := range []string{"v1beta1", "v1beta2"} {
			t.Run(kind+"/"+version, func(t *testing.T) {
				g := NewWithT(t)
				hub := bridgeObject(kind, "v1beta3", ns.Name, strings.ToLower(kind)+"-"+version)
				g.Expect(c.Create(testContext, hub)).To(Succeed())
				t.Cleanup(func() { deleteAndIgnoreNotFound(t, hub) })
				key := client.ObjectKeyFromObject(hub)
				for _, ready := range []bool{true, false} {
					hub.Object["status"] = bridgeStatus(kind, true, "Installed")
					g.Expect(unstructured.SetNestedField(hub.Object, ready, "status", "ready")).To(Succeed())
					if kind == "OCIManagedControlPlane" {
						g.Expect(unstructured.SetNestedField(hub.Object, ready, "status", "initialized")).To(Succeed())
					}
					g.Expect(c.Status().Update(testContext, hub)).To(Succeed())
					view := bridgeObject(kind, version, ns.Name, hub.GetName())
					g.Expect(c.Get(testContext, key, view)).To(Succeed())
					updateStatusAsStage1(t, c, view)
					g.Expect(c.Get(testContext, key, hub)).To(Succeed())
					expectBridgeMilestone(g, hub, kind, true)
					readyNow, _, err := unstructured.NestedBool(hub.Object, "status", "ready")
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(readyNow).To(BeFalse())
					conditions, _, err := unstructured.NestedSlice(hub.Object, "status", "conditions")
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(conditions).To(HaveLen(1))
					g.Expect(conditions[0].(map[string]interface{})["reason"]).To(Equal("OldClientUpdate"))
					if kind == "OCIManagedControlPlane" {
						ver, _, err := unstructured.NestedString(hub.Object, "status", "addonStatus", "cni", "currentlyInstalledVersion")
						g.Expect(err).NotTo(HaveOccurred())
						g.Expect(ver).To(Equal("Installed"))
					}
				}
			})
		}
	}
}

func TestV1Beta3LegacyEmptyInitialization(t *testing.T) {
	g := NewWithT(t)
	c, err := client.New(testEnvironment.Config, client.Options{Scheme: testEnvironment.GetScheme()})
	g.Expect(err).NotTo(HaveOccurred())
	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{GenerateName: "legacy-empty-init-"}}
	g.Expect(c.Create(testContext, ns)).To(Succeed())
	t.Cleanup(func() { deleteAndIgnoreNotFound(t, ns) })

	for _, tc := range []struct {
		kind, milestone string
	}{
		{"OCIMachine", "provisioned"},
		{"OCIManagedControlPlane", "controlPlaneInitialized"},
	} {
		for _, version := range []string{"v1beta1", "v1beta2"} {
			t.Run(tc.kind+"/"+version, func(t *testing.T) {
				g := NewWithT(t)
				hub := bridgeObject(tc.kind, "v1beta3", ns.Name, strings.ToLower(tc.kind)+"-"+version)
				g.Expect(c.Create(testContext, hub)).To(Succeed())
				t.Cleanup(func() { deleteAndIgnoreNotFound(t, hub) })
				hub.Object["status"] = bridgeStatus(tc.kind, true, "Installed")
				g.Expect(c.Status().Update(testContext, hub)).To(Succeed())
				key := client.ObjectKeyFromObject(hub)
				view := bridgeObject(tc.kind, version, ns.Name, hub.GetName())
				g.Expect(c.Get(testContext, key, view)).To(Succeed())

				// A full status update can send the wrapper without the milestone.
				g.Expect(unstructured.SetNestedMap(view.Object, map[string]interface{}{}, "status", "v1beta2", "initialization")).To(Succeed())
				g.Expect(c.Status().Update(testContext, view)).To(Succeed())
				g.Expect(c.Get(testContext, key, hub)).To(Succeed())
				expectBridgeMilestone(g, hub, tc.kind, true)

				// Removing only the milestone with a merge patch also leaves an empty wrapper.
				patch := `{"status":{"v1beta2":{"initialization":{"` + tc.milestone + `":null}}}}`
				g.Expect(c.Status().Patch(testContext, view, client.RawPatch(types.MergePatchType, []byte(patch)))).To(Succeed())
				g.Expect(c.Get(testContext, key, hub)).To(Succeed())
				expectBridgeMilestone(g, hub, tc.kind, true)

				// An explicitly supplied boolean keeps the existing status-write behavior.
				g.Expect(unstructured.SetNestedField(view.Object, false, "status", "v1beta2", "initialization", tc.milestone)).To(Succeed())
				g.Expect(c.Status().Update(testContext, view)).To(Succeed())
				g.Expect(c.Get(testContext, key, hub)).To(Succeed())
				value, found, err := unstructured.NestedBool(hub.Object, "status", "initialization", tc.milestone)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(found).To(BeTrue())
				g.Expect(value).To(BeFalse())
			})
		}
	}
}

func TestV1Beta3LegacyAddonStatusReplacement(t *testing.T) {
	g := NewWithT(t)
	c, err := client.New(testEnvironment.Config, client.Options{Scheme: testEnvironment.GetScheme()})
	g.Expect(err).NotTo(HaveOccurred())
	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{GenerateName: "legacy-addon-status-"}}
	g.Expect(c.Create(testContext, ns)).To(Succeed())
	hub := bridgeObject("OCIManagedControlPlane", "v1beta3", ns.Name, "cp")
	g.Expect(c.Create(testContext, hub)).To(Succeed())
	t.Cleanup(func() {
		deleteAndIgnoreNotFound(t, hub)
		deleteAndIgnoreNotFound(t, ns)
	})
	hub.Object["status"] = bridgeStatus(hub.GetKind(), true, "Installed")
	g.Expect(c.Status().Update(testContext, hub)).To(Succeed())
	key := client.ObjectKeyFromObject(hub)
	v1 := bridgeObject(hub.GetKind(), "v1beta1", ns.Name, hub.GetName())
	g.Expect(c.Get(testContext, key, v1)).To(Succeed())
	current := &v3.OCIManagedControlPlane{}
	expectAddonVersion := func(want string) {
		t.Helper()
		g.Expect(c.Get(testContext, key, current)).To(Succeed())
		g.Expect(current.Status.AddonStatus["cni"].CurrentlyInstalledVersion).To(HaveValue(Equal(want)))
	}
	// A client may still carry Stage 1's v2 conversion annotation.
	v1.SetAnnotations(map[string]string{utilconversion.DataAnnotation: `{"apiVersion":"infrastructure.cluster.x-k8s.io/v1beta2","status":{"addonStatus":{"cni":{"currentlyInstalledVersion":"Stale"}}}}`})
	updateStatusAsStage1(t, c, v1)
	expectAddonVersion("Installed")

	// Clients older than the condition bridge may omit the entire wrapper or
	// status. The API server still has the completed milestone and observations.
	for _, path := range [][]string{{"status", "v1beta2"}, {"status"}} {
		g.Expect(c.Get(testContext, key, v1)).To(Succeed())
		unstructured.RemoveNestedField(v1.Object, path...)
		g.Expect(c.Status().Update(testContext, v1)).To(Succeed())
		expectAddonVersion("Installed")
		g.Expect(current.Status.Initialization.ControlPlaneInitialized).To(HaveValue(BeTrue()))
	}

	// A current client using v1beta1 can intentionally edit or clear the map.
	typed := &legacy.OCIManagedControlPlane{}
	g.Expect(c.Get(testContext, key, typed)).To(Succeed())
	g.Expect(typed.Status.V1Beta2).NotTo(BeNil())
	g.Expect(typed.Status.V1Beta2.AddonStatus).To(HaveKey("cni"))
	typed.Status.V1Beta2.AddonStatus["cni"] = legacy.AddonStatus{CurrentlyInstalledVersion: ptr.To("Updated")}
	g.Expect(c.Status().Update(testContext, typed)).To(Succeed())
	expectAddonVersion("Updated")
	typed.Status.V1Beta2.Initialization = &legacy.ControlPlaneInitializationStatus{}
	typed.Status.V1Beta2.AddonStatus = nil
	g.Expect(c.Status().Update(testContext, typed)).To(Succeed())
	g.Expect(c.Get(testContext, key, current)).To(Succeed())
	g.Expect(current.Status.AddonStatus).To(BeEmpty())
	g.Expect(current.Status.Initialization.ControlPlaneInitialized).To(HaveValue(BeTrue()))
}
