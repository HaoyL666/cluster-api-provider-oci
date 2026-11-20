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
	old "github.com/oracle/cluster-api-provider-oci/api/v1beta2"
	next "github.com/oracle/cluster-api-provider-oci/api/v1beta3"
	preserve "github.com/oracle/cluster-api-provider-oci/internal/conversion"
	utilconversion "sigs.k8s.io/cluster-api/util/conversion"
	"sigs.k8s.io/controller-runtime/pkg/conversion"
)

// ConvertTo converts OCICluster through the existing typed v2 mappings to the v3 hub.
func (src *OCICluster) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCICluster)
	source := src.DeepCopy()
	if err := rejectLegacyRuleIDs(source.Spec.NetworkSpec.Vcn.NetworkSecurityGroups); err != nil {
		return err
	}
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCICluster{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCICluster{}
		if err := old.Convert_v1beta3_OCICluster_To_v1beta2_OCICluster(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCICluster{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	if hasData {
		if err := utilconversion.MarshalData(saved, intermediate); err != nil {
			return err
		}
	}
	return old.Convert_v1beta2_OCICluster_To_v1beta3_OCICluster(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCICluster) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCICluster)
	intermediate := &old.OCICluster{}
	if err := old.Convert_v1beta3_OCICluster_To_v1beta2_OCICluster(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	return preserve.StoreSpecFields(source, dst, next.GroupVersion.String(),
		[]string{"networkSpec", "vcn", "networkSecurityGroup", "skip"},
		[]string{"networkSpec", "vcn", "natGateway", "skip"},
		[]string{"networkSpec", "vcn", "serviceGateway", "skip"},
		[]string{"networkSpec", "vcn", "internetGateway", "skip"},
		[]string{"networkSpec", "vcn", "routeTable", "skip"},
		[]string{"networkSpec", "apiServerLoadBalancer", "loadBalancerType"},
		[]string{"clientOverrides"},
	)
}

func (src *OCIClusterList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIClusterList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCICluster, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIClusterList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIClusterList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCICluster, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConvertTo converts OCIManagedCluster through the existing typed v2 mappings to the v3 hub.
func (src *OCIManagedCluster) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedCluster)
	source := src.DeepCopy()
	if err := rejectLegacyRuleIDs(source.Spec.NetworkSpec.Vcn.NetworkSecurityGroups); err != nil {
		return err
	}
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIManagedCluster{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIManagedCluster{}
		if err := old.Convert_v1beta3_OCIManagedCluster_To_v1beta2_OCIManagedCluster(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIManagedCluster{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	if hasData {
		if err := utilconversion.MarshalData(saved, intermediate); err != nil {
			return err
		}
	}
	return old.Convert_v1beta2_OCIManagedCluster_To_v1beta3_OCIManagedCluster(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIManagedCluster) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIManagedCluster)
	intermediate := &old.OCIManagedCluster{}
	if err := old.Convert_v1beta3_OCIManagedCluster_To_v1beta2_OCIManagedCluster(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	return preserve.StoreSpecFields(source, dst, next.GroupVersion.String(),
		[]string{"networkSpec", "vcn", "networkSecurityGroup", "skip"},
		[]string{"networkSpec", "vcn", "natGateway", "skip"},
		[]string{"networkSpec", "vcn", "serviceGateway", "skip"},
		[]string{"networkSpec", "vcn", "internetGateway", "skip"},
		[]string{"networkSpec", "vcn", "routeTable", "skip"},
		[]string{"networkSpec", "apiServerLoadBalancer", "loadBalancerType"},
		[]string{"hostUrl"},
	)
}

func (src *OCIManagedClusterList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedClusterList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIManagedCluster, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIManagedClusterList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIManagedClusterList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIManagedCluster, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConvertTo converts OCIMachine through the existing typed v2 mappings to the v3 hub.
func (src *OCIMachine) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIMachine)
	source := src.DeepCopy()
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIMachine{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIMachine{}
		if err := old.Convert_v1beta3_OCIMachine_To_v1beta2_OCIMachine(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIMachine{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	if hasData {
		if err := utilconversion.MarshalData(saved, intermediate); err != nil {
			return err
		}
	}
	return old.Convert_v1beta2_OCIMachine_To_v1beta3_OCIMachine(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIMachine) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIMachine)
	intermediate := &old.OCIMachine{}
	if err := old.Convert_v1beta3_OCIMachine_To_v1beta2_OCIMachine(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	return preserve.ValidateAnnotations(dst)
}

func (src *OCIMachineList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIMachineList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIMachine, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIMachineList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIMachineList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIMachine, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConvertTo converts OCIManagedControlPlane through the existing typed v2 mappings to the v3 hub.
func (src *OCIManagedControlPlane) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedControlPlane)
	source := src.DeepCopy()
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIManagedControlPlane{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIManagedControlPlane{}
		if err := old.Convert_v1beta3_OCIManagedControlPlane_To_v1beta2_OCIManagedControlPlane(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIManagedControlPlane{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	if hasData {
		if err := utilconversion.MarshalData(saved, intermediate); err != nil {
			return err
		}
	}
	return old.Convert_v1beta2_OCIManagedControlPlane_To_v1beta3_OCIManagedControlPlane(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIManagedControlPlane) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIManagedControlPlane)
	intermediate := &old.OCIManagedControlPlane{}
	if err := old.Convert_v1beta3_OCIManagedControlPlane_To_v1beta2_OCIManagedControlPlane(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	return preserve.StoreSpecFields(source, dst, next.GroupVersion.String(),
		[]string{"clusterType"},
		[]string{"addons"},
		[]string{"clusterOptions", "openIdConnectDiscovery"},
		[]string{"clusterOptions", "openIdConnectTokenAuthenticationConfig"},
	)
}

func (src *OCIManagedControlPlaneList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedControlPlaneList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIManagedControlPlane, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIManagedControlPlaneList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIManagedControlPlaneList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIManagedControlPlane, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConvertTo converts OCIClusterTemplate through the existing typed v2 mappings to the v3 hub.
func (src *OCIClusterTemplate) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIClusterTemplate)
	source := src.DeepCopy()
	if err := rejectLegacyRuleIDs(source.Spec.Template.Spec.NetworkSpec.Vcn.NetworkSecurityGroups); err != nil {
		return err
	}
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIClusterTemplate{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIClusterTemplate{}
		if err := old.Convert_v1beta3_OCIClusterTemplate_To_v1beta2_OCIClusterTemplate(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIClusterTemplate{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	return old.Convert_v1beta2_OCIClusterTemplate_To_v1beta3_OCIClusterTemplate(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIClusterTemplate) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIClusterTemplate)
	intermediate := &old.OCIClusterTemplate{}
	if err := old.Convert_v1beta3_OCIClusterTemplate_To_v1beta2_OCIClusterTemplate(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	return preserve.StoreSpecFields(source, dst, next.GroupVersion.String(),
		[]string{"template", "spec", "networkSpec", "vcn", "networkSecurityGroup", "skip"},
		[]string{"template", "spec", "networkSpec", "vcn", "natGateway", "skip"},
		[]string{"template", "spec", "networkSpec", "vcn", "serviceGateway", "skip"},
		[]string{"template", "spec", "networkSpec", "vcn", "internetGateway", "skip"},
		[]string{"template", "spec", "networkSpec", "vcn", "routeTable", "skip"},
		[]string{"template", "spec", "networkSpec", "apiServerLoadBalancer", "loadBalancerType"},
		[]string{"template", "spec", "clientOverrides"},
		[]string{"template", "spec", "availabilityDomains"},
	)
}

func (src *OCIClusterTemplateList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIClusterTemplateList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIClusterTemplate, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIClusterTemplateList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIClusterTemplateList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIClusterTemplate, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConvertTo converts OCIMachineTemplate through the existing typed v2 mappings to the v3 hub.
func (src *OCIMachineTemplate) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIMachineTemplate)
	source := src.DeepCopy()
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIMachineTemplate{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIMachineTemplate{}
		if err := old.Convert_v1beta3_OCIMachineTemplate_To_v1beta2_OCIMachineTemplate(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIMachineTemplate{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	return old.Convert_v1beta2_OCIMachineTemplate_To_v1beta3_OCIMachineTemplate(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIMachineTemplate) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIMachineTemplate)
	intermediate := &old.OCIMachineTemplate{}
	if err := old.Convert_v1beta3_OCIMachineTemplate_To_v1beta2_OCIMachineTemplate(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	return preserve.ValidateAnnotations(dst)
}

func (src *OCIMachineTemplateList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIMachineTemplateList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIMachineTemplate, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIMachineTemplateList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIMachineTemplateList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIMachineTemplate, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConvertTo converts OCIManagedClusterTemplate through the existing typed v2 mappings to the v3 hub.
func (src *OCIManagedClusterTemplate) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedClusterTemplate)
	source := src.DeepCopy()
	if err := rejectLegacyRuleIDs(source.Spec.Template.Spec.NetworkSpec.Vcn.NetworkSecurityGroups); err != nil {
		return err
	}
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIManagedClusterTemplate{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIManagedClusterTemplate{}
		if err := old.Convert_v1beta3_OCIManagedClusterTemplate_To_v1beta2_OCIManagedClusterTemplate(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIManagedClusterTemplate{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	return old.Convert_v1beta2_OCIManagedClusterTemplate_To_v1beta3_OCIManagedClusterTemplate(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIManagedClusterTemplate) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIManagedClusterTemplate)
	intermediate := &old.OCIManagedClusterTemplate{}
	if err := old.Convert_v1beta3_OCIManagedClusterTemplate_To_v1beta2_OCIManagedClusterTemplate(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	return preserve.StoreSpecFields(source, dst, next.GroupVersion.String(),
		[]string{"template", "spec", "networkSpec", "vcn", "networkSecurityGroup", "skip"},
		[]string{"template", "spec", "networkSpec", "vcn", "natGateway", "skip"},
		[]string{"template", "spec", "networkSpec", "vcn", "serviceGateway", "skip"},
		[]string{"template", "spec", "networkSpec", "vcn", "internetGateway", "skip"},
		[]string{"template", "spec", "networkSpec", "vcn", "routeTable", "skip"},
		[]string{"template", "spec", "networkSpec", "apiServerLoadBalancer", "loadBalancerType"},
		[]string{"template", "spec", "hostUrl"},
		[]string{"template", "spec", "availabilityDomains"},
	)
}

func (src *OCIManagedClusterTemplateList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedClusterTemplateList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIManagedClusterTemplate, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIManagedClusterTemplateList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIManagedClusterTemplateList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIManagedClusterTemplate, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConvertTo converts OCIManagedControlPlaneTemplate through the existing typed v2 mappings to the v3 hub.
func (src *OCIManagedControlPlaneTemplate) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedControlPlaneTemplate)
	source := src.DeepCopy()
	hasData, err := preserve.HasDataForVersion(source, next.GroupVersion.String())
	if err != nil {
		return err
	}
	saved := &next.OCIManagedControlPlaneTemplate{}
	if hasData {
		if _, err := utilconversion.UnmarshalData(source, saved); err != nil {
			return err
		}
		projected := &old.OCIManagedControlPlaneTemplate{}
		if err := old.Convert_v1beta3_OCIManagedControlPlaneTemplate_To_v1beta2_OCIManagedControlPlaneTemplate(saved, projected, nil); err != nil {
			return err
		}
		// Historical adapters restore only spec fields absent from v1.
		if err := utilconversion.MarshalData(projected, source); err != nil {
			return err
		}
	}
	intermediate := &old.OCIManagedControlPlaneTemplate{}
	if err := source.convertToV1Beta2(intermediate); err != nil {
		return err
	}
	return old.Convert_v1beta2_OCIManagedControlPlaneTemplate_To_v1beta3_OCIManagedControlPlaneTemplate(intermediate, dst, nil)
}

// ConvertFrom preserves v3-only spec data with the standard CAPI snapshot.
func (dst *OCIManagedControlPlaneTemplate) ConvertFrom(srcRaw conversion.Hub) error {
	source := srcRaw.(*next.OCIManagedControlPlaneTemplate)
	intermediate := &old.OCIManagedControlPlaneTemplate{}
	if err := old.Convert_v1beta3_OCIManagedControlPlaneTemplate_To_v1beta2_OCIManagedControlPlaneTemplate(source, intermediate, nil); err != nil {
		return err
	}
	if err := dst.convertFromV1Beta2(intermediate); err != nil {
		return err
	}
	return preserve.StoreSpecFields(source, dst, next.GroupVersion.String(),
		[]string{"template", "spec", "clusterType"},
		[]string{"template", "spec", "addons"},
		[]string{"template", "spec", "clusterOptions", "openIdConnectDiscovery"},
		[]string{"template", "spec", "clusterOptions", "openIdConnectTokenAuthenticationConfig"},
	)
}

func (src *OCIManagedControlPlaneTemplateList) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*next.OCIManagedControlPlaneTemplateList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]next.OCIManagedControlPlaneTemplate, len(src.Items))
	for i := range src.Items {
		if err := src.Items[i].ConvertTo(&dst.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (dst *OCIManagedControlPlaneTemplateList) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*next.OCIManagedControlPlaneTemplateList)
	dst.ListMeta = src.ListMeta
	dst.Items = make([]OCIManagedControlPlaneTemplate, len(src.Items))
	for i := range src.Items {
		if err := dst.Items[i].ConvertFrom(&src.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

func (src *OCIManagedClusterTemplate) convertToV1Beta2(dst *old.OCIManagedClusterTemplate) error {
	if err := Convert_v1beta1_OCIManagedClusterTemplate_To_v1beta2_OCIManagedClusterTemplate(src, dst, nil); err != nil {
		return err
	}
	restored := &old.OCIManagedClusterTemplate{}
	if ok, err := utilconversion.UnmarshalData(src, restored); err != nil || !ok {
		return err
	}
	target, saved := &dst.Spec.Template.Spec, &restored.Spec.Template.Spec
	target.AvailabilityDomains = saved.AvailabilityDomains
	target.ClientOverrides = saved.ClientOverrides
	target.NetworkSpec.Vcn.NetworkSecurityGroup.Skip = saved.NetworkSpec.Vcn.NetworkSecurityGroup.Skip
	target.NetworkSpec.Vcn.NATGateway.Skip = saved.NetworkSpec.Vcn.NATGateway.Skip
	target.NetworkSpec.Vcn.ServiceGateway.Skip = saved.NetworkSpec.Vcn.ServiceGateway.Skip
	target.NetworkSpec.Vcn.InternetGateway.Skip = saved.NetworkSpec.Vcn.InternetGateway.Skip
	target.NetworkSpec.Vcn.RouteTable.Skip = saved.NetworkSpec.Vcn.RouteTable.Skip
	target.NetworkSpec.APIServerLB.LoadBalancerType = saved.NetworkSpec.APIServerLB.LoadBalancerType
	return nil
}
func (dst *OCIManagedClusterTemplate) convertFromV1Beta2(src *old.OCIManagedClusterTemplate) error {
	if err := Convert_v1beta2_OCIManagedClusterTemplate_To_v1beta1_OCIManagedClusterTemplate(src, dst, nil); err != nil {
		return err
	}
	return nil
}
func (src *OCIManagedControlPlaneTemplate) convertToV1Beta2(dst *old.OCIManagedControlPlaneTemplate) error {
	if err := Convert_v1beta1_OCIManagedControlPlaneTemplate_To_v1beta2_OCIManagedControlPlaneTemplate(src, dst, nil); err != nil {
		return err
	}
	restored := &old.OCIManagedControlPlaneTemplate{}
	if ok, err := utilconversion.UnmarshalData(src, restored); err != nil || !ok {
		return err
	}
	dst.Spec.Template.Spec.ClusterType = restored.Spec.Template.Spec.ClusterType
	dst.Spec.Template.Spec.Addons = restored.Spec.Template.Spec.Addons
	dst.Spec.Template.Spec.ClusterOption.OpenIdConnectDiscovery = restored.Spec.Template.Spec.ClusterOption.OpenIdConnectDiscovery
	dst.Spec.Template.Spec.ClusterOption.OpenIdConnectTokenAuthenticationConfig = restored.Spec.Template.Spec.ClusterOption.OpenIdConnectTokenAuthenticationConfig
	return nil
}
func (dst *OCIManagedControlPlaneTemplate) convertFromV1Beta2(src *old.OCIManagedControlPlaneTemplate) error {
	if err := Convert_v1beta2_OCIManagedControlPlaneTemplate_To_v1beta1_OCIManagedControlPlaneTemplate(src, dst, nil); err != nil {
		return err
	}
	return nil
}
