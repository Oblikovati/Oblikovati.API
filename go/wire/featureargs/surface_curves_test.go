// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestSurfaceCurveFields checks the JSON keys of the curves on surfaces.
func TestSurfaceCurveFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{IntersectSurfaces{}, "setA setB", "output setA setB subdivision tolerance"},
		{MapCurves{}, "curves surfaces", "createHistory curves mappingType surfaces uAxis uMax uMin vAxis vMax vMin"},
		{PedestrianProtection{}, "surfaces", "autoUpdate groundPoint impactDirection impactZone label pedestrianHeight samples " +
			"surfaces upDirection"},
		{HighlightLines{}, "surfaces", "count lightDirection lightOrigin lightSpacing lightWidth subdivisions surfaces " +
			"visualOnly"},
		{TextCurves{}, "origin text", "font normal origin pointSize style text tracking xAxis"},
	})
}
