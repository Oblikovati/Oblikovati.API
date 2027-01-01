// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestCornerBlendFields checks the JSON keys of the corner and bridge tools.
func TestCornerBlendFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{CornerBlend{}, "blends", "alignBaseEdge baseBlendControl baseCurveType baseRadius baseSurface blends continuity " +
			"edgeShapes formFactor lockShape planarizeUHull sideAParam sideAShape sideBParam " +
			"sideBShape structure tolerances trimType"},
		{BallCorner{}, "fillets primarySurface", "buildSurface centerAdjust centerHeight continuity continuityCheck endEdgeRatio " +
			"fillets fourthEndRatio fourthStartRatio lockFourthEdge maxNewSpans primarySurface " +
			"showHelperCurves startEdgeRatio structure trimType"},
		{BridgeFillet{}, "bridge setA setB", "bezierAcross bridge bridgeCurve bridgeTreatment continuityA continuityB flipFillet " +
			"flowControl rangeEnd rangeStart setA setB structure trimType"},
	})
}
