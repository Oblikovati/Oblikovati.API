// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestCurveToolFields checks the JSON keys of the surfaces from curves and of the curve tools.
func TestCurveToolFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{Rail{}, "profile rail1", "crown curvePivot curveSegments fixedCurve generationEnd generationStart moreProfiles " +
			"profile rail1 rail1Continuity rail1End rail1Start rail2 rail2Continuity rail2End " +
			"rail2Start railPivot rebuildRails rotation scale sweepMode sweepPivot " +
			"transformControl viewVector"},
		{Square{}, "c0 c1 d0 d1", "blend13 blend24 blendType c0 c0Continuity c0Rebuild c0TangentAngle c1 c1Continuity " +
			"c1Rebuild c1TangentAngle crown d0 d0Continuity d0Rebuild d0TangentAngle d1 " +
			"d1Continuity d1Rebuild d1TangentAngle influence13 influence24 insertAtMidpoint"},
		{SurfaceRevolve{}, "profile", "angle axisDirection axisOrigin axisRef degree periodic pitch profile segments " +
			"startAngle surfaceType"},
		{SurfacePrimitive{}, "shape", "axis capped degree depth height history majorRadius minorRadius position radius " +
			"rational secondRadius shape sphereType sweep width"},
		{KeypointCurve{}, "shape", "angle axis curve definition degree fromCurve length points projected radius ratio " +
			"shape spans sweep"},
		{EditCurve{}, "curve operation", "attach automaticDirection blendContinuity bothSides contactTolerance count criterion " +
			"curve cutLoops cutter cutters cvs degree deviationTolerance direction1 direction2 " +
			"distance end endCondition fixedEnd iterations keep keepOriginals keepTangentLength " +
			"keptPieces lockEnds matchCurvature matchPosition matchTangent maxSpans maxSpansFactor " +
			"minimumSpanLength moreCurves movedEnd offsetMeasure offsetMode operation param1 " +
			"param2 parameter parameters plane points position rail1 rail2 rangeEnd rangeStart " +
			"rebuildType region repeat restoreConnection reverse rotation second sectionMode " +
			"sliceOutput smooth smoothing solution spans startCondition surface tangentAlign " +
			"tangentScale targetCurves targetUv tolerance transform trimType"},
		{PlanarizeCurve{}, "curve", "curve keepOriginals lockEnds plane principalPlane projection viewDirection"},
		{ProjectCurve{}, "curve surface vectorOptions", "create curve limitProjection negativeDistance positiveDistance surface vector " +
			"vectorOptions viewDirection"},
		{CurveFillet{}, "curve second", "chordMode chordalWidth constructionType curve degree explicitControl filletPlane " +
			"formFactor radius second section spans specify tangentOffset trim"},
	})
}

func TestCurveToolJSON(t *testing.T) {
	edge := SurfacingEntityRef{ReferenceKey: "edge/1"}
	assertJSON(t, Rail{Profile: edge, Rail1: edge, Rail1Continuity: "g1", CurvePivot: 0.5, Scale: ptr(0.5), Rail1End: ptr(0.0), RebuildRails: ptr(false)},
		`{"profile":{"referenceKey":"edge/1"},"rail1":{"referenceKey":"edge/1"},"rail1Continuity":"g1","curvePivot":0.5,"scale":0.5,"rail1End":0,"rebuildRails":false}`)
	assertJSON(t, KeypointCurve{Shape: "circle", Points: [][]float64{{1, 2, 3}}, Radius: "5 mm", Degree: 6},
		`{"shape":"circle","points":[[1,2,3]],"degree":6,"radius":"5 mm"}`)
	assertJSON(t, EditCurve{Operation: "trim", Curve: edge, Cutter: &edge, Keep: "start", KeepOriginals: ptr(false)},
		`{"operation":"trim","curve":{"referenceKey":"edge/1"},"keepOriginals":false,"cutter":{"referenceKey":"edge/1"},"keep":"start"}`)
	assertJSON(t, EditCurve{Operation: "fair", Curve: edge, Smoothing: ptr(0.0), LockEnds: ptr(false)},
		`{"operation":"fair","curve":{"referenceKey":"edge/1"},"smoothing":0,"lockEnds":false}`)
}
