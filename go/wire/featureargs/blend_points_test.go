// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestBlendCurveFields checks the JSON keys of the blend curves and their points.
func TestBlendCurveFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{BlendCurve{}, "continuityA continuityB curveA curveB", "alignmentA alignmentB atA atB blendControl closestPoint constraintA constraintB " +
			"continuityA continuityB curveA curveB degree flipA flipB formFactor knotSpacing " +
			"lockShape masterFeatureIds planar planeRef pointA pointB points rebuild " +
			"reduceContinuity scaleA scaleB shapeType showPoints tA tB"},
		{BlendCurvePoint{}, "", "attachment constraint continuity id param position shown tangentLength uv"},
		{BlendConstraint{}, "", "curvatureType direction directionRef directionType interpolation"},
		{EditPointOption{}, "index", "constraint continuity index"},
		{EditPointCurve{}, "points", "degree endSnap knots parametrization pivotPosition pointOptions points " +
			"progressiveDegree startSnap weights"},
		{CvCurve{}, "degree points", "degree endSnap knots parametrization pivotPosition points progressiveDegree startSnap " +
			"weights"},
		{CurveEndpointSnap{}, "target", "at constraint continuity flip scale t target"},
	})
}

func TestBlendCurvePointsJSON(t *testing.T) {
	assertJSON(t, BlendCurve{Points: []BlendCurvePoint{{ID: "p1", Position: []string{"1 mm", "0", "0"}, Shown: ptr(false)}}, Degree: 3},
		`{"curveA":{},"curveB":{},"continuityA":"","continuityB":"","points":[{"id":"p1","position":["1 mm","0","0"],"shown":false}],"degree":3}`)
}
