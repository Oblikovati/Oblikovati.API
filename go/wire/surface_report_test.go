// SPDX-License-Identifier: Apache-2.0

package wire

import (
	"encoding/json"
	"testing"
)

// TestSurfaceReportTellsZeroFromNotMeasured checks that a measured deviation of 0 stays in the
// JSON, and that outputs without a report keep the JSON that they had before.
func TestSurfaceReportTellsZeroFromNotMeasured(t *testing.T) {
	zero := 0.0
	cases := []struct {
		name    string
		outputs FeatureOutputs
		want    string
	}{
		{"no report", FeatureOutputs{BodyKey: "body/1"}, `{"bodyKey":"body/1"}`},
		{"measured zero", FeatureOutputs{SurfaceReport: &SurfaceReport{MaxDeviation: &zero}}, `{"surfaceReport":{"maxDeviation":0}}`},
		{
			"rate not measured",
			FeatureOutputs{SurfaceReport: &SurfaceReport{Alignment: &SurfaceAlignmentReport{Requested: "g2", Achieved: "g1", MaxG2CurvDiff: 0.2}}},
			`{"surfaceReport":{"alignment":{"requested":"g2","achieved":"g1","maxG0Gap":0,"maxG1AngleDeg":0,"maxG2CurvDiff":0.2}}}`,
		},
	}
	for _, c := range cases {
		got, err := json.Marshal(c.outputs)
		if err != nil || string(got) != c.want {
			t.Errorf("%s: got %s (%v), want %s", c.name, got, err, c.want)
		}
	}
}
