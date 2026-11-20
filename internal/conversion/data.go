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

// Package conversion provides shared helpers for API conversion.
package conversion

import (
	"encoding/json"
	"fmt"

	apivalidation "k8s.io/apimachinery/pkg/api/validation"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"
	clusterv1beta1 "sigs.k8s.io/cluster-api/api/core/v1beta1"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	utilconversion "sigs.k8s.io/cluster-api/util/conversion"
)

// conversionData is a partial hub object in CAPI's standard annotation format.
// Only fields which cannot round-trip through the typed view belong here.
type conversionData struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              map[string]interface{} `json:"spec,omitempty"`
	Status            map[string]interface{} `json:"status,omitempty"`
}

// StoreData replaces obsolete snapshots with only the remaining lossy fields.
// Objects fully represented by typed conversions need no preservation annotation.
func StoreData(to metav1.Object, apiVersion string, spec, status map[string]interface{}) error {
	delete(to.GetAnnotations(), utilconversion.DataAnnotation)
	if len(spec) != 0 || len(status) != 0 {
		snapshot := &conversionData{TypeMeta: metav1.TypeMeta{APIVersion: apiVersion}, Spec: spec, Status: status}
		if err := utilconversion.MarshalData(snapshot, to); err != nil {
			return err
		}
	}
	return ValidateAnnotations(to)
}

// StoreSpecFields supplements the v2 conversion's small status snapshot with
// explicit spec fields missing from v1. Paths are relative to the hub spec.
func StoreSpecFields(from, to metav1.Object, apiVersion string, paths ...[]string) error {
	data, err := runtime.DefaultUnstructuredConverter.ToUnstructured(from)
	if err != nil {
		return err
	}
	spec := map[string]interface{}{}
	for _, path := range paths {
		value, found, err := unstructured.NestedFieldCopy(data, append([]string{"spec"}, path...)...)
		if err != nil {
			return err
		}
		if found {
			if err := unstructured.SetNestedField(spec, value, path...); err != nil {
				return err
			}
		}
	}
	previous := &conversionData{}
	if _, err := utilconversion.UnmarshalData(to, previous); err != nil {
		return err
	}
	return StoreData(to, apiVersion, spec, previous.Status)
}

// HasDataForVersion distinguishes new snapshots from historical v1beta2 payloads.
// CAPI's standard snapshot includes apiVersion when the source TypeMeta is set.
func HasDataForVersion(from metav1.Object, apiVersion string) (bool, error) {
	raw, exists := from.GetAnnotations()[utilconversion.DataAnnotation]
	if !exists {
		return false, nil
	}
	var version metav1.TypeMeta
	if err := json.Unmarshal([]byte(raw), &version); err != nil {
		return false, err
	}
	return version.APIVersion == apiVersion, nil
}

// ValidateAnnotations rejects snapshots which exceed Kubernetes' annotation limit.
func ValidateAnnotations(to metav1.Object) error {
	if errs := apivalidation.ValidateAnnotations(to.GetAnnotations(), field.NewPath("metadata", "annotations")); len(errs) > 0 {
		return fmt.Errorf("conversion data is not representable in annotations: %w", errs.ToAggregate())
	}
	return nil
}

// Initialization seeds a milestone from an authoritative legacy readiness value.
// A present typed bridge takes precedence over this fallback.
func Initialization(legacyReady bool) *bool {
	if !legacyReady {
		return nil
	}
	initialized := true
	return &initialized
}

// CloneBool prevents conversions from sharing mutable initialization state.
func CloneBool(in *bool) *bool {
	if in == nil {
		return nil
	}
	value := *in
	return &value
}

// CloneSlice preserves nil versus empty slices while breaking slice aliasing.
func CloneSlice[T any](in []T) []T {
	if in == nil {
		return nil
	}
	out := make([]T, len(in))
	copy(out, in)
	return out
}

// CloneMap preserves nil versus empty string maps.
func CloneMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

// LegacyConditionsToV1Beta2 converts the legacy condition Go representation without changing its wire fields.
func LegacyConditionsToV1Beta2(in clusterv1beta1.Conditions) clusterv1.Conditions {
	if in == nil {
		return nil
	}
	var out clusterv1.Conditions
	clusterv1beta1.Convert_v1beta1_Conditions_To_v1beta2_Deprecated_V1Beta1_Conditions(&in, &out)
	return out
}

// LegacyConditionsToV1Beta1 restores conditions for retained provider APIs.
func LegacyConditionsToV1Beta1(in clusterv1.Conditions) clusterv1beta1.Conditions {
	if in == nil {
		return nil
	}
	var out clusterv1beta1.Conditions
	clusterv1beta1.Convert_v1beta2_Deprecated_V1Beta1_Conditions_To_v1beta1_Conditions(&in, &out)
	return out
}
