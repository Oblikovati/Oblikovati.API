// SPDX-License-Identifier: Apache-2.0

package featureargs

import (
	"encoding/json"
	"testing"
)

func ptr[T any](v T) *T { return &v }

// assertJSON checks the exact JSON of val, and that it decodes to the same value.
func assertJSON[T any](t *testing.T, val T, want string) {
	t.Helper()
	if got := assertJSONRoundTrip(t, val); got != want {
		t.Errorf("%T = %s, want %s", val, got, want)
	}
}

func TestCurvesOnSurfacesJSON(t *testing.T) {
	face := SurfacingEntityRef{FeatureID: 3, ReferenceKey: "face/1"}
	assertJSON(t, ContourSections{Surfaces: []SurfacingEntityRef{face}, Normal: []float64{1, 0, 0}, StepSize: "20 mm", RangeStart: "0 mm", RangeEnd: "100 mm"},
		`{"surfaces":[{"featureId":3,"referenceKey":"face/1"}],"normal":[1,0,0],"stepSize":"20 mm","rangeStart":"0 mm","rangeEnd":"100 mm"}`)
	assertJSON(t, CurveOnSurface{Surface: face, UVPoints: [][]float64{{0, 0.5}, {1, 0.5}}, Degree: ptr(1), Usage: "visual"},
		`{"surface":{"featureId":3,"referenceKey":"face/1"},"uvPoints":[[0,0.5],[1,0.5]],"degree":1,"usage":"visual"}`)
}

func TestDirectSurfaceEditsJSON(t *testing.T) {
	face := SurfacingEntityRef{ReferenceKey: "face/1"}
	assertJSON(t, ReverseSurfaceUV{Target: face, Operation: "swapUv"}, `{"target":{"referenceKey":"face/1"},"operation":"swapUv"}`)
	assertJSON(t, ZeroTransforms{Targets: []SurfacingEntityRef{{BodyKey: "body/1"}}}, `{"targets":[{"bodyKey":"body/1"}]}`)
	assertJSON(t, SoftProportionalModification{Target: face, Active: []SoftVertexRef{{U: 2, V: 1}}, Delta: []string{"0", "0", "15 mm"}, Radius: "30 mm"},
		`{"target":{"referenceKey":"face/1"},"active":[{"u":2,"v":1}],"delta":["0","0","15 mm"],"radius":"30 mm"}`)
}

// TestFalseAndZeroStayInTheJSON checks the inputs whose default is not false or zero: the host
// must see the difference between "not given" and an explicit false or 0.
func TestFalseAndZeroStayInTheJSON(t *testing.T) {
	face := SurfacingEntityRef{ReferenceKey: "face/1"}
	assertJSON(t, SymmetryPlaneAlign{Target: face, ProjectForPosition: ptr(false)},
		`{"target":{"referenceKey":"face/1"},"projectForPosition":false}`)
	assertJSON(t, ProportionalCvModification{Target: face, RegionEnd: [2]int{4, 0}, Delta: []string{"10 mm", "0", "0"}, FalloffU: ptr(0.0), FalloffV: ptr(0.0)},
		`{"target":{"referenceKey":"face/1"},"regionStart":[0,0],"regionEnd":[4,0],"delta":["10 mm","0","0"],"falloffU":0,"falloffV":0}`)
	assertJSON(t, SymmetricFillet{ContactCurves: []SurfacingEntityRef{face}, SetB: []SurfacingEntityRef{face}, RangeStart: ptr(0.0), RangeEnd: ptr(0.5), FlowControl: &FilletFlowControl{Start: "extend"}},
		`{"contactCurves":[{"referenceKey":"face/1"}],"setB":[{"referenceKey":"face/1"}],"flowControl":{"start":"extend"},"rangeStart":0,"rangeEnd":0.5}`)
}

func TestNewSurfaceFieldsRoundTrip(t *testing.T) {
	assertJSON(t, Extend{EdgeRef: "edge/1", Percent: "50"}, `{"edgeRef":"edge/1","percent":"50"}`)
	assertJSONRoundTrip(t, AlignSurface{
		Continuity: "g0", Modify: "both", Intersection: "free", AlignmentType: "directional", AlignmentVector: []float64{0, 0, 1},
		LockPositionRow: true, LockTangentRow: true, PositionInfluence: "1", BlendRows: 2, PartialMode: "general",
		PartialStart: ptr(0.0), PartialEnd: ptr(0.5), InteriorAllowed: "start", StartSkew: "0.1", EndSkew: "-0.1",
		TangentScaleStart: "1.2", TangentScaleEnd: "0.8", ExplicitDegree: 5, ExplicitSpans: 2,
	})
	assertJSONRoundTrip(t, SurfaceFillet{
		ConstructionType: "theoretical", ContactWidth: "8 mm", ChordMode: "tangentLength", CurvatureSide: "side1",
		CrownMode: "absolute", CrownValue: "1 mm", RadiusStations: []FilletRadiusStation{{Position: 0, Radius: "5 mm"}, {Position: 1, Radius: "d1"}},
		FlowControl: &FilletFlowControl{Start: "edgeAlign", Interior: "free", End: "extend"},
		RangeStart:  ptr(0.0), RangeEnd: ptr(1.0), MinimumRadius: "2 mm", SpanRule: "maximum", MaxSpans: 8,
	})
}

// TestPresentSurfaceRequestsKeepTheirJSON checks that a request of contract 0.172.0 does not get
// a new key.
func TestPresentSurfaceRequestsKeepTheirJSON(t *testing.T) {
	align, _ := json.Marshal(AlignSurface{MasterFaceKey: "m", MasterEdgeKey: "me", SlaveFaceKey: "s", SlaveEdgeKey: "se", Continuity: "g1"})
	if want := `{"masterFaceKey":"m","masterEdgeKey":"me","slaveFaceKey":"s","slaveEdgeKey":"se","continuity":"g1"}`; string(align) != want {
		t.Errorf("align = %s, want %s", align, want)
	}
	fillet, _ := json.Marshal(SurfaceFillet{Radius: "5 mm"})
	if want := `{"setA":null,"setB":null,"radius":"5 mm"}`; string(fillet) != want {
		t.Errorf("fillet = %s, want %s", fillet, want)
	}
}
