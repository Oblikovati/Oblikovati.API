// SPDX-License-Identifier: Apache-2.0

package featureargs

// Surfaces that come from curves, and the surface primitives. A curve input selects a curve, an
// edge, or a sketch curve. Lengths, angles, and scales are ScalarParameter expressions.

const (
	KindRail             = "rail"
	KindSquare           = "square"
	KindSurfaceRevolve   = "surfaceRevolve"
	KindSurfacePrimitive = "surfacePrimitive"
)

// Rail moves the curve Profile along one or two rails (KindRail). MoreProfiles has the other
// generation curves in their order along the rails. Crown is the height of the crown (default 0).
// Rail1Continuity and Rail2Continuity are "g0" (default) | "g1" | "g2" | "g3"; above "g0" the
// rail must be an edge of a surface.
//
// With two rails, TransformControl is "proportional" (default) | "nonProportional" |
// "rotateNoTrim" | "rotateAndTrim". The next options are for one rail only. SweepMode is
// "natural" (default) | "view" | "parallel", with ViewVector "x" (default) | "y" | "z" for
// "view". SweepPivot is "closest" (default) | "offCurve" | "onCurve", with the parameters
// CurvePivot and RailPivot (0 to 1, default 0) for "onCurve". FixedCurve is "rail" (default) |
// "generation". Rotation (default "0 deg") and Scale (default 1) are those at the end of the rail.
//
// CurveSegments uses only the part (0 to 1) of each curve between its Start (default 0) and its
// End (default 1); without it these six numbers are refused. RebuildRails (default true) makes
// the rails compatible first.
type Rail struct {
	Profile          SurfacingEntityRef   `json:"profile"`
	MoreProfiles     []SurfacingEntityRef `json:"moreProfiles,omitempty"`
	Rail1            SurfacingEntityRef   `json:"rail1"`
	Rail2            *SurfacingEntityRef  `json:"rail2,omitempty"`
	Crown            string               `json:"crown,omitempty"`
	Rail1Continuity  string               `json:"rail1Continuity,omitempty"`
	Rail2Continuity  string               `json:"rail2Continuity,omitempty"`
	TransformControl string               `json:"transformControl,omitempty"`
	SweepMode        string               `json:"sweepMode,omitempty"`
	ViewVector       string               `json:"viewVector,omitempty"`
	SweepPivot       string               `json:"sweepPivot,omitempty"`
	CurvePivot       float64              `json:"curvePivot,omitempty"`
	RailPivot        float64              `json:"railPivot,omitempty"`
	FixedCurve       string               `json:"fixedCurve,omitempty"`
	Rotation         string               `json:"rotation,omitempty"`
	Scale            *float64             `json:"scale,omitempty"`
	CurveSegments    bool                 `json:"curveSegments,omitempty"`
	GenerationStart  *float64             `json:"generationStart,omitempty"`
	GenerationEnd    *float64             `json:"generationEnd,omitempty"`
	Rail1Start       *float64             `json:"rail1Start,omitempty"`
	Rail1End         *float64             `json:"rail1End,omitempty"`
	Rail2Start       *float64             `json:"rail2Start,omitempty"`
	Rail2End         *float64             `json:"rail2End,omitempty"`
	RebuildRails     *bool                `json:"rebuildRails,omitempty"`
}

// Kind reports the feature kind Rail creates.
func (Rail) Kind() string { return KindRail }

// Square fills the region between four connected curves (KindSquare). C0 and C1 are opposite
// boundaries, and D0 and D1 are the other two. The continuity of a boundary is "free" (default) |
// "g0" | "g1" | "g2" | "impliedTangent" | "impliedCurvature". A tangent angle (default "0 deg",
// less than 90 degrees) turns the surface from the tangent plane, only with "g1". A rebuild flag
// fits that boundary with the fewest uniform spans.
//
// BlendType is "linear" (default) | "cubic". Blend13 and Blend24 (0 to 1, default 0.5) are the
// weights of the pair C0, C1 and of the pair D0, D1. Influence13 and Influence24 (default 1) are
// the lengths of the tangents, for "cubic". InsertAtMidpoint (default true) adds knots; false
// raises the degree. Crown is the height of the crown (default 0).
type Square struct {
	C0               SurfacingEntityRef `json:"c0"`
	C1               SurfacingEntityRef `json:"c1"`
	D0               SurfacingEntityRef `json:"d0"`
	D1               SurfacingEntityRef `json:"d1"`
	C0Continuity     string             `json:"c0Continuity,omitempty"`
	C1Continuity     string             `json:"c1Continuity,omitempty"`
	D0Continuity     string             `json:"d0Continuity,omitempty"`
	D1Continuity     string             `json:"d1Continuity,omitempty"`
	C0TangentAngle   string             `json:"c0TangentAngle,omitempty"`
	C1TangentAngle   string             `json:"c1TangentAngle,omitempty"`
	D0TangentAngle   string             `json:"d0TangentAngle,omitempty"`
	D1TangentAngle   string             `json:"d1TangentAngle,omitempty"`
	C0Rebuild        bool               `json:"c0Rebuild,omitempty"`
	C1Rebuild        bool               `json:"c1Rebuild,omitempty"`
	D0Rebuild        bool               `json:"d0Rebuild,omitempty"`
	D1Rebuild        bool               `json:"d1Rebuild,omitempty"`
	BlendType        string             `json:"blendType,omitempty"`
	Blend13          *float64           `json:"blend13,omitempty"`
	Blend24          *float64           `json:"blend24,omitempty"`
	Influence13      *float64           `json:"influence13,omitempty"`
	Influence24      *float64           `json:"influence24,omitempty"`
	InsertAtMidpoint *bool              `json:"insertAtMidpoint,omitempty"`
	Crown            string             `json:"crown,omitempty"`
}

// Kind reports the feature kind Square creates.
func (Square) Kind() string { return KindSquare }

// SurfaceRevolve turns the curve Profile about an axis into a surface (KindSurfaceRevolve).
// The axis is AxisRef (a work axis, which the surface then follows), or AxisOrigin (cm, default
// the origin) with AxisDirection (default Z). Angle is "360 deg" and StartAngle is "0 deg" when
// empty. SurfaceType is "freeform" (default) | "barrel" (one arc, for side glass).
//
// Segments (default one for each quarter turn), Degree (default 2), and Pitch (the length for one
// turn, default 0) are refused for "barrel". Periodic makes a full turn without a seam.
type SurfaceRevolve struct {
	Profile       SurfacingEntityRef `json:"profile"`
	AxisOrigin    []float64          `json:"axisOrigin,omitempty"`
	AxisDirection []float64          `json:"axisDirection,omitempty"`
	AxisRef       string             `json:"axisRef,omitempty"`
	Angle         string             `json:"angle,omitempty"`
	StartAngle    string             `json:"startAngle,omitempty"`
	SurfaceType   string             `json:"surfaceType,omitempty"`
	Segments      int                `json:"segments,omitempty"`
	Degree        int                `json:"degree,omitempty"`
	Pitch         string             `json:"pitch,omitempty"`
	Periodic      bool               `json:"periodic,omitempty"`
}

// Kind reports the feature kind SurfaceRevolve creates.
func (SurfaceRevolve) Kind() string { return KindSurfaceRevolve }

// SurfacePrimitive makes surfaces with the shape of a primitive (KindSurfacePrimitive). Position
// (cm, default the origin) is the center; for a cylinder and a cone it is the center of the base.
// Axis defaults to Z. Shape selects the sizes, and an argument of another shape is refused:
//
//   - "plane": Axis, Width, Depth.
//   - "cube": Width, Depth, Height.
//   - "cylinder": Axis, Radius, Height, Sweep, Capped.
//   - "sphere": SphereType, Radius, Sweep.
//   - "cone": Axis, Radius, SecondRadius, Height, Sweep, Capped.
//   - "torus": Axis, MajorRadius, MinorRadius, Sweep.
//
// Sweep defaults to "360 deg". SphereType is "surface" (default) | "shellNoPole" |
// "selfInflatedCube" | "shellTennisBall". History keeps the sizes for a later edit; without it
// the result is a base feature. Rational (default: the document option rationalPrimitives) makes
// an exact shape with weights; without weights, Degree (default 3) is the degree of the
// approximation.
type SurfacePrimitive struct {
	Shape        string    `json:"shape"`
	Position     []float64 `json:"position,omitempty"`
	Axis         []float64 `json:"axis,omitempty"`
	Radius       string    `json:"radius,omitempty"`
	SecondRadius string    `json:"secondRadius,omitempty"`
	MajorRadius  string    `json:"majorRadius,omitempty"`
	MinorRadius  string    `json:"minorRadius,omitempty"`
	Width        string    `json:"width,omitempty"`
	Depth        string    `json:"depth,omitempty"`
	Height       string    `json:"height,omitempty"`
	Sweep        string    `json:"sweep,omitempty"`
	Capped       bool      `json:"capped,omitempty"`
	SphereType   string    `json:"sphereType,omitempty"`
	History      bool      `json:"history,omitempty"`
	Rational     *bool     `json:"rational,omitempty"`
	Degree       int       `json:"degree,omitempty"`
}

// Kind reports the feature kind SurfacePrimitive creates.
func (SurfacePrimitive) Kind() string { return KindSurfacePrimitive }

// curveSurfaceArgs is the contribution of the surfaces from curves to [All].
var curveSurfaceArgs = []Arg{Rail{}, Square{}, SurfaceRevolve{}, SurfacePrimitive{}}
