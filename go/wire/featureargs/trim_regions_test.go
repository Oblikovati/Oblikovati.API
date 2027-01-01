// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestTrimAndFlangeFields checks the JSON keys of the regions of a trim and of the options of fillets, flanges, and alignment.
func TestTrimAndFlangeFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{Trim{}, "", "extend keepPositive limitProjection normal origin projectionDirection regionPins " +
			"stages targetBodyKey targetFaceKey toolBodyIndex toolLineIndex toolRef " +
			"toolSketchIndex trimMode"},
		{RegionPin{}, "action uv", "action uv"},
		{TrimStage{}, "regionPins toolRefs", "regionPins toolRefs"},
		{RuledSurface{}, "distance profileIndex sketchIndex", "automaticEdgeChain curve direction distance draft draftAngle edgeRefs filletRadius " +
			"flangeMode flip profileIndex pullDirection sketchIndex type"},
		{DraftFlange{}, "", "angleStations crownFlip crownMode crownValue doubleSided intersectFlanges lengthMode " +
			"lengthStations radial structure toSurface"},
		{SurfaceFillet{}, "radius setA setB", "biasFactor chordMode chordalWidth constructionType contactWidth continuity crownMode " +
			"crownValue curvatureSide flipNormalA flipNormalB flowControl formFactor maxSpans " +
			"minimumRadius radius radiusStations rangeEnd rangeStart sectionMode setA setB " +
			"spanRule specify tangentOffset trimType"},
		{AlignSurface{}, "continuity masterEdgeKey masterFaceKey slaveEdgeKey slaveFaceKey", "alignmentType alignmentVector blendRows continuity curvatureScale endSkew " +
			"explicitDegree explicitSpans interiorAllowed intersection lockPositionRow " +
			"lockTangentRow masterEdgeKey masterFaceKey masterFeatureId modify modifyMode " +
			"partialEnd partialMode partialStart positionInfluence slaveCurve slaveCurveEnd " +
			"slaveEdgeKey slaveFaceKey slaveFeatureId startSkew tangentScale tangentScaleEnd " +
			"tangentScaleStart vectorOption"},
	})
}
