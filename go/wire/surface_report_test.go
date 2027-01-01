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

// TestSurfaceReportDetailsSurviveARoundTrip checks the keys of the values that the surface tools
// report.
func TestSurfaceReportDetailsSurviveARoundTrip(t *testing.T) {
	want := `{"sides":[{"side":1,"requested":"g3","achieved":"g3","maxG1AngleDeg":0,"maxG2CurvDiff":0,"maxG0Gap":0,"maxG3RateDiff":0.1}],` +
		`"members":[{"role":"flange","key":"b","sourceKey":"e","group":0,"index":1}],` +
		`"deviation":{"maximum":0.1,"mean":0.05,"standardDeviation":0.01,"place":[0,0,1]},"toleranceMet":false,` +
		`"builtTolerances":{"position":0.001,"tangentDeg":0.1,"curvature":0.1},` +
		`"meshCheck":{"triangles":2,"vertices":4,"borders":1,"components":1,"degenerate":0,"nonManifoldEdges":0,"orientationErrors":0,"selfIntersections":0},` +
		`"keypoints":[{"index":0,"role":"center","position":[0,0,0]}],"blendPoints":[{"id":"p1","position":[0,0,0],"param":0,"achieved":"g2"}],` +
		`"projectTangent":{"position":[0,0,0],"tangent":[1,0,0],"targetUv":[0.5,0.5],"degree":5,"controlPoints":6,"tangentErrorDeg":0,"curvatureError":0},` +
		`"gapCheck":{"maximumError":0.002,"places":[[0,0,0]]},"minimumGap":0.5,"freeEdgeKeys":["e"],"nonManifoldEdgeKeys":["n"],"corners":[[0,0,0]],` +
		`"form":{"u":"closed","v":"open","spansU":4,"spansV":1,"distinctCvsU":4,"distinctCvsV":4},"stitchCount":0,"skippedCount":0,"usedWidth":2,` +
		`"samples":{"used":40,"required":36},"curves":[{"edgeKey":"e","firstStation":0,"lastStation":9}],"missedStations":[3],` +
		`"labelPlace":[0,0,1],"clipped":true,"wrappedAxes":["u"]}`
	var report SurfaceReport
	if err := json.Unmarshal([]byte(want), &report); err != nil {
		t.Fatal(err)
	}
	if got, _ := json.Marshal(report); string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
