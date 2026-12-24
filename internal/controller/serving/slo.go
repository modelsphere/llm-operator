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

// sloRequirementGroups are the API groups whose LLMSLORequirement objects
// name the SLO a release renders for itself.
var sloRequirementGroups = map[string]struct{}{
	"inference.modelsphere.dev": {},
	"inference.x-k8s.io":        {},
}

// sloNameFromManifest reads the SLO name from a multi-document helm manifest.
// An LLMSLORequirement in inference.modelsphere.dev or inference.x-k8s.io wins,
// and its metadata.name is the result. Otherwise the first ModelRoute in a
// routing group with a non-empty spec.slo.name is used exactly as rendered
// (it may be "ns/name" when the route points at another namespace).
// No match returns "". A document that does not decode is an error.
func sloNameFromManifest(manifest string) (string, error) {
	reader := k8syaml.NewYAMLReader(bufio.NewReader(strings.NewReader(manifest)))
	var routeName string
	for {
		doc, err := reader.Read()
		if err == io.EOF {
			return routeName, nil
		}
		if err != nil {
			return "", fmt.Errorf("decode manifest: %w", err)
		}
		if len(bytes.TrimSpace(doc)) == 0 {
			continue
		}
		obj := map[string]any{}
		if err := k8syaml.Unmarshal(doc, &obj); err != nil {
			return "", fmt.Errorf("decode manifest: %w", err)
		}
		if len(obj) == 0 {
			continue
		}
		u := &unstructured.Unstructured{Object: obj}
		group, _, _ := strings.Cut(u.GetAPIVersion(), "/")
		switch u.GetKind() {
		case sloRequirementKind:
			if _, ok := sloRequirementGroups[group]; !ok {
				continue
			}
			if name := u.GetName(); name != "" {
				return name, nil
			}
		case modelRouteKind:
			if routeName != "" {
				continue
			}
			if _, ok := modelRouteGroups[group]; !ok {
				continue
			}
			name, found, err := unstructured.NestedString(u.Object, "spec", "slo", "name")
			if err != nil || !found || name == "" {
				continue
			}
			routeName = name
		}
	}
}

// setSLOStatus sets status.slo from a rendered helm manifest.
// It reports whether the value changed. A manifest that does not decode is
// logged and leaves status.slo unchanged.
func setSLOStatus(ctx context.Context, obj *servingv1alpha1.LLMService, manifest string) bool {
	name, err := sloNameFromManifest(manifest)
	if err != nil {
		logf.FromContext(ctx).Error(err, "Could not read SLO name from helm manifest")
		return false
	}
	next := sloStatus(name)
	if sloEqual(obj.Status.SLO, next) {
		return false
	}
	obj.Status.SLO = next
	return true
}

func sloStatus(name string) *servingv1alpha1.LLMServiceSLOStatus {
	if name == "" {
		return nil
	}
	return &servingv1alpha1.LLMServiceSLOStatus{Name: name}
}

func sloEqual(a, b *servingv1alpha1.LLMServiceSLOStatus) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Name == b.Name
}
