// SPDX-License-Identifier: Apache-2.0

package wire

// LocatorOptions has the options of a locator. An absent option has its default, and an option
// that the kind does not read is refused. Lengths and angles are ScalarParameter expressions.
//
// Measurements: ProjectedAlong measures the part of a distance or an angle that is square to this
// direction. ShowPrefix adds the name of the value to the label. Text is the text of "annotation"
// and "deviation". Range is the part (0 to 1 each) of the first curve that is measured.
//
// Samples of a deviation, a continuity, or a comb: Spacing is "perSpan" (default; PerSpan 1 to
// 200, default 20) | "arcLength" (ArcLength, default "5 mm"; for "angularDeviation" "1 mm").
// Samples (2 to 1000, default 10) is for "gapCheck", and CombSamples (default 20) for a comb by
// length. ShowMin, ShowMean, ShowMax, and ShowComb select the shown values. MinThreshold and
// MaxThreshold hide smaller and larger values. ModifyRange uses Range. CheckInterior also checks
// inside a surface.
//
// Continuity: the level "g0" | "g1" | "g2" (default). GapTolerance (default "0.01 mm"),
// AngleTolerance (default "0.1 deg"), and CurvatureTolerance (default 0.1) are the limits.
// Display is "position" | "tangent" | "curvature". ChainSelect adds the items that continue an
// item up to the continuity Connected ("g0" default | "g1" | "g2"), and Connect checks the joints
// between them. Scope is "active" | "all".
//
// Gap check: CheckRadius (default "10 mm") is the largest gap, GuideCurve takes the last anchor
// as the guide, and Surfaces shows the sides.
//
// Comb of a curve: PlotValue is "curvature" (default) | "radius" | "unitNormal". CombDisplay is
// "combAndOutline" (default) | "outline" | "comb". CombScale (default 1) and AutoScale give the
// size; TangencyScale (10), CurvatureScale (5), and DeviationScale (1) are those of the other
// combs. SurfaceRelative measures against the surface. Invert turns the comb. Torsion and
// Inflections add them. ShowRadiusLimit colors radii outside RadiusMinimum (default "1 mm") with
// RadiusMin on and RadiusMaximum (default "1 m") with RadiusMax on. EnableCombCutoff cuts at
// CombCutoff (default "10 mm").
//
// Deviation map: AcceptableDistance (default "1 mm"), RampDistance (default "10 mm"), AutoRange,
// Absolute, and Bands, as in [DeviationMapArgs].
//
// Contact analysis: SphereRadius (default "100 mm"), SmallestRadius (default "1 mm"), and
// TriangleAngle (default "0.2 deg"), as in [ContactAnalysisArgs].
//
// Surface evaluation: CurvatureType is "gaussian" | "mean" | "principalMin" | "principalMax".
// CurvatureValue (1/cm) is the value of "curvatureCurves". IsoparmsU and IsoparmsV (1 to 64,
// default 1) are for "patchPrecision". Subdivisions (1 to 6, default 4) is the density of the
// search. HorizonType is "perspective" (default; from ViewPoint, cm) | "orthogonal" (along
// ViewDirection).
//
// Labels: Persistent keeps the locator after its tool ends. ShowMaxLabels, ShowEdgeLabels, and
// SimpleDisplay select the labels.
type LocatorOptions struct {
	ProjectedAlong     []float64 `json:"projectedAlong,omitempty"`
	ShowPrefix         *bool     `json:"showPrefix,omitempty"`
	Text               string    `json:"text,omitempty"`
	Range              []float64 `json:"range,omitempty"`
	Spacing            string    `json:"spacing,omitempty"`
	PerSpan            int       `json:"perSpan,omitempty"`
	ArcLength          string    `json:"arcLength,omitempty"`
	Samples            int       `json:"samples,omitempty"`
	CombSamples        int       `json:"combSamples,omitempty"`
	ShowMin            *bool     `json:"showMin,omitempty"`
	ShowMean           *bool     `json:"showMean,omitempty"`
	ShowMax            *bool     `json:"showMax,omitempty"`
	ShowComb           *bool     `json:"showComb,omitempty"`
	MinThreshold       string    `json:"minThreshold,omitempty"`
	MaxThreshold       string    `json:"maxThreshold,omitempty"`
	ModifyRange        *bool     `json:"modifyRange,omitempty"`
	CheckInterior      *bool     `json:"checkInterior,omitempty"`
	Continuity         string    `json:"continuity,omitempty"`
	GapTolerance       string    `json:"gapTolerance,omitempty"`
	AngleTolerance     string    `json:"angleTolerance,omitempty"`
	CurvatureTolerance *float64  `json:"curvatureTolerance,omitempty"`
	Display            string    `json:"display,omitempty"`
	ChainSelect        *bool     `json:"chainSelect,omitempty"`
	Connected          string    `json:"connected,omitempty"`
	Connect            *bool     `json:"connect,omitempty"`
	Scope              string    `json:"scope,omitempty"`
	CheckRadius        string    `json:"checkRadius,omitempty"`
	GuideCurve         *bool     `json:"guideCurve,omitempty"`
	Surfaces           *bool     `json:"surfaces,omitempty"`
	PlotValue          string    `json:"plotValue,omitempty"`
	CombDisplay        string    `json:"combDisplay,omitempty"`
	CombScale          *float64  `json:"combScale,omitempty"`
	AutoScale          *bool     `json:"autoScale,omitempty"`
	TangencyScale      *float64  `json:"tangencyScale,omitempty"`
	CurvatureScale     *float64  `json:"curvatureScale,omitempty"`
	DeviationScale     *float64  `json:"deviationScale,omitempty"`
	SurfaceRelative    *bool     `json:"surfaceRelative,omitempty"`
	Invert             *bool     `json:"invert,omitempty"`
	Torsion            *bool     `json:"torsion,omitempty"`
	Inflections        *bool     `json:"inflections,omitempty"`
	ShowRadiusLimit    *bool     `json:"showRadiusLimit,omitempty"`
	RadiusMin          *bool     `json:"radiusMin,omitempty"`
	RadiusMinimum      string    `json:"radiusMinimum,omitempty"`
	RadiusMax          *bool     `json:"radiusMax,omitempty"`
	RadiusMaximum      string    `json:"radiusMaximum,omitempty"`
	EnableCombCutoff   *bool     `json:"enableCombCutoff,omitempty"`
	CombCutoff         string    `json:"combCutoff,omitempty"`
	AcceptableDistance string    `json:"acceptableDistance,omitempty"`
	RampDistance       string    `json:"rampDistance,omitempty"`
	AutoRange          *bool     `json:"autoRange,omitempty"`
	Absolute           *bool     `json:"absolute,omitempty"`
	Bands              *bool     `json:"bands,omitempty"`
	SphereRadius       string    `json:"sphereRadius,omitempty"`
	SmallestRadius     string    `json:"smallestRadius,omitempty"`
	TriangleAngle      string    `json:"triangleAngle,omitempty"`
	CurvatureType      string    `json:"curvatureType,omitempty"`
	CurvatureValue     *float64  `json:"curvatureValue,omitempty"`
	IsoparmsU          int       `json:"isoparmsU,omitempty"`
	IsoparmsV          int       `json:"isoparmsV,omitempty"`
	Subdivisions       int       `json:"subdivisions,omitempty"`
	HorizonType        string    `json:"horizonType,omitempty"`
	ViewPoint          []float64 `json:"viewPoint,omitempty"`
	ViewDirection      []float64 `json:"viewDirection,omitempty"`
	Persistent         *bool     `json:"persistent,omitempty"`
	ShowMaxLabels      *bool     `json:"showMaxLabels,omitempty"`
	ShowEdgeLabels     *bool     `json:"showEdgeLabels,omitempty"`
	SimpleDisplay      *bool     `json:"simpleDisplay,omitempty"`
}
