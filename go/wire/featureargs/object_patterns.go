// SPDX-License-Identifier: Apache-2.0

package featureargs

const (
	KindPatternSurface  = "patternSurface"
	KindPatternPath     = "patternPath"
	KindFeatureModifier = "featureModifier"
)

// PatternSurface puts copies of Sources (bodies, surfaces, or curves) on one face, Surface
// (KindPatternSurface). A copy outside the trims is left out; IgnoreInternalTrim puts copies over
// the holes.
//
// Position moves each copy along the normal, U, and V (three lengths), and Rotation turns it
// (three angles). Primary goes along U by default, with 3 copies. SecondaryDirection is "u"
// (default) | "v" | "perpendicular". For "perpendicular", SecondarySide is "both" (default) |
// "positive" | "negative", with NumberPositive and NumberNegative (1 to 1000, default 3), and
// PositiveEnd and NegativeEnd (0 to 1, default 1). Orientation is "normal" (default) | "tangent"
// | "none".
type PatternSurface struct {
	Sources            []SurfacingEntityRef `json:"sources"`
	Surface            SurfacingEntityRef   `json:"surface"`
	Position           []string             `json:"position,omitempty"`
	Rotation           []string             `json:"rotation,omitempty"`
	Primary            *PatternAxis         `json:"primary,omitempty"`
	Secondary          *PatternAxis         `json:"secondary,omitempty"`
	SecondaryDirection string               `json:"secondaryDirection,omitempty"`
	SecondarySide      string               `json:"secondarySide,omitempty"`
	NumberPositive     int                  `json:"numberPositive,omitempty"`
	NumberNegative     int                  `json:"numberNegative,omitempty"`
	PositiveEnd        *float64             `json:"positiveEnd,omitempty"`
	NegativeEnd        *float64             `json:"negativeEnd,omitempty"`
	Orientation        string               `json:"orientation,omitempty"`
	IgnoreInternalTrim bool                 `json:"ignoreInternalTrim,omitempty"`
}

// Kind reports the feature kind PatternSurface creates.
func (PatternSurface) Kind() string { return KindPatternSurface }

// PatternPath puts copies of Sources (bodies, surfaces, or curves) along Paths, which are curves
// or edges (KindPatternPath). Each path has its own group of copies. Axis defaults to the spacing
// "100 mm" with 5 copies. Position (three lengths) and Rotation (three angles) move each copy in
// the frame of the path, and IncrementalRotation (three angles) adds one more turn for each copy.
// Orientation is "normal" (default) | "tangent" | "none".
type PatternPath struct {
	Sources             []SurfacingEntityRef `json:"sources"`
	Paths               []SurfacingEntityRef `json:"paths"`
	Axis                *PatternAxis         `json:"axis,omitempty"`
	Position            []string             `json:"position,omitempty"`
	Rotation            []string             `json:"rotation,omitempty"`
	IncrementalRotation []string             `json:"incrementalRotation,omitempty"`
	Orientation         string               `json:"orientation,omitempty"`
}

// Kind reports the feature kind PatternPath creates.
func (PatternPath) Kind() string { return KindPatternPath }

// FeatureModifier moves Sources (surfaces or curves) from SourceReference to each of
// TargetReferences, and bends them to fit (KindFeatureModifier). All references are surfaces, or
// all are curves.
//
// MultipleOutputs (default true) false uses only the first target. KeepContinuity between the
// sources is "none" (default) | "g1" | "g2". KeepRatio keeps the proportions, and ShrinkToTrim
// uses only the part inside the trims. CVMode moves only control points. MinimumDegree is 1 to 9
// (default 3). ScaleU and ScaleV are 0.01 to 100 (default "1"), SlideU and SlideV are -1 to 1,
// and RotationSteps are quarter turns (-3 to 3). Mirror and FlipSide turn the result. For curves,
// VectorOption is "normal" (default) | "x" | "y" | "z" | "view" | "picked"; the last two need
// Vector.
type FeatureModifier struct {
	Sources          []SurfacingEntityRef `json:"sources"`
	SourceReference  SurfacingEntityRef   `json:"sourceReference"`
	TargetReferences []SurfacingEntityRef `json:"targetReferences"`
	KeepContinuity   string               `json:"keepContinuity,omitempty"`
	KeepRatio        bool                 `json:"keepRatio,omitempty"`
	ShrinkToTrim     bool                 `json:"shrinkToTrim,omitempty"`
	CVMode           bool                 `json:"cvMode,omitempty"`
	MultipleOutputs  *bool                `json:"multipleOutputs,omitempty"`
	MinimumDegree    int                  `json:"minimumDegree,omitempty"`
	ScaleU           string               `json:"scaleU,omitempty"`
	ScaleV           string               `json:"scaleV,omitempty"`
	SlideU           float64              `json:"slideU,omitempty"`
	SlideV           float64              `json:"slideV,omitempty"`
	RotationSteps    int                  `json:"rotationSteps,omitempty"`
	Mirror           bool                 `json:"mirror,omitempty"`
	FlipSide         bool                 `json:"flipSide,omitempty"`
	VectorOption     string               `json:"vectorOption,omitempty"`
	Vector           []float64            `json:"vector,omitempty"`
}

// Kind reports the feature kind FeatureModifier creates.
func (FeatureModifier) Kind() string { return KindFeatureModifier }

// objectPatternArgs is the contribution of object_patterns.go to [All].
var objectPatternArgs = []Arg{
	PatternSurface{},
	PatternPath{},
	FeatureModifier{},
}
