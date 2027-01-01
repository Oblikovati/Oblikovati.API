// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestSubdivToolFields checks the JSON keys of the subdivision tools.
func TestSubdivToolFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{EditSubdiv{}, "bodies operation", "adaptive align alignTarget approximation bodies bothSides bridgeProfile bridgesFaces " +
			"creaseEdges crosses crown cutPath direction directionType distance distribution " +
			"divisions edgeFlow edgeLoop edgesAsNewBodies flip1 flip2 keepOriginal lockEnds mode " +
			"normal oneFace operation otherPicks path picks piece plane projection rangeEnd " +
			"rangeStart rotation share sharpness singleFace strength tolerance weldTogether"},
		{CagePathPoint{}, "at edge", "at edge"},
		{FreeformBridge{}, "body side1 side2", "body faces side1 side2 twists"},
		{FreeformThicken{}, "body thickness", "axis body flip thickness type"},
		{FreeformMirror{}, "body plane", "body plane weld weldTolerance"},
		{FreeformSubdivide{}, "body faces", "body exact faces length width"},
		{FreeformInsertEdge{}, "body edges", "body bothSides edges exact location"},
		{FreeformMakeUniform{}, "body", "body"},
		{FreeformWeldVertices{}, "body vertices", "body mode tolerance vertices"},
	})
}

// TestSubdivShapeFields checks the JSON keys of the subdivision shapes.
func TestSubdivShapeFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{FreeformCylinder{}, "", "capped facesAlong facesAround height plane radius symX symY symZ symmetric"},
		{FreeformSphere{}, "", "facesAlong facesAround plane radius symX symY symZ"},
		{FreeformTorus{}, "", "facesAlong facesAround plane radius ring symX symY symZ"},
		{FreeformFace{}, "", "align blendFactor corners divisions persistentProjection regionLoop snapDistance " +
			"support target"},
		{FreeformConvert{}, "surface", "deviationLength deviationWidth facesLength facesWidth surface"},
		{SubdivRevolve{}, "curve", "axis curve profileSegments radialSegments sweepEnd sweepStart"},
		{FreeformSweep{}, "profiles rails", "profileCurvatureBias profileDivisions profileMode profiles railCurvatureBias " +
			"railDivisions railMode rails sweepMode"},
		{FreeformFromMesh{}, "mesh", "align curvatureBias guides inputType mesh reducePercent subdivisions targetFaces"},
	})
}

func TestEditSubdivJSON(t *testing.T) {
	assertJSON(t, EditSubdiv{Operation: "bridge", Bodies: []string{"#4"}, Picks: [][2]int{{0, 0}}, OtherPicks: [][2]int{{0, 9}}, Piece: ptr(0), LockEnds: ptr(false)},
		`{"operation":"bridge","bodies":["#4"],"picks":[[0,0]],"otherPicks":[[0,9]],"piece":0,"lockEnds":false}`)
}
