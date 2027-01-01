// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestConversionFields checks the JSON keys of the tools that make a surface again.
func TestConversionFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{CombineSurfaces{}, "surfaces", "autoSmoothU autoSmoothV bezierStrips cvGuideEdge degreeU degreeV extend hideInputs " +
			"lockU lockV maxSmoothingDeviation normalFlipped showDeviation smoothU smoothV spansU " +
			"spansV surfaces tolerances useConstructionOptions"},
		{ConvertSurface{}, "operation targets", "degreeU degreeV extend hullType includeEdges iterations keepOriginals operation plane " +
			"planeNormal planeRef projection row rowDirection spansU spansV swapUv targets"},
		{CloseObject{}, "target", "direction operation preserveShape target"},
	})
}
