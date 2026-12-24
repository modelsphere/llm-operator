/*
Copyright 2026.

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

package serving

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	k8syaml "k8s.io/apimachinery/pkg/util/yaml"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	servingv1alpha1 "github.com/modelsphere/llm-operator/api/serving/v1alpha1"
)

const sloRequirementKind = "LLMSLORequirement"

// sloRequirementGroups are the API groups whose LLMSLORequirement names the
// SLO a release renders.
var sloRequirementGroups = map[string]struct{}{
	"inference.modelsphere.dev": {},
	"inference.x-k8s.io":        {},
}

// walkManifest calls fn for each decoded document. Empty documents are
// skipped. A document that does not decode is an error.
func walkManifest(manifest string, fn func(*unstructured.Unstructured) error) error {
	reader := k8syaml.NewYAMLReader(bufio.NewReader(strings.NewReader(manifest)))
	for {
		doc, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("decode manifest: %w", err)
		}
		if len(bytes.TrimSpace(doc)) == 0 {
			continue
		}
		obj := map[string]any{}
		if err := k8syaml.Unmarshal(doc, &obj); err != nil {
			return fmt.Errorf("decode manifest: %w", err)
		}
		if len(obj) == 0 {
			continue
		}
		if err := fn(&unstructured.Unstructured{Object: obj}); err != nil {
			return err
		}
	}
}

// sloNameFromManifest returns the SLO name a release renders. An
// LLMSLORequirement (inference.modelsphere.dev or inference.x-k8s.io) wins
// via metadata.name; otherwise the first routing-group ModelRoute with a
// non-empty spec.slo.name is copied as written (it may be "ns/name").
func sloNameFromManifest(manifest string) (string, error) {
	var requirement, route string
	err := walkManifest(manifest, func(u *unstructured.Unstructured) error {
		group, _, _ := strings.Cut(u.GetAPIVersion(), "/")
		_, reqGroup := sloRequirementGroups[group]
		_, routeGroup := modelRouteGroups[group]
		switch {
		case u.GetKind() == sloRequirementKind && requirement == "" && reqGroup:
			requirement = u.GetName()
		case u.GetKind() == modelRouteKind && route == "" && routeGroup:
			if name, _, _ := unstructured.NestedString(u.Object, "spec", "slo", "name"); name != "" {
				route = name
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if requirement != "" {
		return requirement, nil
	}
	return route, nil
}

// setSLOStatus sets status.slo from manifest. A decode error is logged and
// leaves status.slo unchanged. An empty name clears it.
func setSLOStatus(ctx context.Context, obj *servingv1alpha1.LLMService, manifest string) {
	name, err := sloNameFromManifest(manifest)
	if err != nil {
		logf.FromContext(ctx).Error(err, "Could not read SLO name from helm manifest")
		return
	}
	if name == "" {
		obj.Status.SLO = nil
		return
	}
	obj.Status.SLO = &servingv1alpha1.LLMServiceSLOStatus{Name: name}
}
