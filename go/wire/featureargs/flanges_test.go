// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestFlangeFields checks the JSON keys of the flange tools and their shared options.
func TestFlangeFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{FilletFlange{}, "contactCurves", "chainSelect contactCurves flange flipWall rangeEnd rangeStart section shiftMethod " +
			"showWall structure trimType variable wallAngle wallAngleStations wallDirection " +
			"wallDirectionRef wallType"},
		{TubeFlange{}, "contactCurves", "contactCurves flange pullDirection rangeEnd rangeStart section structure trimType " +
			"variable"},
		{PanelGap{}, "primaryCurves", "closeoutFlanges flipGapSide flipSurfaceSide gapCheck gapCheckSamples " +
			"gapCheckThreshold gapDistance gapPosition gapStations primaryCurves primaryFlange " +
			"primaryRangeEnd primaryRangeStart primarySection secondaryCurves secondaryFlange " +
			"secondaryRangeEnd secondaryRangeStart secondarySection structure trimType"},
		{RollSection{}, "", "centerRadius flip formFactor radius radiusStations sectionMode specify tangentOffset"},
		{FlangeSection{}, "", "angle angleStations create flip length lengthStations type"},
		{LawStation{}, "position value", "position value"},
		{SurfaceStructure{}, "", "bezier degreeU degreeV explicitControl maxSpans shortEdgeTolerance spansU spansV " +
			"surfaceType"},
		{BuildTolerances{}, "", "curvature position tangent topological"},
	})
}

func TestFilletFlangeJSON(t *testing.T) {
	assertJSON(t, FilletFlange{ContactCurves: []SurfacingEntityRef{{ReferenceKey: "e"}}, WallAngleStations: []LawStation{{0, "-5 deg"}, {1, "5 deg"}}, Flange: &FlangeSection{Create: ptr(false)}},
		`{"contactCurves":[{"referenceKey":"e"}],"wallAngleStations":[{"position":0,"value":"-5 deg"},{"position":1,"value":"5 deg"}],"flange":{"create":false}}`)
}
