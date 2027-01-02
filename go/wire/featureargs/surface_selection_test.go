// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestPresentKindsKeepTheirJSON checks that a request of contract 0.173.0 does not get a new key.
func TestPresentKindsKeepTheirJSON(t *testing.T) {
	assertJSON(t, FillSurface{Continuity: "g1", Sides: 4}, `{"continuity":"g1","sides":4}`)
	assertJSON(t, BridgeSurface{ContinuityA: "g1"}, `{"continuityA":"g1"}`)
	assertJSON(t, SurfaceOffset{Distance: "2 mm"}, `{"distance":"2 mm"}`)
	assertJSON(t, RuledSurface{EdgeRefs: []string{"e"}, Distance: "5 mm"}, `{"sketchIndex":0,"profileIndex":0,"edgeRefs":["e"],"distance":"5 mm"}`)
	assertJSON(t, NetworkSurface{UCurves: [][][]float64{{{0, 0, 0}}}}, `{"uCurves":[[[0,0,0]]],"vCurves":null}`)
	assertJSON(t, BoundaryPatch{EdgeLoopRefs: []string{"e"}}, `{"sketchIndex":0,"profileIndex":0,"edgeLoopRefs":["e"]}`)
	assertJSON(t, FreeformBox{SizeX: "1 cm", Level: 1}, `{"sizeX":"1 cm","level":1}`)
	assertJSON(t, FreeformPlane{SizeX: "1 cm"}, `{"sizeX":"1 cm"}`)
	assertJSON(t, FreeformQuadBall{Radius: "1 cm"}, `{"radius":"1 cm"}`)
}

func TestSurfaceSelectionJSON(t *testing.T) {
	edge := SurfacingEntityRef{ReferenceKey: "edge/1"}
	assertJSON(t, FillSurface{SurfaceKeys: []string{"a", "b"}, BoundaryContinuities: []string{"g1", "g2"}},
		`{"surfaceKeys":["a","b"],"boundaryContinuities":["g1","g2"]}`)
	assertJSON(t, BridgeSurface{SurfaceKeys: []string{"a", "b"}, ExplicitControl: true, ExplicitDegree: 5, ExplicitSpans: 1},
		`{"surfaceKeys":["a","b"],"explicitControl":true,"explicitDegree":5,"explicitSpans":1}`)
	assertJSON(t, RuledSurface{Distance: "5 mm", Curve: &edge, AutomaticEdgeChain: true},
		`{"sketchIndex":0,"profileIndex":0,"distance":"5 mm","curve":{"referenceKey":"edge/1"},"automaticEdgeChain":true}`)
	assertJSON(t, NetworkSurface{UCurveRefs: []SurfacingEntityRef{edge}, CrownMode: "absolute", CrownValue: "1 mm", RebuildSpans: ptr(0)},
		`{"uCurves":null,"vCurves":null,"uCurveRefs":[{"referenceKey":"edge/1"}],"crownMode":"absolute","crownValue":"1 mm","rebuildSpans":0}`)
	assertJSON(t, BoundaryPatch{Condition: "impliedTangent", RequirePlanar: true},
		`{"sketchIndex":0,"profileIndex":0,"condition":"impliedTangent","requirePlanar":true}`)
	assertJSON(t, SurfaceOffset{Distance: "2 mm", SurfaceKeys: []string{"a"}}, `{"distance":"2 mm","surfaceKeys":["a"]}`)
	assertJSON(t, FreeformBox{Plane: "plane/4", SymHeight: true}, `{"plane":"plane/4","symHeight":true}`)
}
