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
	"fmt"
	preserve "github.com/oracle/cluster-api-provider-oci/internal/conversion"
	legacy "sigs.k8s.io/cluster-api/api/core/v1beta1"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sort"
	"unicode/utf8"
)

func failureDomainsToList(in legacy.FailureDomains) ([]clusterv1.FailureDomain, error) {
	if in == nil {
		return nil, nil
	}
	names := make([]string, 0, len(in))
	for name := range in {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]clusterv1.FailureDomain, 0, len(in))
	for _, name := range names {
		if name == "" || utf8.RuneCountInString(name) > 256 {
			return nil, fmt.Errorf("failure domain name is not representable in v1beta3: %q", name)
		}
		value := in[name]
		controlPlane := value.ControlPlane
		out = append(out, clusterv1.FailureDomain{Name: name, ControlPlane: &controlPlane, Attributes: preserve.CloneMap(value.Attributes)})
	}
	return out, nil
}

func failureDomainsToMap(in []clusterv1.FailureDomain) (legacy.FailureDomains, error) {
	if in == nil {
		return nil, nil
	}
	out := make(legacy.FailureDomains, len(in))
	for _, domain := range in {
		if domain.Name == "" || utf8.RuneCountInString(domain.Name) > 256 {
			return nil, fmt.Errorf("invalid failure domain name %q", domain.Name)
		}
		if _, exists := out[domain.Name]; exists {
			return nil, fmt.Errorf("duplicate failure domain name %q", domain.Name)
		}
		controlPlane := domain.ControlPlane != nil && *domain.ControlPlane
		out[domain.Name] = legacy.FailureDomainSpec{ControlPlane: controlPlane, Attributes: preserve.CloneMap(domain.Attributes)}
	}
	return out, nil
}
