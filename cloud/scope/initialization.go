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

package scope

import (
	core "github.com/oracle/cluster-api-provider-oci/api/v1beta3"
	exp "github.com/oracle/cluster-api-provider-oci/exp/api/v1beta3"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// RecordInitialization retains completed initialization from authoritative legacy status.
// At reconciliation entry, call it after creating the patch baseline and before
// lifecycle changes. Call it again before patching to record new completion.
func RecordInitialization(to client.Object) {
	switch obj := to.(type) {
	case *core.OCICluster:
		if obj.Status.Ready {
			obj.Status.Initialization.Provisioned = ptr.To(true)
		}
	case *core.OCIManagedCluster:
		if obj.Status.Ready {
			obj.Status.Initialization.Provisioned = ptr.To(true)
		}
	case *core.OCIMachine:
		if obj.Status.Ready {
			obj.Status.Initialization.Provisioned = ptr.To(true)
		}
	case *core.OCIManagedControlPlane:
		if obj.Status.Initialized {
			obj.Status.Initialization.ControlPlaneInitialized = ptr.To(true)
		}
	case *exp.OCIMachinePool:
		if obj.Status.Ready {
			obj.Status.Initialization.Provisioned = ptr.To(true)
		}
	case *exp.OCIManagedMachinePool:
		if obj.Status.Ready {
			obj.Status.Initialization.Provisioned = ptr.To(true)
		}
	case *exp.OCIVirtualMachinePool:
		if obj.Status.Ready {
			obj.Status.Initialization.Provisioned = ptr.To(true)
		}
	case *exp.OCIMachinePoolMachine:
		if obj.Status.Ready {
			obj.Status.Initialization.Provisioned = ptr.To(true)
		}
	}
}
