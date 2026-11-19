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

package v1beta1

import (
	old "github.com/oracle/cluster-api-provider-oci/exp/api/v1beta2"
	next "github.com/oracle/cluster-api-provider-oci/exp/api/v1beta3"
	preserve "github.com/oracle/cluster-api-provider-oci/internal/conversion"
	utilconversion "sigs.k8s.io/cluster-api/util/conversion"
	"sigs.k8s.io/controller-runtime/pkg/conversion"
)

// ConvertTo converts OCIMachinePool through the existing typed v2 mappings to the v3 hub.
func (src *OCIMachinePool) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIMachinePool)
	source := src.DeepCopy()
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIMachinePool{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIMachinePool{}
		if err := old.Convert_v1beta3_OCIMachinePool_To_v1beta2_OCIMachinePool(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIMachinePool{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	if hasData {
		if err := utilconversion.MarshalData(saved, intermediate); err != nil {
			return err
		}
	}
	return old.Convert_v1beta2_OCIMachinePool_To_v1beta3_OCIMachinePool(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIMachinePool) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIMachinePool)
	intermediate := &old.OCIMachinePool{}
	if err := old.Convert_v1beta3_OCIMachinePool_To_v1beta2_OCIMachinePool(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	// The v2 conversion already wrote the v3 snapshot; typed metadata carries it forward.
	return preserve.ValidateAnnotations(dst)
}

func (src *OCIMachinePoolList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIMachinePoolList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIMachinePool, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIMachinePoolList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIMachinePoolList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIMachinePool, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConvertTo converts OCIManagedMachinePool through the existing typed v2 mappings to the v3 hub.
func (src *OCIManagedMachinePool) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedMachinePool)
	source := src.DeepCopy()
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIManagedMachinePool{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIManagedMachinePool{}
		if err := old.Convert_v1beta3_OCIManagedMachinePool_To_v1beta2_OCIManagedMachinePool(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIManagedMachinePool{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	if hasData {
		if err := utilconversion.MarshalData(saved, intermediate); err != nil {
			return err
		}
	}
	return old.Convert_v1beta2_OCIManagedMachinePool_To_v1beta3_OCIManagedMachinePool(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIManagedMachinePool) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIManagedMachinePool)
	intermediate := &old.OCIManagedMachinePool{}
	if err := old.Convert_v1beta3_OCIManagedMachinePool_To_v1beta2_OCIManagedMachinePool(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	// The v2 conversion already wrote the v3 snapshot; typed metadata carries it forward.
	return preserve.ValidateAnnotations(dst)
}

func (src *OCIManagedMachinePoolList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedMachinePoolList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIManagedMachinePool, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIManagedMachinePoolList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIManagedMachinePoolList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIManagedMachinePool, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConvertTo converts OCIVirtualMachinePool through the existing typed v2 mappings to the v3 hub.
func (src *OCIVirtualMachinePool) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIVirtualMachinePool)
	source := src.DeepCopy()
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIVirtualMachinePool{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIVirtualMachinePool{}
		if err := old.Convert_v1beta3_OCIVirtualMachinePool_To_v1beta2_OCIVirtualMachinePool(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIVirtualMachinePool{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	if hasData {
		if err := utilconversion.MarshalData(saved, intermediate); err != nil {
			return err
		}
	}
	return old.Convert_v1beta2_OCIVirtualMachinePool_To_v1beta3_OCIVirtualMachinePool(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIVirtualMachinePool) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIVirtualMachinePool)
	intermediate := &old.OCIVirtualMachinePool{}
	if err := old.Convert_v1beta3_OCIVirtualMachinePool_To_v1beta2_OCIVirtualMachinePool(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	// The v2 conversion already wrote the v3 snapshot; typed metadata carries it forward.
	return preserve.ValidateAnnotations(dst)
}

func (src *OCIVirtualMachinePoolList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIVirtualMachinePoolList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIVirtualMachinePool, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIVirtualMachinePoolList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIVirtualMachinePoolList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIVirtualMachinePool, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConvertTo converts OCIMachinePoolMachine through the existing typed v2 mappings to the v3 hub.
func (src *OCIMachinePoolMachine) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIMachinePoolMachine)
	source := src.DeepCopy()
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIMachinePoolMachine{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIMachinePoolMachine{}
		if err := old.Convert_v1beta3_OCIMachinePoolMachine_To_v1beta2_OCIMachinePoolMachine(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIMachinePoolMachine{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	if hasData {
		if err := utilconversion.MarshalData(saved, intermediate); err != nil {
			return err
		}
	}
	return old.Convert_v1beta2_OCIMachinePoolMachine_To_v1beta3_OCIMachinePoolMachine(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIMachinePoolMachine) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIMachinePoolMachine)
	intermediate := &old.OCIMachinePoolMachine{}
	if err := old.Convert_v1beta3_OCIMachinePoolMachine_To_v1beta2_OCIMachinePoolMachine(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	// The v2 conversion already wrote the v3 snapshot; typed metadata carries it forward.
	return preserve.ValidateAnnotations(dst)
}

func (src *OCIMachinePoolMachineList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIMachinePoolMachineList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIMachinePoolMachine, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIMachinePoolMachineList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIMachinePoolMachineList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIMachinePoolMachine, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConvertTo converts OCIManagedMachinePoolTemplate through the existing typed v2 mappings to the v3 hub.
func (src *OCIManagedMachinePoolTemplate) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedMachinePoolTemplate)
	source := src.DeepCopy()
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIManagedMachinePoolTemplate{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIManagedMachinePoolTemplate{}
		if err := old.Convert_v1beta3_OCIManagedMachinePoolTemplate_To_v1beta2_OCIManagedMachinePoolTemplate(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIManagedMachinePoolTemplate{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	return old.Convert_v1beta2_OCIManagedMachinePoolTemplate_To_v1beta3_OCIManagedMachinePoolTemplate(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIManagedMachinePoolTemplate) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIManagedMachinePoolTemplate)
	intermediate := &old.OCIManagedMachinePoolTemplate{}
	if err := old.Convert_v1beta3_OCIManagedMachinePoolTemplate_To_v1beta2_OCIManagedMachinePoolTemplate(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	snapshot := source.DeepCopy()
	snapshot.APIVersion = next.GroupVersion.String()
	if err := utilconversion.MarshalData(snapshot, dst); err != nil {
		return err
	}
	return preserve.ValidateAnnotations(dst)
}

func (src *OCIManagedMachinePoolTemplateList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedMachinePoolTemplateList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIManagedMachinePoolTemplate, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIManagedMachinePoolTemplateList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIManagedMachinePoolTemplateList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIManagedMachinePoolTemplate, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (src *OCIManagedMachinePoolTemplate) convertToV1Beta2(dst *old.OCIManagedMachinePoolTemplate) error {
	if err := Convert_v1beta1_OCIManagedMachinePoolTemplate_To_v1beta2_OCIManagedMachinePoolTemplate(src, dst, nil); err != nil {
		return err
	}
	restored := &old.OCIManagedMachinePoolTemplate{}
	if ok, err := utilconversion.UnmarshalData(src, restored); err != nil || !ok {
		return err
	}
	dst.Spec.Template.Spec.NodePoolCyclingDetails = restored.Spec.Template.Spec.NodePoolCyclingDetails
	return nil
}
func (dst *OCIManagedMachinePoolTemplate) convertFromV1Beta2(src *old.OCIManagedMachinePoolTemplate) error {
	if err := Convert_v1beta2_OCIManagedMachinePoolTemplate_To_v1beta1_OCIManagedMachinePoolTemplate(src, dst, nil); err != nil {
		return err
	}
	return nil
}
