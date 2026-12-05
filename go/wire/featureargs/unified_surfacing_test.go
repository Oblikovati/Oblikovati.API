// SPDX-License-Identifier: Apache-2.0

package featureargs

import (
	"encoding/json"
	"reflect"
	"testing"

	"oblikovati.org/api/types"
)

func assertJSONRoundTrip[T any](t *testing.T, val T) string {
	t.Helper()
	b, err := json.Marshal(val)
	if err != nil {
		t.Fatalf("marshal %T: %v", val, err)
	}
	var back T
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("unmarshal %T: %v", val, err)
	}
	if !reflect.DeepEqual(val, back) {
		t.Fatalf("%T mismatch: sent %#v, got %#v (json %s)", val, val, back, b)
	}
	return string(b)
}

func TestUnifiedSurfacingFeatureArgsRoundTrip(t *testing.T) {
	tHalf := 0.5
	smoothTrue := true
	weight := 1.25
	bodyIdx := 2
	sketchIdx := 1

	assertJSONRoundTrip(t, NonParametricBaseFeature{
		OutputType: "surface",
		Name:       "Base1",
		Definition: &types.BrepBodyDefinition{
			Faces: []types.BrepFaceDef{{
				Surface: types.BrepSurfaceDef{
					Kind: "bspline",
					BSpline: &types.BSplineSurfaceDef{
						DegreeU: 1, DegreeV: 1, PolesU: 2, PolesV: 2,
						Poles:  []types.Point{{X: 0, Y: 0, Z: 0}, {X: 0, Y: 1, Z: 0}, {X: 1, Y: 0, Z: 0}, {X: 1, Y: 1, Z: 0}},
						KnotsU: []float64{0, 0, 1, 1}, KnotsV: []float64{0, 0, 1, 1},
					},
				},
			}},
		},
	})

	assertJSONRoundTrip(t, CvSculpt{
		TargetFeatureID: 12, TargetFaceKey: "face/a", Frame: "uvn",
		Deltas:               []CvSculptDelta{{U: 1, V: 2, Delta: [3]float64{0, 0, 0.25}, DeltaExpr: [3]string{"0", "0", "d0 * 0.1"}, Weight: &weight}},
		Falloff:              &CvSculptFalloff{Radius: "25 mm", Shape: "gaussian"},
		SymmetryWorkPlaneRef: "origin/plane/xz",
	})

	assertJSONRoundTrip(t, ConvertToBaseFeature{BodyKey: "body/7", BodyIndex: &bodyIdx, Name: "BakedHood"})

	assertJSONRoundTrip(t, SurfaceFillet{
		SetA:   []SurfacingEntityRef{{FeatureID: 3, ReferenceKey: "face/1"}},
		SetB:   []SurfacingEntityRef{{FeatureID: 4, ReferenceKey: "face/2"}},
		Radius: "12 mm", ChordalWidth: "18 mm", SectionMode: "g2Curvature",
		Continuity: "g2", FormFactor: "0.75", TrimType: "auto", FlipNormalA: true,
	})

	assertJSONRoundTrip(t, AlignSurface{
		MasterFeatureID: 2, MasterFaceKey: "face/m", MasterEdgeKey: "edge/m",
		SlaveFeatureID: 5, SlaveFaceKey: "face/s", SlaveEdgeKey: "edge/s",
		Continuity: "g2", ModifyMode: "edge", TangentScale: "1.1", CurvatureScale: "0.9",
	})

	assertJSONRoundTrip(t, RebuildSurface{
		TargetFeatureID: 5, TargetFaceKey: "face/s", DegreeU: 5, DegreeV: 5,
		SpansU: 2, SpansV: 2, NonRational: true, MaxDeviation: "0.01 mm",
	})

	assertJSONRoundTrip(t, BlendCurve{
		CurveA:      SurfacingEntityRef{FeatureID: 1, ReferenceKey: "edge/a"},
		CurveB:      SurfacingEntityRef{SketchIndex: &sketchIdx, EntityID: 9},
		ContinuityA: "g2", ContinuityB: "g1", AtA: "end", AtB: "param", TB: &tHalf,
		ScaleA: "1.2", ScaleB: "0.8", FlipB: true,
	})

	snap := &CurveEndpointSnap{Target: SurfacingEntityRef{FeatureID: 1, ReferenceKey: "edge/a"}, Continuity: "g2", At: "end", Scale: "1.0"}
	assertJSONRoundTrip(t, CvCurve{
		Degree: 3, Points: [][]float64{{0, 0, 0}, {1, 2, 0}, {3, 2, 0}, {4, 0, 0}},
		Weights: []float64{1, 1, 1, 1}, Knots: []float64{0, 0, 0, 0, 1, 1, 1, 1},
		Parametrization: "chord", ProgressiveDegree: true, StartSnap: snap,
	})

	assertJSONRoundTrip(t, EditPointCurve{
		Degree: 3, Points: [][]float64{{0, 0, 0}, {2, 1, 0}, {4, 0, 0}},
		Parametrization: "centripetal", EndSnap: snap,
	})

	assertJSONRoundTrip(t, Deform{
		Mode: "bend", TargetFeatureID: 9, TargetBodyKey: "body/9",
		Axis: []float64{0, 0, 1}, AxisOrigin: []float64{0, 0, 0},
		Magnitude: "15 deg", RangeMin: "-50 mm", RangeMax: "50 mm", LatticeCounts: [3]int{4, 4, 2},
	})

	assertJSONRoundTrip(t, Loft{
		Sections:  []LoftSection{{FeatureID: 1, EdgeRef: "edge/1"}, {FeatureID: 2, EdgeRef: "edge/2"}},
		CrownMode: "proportional", CrownValue: "5 mm", CrownShape: "smooth", CrownPosition: "0.5", CrownFlip: true,
		FlowStart: "extend", FlowEnd: "connectEnds", ExplicitControl: true, DegreeU: 5, DegreeV: 3,
		Rebuild: true, RebuildSpans: 4, Topology: "bezierPatches", MinSpanLength: "2 mm",
	})

	assertJSONRoundTrip(t, Sweep{
		SketchIndex: 0, ProfileIndex: 0, PathSketchIndex: 1, PathIndex: 0,
		Rail2: &LoftRail{PathSketchIndex: 2, PathIndex: 0}, BoundaryContinuity: "g2", Parallel: true,
	})

	assertJSONRoundTrip(t, BoundaryPatch{
		EdgeLoopRefs: []string{"edge/1", "edge/2", "edge/3", "edge/4"},
		Crown:        "3 mm", BoundaryContinuities: []string{"g2", "g1", "g2", "implied"},
	})

	assertJSONRoundTrip(t, RuledSurface{
		EdgeRefs: []string{"edge/1"}, Distance: "20 mm", FlangeMode: "draft",
		PullDirection: []float64{0, 0, 1}, DraftAngle: "5 deg", FilletRadius: "4 mm",
	})

	assertJSONRoundTrip(t, Trim{
		TargetBodyKey: "body/1", TargetFaceKey: "face/1", ToolRef: "edge/cos1",
		TrimMode: "keepInside", ProjectionDirection: []float64{0, 0, -1}, Extend: true,
	})

	assertJSONRoundTrip(t, Extend{
		EdgeRefs: []string{"edge/1"}, Distance: "10 mm", ExtendMode: "extrapolate", Merge: true,
	})

	assertJSONRoundTrip(t, Mirror{
		WorkPlaneRef: "origin/plane/xz", IncludedSurfaceKeys: []string{"body/srf1"},
		SourceFeatureIDs: []uint64{4, 7}, Mode: "body",
	})

	assertJSONRoundTrip(t, FairSurface{
		TargetFeatureID: 6, TargetFaceKey: "face/6", Continuity: "g2",
		SmoothingFactor: "0.35", Iterations: 5, LockBoundary: true,
		SmoothU: &smoothTrue, SmoothV: &smoothTrue, EdgeInfluence: "0.8",
	})
}
