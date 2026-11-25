//go:build e2e
// +build e2e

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

package e2e

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	infrav3 "github.com/oracle/cluster-api-provider-oci/api/v1beta3"
	"k8s.io/apimachinery/pkg/api/meta"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func waitForInfraProvisioned(ctx context.Context, reader client.Reader, cluster *clusterv1.Cluster, machineCount int, intervals ...interface{}) {
	By("Reading the provisioned cluster and machines through CAPOCI v1beta3")
	Eventually(func(g Gomega) {
		infra := &infrav3.OCICluster{}
		g.Expect(reader.Get(ctx, client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Spec.InfrastructureRef.Name}, infra)).To(Succeed())
		g.Expect(infra.Status.Initialization.Provisioned).To(HaveValue(BeTrue()))
		g.Expect(meta.IsStatusConditionTrue(infra.Status.Conditions, clusterv1.ReadyCondition)).To(BeTrue(), "OCICluster %s: %+v", infra.Name, infra.Status.Conditions)

		machines := &infrav3.OCIMachineList{}
		g.Expect(reader.List(ctx, machines, client.InNamespace(cluster.Namespace), client.MatchingLabels{clusterv1.ClusterNameLabel: cluster.Name})).To(Succeed())
		g.Expect(machines.Items).To(HaveLen(machineCount))
		for _, m := range machines.Items {
			g.Expect(m.Status.Initialization.Provisioned).To(HaveValue(BeTrue()), "OCIMachine %s", m.Name)
			g.Expect(meta.IsStatusConditionTrue(m.Status.Conditions, clusterv1.ReadyCondition)).To(BeTrue(), "OCIMachine %s: %+v", m.Name, m.Status.Conditions)
		}
	}, intervals...).Should(Succeed())
}

func waitForManagedControlPlaneAvailable(ctx context.Context, reader client.Reader, cluster *clusterv1.Cluster, intervals ...interface{}) {
	By("Reading the initialized and available OKE control plane through CAPOCI v1beta3")
	Eventually(func(g Gomega) {
		cp := &infrav3.OCIManagedControlPlane{}
		g.Expect(reader.Get(ctx, client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Spec.ControlPlaneRef.Name}, cp)).To(Succeed())
		g.Expect(cp.Status.Initialization.ControlPlaneInitialized).To(HaveValue(BeTrue()))
		g.Expect(meta.IsStatusConditionTrue(cp.Status.Conditions, clusterv1.AvailableCondition)).To(BeTrue(), "OCIManagedControlPlane %s: %+v", cp.Name, cp.Status.Conditions)
	}, intervals...).Should(Succeed())
}
