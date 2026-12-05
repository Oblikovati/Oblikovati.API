// SPDX-License-Identifier: Apache-2.0

package wire

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestCoordinateFrameEditPreservesIndependentChanges(t *testing.T) {
	cases := []struct {
		edit             SketchCoordinateFrameEdit
		required, absent string
	}{
		{SketchCoordinateFrameEdit{SketchIndex: 1, Origin: &SketchFrameOrigin{Position: []float64{1, 2, 3}}}, `"origin":{"position":[1,2,3]}`, `"alignment"`},
		{SketchCoordinateFrameEdit{SketchIndex: 1, Alignment: &SketchAxisAlignment{Axis: "origin/axis/z"}}, `"axisIsX":false`, `"origin"`},
	}
	for _, sample := range cases {
		encoded, err := json.Marshal(sample.edit)
		if err != nil || !strings.Contains(string(encoded), sample.required) || strings.Contains(string(encoded), sample.absent) {
			t.Fatalf("edit %v encoded %s error %v: expected %s and no %s", sample.edit, encoded, err, sample.required, sample.absent)
		}
	}
}

func TestCoordinateFrameOriginReferenceRoundTrip(t *testing.T) {
	for _, origin := range []SketchFrameOrigin{{DatumRef: "point/17"}, {TopologyKey: "4f4b524b"}, {SketchEntityKey: "named-sketch-point"}} {
		input := SketchCoordinateFrameEdit{SketchIndex: 3, Origin: &origin}
		encoded, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		var decoded SketchCoordinateFrameEdit
		if err := json.Unmarshal(encoded, &decoded); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(decoded, input) {
			t.Fatalf("origin %+v: expected %+v", decoded.Origin, origin)
		}
	}
}

func TestCoordinateFrameExpectedGenerationDistinguishesZeroFromOmission(t *testing.T) {
	zero := uint64(0)
	edit := SketchCoordinateFrameEdit{SketchIndex: 1, ExpectedGeneration: &zero, Origin: &SketchFrameOrigin{Position: []float64{1, 2, 3}}}
	encoded, err := json.Marshal(edit)
	if err != nil || !strings.Contains(string(encoded), `"expectedGeneration":0`) {
		t.Fatalf("encoded %s error %v: expected explicit generation zero", encoded, err)
	}
}
