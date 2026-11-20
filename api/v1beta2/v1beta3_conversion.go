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

package v1beta2

import (
	v1beta3 "github.com/oracle/cluster-api-provider-oci/api/v1beta3"
	preserve "github.com/oracle/cluster-api-provider-oci/internal/conversion"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/conversion"
	utilconversion "sigs.k8s.io/cluster-api/util/conversion"
)

// Convert_v1beta2_OCIClusterStatus_To_v1beta3_OCIClusterStatus maps canonical and legacy observations separately.
func Convert_v1beta2_OCIClusterStatus_To_v1beta3_OCIClusterStatus(in *OCIClusterStatus, out *v1beta3.OCIClusterStatus, s conversion.Scope) error {
	*out = v1beta3.OCIClusterStatus{}
	out.Ready = in.Ready
	out.Initialization.Provisioned = preserve.Initialization(in.Ready)
	if in.V1Beta2 != nil && in.V1Beta2.Initialization != nil {
		out.Initialization.Provisioned = preserve.CloneBool(in.V1Beta2.Initialization.Provisioned)
	}
	if in.V1Beta2 != nil {
		out.Conditions = append([]metav1.Condition{}, in.V1Beta2.Conditions...)
	}
	var err error
	out.FailureDomains, err = failureDomainsToList(in.FailureDomains)
	if err != nil {
		return err
	}
	if in.Conditions != nil {
		out.Deprecated = &v1beta3.OCIClusterDeprecatedStatus{V1Beta1: &v1beta3.OCIClusterV1Beta1DeprecatedStatus{}}
		out.Deprecated.V1Beta1.Conditions = preserve.LegacyConditionsToV1Beta2(in.Conditions)
	}
	return nil
}

// Convert_v1beta3_OCIClusterStatus_To_v1beta2_OCIClusterStatus maps canonical and legacy observations separately.
func Convert_v1beta3_OCIClusterStatus_To_v1beta2_OCIClusterStatus(in *v1beta3.OCIClusterStatus, out *OCIClusterStatus, s conversion.Scope) error {
	*out = OCIClusterStatus{}
	out.Ready = in.Ready
	if in.Conditions != nil {
		out.V1Beta2 = &OCIClusterV1Beta2Status{Conditions: preserve.CloneSlice(in.Conditions)}
	}
	var err error
	out.FailureDomains, err = failureDomainsToMap(in.FailureDomains)
	if err != nil {
		return err
	}
	if in.Deprecated != nil && in.Deprecated.V1Beta1 != nil {
		out.Conditions = preserve.LegacyConditionsToV1Beta1(in.Deprecated.V1Beta1.Conditions)
	}
	if out.V1Beta2 == nil {
		out.V1Beta2 = &OCIClusterV1Beta2Status{}
	}
	out.V1Beta2.Initialization = &ResourceInitializationStatus{Provisioned: preserve.CloneBool(in.Initialization.Provisioned)}
	return nil
}

// Convert_v1beta2_OCICluster_To_v1beta3_OCICluster restores only fields absent from the legacy view.
func Convert_v1beta2_OCICluster_To_v1beta3_OCICluster(in *OCICluster, out *v1beta3.OCICluster, s conversion.Scope) error {
	if err := autoConvert_v1beta2_OCICluster_To_v1beta3_OCICluster(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	hasData, err := preserve.HasDataForVersion(in, v1beta3.GroupVersion.String())
	if err != nil {
		return err
	}
	if hasData {
		restored := &v1beta3.OCICluster{}
		if _, err := utilconversion.UnmarshalData(out, restored); err != nil {
			return err
		}
		if restored.Status.Deprecated != nil {
			if out.Status.Deprecated == nil {
				out.Status.Deprecated = &v1beta3.OCIClusterDeprecatedStatus{}
			}
			if restored.Status.Deprecated.V1Beta1 != nil && out.Status.Deprecated.V1Beta1 == nil {
				out.Status.Deprecated.V1Beta1 = &v1beta3.OCIClusterV1Beta1DeprecatedStatus{}
			}
		}
		for i := range out.Status.FailureDomains {
			domain := &out.Status.FailureDomains[i]
			for _, saved := range restored.Status.FailureDomains {
				if domain.Name == saved.Name && saved.ControlPlane == nil && domain.ControlPlane != nil && !*domain.ControlPlane {
					domain.ControlPlane = nil
				}
			}
		}
	}
	// Historical v1beta2 snapshots are not v3 data; current typed fields are authoritative.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return nil
}

// Convert_v1beta3_OCICluster_To_v1beta2_OCICluster preserves only representation details absent from typed v2 fields.
func Convert_v1beta3_OCICluster_To_v1beta2_OCICluster(in *v1beta3.OCICluster, out *OCICluster, s conversion.Scope) error {
	if err := autoConvert_v1beta3_OCICluster_To_v1beta2_OCICluster(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	status := map[string]interface{}{}
	if in.Status.Deprecated != nil && len(out.Status.Conditions) == 0 {
		deprecated := map[string]interface{}{}
		if in.Status.Deprecated.V1Beta1 != nil {
			deprecated["v1beta1"] = map[string]interface{}{}
		}
		status["deprecated"] = deprecated
	}
	var domains []interface{}
	for _, domain := range in.Status.FailureDomains {
		if domain.ControlPlane == nil {
			domains = append(domains, map[string]interface{}{"name": domain.Name})
		}
	}
	if len(domains) != 0 {
		status["failureDomains"] = domains
	}
	return preserve.StoreData(out, v1beta3.GroupVersion.String(), nil, status)
}

// Convert_v1beta2_OCIManagedClusterStatus_To_v1beta3_OCIManagedClusterStatus maps canonical and legacy observations separately.
func Convert_v1beta2_OCIManagedClusterStatus_To_v1beta3_OCIManagedClusterStatus(in *OCIManagedClusterStatus, out *v1beta3.OCIManagedClusterStatus, s conversion.Scope) error {
	*out = v1beta3.OCIManagedClusterStatus{}
	out.Ready = in.Ready
	out.Initialization.Provisioned = preserve.Initialization(in.Ready)
	if in.V1Beta2 != nil && in.V1Beta2.Initialization != nil {
		out.Initialization.Provisioned = preserve.CloneBool(in.V1Beta2.Initialization.Provisioned)
	}
	if in.V1Beta2 != nil {
		out.Conditions = append([]metav1.Condition{}, in.V1Beta2.Conditions...)
	}
	var err error
	out.FailureDomains, err = failureDomainsToList(in.FailureDomains)
	if err != nil {
		return err
	}
	if in.Conditions != nil {
		out.Deprecated = &v1beta3.OCIManagedClusterDeprecatedStatus{V1Beta1: &v1beta3.OCIManagedClusterV1Beta1DeprecatedStatus{}}
		out.Deprecated.V1Beta1.Conditions = preserve.LegacyConditionsToV1Beta2(in.Conditions)
	}
	return nil
}

// Convert_v1beta3_OCIManagedClusterStatus_To_v1beta2_OCIManagedClusterStatus maps canonical and legacy observations separately.
func Convert_v1beta3_OCIManagedClusterStatus_To_v1beta2_OCIManagedClusterStatus(in *v1beta3.OCIManagedClusterStatus, out *OCIManagedClusterStatus, s conversion.Scope) error {
	*out = OCIManagedClusterStatus{}
	out.Ready = in.Ready
	if in.Conditions != nil {
		out.V1Beta2 = &OCIManagedClusterV1Beta2Status{Conditions: preserve.CloneSlice(in.Conditions)}
	}
	var err error
	out.FailureDomains, err = failureDomainsToMap(in.FailureDomains)
	if err != nil {
		return err
	}
	if in.Deprecated != nil && in.Deprecated.V1Beta1 != nil {
		out.Conditions = preserve.LegacyConditionsToV1Beta1(in.Deprecated.V1Beta1.Conditions)
	}
	if out.V1Beta2 == nil {
		out.V1Beta2 = &OCIManagedClusterV1Beta2Status{}
	}
	out.V1Beta2.Initialization = &ResourceInitializationStatus{Provisioned: preserve.CloneBool(in.Initialization.Provisioned)}
	return nil
}

// Convert_v1beta2_OCIManagedCluster_To_v1beta3_OCIManagedCluster restores only fields absent from the legacy view.
func Convert_v1beta2_OCIManagedCluster_To_v1beta3_OCIManagedCluster(in *OCIManagedCluster, out *v1beta3.OCIManagedCluster, s conversion.Scope) error {
	if err := autoConvert_v1beta2_OCIManagedCluster_To_v1beta3_OCIManagedCluster(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	hasData, err := preserve.HasDataForVersion(in, v1beta3.GroupVersion.String())
	if err != nil {
		return err
	}
	if hasData {
		restored := &v1beta3.OCIManagedCluster{}
		if _, err := utilconversion.UnmarshalData(out, restored); err != nil {
			return err
		}
		if restored.Status.Deprecated != nil {
			if out.Status.Deprecated == nil {
				out.Status.Deprecated = &v1beta3.OCIManagedClusterDeprecatedStatus{}
			}
			if restored.Status.Deprecated.V1Beta1 != nil && out.Status.Deprecated.V1Beta1 == nil {
				out.Status.Deprecated.V1Beta1 = &v1beta3.OCIManagedClusterV1Beta1DeprecatedStatus{}
			}
		}
		for i := range out.Status.FailureDomains {
			domain := &out.Status.FailureDomains[i]
			for _, saved := range restored.Status.FailureDomains {
				if domain.Name == saved.Name && saved.ControlPlane == nil && domain.ControlPlane != nil && !*domain.ControlPlane {
					domain.ControlPlane = nil
				}
			}
		}
	}
	// Historical v1beta2 snapshots are not v3 data; current typed fields are authoritative.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return nil
}

// Convert_v1beta3_OCIManagedCluster_To_v1beta2_OCIManagedCluster preserves only representation details absent from typed v2 fields.
func Convert_v1beta3_OCIManagedCluster_To_v1beta2_OCIManagedCluster(in *v1beta3.OCIManagedCluster, out *OCIManagedCluster, s conversion.Scope) error {
	if err := autoConvert_v1beta3_OCIManagedCluster_To_v1beta2_OCIManagedCluster(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	status := map[string]interface{}{}
	if in.Status.Deprecated != nil && len(out.Status.Conditions) == 0 {
		deprecated := map[string]interface{}{}
		if in.Status.Deprecated.V1Beta1 != nil {
			deprecated["v1beta1"] = map[string]interface{}{}
		}
		status["deprecated"] = deprecated
	}
	var domains []interface{}
	for _, domain := range in.Status.FailureDomains {
		if domain.ControlPlane == nil {
			domains = append(domains, map[string]interface{}{"name": domain.Name})
		}
	}
	if len(domains) != 0 {
		status["failureDomains"] = domains
	}
	return preserve.StoreData(out, v1beta3.GroupVersion.String(), nil, status)
}

// Convert_v1beta2_OCIMachineStatus_To_v1beta3_OCIMachineStatus maps canonical and legacy observations separately.
func Convert_v1beta2_OCIMachineStatus_To_v1beta3_OCIMachineStatus(in *OCIMachineStatus, out *v1beta3.OCIMachineStatus, s conversion.Scope) error {
	*out = v1beta3.OCIMachineStatus{}
	out.Ready = in.Ready
	out.Addresses = preserve.CloneSlice(in.Addresses)
	out.FailureReason = in.FailureReason
	out.FailureMessage = in.FailureMessage
	out.LaunchInstanceWorkRequestId = in.LaunchInstanceWorkRequestId
	out.CreateBackendWorkRequestId = in.CreateBackendWorkRequestId
	out.DeleteBackendWorkRequestId = in.DeleteBackendWorkRequestId
	out.Initialization.Provisioned = preserve.Initialization(in.Ready)
	if in.V1Beta2 != nil && in.V1Beta2.Initialization != nil {
		out.Initialization.Provisioned = preserve.CloneBool(in.V1Beta2.Initialization.Provisioned)
	}
	if in.V1Beta2 != nil {
		out.Conditions = append([]metav1.Condition{}, in.V1Beta2.Conditions...)
	}
	if in.Conditions != nil {
		out.Deprecated = &v1beta3.OCIMachineDeprecatedStatus{V1Beta1: &v1beta3.OCIMachineV1Beta1DeprecatedStatus{}}
		out.Deprecated.V1Beta1.Conditions = preserve.LegacyConditionsToV1Beta2(in.Conditions)
	}
	return nil
}

// Convert_v1beta3_OCIMachineStatus_To_v1beta2_OCIMachineStatus maps canonical and legacy observations separately.
func Convert_v1beta3_OCIMachineStatus_To_v1beta2_OCIMachineStatus(in *v1beta3.OCIMachineStatus, out *OCIMachineStatus, s conversion.Scope) error {
	*out = OCIMachineStatus{}
	out.Ready = in.Ready
	out.Addresses = preserve.CloneSlice(in.Addresses)
	out.FailureReason = in.FailureReason
	out.FailureMessage = in.FailureMessage
	out.LaunchInstanceWorkRequestId = in.LaunchInstanceWorkRequestId
	out.CreateBackendWorkRequestId = in.CreateBackendWorkRequestId
	out.DeleteBackendWorkRequestId = in.DeleteBackendWorkRequestId
	if in.Conditions != nil {
		out.V1Beta2 = &OCIMachineV1Beta2Status{Conditions: preserve.CloneSlice(in.Conditions)}
	}
	if in.Deprecated != nil && in.Deprecated.V1Beta1 != nil {
		out.Conditions = preserve.LegacyConditionsToV1Beta1(in.Deprecated.V1Beta1.Conditions)
	}
	if out.V1Beta2 == nil {
		out.V1Beta2 = &OCIMachineV1Beta2Status{}
	}
	out.V1Beta2.Initialization = &ResourceInitializationStatus{Provisioned: preserve.CloneBool(in.Initialization.Provisioned)}
	return nil
}

// Convert_v1beta2_OCIMachine_To_v1beta3_OCIMachine restores only fields absent from the legacy view.
func Convert_v1beta2_OCIMachine_To_v1beta3_OCIMachine(in *OCIMachine, out *v1beta3.OCIMachine, s conversion.Scope) error {
	if err := autoConvert_v1beta2_OCIMachine_To_v1beta3_OCIMachine(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	hasData, err := preserve.HasDataForVersion(in, v1beta3.GroupVersion.String())
	if err != nil {
		return err
	}
	if hasData {
		restored := &v1beta3.OCIMachine{}
		if _, err := utilconversion.UnmarshalData(out, restored); err != nil {
			return err
		}
		if restored.Status.Deprecated != nil {
			if out.Status.Deprecated == nil {
				out.Status.Deprecated = &v1beta3.OCIMachineDeprecatedStatus{}
			}
			if restored.Status.Deprecated.V1Beta1 != nil && out.Status.Deprecated.V1Beta1 == nil {
				out.Status.Deprecated.V1Beta1 = &v1beta3.OCIMachineV1Beta1DeprecatedStatus{}
			}
		}
	}
	// Historical v1beta2 snapshots are not v3 data; current typed fields are authoritative.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return nil
}

// Convert_v1beta3_OCIMachine_To_v1beta2_OCIMachine preserves only representation details absent from typed v2 fields.
func Convert_v1beta3_OCIMachine_To_v1beta2_OCIMachine(in *v1beta3.OCIMachine, out *OCIMachine, s conversion.Scope) error {
	if err := autoConvert_v1beta3_OCIMachine_To_v1beta2_OCIMachine(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	status := map[string]interface{}{}
	if in.Status.Deprecated != nil && len(out.Status.Conditions) == 0 {
		deprecated := map[string]interface{}{}
		if in.Status.Deprecated.V1Beta1 != nil {
			deprecated["v1beta1"] = map[string]interface{}{}
		}
		status["deprecated"] = deprecated
	}
	return preserve.StoreData(out, v1beta3.GroupVersion.String(), nil, status)
}

// Convert_v1beta2_OCIManagedControlPlaneStatus_To_v1beta3_OCIManagedControlPlaneStatus maps canonical and legacy observations separately.
func Convert_v1beta2_OCIManagedControlPlaneStatus_To_v1beta3_OCIManagedControlPlaneStatus(in *OCIManagedControlPlaneStatus, out *v1beta3.OCIManagedControlPlaneStatus, s conversion.Scope) error {
	*out = v1beta3.OCIManagedControlPlaneStatus{}
	out.Ready = in.Ready
	out.Version = in.Version
	if in.AddonStatus != nil {
		out.AddonStatus = make(map[string]v1beta3.AddonStatus, len(in.AddonStatus))
		for name, value := range in.AddonStatus {
			var converted v1beta3.AddonStatus
			if err := Convert_v1beta2_AddonStatus_To_v1beta3_AddonStatus(&value, &converted, s); err != nil {
				return err
			}
			out.AddonStatus[name] = converted
		}
	}
	out.Initialized = in.Initialized
	out.Initialization.ControlPlaneInitialized = preserve.Initialization(in.Initialized)
	if in.V1Beta2 != nil && in.V1Beta2.Initialization != nil {
		out.Initialization.ControlPlaneInitialized = preserve.CloneBool(in.V1Beta2.Initialization.ControlPlaneInitialized)
	}
	if in.V1Beta2 != nil {
		out.Conditions = append([]metav1.Condition{}, in.V1Beta2.Conditions...)
	}
	if in.Conditions != nil {
		out.Deprecated = &v1beta3.OCIManagedControlPlaneDeprecatedStatus{V1Beta1: &v1beta3.OCIManagedControlPlaneV1Beta1DeprecatedStatus{}}
		out.Deprecated.V1Beta1.Conditions = preserve.LegacyConditionsToV1Beta2(in.Conditions)
	}
	return nil
}

// Convert_v1beta3_OCIManagedControlPlaneStatus_To_v1beta2_OCIManagedControlPlaneStatus maps canonical and legacy observations separately.
func Convert_v1beta3_OCIManagedControlPlaneStatus_To_v1beta2_OCIManagedControlPlaneStatus(in *v1beta3.OCIManagedControlPlaneStatus, out *OCIManagedControlPlaneStatus, s conversion.Scope) error {
	*out = OCIManagedControlPlaneStatus{}
	out.Ready = in.Ready
	out.Version = in.Version
	if in.AddonStatus != nil {
		out.AddonStatus = make(map[string]AddonStatus, len(in.AddonStatus))
		for name, value := range in.AddonStatus {
			var converted AddonStatus
			if err := Convert_v1beta3_AddonStatus_To_v1beta2_AddonStatus(&value, &converted, s); err != nil {
				return err
			}
			out.AddonStatus[name] = converted
		}
	}
	out.Initialized = in.Initialized
	if in.Conditions != nil {
		out.V1Beta2 = &OCIManagedControlPlaneV1Beta2Status{Conditions: preserve.CloneSlice(in.Conditions)}
	}
	if in.Deprecated != nil && in.Deprecated.V1Beta1 != nil {
		out.Conditions = preserve.LegacyConditionsToV1Beta1(in.Deprecated.V1Beta1.Conditions)
	}
	if out.V1Beta2 == nil {
		out.V1Beta2 = &OCIManagedControlPlaneV1Beta2Status{}
	}
	out.V1Beta2.Initialization = &ControlPlaneInitializationStatus{ControlPlaneInitialized: preserve.CloneBool(in.Initialization.ControlPlaneInitialized)}
	return nil
}

// Convert_v1beta2_OCIManagedControlPlane_To_v1beta3_OCIManagedControlPlane restores only fields absent from the legacy view.
func Convert_v1beta2_OCIManagedControlPlane_To_v1beta3_OCIManagedControlPlane(in *OCIManagedControlPlane, out *v1beta3.OCIManagedControlPlane, s conversion.Scope) error {
	if err := autoConvert_v1beta2_OCIManagedControlPlane_To_v1beta3_OCIManagedControlPlane(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	hasData, err := preserve.HasDataForVersion(in, v1beta3.GroupVersion.String())
	if err != nil {
		return err
	}
	if hasData {
		restored := &v1beta3.OCIManagedControlPlane{}
		if _, err := utilconversion.UnmarshalData(out, restored); err != nil {
			return err
		}
		if restored.Status.Deprecated != nil {
			if out.Status.Deprecated == nil {
				out.Status.Deprecated = &v1beta3.OCIManagedControlPlaneDeprecatedStatus{}
			}
			if restored.Status.Deprecated.V1Beta1 != nil && out.Status.Deprecated.V1Beta1 == nil {
				out.Status.Deprecated.V1Beta1 = &v1beta3.OCIManagedControlPlaneV1Beta1DeprecatedStatus{}
			}
		}
	}
	// Historical v1beta2 snapshots are not v3 data; current typed fields are authoritative.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return nil
}

// Convert_v1beta3_OCIManagedControlPlane_To_v1beta2_OCIManagedControlPlane preserves only representation details absent from typed v2 fields.
func Convert_v1beta3_OCIManagedControlPlane_To_v1beta2_OCIManagedControlPlane(in *v1beta3.OCIManagedControlPlane, out *OCIManagedControlPlane, s conversion.Scope) error {
	if err := autoConvert_v1beta3_OCIManagedControlPlane_To_v1beta2_OCIManagedControlPlane(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	status := map[string]interface{}{}
	if in.Status.Deprecated != nil && len(out.Status.Conditions) == 0 {
		deprecated := map[string]interface{}{}
		if in.Status.Deprecated.V1Beta1 != nil {
			deprecated["v1beta1"] = map[string]interface{}{}
		}
		status["deprecated"] = deprecated
	}
	return preserve.StoreData(out, v1beta3.GroupVersion.String(), nil, status)
}

// Convert_v1beta2_OCIClusterTemplate_To_v1beta3_OCIClusterTemplate converts typed template fields without a preservation snapshot.
func Convert_v1beta2_OCIClusterTemplate_To_v1beta3_OCIClusterTemplate(in *OCIClusterTemplate, out *v1beta3.OCIClusterTemplate, s conversion.Scope) error {
	if err := autoConvert_v1beta2_OCIClusterTemplate_To_v1beta3_OCIClusterTemplate(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	// Every template field is typed in both versions; discard only obsolete root snapshots.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return preserve.ValidateAnnotations(out)
}

// Convert_v1beta3_OCIClusterTemplate_To_v1beta2_OCIClusterTemplate converts typed template fields without a preservation snapshot.
func Convert_v1beta3_OCIClusterTemplate_To_v1beta2_OCIClusterTemplate(in *v1beta3.OCIClusterTemplate, out *OCIClusterTemplate, s conversion.Scope) error {
	if err := autoConvert_v1beta3_OCIClusterTemplate_To_v1beta2_OCIClusterTemplate(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	// Every template field is typed in both versions; discard only obsolete root snapshots.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return preserve.ValidateAnnotations(out)
}

// Convert_v1beta2_OCIMachineTemplate_To_v1beta3_OCIMachineTemplate converts typed template fields without a preservation snapshot.
func Convert_v1beta2_OCIMachineTemplate_To_v1beta3_OCIMachineTemplate(in *OCIMachineTemplate, out *v1beta3.OCIMachineTemplate, s conversion.Scope) error {
	if err := autoConvert_v1beta2_OCIMachineTemplate_To_v1beta3_OCIMachineTemplate(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	// Every template field is typed in both versions; discard only obsolete root snapshots.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return preserve.ValidateAnnotations(out)
}

// Convert_v1beta3_OCIMachineTemplate_To_v1beta2_OCIMachineTemplate converts typed template fields without a preservation snapshot.
func Convert_v1beta3_OCIMachineTemplate_To_v1beta2_OCIMachineTemplate(in *v1beta3.OCIMachineTemplate, out *OCIMachineTemplate, s conversion.Scope) error {
	if err := autoConvert_v1beta3_OCIMachineTemplate_To_v1beta2_OCIMachineTemplate(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	// Every template field is typed in both versions; discard only obsolete root snapshots.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return preserve.ValidateAnnotations(out)
}

// Convert_v1beta2_OCIManagedClusterTemplate_To_v1beta3_OCIManagedClusterTemplate converts typed template fields without a preservation snapshot.
func Convert_v1beta2_OCIManagedClusterTemplate_To_v1beta3_OCIManagedClusterTemplate(in *OCIManagedClusterTemplate, out *v1beta3.OCIManagedClusterTemplate, s conversion.Scope) error {
	if err := autoConvert_v1beta2_OCIManagedClusterTemplate_To_v1beta3_OCIManagedClusterTemplate(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	// Every template field is typed in both versions; discard only obsolete root snapshots.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return preserve.ValidateAnnotations(out)
}

// Convert_v1beta3_OCIManagedClusterTemplate_To_v1beta2_OCIManagedClusterTemplate converts typed template fields without a preservation snapshot.
func Convert_v1beta3_OCIManagedClusterTemplate_To_v1beta2_OCIManagedClusterTemplate(in *v1beta3.OCIManagedClusterTemplate, out *OCIManagedClusterTemplate, s conversion.Scope) error {
	if err := autoConvert_v1beta3_OCIManagedClusterTemplate_To_v1beta2_OCIManagedClusterTemplate(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	// Every template field is typed in both versions; discard only obsolete root snapshots.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return preserve.ValidateAnnotations(out)
}

// Convert_v1beta2_OCIManagedControlPlaneTemplate_To_v1beta3_OCIManagedControlPlaneTemplate converts typed template fields without a preservation snapshot.
func Convert_v1beta2_OCIManagedControlPlaneTemplate_To_v1beta3_OCIManagedControlPlaneTemplate(in *OCIManagedControlPlaneTemplate, out *v1beta3.OCIManagedControlPlaneTemplate, s conversion.Scope) error {
	if err := autoConvert_v1beta2_OCIManagedControlPlaneTemplate_To_v1beta3_OCIManagedControlPlaneTemplate(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	// Every template field is typed in both versions; discard only obsolete root snapshots.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return preserve.ValidateAnnotations(out)
}

// Convert_v1beta3_OCIManagedControlPlaneTemplate_To_v1beta2_OCIManagedControlPlaneTemplate converts typed template fields without a preservation snapshot.
func Convert_v1beta3_OCIManagedControlPlaneTemplate_To_v1beta2_OCIManagedControlPlaneTemplate(in *v1beta3.OCIManagedControlPlaneTemplate, out *OCIManagedControlPlaneTemplate, s conversion.Scope) error {
	if err := autoConvert_v1beta3_OCIManagedControlPlaneTemplate_To_v1beta2_OCIManagedControlPlaneTemplate(in, out, s); err != nil {
		return err
	}
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	// Every template field is typed in both versions; discard only obsolete root snapshots.
	delete(out.Annotations, utilconversion.DataAnnotation)
	return preserve.ValidateAnnotations(out)
}
