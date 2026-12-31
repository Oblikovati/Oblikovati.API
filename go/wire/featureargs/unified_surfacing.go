// SPDX-License-Identifier: Apache-2.0

package featureargs

// Unified Class-A surfacing & parametric CAD feature kinds (G5, G6, G9).
// Every dimensional, angular, radius, or scale input accepts a unit-bearing
// ScalarParameter expression string (e.g. "15 mm", "0.5 * d0", "3 deg");
// explicit 3D coordinates and offsets use database units (cm). Entity inputs
// use immutable (FeatureID, ReferenceKey) selectors rather than display names.

const (
	KindCvSculpt             = "cvSculpt"
	KindConvertToBaseFeature = "convertToBaseFeature"
	KindSurfaceFillet        = "surfaceFillet"
	KindAlignSurface         = "alignSurface"
	KindRebuildSurface       = "rebuildSurface"
	KindBlendCurve           = "blendCurve"
	KindCvCurve              = "cvCurve"
	KindEditPointCurve       = "editPointCurve"
	KindDeform               = "deform"
)

// SurfacingEntityRef is the canonical immutable selector for a face, edge,
// body, or sketch curve consumed by a Class-A surfacing feature. It binds by
// (FeatureID, ReferenceKey) — or (SketchIndex, EntityID) for sketch entities —
// so renaming features or sketches in the Model Browser never breaks links.
type SurfacingEntityRef struct {
	FeatureID    uint64 `json:"featureId,omitempty"`
	ReferenceKey string `json:"referenceKey,omitempty"`
	BodyKey      string `json:"bodyKey,omitempty"`
	SketchIndex  *int   `json:"sketchIndex,omitempty"`
	EntityID     uint64 `json:"entityId,omitempty"`
}

// CvSculptDelta records one control-vertex displacement on a procedural surface
// inside a non-destructive [CvSculpt] feature. Delta is [du, dv, dn] in local
// UVN frame or [dx, dy, dz] in world frame (database units, cm); DeltaExpr
// optionally supplies ScalarParameter expressions overriding Delta entries.
type CvSculptDelta struct {
	U         int        `json:"u"`
	V         int        `json:"v"`
	Delta     [3]float64 `json:"delta"`
	DeltaExpr [3]string  `json:"deltaExpr,omitempty"`
	Weight    *float64   `json:"weight,omitempty"`
}

// CvSculptFalloff configures proportional neighborhood falloff around sculpted CVs.
// Radius is a ScalarParameter expression (e.g. "25 mm"); Shape is "smooth",
// "linear", or "gaussian".
type CvSculptFalloff struct {
	Radius string `json:"radius,omitempty"`
	Shape  string `json:"shape,omitempty"`
}

// CvSculpt records non-destructive control-vertex sculpting (SurfaceDirectEdit)
// on a procedural surface so upstream parametric sketch/parameter edits replay
// deterministically without wiping out manual Class-A sculpting (KindCvSculpt).
// Frame is "uvn" (default, local tangent/normal frame) or "world" (cm).
type CvSculpt struct {
	TargetFeatureID      uint64           `json:"targetFeatureId,omitempty"`
	TargetFaceKey        string           `json:"targetFaceKey"`
	Frame                string           `json:"frame,omitempty"`
	Deltas               []CvSculptDelta  `json:"deltas"`
	Falloff              *CvSculptFalloff `json:"falloff,omitempty"`
	SymmetryWorkPlaneRef string           `json:"symmetryWorkPlaneRef,omitempty"`
}

// Kind reports the feature kind CvSculpt creates.
func (CvSculpt) Kind() string { return KindCvSculpt }

// ConvertToBaseFeature explicitly bakes a procedural body into a
// NonParametricBaseFeature (ADR-0044) when intentional history removal is
// requested (KindConvertToBaseFeature).
type ConvertToBaseFeature struct {
	BodyKey   string `json:"bodyKey"`
	BodyIndex *int   `json:"bodyIndex,omitempty"`
	Name      string `json:"name,omitempty"`
}

// Kind reports the feature kind ConvertToBaseFeature creates.
func (ConvertToBaseFeature) Kind() string { return KindConvertToBaseFeature }

// SurfaceFillet constructs a Class-A rolling-ball, chordal, or G2/G3 fillet
// between two sets of analytic or NURBS faces (KindSurfaceFillet).
// SectionMode is "circular" | "chordal" | "g0Chamfer" | "g1Tangent" | "g2Curvature" | "g3";
// Continuity is "g1" | "g2" | "g3"; TrimType is "auto" | "curvesOnSurface" | "off".
// Radius, ChordalWidth, and FormFactor accept ScalarParameter expressions.
//
// ConstructionType is "radius" (default) | "chord" (ChordMode "chordalDistance", default, or
// "tangentLength"; ChordalWidth has the value) | "theoretical" (ContactWidth has the value).
// CurvatureSide is "both" (default) | "side1" | "side2", for "g2Curvature" and "g3". CrownMode
// "proportional" (default) | "absolute" and CrownValue are for "g0Chamfer". RadiusStations (2 or
// more, in order of position) replace Radius. RangeStart and RangeEnd are fractions of the
// length (default 0 and 1). MinimumRadius is off when empty. SpanRule is "" (automatic) |
// "maximum" | "exact", with MaxSpans. ContactWidth, CrownValue, and MinimumRadius accept
// ScalarParameter expressions.
type SurfaceFillet struct {
	SetA         []SurfacingEntityRef `json:"setA"`
	SetB         []SurfacingEntityRef `json:"setB"`
	Radius       string               `json:"radius"`
	ChordalWidth string               `json:"chordalWidth,omitempty"`
	SectionMode  string               `json:"sectionMode,omitempty"`
	Continuity   string               `json:"continuity,omitempty"`
	FormFactor   string               `json:"formFactor,omitempty"`
	TrimType     string               `json:"trimType,omitempty"`
	FlipNormalA  bool                 `json:"flipNormalA,omitempty"`
	FlipNormalB  bool                 `json:"flipNormalB,omitempty"`

	ConstructionType string                `json:"constructionType,omitempty"`
	ContactWidth     string                `json:"contactWidth,omitempty"`
	ChordMode        string                `json:"chordMode,omitempty"`
	CurvatureSide    string                `json:"curvatureSide,omitempty"`
	CrownMode        string                `json:"crownMode,omitempty"`
	CrownValue       string                `json:"crownValue,omitempty"`
	RadiusStations   []FilletRadiusStation `json:"radiusStations,omitempty"`
	FlowControl      *FilletFlowControl    `json:"flowControl,omitempty"`
	RangeStart       *float64              `json:"rangeStart,omitempty"`
	RangeEnd         *float64              `json:"rangeEnd,omitempty"`
	MinimumRadius    string                `json:"minimumRadius,omitempty"`
	SpanRule         string                `json:"spanRule,omitempty"`
	MaxSpans         int                   `json:"maxSpans,omitempty"`
}

// Kind reports the feature kind SurfaceFillet creates.
func (SurfaceFillet) Kind() string { return KindSurfaceFillet }

// AlignSurface aligns a slave surface edge to a master surface edge with G0–G3
// continuity (KindAlignSurface). Analytic master faces are losslessly promoted
// on demand. Continuity is "g0" | "g1" | "g2" | "g3"; ModifyMode is "edge" |
// "project" | "interior"; TangentScale and CurvatureScale accept ScalarParameter
// expressions.
//
// Modify is "slave" (default) | "master" | "both"; Intersection "fixed" (default) | "free" is for
// "both". AlignmentType is "default" | "project" | "directional" | "colinear"; "project" and
// "directional" read AlignmentVector. LockPositionRow and LockTangentRow keep CV rows.
// PositionInfluence (0 to 1, "g0" only) moves the master by half of that part of the gap.
// BlendRows spreads the change over more CV rows. PartialMode is "off" (default) | "tJoin" |
// "general", with PartialStart and PartialEnd as fractions of the edge (default 0 and 1) and
// InteriorAllowed "start" | "end" | "both" (default) for "general". TangentScaleStart and
// TangentScaleEnd default to TangentScale. ExplicitDegree and ExplicitSpans are automatic at 0.
// PositionInfluence, the skews, and the scales accept ScalarParameter expressions.
type AlignSurface struct {
	MasterFeatureID uint64 `json:"masterFeatureId,omitempty"`
	MasterFaceKey   string `json:"masterFaceKey"`
	MasterEdgeKey   string `json:"masterEdgeKey"`
	SlaveFeatureID  uint64 `json:"slaveFeatureId,omitempty"`
	SlaveFaceKey    string `json:"slaveFaceKey"`
	SlaveEdgeKey    string `json:"slaveEdgeKey"`
	Continuity      string `json:"continuity"`
	ModifyMode      string `json:"modifyMode,omitempty"`
	TangentScale    string `json:"tangentScale,omitempty"`
	CurvatureScale  string `json:"curvatureScale,omitempty"`

	Modify            string    `json:"modify,omitempty"`
	Intersection      string    `json:"intersection,omitempty"`
	AlignmentType     string    `json:"alignmentType,omitempty"`
	AlignmentVector   []float64 `json:"alignmentVector,omitempty"`
	LockPositionRow   bool      `json:"lockPositionRow,omitempty"`
	LockTangentRow    bool      `json:"lockTangentRow,omitempty"`
	PositionInfluence string    `json:"positionInfluence,omitempty"`
	BlendRows         int       `json:"blendRows,omitempty"`
	PartialMode       string    `json:"partialMode,omitempty"`
	PartialStart      *float64  `json:"partialStart,omitempty"`
	PartialEnd        *float64  `json:"partialEnd,omitempty"`
	InteriorAllowed   string    `json:"interiorAllowed,omitempty"`
	StartSkew         string    `json:"startSkew,omitempty"`
	EndSkew           string    `json:"endSkew,omitempty"`
	TangentScaleStart string    `json:"tangentScaleStart,omitempty"`
	TangentScaleEnd   string    `json:"tangentScaleEnd,omitempty"`
	ExplicitDegree    int       `json:"explicitDegree,omitempty"`
	ExplicitSpans     int       `json:"explicitSpans,omitempty"`
}

// Kind reports the feature kind AlignSurface creates.
func (AlignSurface) Kind() string { return KindAlignSurface }

// RebuildSurface reparameterizes a target surface face to explicit NURBS degree
// and span counts while tracking MaxDeviation (ScalarParameter expression)
// (KindRebuildSurface).
type RebuildSurface struct {
	TargetFeatureID uint64 `json:"targetFeatureId,omitempty"`
	TargetFaceKey   string `json:"targetFaceKey"`
	DegreeU         int    `json:"degreeU,omitempty"`
	DegreeV         int    `json:"degreeV,omitempty"`
	SpansU          int    `json:"spansU,omitempty"`
	SpansV          int    `json:"spansV,omitempty"`
	NonRational     bool   `json:"nonRational,omitempty"`
	MaxDeviation    string `json:"maxDeviation,omitempty"`
}

// Kind reports the feature kind RebuildSurface creates.
func (RebuildSurface) Kind() string { return KindRebuildSurface }

// BlendCurve creates an associative G0–G3 transition curve between two sketch
// curves or B-Rep edges (KindBlendCurve). ContinuityA/B are "g0"|"g1"|"g2"|"g3";
// AtA/AtB are "start"|"end"|"param" (using TA/TB when "param"); ScaleA/ScaleB
// accept ScalarParameter expressions.
type BlendCurve struct {
	CurveA      SurfacingEntityRef `json:"curveA"`
	CurveB      SurfacingEntityRef `json:"curveB"`
	ContinuityA string             `json:"continuityA"`
	ContinuityB string             `json:"continuityB"`
	AtA         string             `json:"atA,omitempty"`
	AtB         string             `json:"atB,omitempty"`
	TA          *float64           `json:"tA,omitempty"`
	TB          *float64           `json:"tB,omitempty"`
	ScaleA      string             `json:"scaleA,omitempty"`
	ScaleB      string             `json:"scaleB,omitempty"`
	FlipA       bool               `json:"flipA,omitempty"`
	FlipB       bool               `json:"flipB,omitempty"`
}

// Kind reports the feature kind BlendCurve creates.
func (BlendCurve) Kind() string { return KindBlendCurve }

// CurveEndpointSnap binds a [CvCurve] or [EditPointCurve] start/end point
// associatively to an existing 2D/3D sketch entity or B-Rep edge with G0–G3
// continuity. At is "start"|"end"|"param"; Scale accepts a ScalarParameter expression.
type CurveEndpointSnap struct {
	Target     SurfacingEntityRef `json:"target"`
	Continuity string             `json:"continuity,omitempty"`
	At         string             `json:"at,omitempty"`
	T          *float64           `json:"t,omitempty"`
	Scale      string             `json:"scale,omitempty"`
	Flip       bool               `json:"flip,omitempty"`
}

// CvCurve authors a 3D NURBS curve from explicit control vertices in database
// units (cm) (KindCvCurve). Parametrization is "uniform" | "chord" | "centripetal".
type CvCurve struct {
	Degree            int                `json:"degree"`
	Points            [][]float64        `json:"points"`
	Weights           []float64          `json:"weights,omitempty"`
	Knots             []float64          `json:"knots,omitempty"`
	Parametrization   string             `json:"parametrization,omitempty"`
	ProgressiveDegree bool               `json:"progressiveDegree,omitempty"`
	StartSnap         *CurveEndpointSnap `json:"startSnap,omitempty"`
	EndSnap           *CurveEndpointSnap `json:"endSnap,omitempty"`
}

// Kind reports the feature kind CvCurve creates.
func (CvCurve) Kind() string { return KindCvCurve }

// EditPointCurve authors a 3D NURBS curve interpolating explicit edit points
// in database units (cm) (KindEditPointCurve). Parametrization is "uniform" |
// "chord" | "centripetal" (explicitly modeled to prevent interpolation drift).
type EditPointCurve struct {
	Degree            int                `json:"degree,omitempty"`
	Points            [][]float64        `json:"points"`
	Weights           []float64          `json:"weights,omitempty"`
	Knots             []float64          `json:"knots,omitempty"`
	Parametrization   string             `json:"parametrization,omitempty"`
	ProgressiveDegree bool               `json:"progressiveDegree,omitempty"`
	StartSnap         *CurveEndpointSnap `json:"startSnap,omitempty"`
	EndSnap           *CurveEndpointSnap `json:"endSnap,omitempty"`
}

// Kind reports the feature kind EditPointCurve creates.
func (EditPointCurve) Kind() string { return KindEditPointCurve }

// Deform applies a parametric global deformation to a target solid or surface
// body (KindDeform). Mode is "lattice" | "bend" | "twist" | "taper" | "stretch".
// Axis is a 3D direction vector (or [ox, oy, oz, dx, dy, dz] in cm); AxisOrigin
// optionally supplies an explicit [x, y, z] origin in cm. Magnitude, RangeMin,
// and RangeMax accept ScalarParameter expressions; LatticeCounts is [nu, nv, nw]
// for "lattice" FFD mode.
type Deform struct {
	Mode            string    `json:"mode"`
	TargetFeatureID uint64    `json:"targetFeatureId,omitempty"`
	TargetBodyKey   string    `json:"targetBodyKey"`
	Axis            []float64 `json:"axis,omitempty"`
	AxisOrigin      []float64 `json:"axisOrigin,omitempty"`
	Magnitude       string    `json:"magnitude"`
	RangeMin        string    `json:"rangeMin,omitempty"`
	RangeMax        string    `json:"rangeMax,omitempty"`
	LatticeCounts   [3]int    `json:"latticeCounts,omitempty"`
}

// Kind reports the feature kind Deform creates.
func (Deform) Kind() string { return KindDeform }

// unifiedSurfacingArgs is the unified surfacing family's contribution to [All].
var unifiedSurfacingArgs = []Arg{
	CvSculpt{}, ConvertToBaseFeature{}, SurfaceFillet{}, AlignSurface{},
	RebuildSurface{}, BlendCurve{}, CvCurve{}, EditPointCurve{}, Deform{},
}
