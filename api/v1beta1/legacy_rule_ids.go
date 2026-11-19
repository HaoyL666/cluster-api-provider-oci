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

import "fmt"

// These deprecated IDs are unused by reconciliation and have no v2/v3 representation.
// Refuse a lossy automatic conversion so an operator can review still-present values.
func rejectLegacyRuleIDs(groups []*NSG) error {
	for _, group := range groups {
		if group == nil {
			continue
		}
		for _, rule := range group.IngressRules {
			if rule.ID != nil && *rule.ID != "" {
				return fmt.Errorf("cannot convert deprecated ingress rule ID %q: review and clear unused v1beta1 rule IDs before upgrading", *rule.ID)
			}
		}
		for _, rule := range group.EgressRules {
			if rule.ID != nil && *rule.ID != "" {
				return fmt.Errorf("cannot convert deprecated egress rule ID %q: review and clear unused v1beta1 rule IDs before upgrading", *rule.ID)
			}
		}
	}
	return nil
}
