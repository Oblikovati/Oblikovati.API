// SPDX-License-Identifier: Apache-2.0

package featureargs

// KindSymmetricFillet is the kind of [SymmetricFillet].
const KindSymmetricFillet = "symmetricFillet"

// FilletFlowControl tells how the edges of a fillet surface flow into the neighbor surfaces.
// Start and End are "free" (default) | "edgeAlign" | "extend"; Interior is "free" (default) |
// "edgeAlign". The kinds that say so also take "connect" (joins the adjacent results), "stop"
// (ends square), and "taper" (becomes smaller to zero).
type FilletFlowControl struct {
	Start    string `json:"start,omitempty"`
	Interior string `json:"interior,omitempty"`
	End      string `json:"end,omitempty"`
}

// FilletRadiusStation is the radius (ScalarParameter expression) at one Position, a fraction
// (0 to 1) of the fillet length.
type FilletRadiusStation struct {
	Position float64 `json:"position"`
	Radius   string  `json:"radius"`
}

// SymmetricFillet makes a fillet that starts at a contact line on the first surface set
// (KindSymmetricFillet). The contact line gives the size, thus there is no radius.
// ContactCurves are curves on a surface, inside the first set, which they also name; SetB has
// the opposite faces. SectionMode is "circular" (default) | "g1Tangent" | "g2Curvature" | "g3".
// CurvatureSide is "both" (default) | "side1" | "side2" and is for "g2Curvature" and "g3"; the
// other side is then G1. FormFactor is a ScalarParameter expression (default "1"). RangeStart
// and RangeEnd are fractions of the contact line (default 0 and 1). TrimType is "auto"
// (default) | "curvesOnSurface" | "off".
type SymmetricFillet struct {
	ContactCurves []SurfacingEntityRef `json:"contactCurves"`
	SetB          []SurfacingEntityRef `json:"setB"`
	SectionMode   string               `json:"sectionMode,omitempty"`
	CurvatureSide string               `json:"curvatureSide,omitempty"`
	FormFactor    string               `json:"formFactor,omitempty"`
	FlipFillet    bool                 `json:"flipFillet,omitempty"`
	FlowControl   *FilletFlowControl   `json:"flowControl,omitempty"`
	RangeStart    *float64             `json:"rangeStart,omitempty"`
	RangeEnd      *float64             `json:"rangeEnd,omitempty"`
	ChainSelect   bool                 `json:"chainSelect,omitempty"`
	TrimType      string               `json:"trimType,omitempty"`
}

// Kind reports the feature kind SymmetricFillet creates.
func (SymmetricFillet) Kind() string { return KindSymmetricFillet }

// symmetricFilletArgs is the contribution of the symmetric fillet to [All].
var symmetricFilletArgs = []Arg{SymmetricFillet{}}
