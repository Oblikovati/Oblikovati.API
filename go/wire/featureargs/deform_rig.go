// SPDX-License-Identifier: Apache-2.0

package featureargs

// DeformRig has the inputs of the rig modes of [Deform]. Targets are surfaces, curves, meshes, or
// subdivision bodies; each can be in one rig only.
//
//   - "bendAlongCurve": AxisLine (default the longest axis of the box of the targets) goes onto
//     the connected Curves. ScaleToLength (default true) fits the length, and
//     RespectSurfaceNormal (default true) follows the normal of the surface of the curves.
//   - "twistAboutCurve": Curves is the axis, and TwistHandles are the angles along it (default 0
//     deg at 0 and 45 deg at 1).
//   - "conform": puts the targets from SourcePlane (default the best-fit plane) onto Destination,
//     a surface, a curve on a surface, or a mesh. FlipDestination uses its other side, and
//     ParallelNormals keeps the normals of the source plane.
//   - "cage": Cage (default a box of 2 x 2 x 2 cells, 5% larger than the targets).
//   - "transformer": Roles of the targets, and FreeModifiers and PredefinedModifiers that pull
//     them. ScaleTangent (0 to 2, default 1) is the size of the tangents at the fixed border,
//     also for "cage".
//
// Placement moves the result of bend and conform. Constraints are curves, and Clampers are places
// (cm), that stay. Fitting is "explicit" (default) | "adaptive". MinDegreeU and MinDegreeV are 1
// to 7, default 3. MinSpansU and MinSpansV are 1 to 100; the default is 10 for bend and twist,
// and 4 for the other modes. MeshOutput gives a mesh. ShrinkTrim (default true) removes the
// surface outside the trims. Committed keeps the shape and removes the rig.
type DeformRig struct {
	Targets              []SurfacingEntityRef `json:"targets"`
	AxisLine             *RigAxis             `json:"axisLine,omitempty"`
	Curves               []SurfacingEntityRef `json:"curves,omitempty"`
	ScaleToLength        *bool                `json:"scaleToLength,omitempty"`
	RespectSurfaceNormal *bool                `json:"respectSurfaceNormal,omitempty"`
	TwistHandles         []TwistHandle        `json:"twistHandles,omitempty"`
	SourcePlane          *RigPlane            `json:"sourcePlane,omitempty"`
	Destination          *SurfacingEntityRef  `json:"destination,omitempty"`
	FlipDestination      bool                 `json:"flipDestination,omitempty"`
	ParallelNormals      bool                 `json:"parallelNormals,omitempty"`
	Placement            *RigPlacement        `json:"placement,omitempty"`
	Cage                 *RigCage             `json:"cage,omitempty"`
	Roles                []TargetRole         `json:"roles,omitempty"`
	FreeModifiers        []FreeModifier       `json:"freeModifiers,omitempty"`
	PredefinedModifiers  []PredefinedModifier `json:"predefinedModifiers,omitempty"`
	ScaleTangent         *float64             `json:"scaleTangent,omitempty"`
	Constraints          []SurfacingEntityRef `json:"constraints,omitempty"`
	Clampers             [][]float64          `json:"clampers,omitempty"`
	Fitting              string               `json:"fitting,omitempty"`
	MinDegreeU           *int                 `json:"minDegreeU,omitempty"`
	MinDegreeV           *int                 `json:"minDegreeV,omitempty"`
	MinSpansU            *int                 `json:"minSpansU,omitempty"`
	MinSpansV            *int                 `json:"minSpansV,omitempty"`
	MeshOutput           bool                 `json:"meshOutput,omitempty"`
	ShrinkTrim           *bool                `json:"shrinkTrim,omitempty"`
	Committed            bool                 `json:"committed,omitempty"`
}

// RigAxis is a straight axis: Origin (three lengths), Direction, and Length.
type RigAxis struct {
	Origin    []string  `json:"origin"`
	Direction []float64 `json:"direction"`
	Length    string    `json:"length"`
}

// TwistHandle is the twist Angle at one Position, a fraction (0 to 1) of the axis. Falloff is the
// length over which it ends.
type TwistHandle struct {
	Position float64 `json:"position"`
	Angle    string  `json:"angle"`
	Falloff  string  `json:"falloff,omitempty"`
}

// RigPlane is a plane (cm) with its axes.
type RigPlane struct {
	Origin []float64 `json:"origin"`
	Normal []float64 `json:"normal"`
	U      []float64 `json:"u"`
	V      []float64 `json:"v"`
}

// RigPlacement moves the targets on the destination: Translation (two lengths), Rotation (an
// angle), Scale (two scales), and Elevation (a length along the normal). An absent value changes
// nothing.
type RigPlacement struct {
	Translation []string `json:"translation,omitempty"`
	Rotation    string   `json:"rotation,omitempty"`
	Scale       []string `json:"scale,omitempty"`
	Elevation   string   `json:"elevation,omitempty"`
}

// RigCage is a control cage. Vertices has the moved places and RestVertices the places without a
// change (both cm, in the same sequence). Edges and Faces are lists of vertex numbers from 0.
type RigCage struct {
	Vertices     [][]float64 `json:"vertices"`
	RestVertices [][]float64 `json:"restVertices,omitempty"`
	Edges        [][]int     `json:"edges,omitempty"`
	Faces        [][]int     `json:"faces,omitempty"`
}

// TargetRole tells how the target with the number Index (from 0) moves: "flexible" (default) |
// "rigid".
type TargetRole struct {
	Index int    `json:"index"`
	Role  string `json:"role"`
}

// FreeModifier is an item that the user moves, and the targets follow. The host makes Original,
// the first shape of the item.
type FreeModifier struct {
	Ref      SurfacingEntityRef `json:"ref"`
	Original string             `json:"original,omitempty"`
}

// PredefinedModifier pulls the item Origin to the item Destination.
type PredefinedModifier struct {
	Origin      SurfacingEntityRef `json:"origin"`
	Destination SurfacingEntityRef `json:"destination"`
}
