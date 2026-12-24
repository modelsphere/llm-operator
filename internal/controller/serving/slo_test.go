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
	"testing"

	servingv1alpha1 "github.com/modelsphere/llm-operator/api/serving/v1alpha1"
)

func TestSLO(t *testing.T) {
	route := "apiVersion: routing.modelsphere.dev/v1alpha1\nkind: ModelRoute\nmetadata: {name: r}\nspec: {slo: {name: ns/name}}\n"
	req := "apiVersion: inference.modelsphere.dev/v1alpha1\nkind: LLMSLORequirement\nmetadata: {name: lat}\n"
	none := "apiVersion: v1\nkind: ConfigMap\nmetadata: {name: x}\n"
	cases := []struct{ in, want string }{{route + "---\n" + req, "lat"}, {route, "ns/name"}, {none, ""}}
	for _, tc := range cases {
		if got, err := sloNameFromManifest(tc.in); err != nil || got != tc.want {
			t.Fatalf("got %q, %v; want %q", got, err, tc.want)
		}
	}
	obj := &servingv1alpha1.LLMService{}
	setSLOStatus(t.Context(), obj, route)
	if obj.Status.SLO == nil || obj.Status.SLO.Name != "ns/name" {
		t.Fatalf("set %#v", obj.Status.SLO)
	}
	setSLOStatus(t.Context(), obj, none)
	if obj.Status.SLO != nil {
		t.Fatalf("clear %#v", obj.Status.SLO)
	}
}
