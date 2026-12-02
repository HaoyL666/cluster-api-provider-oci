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
	"context"
	"encoding/json"
	"net/http"

	jsonpatch "gomodules.xyz/jsonpatch/v2"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// +kubebuilder:webhook:verbs=update,path=/mutate-capoci-legacy-status,mutating=true,failurePolicy=fail,matchPolicy=Exact,groups=infrastructure.cluster.x-k8s.io,resources=ociclusters/status;ocimachines/status;ocimanagedclusters/status;ocimanagedcontrolplanes/status;ocimachinepools/status;ocimanagedmachinepools/status;ocivirtualmachinepools/status;ocimachinepoolmachines/status,versions=v1beta1;v1beta2,name=legacystatus.infrastructure.cluster.x-k8s.io,sideEffects=None,admissionReviewVersions=v1

// RegisterLegacyStatusWebhook preserves status fields that older typed clients
// omit on a full status update. OldObject is the API server's previous state.
func RegisterLegacyStatusWebhook(server webhook.Server) {
	server.Register("/mutate-capoci-legacy-status", &admission.Webhook{Handler: admission.HandlerFunc(preserveLegacyStatus)})
}

func preserveLegacyStatus(_ context.Context, req admission.Request) admission.Response {
	type bridge struct {
		Initialization map[string]*bool           `json:"initialization"`
		AddonStatus    map[string]json.RawMessage `json:"addonStatus"`
	}
	type status struct {
		Ready       bool    `json:"ready"`
		Initialized bool    `json:"initialized"`
		V1Beta2     *bridge `json:"v1beta2"`
	}
	var incoming, previous struct {
		Status *status `json:"status"`
	}
	if err := json.Unmarshal(req.Object.Raw, &incoming); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	var current *bridge
	if incoming.Status != nil {
		current = incoming.Status.V1Beta2
	}
	var initialization map[string]*bool
	if current != nil {
		initialization = current.Initialization
	}
	field := "provisioned"
	controlPlane := req.Kind.Kind == "OCIManagedControlPlane"
	if controlPlane {
		field = "controlPlaneInitialized"
	}
	missingMilestone := initialization[field] == nil
	// A client that carries the initialization wrapper may intentionally clear
	// addonStatus. The v1beta2 API also exposes addonStatus at the top level.
	missingAddonStatus := initialization == nil && controlPlane && req.Kind.Version == "v1beta1" && (current == nil || current.AddonStatus == nil)
	if !missingMilestone && !missingAddonStatus {
		return admission.Allowed("")
	}
	if err := json.Unmarshal(req.OldObject.Raw, &previous); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	old := previous.Status
	if old == nil {
		return admission.Allowed("")
	}

	completed := old.Ready
	if controlPlane {
		completed = old.Initialized
	}
	// Objects still in legacy storage may have only Ready or Initialized.
	if old.V1Beta2 != nil && old.V1Beta2.Initialization != nil {
		completed = ptr.Deref(old.V1Beta2.Initialization[field], false)
	}

	fields := map[string]interface{}{}
	if missingMilestone && completed {
		if initialization == nil {
			initialization = make(map[string]*bool)
		}
		initialization[field] = ptr.To(true)
		fields["initialization"] = initialization
	}
	if missingAddonStatus && old.V1Beta2 != nil && len(old.V1Beta2.AddonStatus) > 0 {
		fields["addonStatus"] = old.V1Beta2.AddonStatus
	}
	if len(fields) == 0 {
		return admission.Allowed("")
	}
	if incoming.Status == nil {
		return admission.Patched("", jsonpatch.NewOperation("add", "/status", map[string]interface{}{"v1beta2": fields}))
	}
	if current == nil {
		return admission.Patched("", jsonpatch.NewOperation("add", "/status/v1beta2", fields))
	}
	var patches []jsonpatch.Operation
	for name, value := range fields {
		patches = append(patches, jsonpatch.NewOperation("add", "/status/v1beta2/"+name, value))
	}
	return admission.Patched("", patches...)
}
