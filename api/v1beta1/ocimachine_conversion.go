/*
Copyright (c) 2022, Oracle and/or its affiliates.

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

package v1beta1

import (
	"github.com/oracle/cluster-api-provider-oci/api/v1beta2"
	utilconversion "sigs.k8s.io/cluster-api/util/conversion"
)

// ConvertTo converts the v1beta1 OCIMachine receiver to a v1beta2 OCIMachine.
func (src *OCIMachine) convertToV1Beta2(dst *v1beta2.OCIMachine) error {
	if err := Convert_v1beta1_OCIMachine_To_v1beta2_OCIMachine(src, dst, nil); err != nil {
		return err
	}

	// Manually restore data.
	restored := &v1beta2.OCIMachine{}
	if ok, err := utilconversion.UnmarshalData(src, restored); err != nil || !ok {
		return err
	}

	return nil
}

// ConvertFrom converts the v1beta2 OCIMachine to a v1beta1 OCIMachine.
func (dst *OCIMachine) convertFromV1Beta2(src *v1beta2.OCIMachine) error {
	if err := Convert_v1beta2_OCIMachine_To_v1beta1_OCIMachine(src, dst, nil); err != nil {
		return err
	}

	return nil
}

// ConvertTo converts the v1beta1 OCIMachineTemplate receiver to a v1beta2 OCIMachineTemplate.
func (r *OCIMachineTemplate) convertToV1Beta2(dst *v1beta2.OCIMachineTemplate) error {

	if err := Convert_v1beta1_OCIMachineTemplate_To_v1beta2_OCIMachineTemplate(r, dst, nil); err != nil {
		return err
	}

	// Manually restore data.
	restored := &v1beta2.OCIMachineTemplate{}
	if ok, err := utilconversion.UnmarshalData(r, restored); err != nil || !ok {
		return err
	}

	return nil
}

// ConvertFrom converts the v1beta2 OCIMachineTemplate receiver to a v1beta1 OCIMachineTemplate.
func (r *OCIMachineTemplate) convertFromV1Beta2(src *v1beta2.OCIMachineTemplate) error {

	if err := Convert_v1beta2_OCIMachineTemplate_To_v1beta1_OCIMachineTemplate(src, r, nil); err != nil {
		return err
	}

	return nil
}
