// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestBoundarySurfaceFields checks the JSON keys of the surfaces along a boundary.
func TestBoundarySurfaceFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{AcceleratedCurve{}, "ref", "flip ref set"},
		{AcceleratedSurface{}, "curves", "continuity continuityCheck curves flowControl formFactor length normalDistance " +
			"structure trimType"},
		{ProfileBlend{}, "profiles side1 side2", "chainSelect continuity1 continuity2 interiorEdgeAlign profiles side1 side2 structure"},
		{TubularOffset{}, "pathCurves", "flip intersectingSurfaces normalOffset pathCurves periodic periodicAngle radius " +
			"radiusStations structure surface tangentOffset trimType"},
		{CurveBevel{}, "curves", "caps corners curves depth extrusionDepth sides width"},
	})
}

// TestSeamFields checks the JSON keys of the seam tools.
func TestSeamFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{StitchAndSeam{}, "curves", "bulgeSize curves extensionLength flipDirection flipSeamSide flipStitch " +
			"flipSurfaceSide flowControl flowInterior grooveSize jitter jitterAmount jitterSeed " +
			"quickStitch rangeEnd rangeStart seamDepth seamGap seamOffset seamShape seamType sideA " +
			"sideB stitchAngle stitchDiameter stitchLength stitchSpacing stitchTautness " +
			"taperLength trimStitches trimType"},
		{SeamSide{}, "", "bulge groove stitch"},
		{Unstitch{}, "targets", "keepOriginals targets"},
	})
}
