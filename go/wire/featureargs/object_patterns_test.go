// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestObjectPatternFields checks the JSON keys of the patterns of objects.
func TestObjectPatternFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{PatternAxis{}, "", "end number offset rangeFit rotation rotationOn scale spacing specify stagger start"},
		{PatternSurface{}, "sources surface", "ignoreInternalTrim negativeEnd numberNegative numberPositive orientation position " +
			"positiveEnd primary rotation secondary secondaryDirection secondarySide sources " +
			"surface"},
		{PatternPath{}, "paths sources", "axis incrementalRotation orientation paths position rotation sources"},
		{FeatureModifier{}, "sourceReference sources targetReferences", "cvMode flipSide keepContinuity keepRatio minimumDegree mirror multipleOutputs " +
			"rotationSteps scaleU scaleV shrinkToTrim slideU slideV sourceReference sources " +
			"targetReferences vector vectorOption"},
	})
}
