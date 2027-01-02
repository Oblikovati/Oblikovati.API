// SPDX-License-Identifier: Apache-2.0

package featureargs

// Tools that connect, divide, copy, scale, and repair complete objects. A surface or body text is
// a reference key. Lengths, angles, and scales are ScalarParameter expressions; points are in cm.

const (
	KindAttach               = "attach"
	KindDetach               = "detach"
	KindDuplicateObject      = "duplicateObject"
	KindDuplicateMirror      = "duplicateMirror"
	KindScaleNonProportional = "scaleNonProportional"
	KindRotationalScale      = "rotationalScale"
	KindCopyObject           = "copyObject"
	KindRepairBodies         = "repairBodies"
)

// Attach joins two curves (Curve, SecondCurve) or two surfaces (Surface, SecondSurface) into one
// (KindAttach). Type is "blend" (default) | "connect" (the shapes stay). Position (default "0.1
// mm") is the largest gap. BlendBias (0 to 1, default 0) moves the blend between the two ends,
// and InsertSpans keeps more of the shapes; both are for "blend". KeepOriginals is false by
// default.
type Attach struct {
	Curve         *SurfacingEntityRef `json:"curve,omitempty"`
	SecondCurve   *SurfacingEntityRef `json:"secondCurve,omitempty"`
	Surface       string              `json:"surface,omitempty"`
	SecondSurface string              `json:"secondSurface,omitempty"`
	Type          string              `json:"type,omitempty"`
	Position      string              `json:"position,omitempty"`
	BlendBias     float64             `json:"blendBias,omitempty"`
	InsertSpans   bool                `json:"insertSpans,omitempty"`
	KeepOriginals bool                `json:"keepOriginals,omitempty"`
}

// Kind reports the feature kind Attach creates.
func (Attach) Kind() string { return KindAttach }

// Detach divides Curve or Surface at one parameter (KindDetach). At (0 to 1, default 0.5) is a
// part of the parameter range, or AtPoint (cm) is a point near the place. Direction of a surface
// is "u" (default) | "v". KeepOriginals (default true) keeps the source; false replaces it, which
// is possible only for a curve or surface of a surface tool.
type Detach struct {
	Curve         *SurfacingEntityRef `json:"curve,omitempty"`
	Surface       string              `json:"surface,omitempty"`
	At            *float64            `json:"at,omitempty"`
	AtPoint       []float64           `json:"atPoint,omitempty"`
	Direction     string              `json:"direction,omitempty"`
	KeepOriginals *bool               `json:"keepOriginals,omitempty"`
}

// Kind reports the feature kind Detach creates.
func (Detach) Kind() string { return KindDetach }

// DuplicateObject makes Times copies (default 1) of Source (KindDuplicateObject). Translation,
// Rotation, and Scale have 3 expressions each (default 0, 0 deg, 1), and each copy adds them
// again to the copy before. Geometry is "copy" (default) | "instance" (the copies follow the
// source). Stored is the id of a feature whose shape a "copy" keeps; the host writes it.
type DuplicateObject struct {
	Source      SurfacingEntityRef `json:"source"`
	Stored      uint64             `json:"stored,omitempty"`
	Times       int                `json:"times,omitempty"`
	Translation []string           `json:"translation,omitempty"`
	Rotation    []string           `json:"rotation,omitempty"`
	Scale       []string           `json:"scale,omitempty"`
	Geometry    string             `json:"geometry,omitempty"`
}

// Kind reports the feature kind DuplicateObject creates.
func (DuplicateObject) Kind() string { return KindDuplicateObject }

// DuplicateMirror makes the mirror image of Source (KindDuplicateMirror). MirrorPlane is "xz"
// (default) | "yz" | "xy". Normals is "reflected" (default) | "swapUv" | "reverseU" | "reverseV".
// Stored is as in [DuplicateObject].
type DuplicateMirror struct {
	Source      SurfacingEntityRef `json:"source"`
	Stored      uint64             `json:"stored,omitempty"`
	MirrorPlane string             `json:"mirrorPlane,omitempty"`
	Normals     string             `json:"normals,omitempty"`
}

// Kind reports the feature kind DuplicateMirror creates.
func (DuplicateMirror) Kind() string { return KindDuplicateMirror }

// ScaleNonProportional scales Source by 3 factors (default 1)
// (KindScaleNonProportional). Pivot (cm) defaults
// to the scale pivot of the object. AxisPlane is a work plane that gives the axes (default the
// world axes).
type ScaleNonProportional struct {
	Source    SurfacingEntityRef `json:"source"`
	Scale     []string           `json:"scale,omitempty"`
	Pivot     []float64          `json:"pivot,omitempty"`
	AxisPlane string             `json:"axisPlane,omitempty"`
}

// Kind reports the feature kind ScaleNonProportional creates.
func (ScaleNonProportional) Kind() string { return KindScaleNonProportional }

// RotationalScale scales Source by Factor and turns it by Angle (KindRotationalScale). Plane of
// the rotation is "xy" (default) | "xz" | "yz". Pivot and RotatePivot (cm) default to the pivots
// of the object. Step 0 (default) changes the object;
// a step from 1 to below Divisions (default 1) makes a copy with that part of the change.
type RotationalScale struct {
	Source      SurfacingEntityRef `json:"source"`
	Factor      string             `json:"factor,omitempty"`
	Angle       string             `json:"angle,omitempty"`
	Plane       string             `json:"plane,omitempty"`
	Pivot       []float64          `json:"pivot,omitempty"`
	RotatePivot []float64          `json:"rotatePivot,omitempty"`
	Step        int                `json:"step,omitempty"`
	Divisions   int                `json:"divisions,omitempty"`
}

// Kind reports the feature kind RotationalScale creates.
func (RotationalScale) Kind() string { return KindRotationalScale }

// CopyObject copies bodies as a base feature (KindCopyObject). Output is "surface" (default) |
// "composite" | "join" (to TargetBodyKey). DeleteOriginal removes the sources.
type CopyObject struct {
	BodyKeys       []string `json:"bodyKeys"`
	Output         string   `json:"output,omitempty"`
	TargetBodyKey  string   `json:"targetBodyKey,omitempty"`
	DeleteOriginal bool     `json:"deleteOriginal,omitempty"`
}

// Kind reports the feature kind CopyObject creates.
func (CopyObject) Kind() string { return KindCopyObject }

// RepairBodies repairs the topology of a body (KindRepairBodies). Operation is "heal" | "stitch"
// (in Tolerance, default "0.01 mm") | "reverseNormals". BodyKey defaults to the only solid.
type RepairBodies struct {
	BodyKey   string `json:"bodyKey,omitempty"`
	Operation string `json:"operation"`
	Tolerance string `json:"tolerance,omitempty"`
}

// Kind reports the feature kind RepairBodies creates.
func (RepairBodies) Kind() string { return KindRepairBodies }

// objectToolArgs is the contribution of the object tools to [All].
var objectToolArgs = []Arg{
	Attach{},
	Detach{},
	DuplicateObject{},
	DuplicateMirror{},
	ScaleNonProportional{},
	RotationalScale{},
	CopyObject{},
	RepairBodies{},
}
