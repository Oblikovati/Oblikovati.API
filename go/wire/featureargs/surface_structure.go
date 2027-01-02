// SPDX-License-Identifier: Apache-2.0

package featureargs

// The shared option objects of the surface tools. Lengths, angles, and scales are ScalarParameter
// expressions. Each kind tells its own default values when they are different.

// SurfaceStructure tells how a built surface is divided. ExplicitControl (default false) reads
// DegreeU, DegreeV (1 to 11), SpansU, and SpansV (1 to 100); 0 is automatic. MaxSpans (1 to 100,
// default 100) limits the automatic division. SurfaceType is "multiple" (default) | "single".
// Bezier makes one span in each surface. ShortEdgeTolerance (0.0001 to 10 mm, default "0.01 mm")
// removes shorter edges.
type SurfaceStructure struct {
	ExplicitControl    bool   `json:"explicitControl,omitempty"`
	DegreeU            int    `json:"degreeU,omitempty"`
	DegreeV            int    `json:"degreeV,omitempty"`
	SpansU             int    `json:"spansU,omitempty"`
	SpansV             int    `json:"spansV,omitempty"`
	MaxSpans           int    `json:"maxSpans,omitempty"`
	SurfaceType        string `json:"surfaceType,omitempty"`
	Bezier             bool   `json:"bezier,omitempty"`
	ShortEdgeTolerance string `json:"shortEdgeTolerance,omitempty"`
}

// BuildTolerances replaces the tolerances of the document for one feature. Position and
// Topological are lengths, Tangent is an angle, and Curvature is a relative difference. Each is
// more than 0; an absent value is that of the document.
type BuildTolerances struct {
	Position    string   `json:"position,omitempty"`
	Tangent     string   `json:"tangent,omitempty"`
	Curvature   *float64 `json:"curvature,omitempty"`
	Topological string   `json:"topological,omitempty"`
}

// LawStation is the value of a law at one Position, a fraction (0 to 1) of the length. A list has
// 2 or more stations in order of position, and it replaces the constant value.
type LawStation struct {
	Position float64 `json:"position"`
	Value    string  `json:"value"`
}

// RollSection is the round section of a flange tool. SectionMode is "circular" (default) |
// "g1Tangent" | "g2Curvature". Specify is "radius" (default) | "centerRadius" | "tangentOffset" |
// "both" (Radius and CenterRadius); each has its value in the field of its name. Radius is "10
// mm" by default, and RadiusStations replace it. FormFactor (default "1") is for the sections
// that are not circular. Flip turns the section to the other side.
type RollSection struct {
	SectionMode    string                `json:"sectionMode,omitempty"`
	Specify        string                `json:"specify,omitempty"`
	Radius         string                `json:"radius,omitempty"`
	RadiusStations []FilletRadiusStation `json:"radiusStations,omitempty"`
	CenterRadius   string                `json:"centerRadius,omitempty"`
	TangentOffset  string                `json:"tangentOffset,omitempty"`
	FormFactor     string                `json:"formFactor,omitempty"`
	Flip           bool                  `json:"flip,omitempty"`
}

// FlangeSection is the straight end after a round section. Create (default true) makes it. Type
// is "sweepAngle" (default) | "tangent" | "draftAngle". Angle is "90 deg" and Length is "10 mm"
// (0.01 to 1000 mm) by default; the stations replace them. Flip turns it to the other side.
type FlangeSection struct {
	Create         *bool        `json:"create,omitempty"`
	Type           string       `json:"type,omitempty"`
	Angle          string       `json:"angle,omitempty"`
	AngleStations  []LawStation `json:"angleStations,omitempty"`
	Length         string       `json:"length,omitempty"`
	LengthStations []LawStation `json:"lengthStations,omitempty"`
	Flip           bool         `json:"flip,omitempty"`
}

// PatternAxis tells the places along one direction. Specify is "number" (default) | "spacing" |
// "numberAndSpacing"; Number (1 to 1000, with the original) and Spacing (default "100 mm") are
// both saved. RangeFit puts the last copy at the end. Start and End are the used part (default 0
// and 1). For each copy, Scale (0.01 to 100, default "1") and Offset (default "0 mm") are added
// one time more. Stagger shifts each second row by half a step. RotationOn uses Rotation, three
// angles for each step.
type PatternAxis struct {
	Specify    string   `json:"specify,omitempty"`
	Number     *int     `json:"number,omitempty"`
	Spacing    string   `json:"spacing,omitempty"`
	RangeFit   bool     `json:"rangeFit,omitempty"`
	Start      *float64 `json:"start,omitempty"`
	End        *float64 `json:"end,omitempty"`
	Scale      string   `json:"scale,omitempty"`
	Offset     string   `json:"offset,omitempty"`
	Stagger    bool     `json:"stagger,omitempty"`
	RotationOn bool     `json:"rotationOn,omitempty"`
	Rotation   []string `json:"rotation,omitempty"`
}
