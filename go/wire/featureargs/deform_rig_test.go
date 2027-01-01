// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestDeformRigFields checks the JSON keys of the rigs.
func TestDeformRigFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{Deform{}, "latticeCounts magnitude mode targetBodyKey", "axis axisOrigin latticeCounts magnitude mode rangeMax rangeMin rig targetBodyKey " +
			"targetFeatureId"},
		{DeformRig{}, "targets", "axisLine cage clampers committed constraints curves destination fitting " +
			"flipDestination freeModifiers meshOutput minDegreeU minDegreeV minSpansU minSpansV " +
			"parallelNormals placement predefinedModifiers respectSurfaceNormal roles scaleTangent " +
			"scaleToLength shrinkTrim sourcePlane targets twistHandles"},
		{RigAxis{}, "direction length origin", "direction length origin"},
		{TwistHandle{}, "angle position", "angle falloff position"},
		{RigPlane{}, "normal origin u v", "normal origin u v"},
		{RigPlacement{}, "", "elevation rotation scale translation"},
		{RigCage{}, "vertices", "edges faces restVertices vertices"},
		{TargetRole{}, "index role", "index role"},
		{FreeModifier{}, "ref", "original ref"},
		{PredefinedModifier{}, "destination origin", "destination origin"},
	})
}

func TestDeformRigJSON(t *testing.T) {
	rig := DeformRig{Targets: []SurfacingEntityRef{{BodyKey: "b"}}, TwistHandles: []TwistHandle{{Position: 1, Angle: "30 deg"}}, ShrinkTrim: ptr(false)}
	assertJSON(t, Deform{Mode: "twistAboutCurve", Magnitude: "0", Rig: &rig},
		`{"mode":"twistAboutCurve","targetBodyKey":"","magnitude":"0","latticeCounts":[0,0,0],`+
			`"rig":{"targets":[{"bodyKey":"b"}],"twistHandles":[{"position":1,"angle":"30 deg"}],"shrinkTrim":false}}`)
}
