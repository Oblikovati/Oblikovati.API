// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestExtendedKindFields checks the JSON keys of the present kinds with new options.
func TestExtendedKindFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{Sweep{}, "pathIndex pathSketchIndex profileIndex sketchIndex", "alignVector boundaryContinuity caps definitionType frameTravel guideFaceKey operation " +
			"orientation orientationVector parallel path pathIndex pathPoints pathSketchIndex " +
			"pivotMode profileIndex profileOrientation profileScaling profiles rail2 railIndex " +
			"railSketchIndex rangeEnd rangeStart rebuild scaling sketchIndex structure taper " +
			"targetEnd targetStart toolBodyIndex transition twist twistStations"},
		{SweepProfile{}, "ref", "flip position ref rotation scaleX scaleY"},
		{OrientationVector{}, "", "ref vector"},
		{Stitch{}, "", "detachPeriodic detachSingleCurveEdges keepOriginals maintainAsSurface targetBodyKeys " +
			"tolerance useDocumentTolerance"},
		{FitSurface{}, "cloud", "boundaryCurves cloud degree degreeU degreeV direction directionVector facets " +
			"keepOriginals matchBoundary minimumDegree mode nu nv proximityLimit scan seedNormal " +
			"seedPoint seedUDirection smooth smoothFactor spansU spansV templates"},
		{SurfaceOffset{}, "distance", "bothSides cornerDistances createWall deviationTolerance distance edgeAccuracy flips " +
			"keepContinuity minSpanLength offsetMode shrinkToTrim structure surfaceKeys"},
		{PatternRectangular{}, "sourceFeatures", "boundary computeType countX countXExpr countY countYExpr midPlaneX midPlaneY mirrorX " +
			"mirrorY offsetX offsetY orientation planeRef positioningMethod scalePosition scaleX " +
			"scaleY sourceFeatures sources spacingType staggerX staggerY stepX stepY " +
			"suppressedElements"},
		{PatternCircular{}, "sourceFeatures", "angle axisDir axisPoint boundary centerOriginal computeType count countExpr " +
			"fitToCircle growRadially midPlane orientation positioningMethod rotateDuplicates " +
			"sourceFeatures sources spacingType suppressedElements"},
	})
}
