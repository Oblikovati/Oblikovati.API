// SPDX-License-Identifier: Apache-2.0

package featureargs

// Tools that make or change free curves. A curve input selects a curve, an edge, or a sketch
// curve. Points and vectors are in world coordinates (cm); lengths, angles, and scales are
// ScalarParameter expressions.

const (
	KindKeypointCurve  = "keypointCurve"
	KindEditCurve      = "editCurve"
	KindPlanarizeCurve = "planarizeCurve"
	KindProjectCurve   = "projectCurve"
	KindCurveFillet    = "curveFillet"
)

// KeypointCurve makes a curve from a few points (KindKeypointCurve). Shape selects the inputs:
//
//   - "line": 2 Points.
//   - "arc": 3 Points, start, middle, and end.
//   - "circle": 1 point (the center), Radius, Axis.
//   - "ellipse": 2 Points, as Definition tells: "centerAndEnd" (default) | "axisEndpoints"; Ratio
//     (above 0 to 1, default 0.5) of the second axis; Axis; Sweep.
//   - "lineAtAngle": 1 point on Curve, with the Angle to the curve and the Length.
//   - "tangentToCurve": 1 point; the line goes to the place where it is tangent to Curve.
//   - "perpendicular": 1 point; the line meets Curve at a right angle. Projected (default false)
//     uses the curve in the plane of Axis through the point. FromCurve (default true) starts the
//     line at the curve.
//
// Axis is the normal of the plane (default Z). Sweep defaults to "360 deg". Degree of a line is 1
// to 3 (default 1). An arc or a circle is exact without Degree and Spans; with one of them it is
// an approximation with degree 2 to 7 (default 6) and 1 to 100 spans for an arc or 1 to 32 spans
// for a circle (default 1). A line tangent to two curves is [EditCurve] "tangentLine".
type KeypointCurve struct {
	Shape      string              `json:"shape"`
	Points     [][]float64         `json:"points,omitempty"`
	Degree     int                 `json:"degree,omitempty"`
	Spans      int                 `json:"spans,omitempty"`
	Radius     string              `json:"radius,omitempty"`
	Axis       []float64           `json:"axis,omitempty"`
	Ratio      *float64            `json:"ratio,omitempty"`
	Sweep      string              `json:"sweep,omitempty"`
	Definition string              `json:"definition,omitempty"`
	Curve      *SurfacingEntityRef `json:"curve,omitempty"`
	Angle      string              `json:"angle,omitempty"`
	Length     string              `json:"length,omitempty"`
	Projected  bool                `json:"projected,omitempty"`
	FromCurve  *bool               `json:"fromCurve,omitempty"`
}

// Kind reports the feature kind KeypointCurve creates.
func (KeypointCurve) Kind() string { return KindKeypointCurve }

// EditCurve makes a curve from Curve (KindEditCurve). Operation selects the other inputs, and an
// argument of another operation is refused. KeepOriginals false replaces the source, which is
// possible only for a curve of a surface tool; the default is true, but "rebuild" replaces the
// source without it.
//
//   - "reverse": none.
//   - "rebuild": Degree (default 3) and Spans (default 4), KeepOriginals. Or RebuildType
//     "reduceSpans" | "curvature" | "delMultiKnots" | "uniformKnots" | "matchKnots" (with the
//     knots of Second), with Tolerance (default "1 mm"), MaxSpans (1 to 64, default 10),
//     MaxSpansFactor (0.1 to 10), Degree, Cvs (2 to 200), and Smooth.
//   - "fair": Smoothing (default 0.5), Iterations (default 10), LockEnds (default true).
//   - "offset": Distance in Plane (a work plane), CutLoops, and the offset options below.
//   - "offsetOnSurface": Distance on Surface, and the offset options below.
//   - "project": to Surface or to Plane.
//   - "trim": by Cutter, and Keep is "start" | "end"; or by Cutters, and KeptPieces lists the
//     pieces that stay, from 0. TrimType "range" keeps the part from RangeStart to RangeEnd
//     (default 0 and 1); on a closed curve the start can be after the end. KeepOriginals.
//   - "combine": with Second, each seen along its direction. AutomaticDirection (default true) is
//     square to the plane of the curve; false reads Direction1 and Direction2, "x" | "y" | "z".
//   - "tangentLine": a line tangent to Curve and Second. Solution (from 1, default 1) selects one
//     of the lines.
//   - "addPoints": Points (cm) extend the end End, "end" (default) | "start".
//   - "stretch": moves the end MovedEnd, "end" (default) | "start", to Position (cm). FixedEnd
//     "locked" (default) | "floating" tells if the other end keeps its tangent.
//   - "section": divides the curve, or puts new geometry at the cuts; see SectionMode.
//   - "duplicate": an exact free copy. Curve can be an isoparametric curve with the reference key
//     "iso:<u or v>:<fraction>:<face key>".
//   - "breakAtInflections": divides the curve where its curvature changes the side.
//   - "breakAtCrossings": divides the curve where it meets itself or one of Cutters.
//   - "fit": Degree (1 to 9, default 3) and Spans (1 to 64, default 1). MoreCurves are the next
//     pieces of a chain. Tolerance adds spans until the deviation is in this limit.
//     KeepOriginals.
//   - "transformToRails": moves the ends to Rail1 and Rail2 at Param1 and Param2 (0 to 1, default
//     the nearest place). Transform is "translate" (default) | "rotate" | "rotateScale".
//   - "projectTangent": see TargetCurves.
//
// SectionMode is "segment" (default; each piece stays) | "slice", and SliceOutput "curve"
// (default) | "editPoints" | "points" tells what a slice makes. Criterion is "geometry" (default;
// Cutters or Plane) | "parameter" (Parameters, 0 to 1, or Count equal parts) | "distance"
// (Distance along the curve, Repeat times, default 1).
//
// OffsetMode is "automatic" (default) | "cvOffset" | "explicit" (Degree and Spans) | "original"
// (the control points of the source). OffsetMeasure is "arcLength" (default) | "chordalLength".
// DeviationTolerance and MinimumSpanLength default to "0.1 mm". BothSides makes a second curve.
// Attach and RestoreConnection connect the pieces of a chain. BlendContinuity of the corners is
// "none" (default) | "g1" | "g2". StartCondition and EndCondition at the ends on a surface are
// "free" (default) | "tangent" | "perpendicular".
//
// "projectTangent" puts the end End ("end", default, or "start") on Surface at TargetUV (default
// the nearest place), or on the crossing of two TargetCurves. MatchPosition and MatchTangent
// default to true, and MatchCurvature to false. TangentAlign on a surface is "normal" (default) |
// "u" | "v". Parameter (0 to 1) moves the place along the target. TangentScale "0" (default) and
// KeepTangentLength keep the length of the tangent. Rotation has three angles about world X, Y,
// Z. Reverse turns the tangent. Region is "local" (default) | "global". ContactTolerance defaults
// to "0.01 mm".
type EditCurve struct {
	Operation          string               `json:"operation"`
	Curve              SurfacingEntityRef   `json:"curve"`
	Second             *SurfacingEntityRef  `json:"second,omitempty"`
	MoreCurves         []SurfacingEntityRef `json:"moreCurves,omitempty"`
	KeepOriginals      *bool                `json:"keepOriginals,omitempty"`
	Degree             int                  `json:"degree,omitempty"`
	Spans              int                  `json:"spans,omitempty"`
	RebuildType        string               `json:"rebuildType,omitempty"`
	Tolerance          string               `json:"tolerance,omitempty"`
	MaxSpans           int                  `json:"maxSpans,omitempty"`
	MaxSpansFactor     float64              `json:"maxSpansFactor,omitempty"`
	Cvs                int                  `json:"cvs,omitempty"`
	Smooth             bool                 `json:"smooth,omitempty"`
	Smoothing          *float64             `json:"smoothing,omitempty"`
	Iterations         int                  `json:"iterations,omitempty"`
	LockEnds           *bool                `json:"lockEnds,omitempty"`
	Plane              string               `json:"plane,omitempty"`
	Surface            string               `json:"surface,omitempty"`
	Distance           string               `json:"distance,omitempty"`
	CutLoops           bool                 `json:"cutLoops,omitempty"`
	OffsetMode         string               `json:"offsetMode,omitempty"`
	OffsetMeasure      string               `json:"offsetMeasure,omitempty"`
	DeviationTolerance string               `json:"deviationTolerance,omitempty"`
	MinimumSpanLength  string               `json:"minimumSpanLength,omitempty"`
	BothSides          bool                 `json:"bothSides,omitempty"`
	Attach             bool                 `json:"attach,omitempty"`
	RestoreConnection  bool                 `json:"restoreConnection,omitempty"`
	BlendContinuity    string               `json:"blendContinuity,omitempty"`
	StartCondition     string               `json:"startCondition,omitempty"`
	EndCondition       string               `json:"endCondition,omitempty"`
	Cutter             *SurfacingEntityRef  `json:"cutter,omitempty"`
	Keep               string               `json:"keep,omitempty"`
	TrimType           string               `json:"trimType,omitempty"`
	Cutters            []SurfacingEntityRef `json:"cutters,omitempty"`
	KeptPieces         []int                `json:"keptPieces,omitempty"`
	RangeStart         *float64             `json:"rangeStart,omitempty"`
	RangeEnd           *float64             `json:"rangeEnd,omitempty"`
	AutomaticDirection *bool                `json:"automaticDirection,omitempty"`
	Direction1         string               `json:"direction1,omitempty"`
	Direction2         string               `json:"direction2,omitempty"`
	Solution           int                  `json:"solution,omitempty"`
	Points             [][]float64          `json:"points,omitempty"`
	End                string               `json:"end,omitempty"`
	MovedEnd           string               `json:"movedEnd,omitempty"`
	Position           []float64            `json:"position,omitempty"`
	FixedEnd           string               `json:"fixedEnd,omitempty"`
	SectionMode        string               `json:"sectionMode,omitempty"`
	SliceOutput        string               `json:"sliceOutput,omitempty"`
	Criterion          string               `json:"criterion,omitempty"`
	Parameters         []float64            `json:"parameters,omitempty"`
	Count              int                  `json:"count,omitempty"`
	Repeat             int                  `json:"repeat,omitempty"`
	Rail1              *SurfacingEntityRef  `json:"rail1,omitempty"`
	Rail2              *SurfacingEntityRef  `json:"rail2,omitempty"`
	Param1             *float64             `json:"param1,omitempty"`
	Param2             *float64             `json:"param2,omitempty"`
	Transform          string               `json:"transform,omitempty"`
	TargetUV           []float64            `json:"targetUv,omitempty"`
	TargetCurves       []SurfacingEntityRef `json:"targetCurves,omitempty"`
	MatchPosition      *bool                `json:"matchPosition,omitempty"`
	MatchTangent       *bool                `json:"matchTangent,omitempty"`
	MatchCurvature     bool                 `json:"matchCurvature,omitempty"`
	KeepTangentLength  bool                 `json:"keepTangentLength,omitempty"`
	TangentAlign       string               `json:"tangentAlign,omitempty"`
	Parameter          float64              `json:"parameter,omitempty"`
	TangentScale       string               `json:"tangentScale,omitempty"`
	Rotation           []string             `json:"rotation,omitempty"`
	Reverse            bool                 `json:"reverse,omitempty"`
	Region             string               `json:"region,omitempty"`
	ContactTolerance   string               `json:"contactTolerance,omitempty"`
}

// Kind reports the feature kind EditCurve creates.
func (EditCurve) Kind() string { return KindEditCurve }

// PlanarizeCurve moves the control points of Curve to one plane (KindPlanarizeCurve). Projection
// is "best" (default; the best-fit plane, and LockEnds, default true, keeps the end points) |
// "axis" (PrincipalPlane "xy" | "yz" | "xz") | "plane" (Plane, a work plane or a planar face) |
// "view" (ViewDirection). KeepOriginals (default true) keeps the source; false replaces it, which
// is possible only for a curve or surface of a surface tool.
type PlanarizeCurve struct {
	Curve          SurfacingEntityRef `json:"curve"`
	Projection     string             `json:"projection,omitempty"`
	PrincipalPlane string             `json:"principalPlane,omitempty"`
	ViewDirection  []float64          `json:"viewDirection,omitempty"`
	Plane          string             `json:"plane,omitempty"`
	LockEnds       *bool              `json:"lockEnds,omitempty"`
	KeepOriginals  *bool              `json:"keepOriginals,omitempty"`
}

// Kind reports the feature kind PlanarizeCurve creates.
func (PlanarizeCurve) Kind() string { return KindPlanarizeCurve }

// ProjectCurve puts Curve on Surface (KindProjectCurve). Create is "curvesOnSurfaces" (default) |
// "curves". VectorOptions is the direction: "x" | "y" | "z" | "view" (ViewDirection) | "picked"
// (Vector, a work axis) | "normal" (to the nearest place). LimitProjection keeps the result in
// PositiveDistance and NegativeDistance from the curve along the direction; it is refused for
// "normal".
type ProjectCurve struct {
	Curve            SurfacingEntityRef `json:"curve"`
	Surface          string             `json:"surface"`
	Create           string             `json:"create,omitempty"`
	VectorOptions    string             `json:"vectorOptions"`
	Vector           string             `json:"vector,omitempty"`
	ViewDirection    []float64          `json:"viewDirection,omitempty"`
	LimitProjection  bool               `json:"limitProjection,omitempty"`
	PositiveDistance string             `json:"positiveDistance,omitempty"`
	NegativeDistance string             `json:"negativeDistance,omitempty"`
}

// Kind reports the feature kind ProjectCurve creates.
func (ProjectCurve) Kind() string { return KindProjectCurve }

// CurveFillet makes a corner curve between Curve and Second (KindCurveFillet). Section is
// "tangent" (default; FormFactor, default 1, gives its fullness) | "circular". FilletPlane is
// "automatic" (default) | "x" | "y" | "z". Trim is "off" (default) | "both".
//
// ConstructionType is "radius" (default) | "chord", with ChordalWidth as the value of ChordMode
// "chordalDistance" (default) | "tangentLength". Specify is "centerRadius" (default) |
// "tangentOffset" (TangentOffset replaces Radius). ExplicitControl uses Degree (default 5) and
// Spans (default 1) for the curve.
type CurveFillet struct {
	Curve            SurfacingEntityRef `json:"curve"`
	Second           SurfacingEntityRef `json:"second"`
	Radius           string             `json:"radius,omitempty"`
	Section          string             `json:"section,omitempty"`
	FormFactor       *float64           `json:"formFactor,omitempty"`
	FilletPlane      string             `json:"filletPlane,omitempty"`
	Trim             string             `json:"trim,omitempty"`
	ConstructionType string             `json:"constructionType,omitempty"`
	ChordMode        string             `json:"chordMode,omitempty"`
	ChordalWidth     string             `json:"chordalWidth,omitempty"`
	Specify          string             `json:"specify,omitempty"`
	TangentOffset    string             `json:"tangentOffset,omitempty"`
	ExplicitControl  bool               `json:"explicitControl,omitempty"`
	Degree           int                `json:"degree,omitempty"`
	Spans            int                `json:"spans,omitempty"`
}

// Kind reports the feature kind CurveFillet creates.
func (CurveFillet) Kind() string { return KindCurveFillet }

// curveToolArgs is the contribution of the curve tools to [All].
var curveToolArgs = []Arg{
	KeypointCurve{},
	EditCurve{},
	PlanarizeCurve{},
	ProjectCurve{},
	CurveFillet{},
}
