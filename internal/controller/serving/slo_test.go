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

	"github.com/modelsphere/llm-operator/internal/testutil/cases"
)

type sloManifestCase struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Inputs      struct {
		Manifest string `json:"manifest"`
	} `json:"inputs"`
	Expected struct {
		Name string `json:"name"`
	} `json:"expected"`
}

func TestSLONameFromManifest(t *testing.T) {
	cases.Run(t, "testdata/helpers/sloNameFromManifest", func(t *testing.T, tc sloManifestCase) {
		got, err := sloNameFromManifest(tc.Inputs.Manifest)
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		if got != tc.Expected.Name {
			t.Fatalf("name = %q, want %q", got, tc.Expected.Name)
		}
	})
}
