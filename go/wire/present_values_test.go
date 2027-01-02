// SPDX-License-Identifier: Apache-2.0

package wire

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// presentValues has each type of contract 0.173.0 that got new fields.
func presentValues() map[string]any {
	return map[string]any{
		"AddLightArgs":                 &AddLightArgs{},
		"AssignAppearanceArgs":         &AssignAppearanceArgs{},
		"BodyCollectionInfo":           &BodyCollectionInfo{},
		"BodyInfo":                     &BodyInfo{},
		"CollectionsSetPropertiesArgs": &CollectionsSetPropertiesArgs{},
		"ContinuityTolerances":         &ContinuityTolerances{},
		"CreateWorkAxisArgs":           &CreateWorkAxisArgs{},
		"CreateWorkPlaneArgs":          &CreateWorkPlaneArgs{},
		"CreateWorkPointArgs":          &CreateWorkPointArgs{},
		"DeviationMapArgs":             &DeviationMapArgs{},
		"FilletSideReport":             &FilletSideReport{},
		"LightInfo":                    &LightInfo{},
		"MassPropertiesResult":         &MassPropertiesResult{},
		"ObjectTransformInfo":          &ObjectTransformInfo{},
		"SetLightArgs":                 &SetLightArgs{},
		"SurfaceReport":                &SurfaceReport{},
		"WorkAxisInfo":                 &WorkAxisInfo{},
		"WorkPlaneInfo":                &WorkPlaneInfo{},
		"WorkPointInfo":                &WorkPointInfo{},
	}
}

// TestPresentValuesKeepTheirJSON decodes a full value of each type, made with contract 0.173.0, and
// encodes it again: the text must be the same, thus no new field is in a value of an old host.
func TestPresentValuesKeepTheirJSON(t *testing.T) {
	raw, err := os.ReadFile("testdata/values_0_173_0.json")
	if err != nil {
		t.Fatal(err)
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(raw, &values); err != nil {
		t.Fatal(err)
	}
	for name, target := range presentValues() {
		if err := json.Unmarshal(values[name], target); err != nil {
			t.Errorf("decode %s: %v", name, err)
			continue
		}
		var want bytes.Buffer
		_ = json.Compact(&want, values[name])
		if got, _ := json.Marshal(target); string(got) != want.String() {
			t.Errorf("%s: got %s, want %s", name, got, want.String())
		}
	}
}
