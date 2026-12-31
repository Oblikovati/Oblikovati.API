// SPDX-License-Identifier: Apache-2.0

package featureargs

// Direct edits of a surface or its control vertices (CVs) that stay in the feature history.

const (
	KindReverseSurfaceUV             = "reverseSurfaceUv"
	KindZeroTransforms               = "zeroTransforms"
	KindSymmetryPlaneAlign           = "symmetryPlaneAlign"
	KindProportionalCvModification   = "proportionalCvModification"
	KindSoftProportionalModification = "softProportionalModification"
)

// ReverseSurfaceUV changes the parameter directions of one surface (KindReverseSurfaceUV).
// Operation is "reverseU", "reverseV", or "swapUv". The shape and the trim loops do not move.
type ReverseSurfaceUV struct {
	Target    SurfacingEntityRef `json:"target"`
	Operation string             `json:"operation"`
}

// Kind reports the feature kind ReverseSurfaceUV creates.
func (ReverseSurfaceUV) Kind() string { return KindReverseSurfaceUV }

// ZeroTransforms makes the present position of each body or curve its zero position
// (KindZeroTransforms): the stored translation, rotation, scale, and pivots become the identity,
// and the geometry does not move.
type ZeroTransforms struct {
	Targets []SurfacingEntityRef `json:"targets"`
}

// Kind reports the feature kind ZeroTransforms creates.
func (ZeroTransforms) Kind() string { return KindZeroTransforms }

// SymmetryPlaneAlign aligns an edge of a surface, or an end of a curve, to its own mirror image
// (KindSymmetryPlaneAlign). EdgeKey and CurveEnd ("start" | "end") are optional; the default is
// the natural edge or the end nearest to the plane. PlaneRef defaults to the plane of
// symmetry.set, then "origin/plane/xz". Continuity is "g0" | "g1" (default) | "g2" | "g3".
// ProjectForPosition (default true) moves the edge to the plane; false keeps the gap.
// TangentScale is a ScalarParameter expression (default "1").
type SymmetryPlaneAlign struct {
	Target             SurfacingEntityRef `json:"target"`
	EdgeKey            string             `json:"edgeKey,omitempty"`
	CurveEnd           string             `json:"curveEnd,omitempty"`
	PlaneRef           string             `json:"planeRef,omitempty"`
	Continuity         string             `json:"continuity,omitempty"`
	ProjectForPosition *bool              `json:"projectForPosition,omitempty"`
	TangentScale       string             `json:"tangentScale,omitempty"`
}

// Kind reports the feature kind SymmetryPlaneAlign creates.
func (SymmetryPlaneAlign) Kind() string { return KindSymmetryPlaneAlign }

// ProportionalCvModification moves or smooths a rectangular region of CVs, with a weight that
// decreases with the number of rows from the primary CV (KindProportionalCvModification).
// Operation is "move" (default) or "smooth". RegionStart and RegionEnd are [u,v] indices, both
// included. MoveMode is "nuv" (default) or "xyz", and Delta has three length expressions in
// that order.
//
// The weight of a CV is w(FalloffU)·w(FalloffV) with w(f) = (1−f)·t + f·t²·(3−2t) and
// t = 1 − rows/(rows of the region on that side, with the primary). Falloff 0 is linear, and 1
// (the default) is smooth. SmoothingFactor (0 to 1, default 0.5) and Iterations (default 1) are
// for "smooth" only.
type ProportionalCvModification struct {
	Target          SurfacingEntityRef `json:"target"`
	Operation       string             `json:"operation,omitempty"`
	PrimaryU        int                `json:"primaryU,omitempty"`
	PrimaryV        int                `json:"primaryV,omitempty"`
	RegionStart     [2]int             `json:"regionStart"`
	RegionEnd       [2]int             `json:"regionEnd"`
	MoveMode        string             `json:"moveMode,omitempty"`
	Delta           []string           `json:"delta,omitempty"`
	FalloffU        *float64           `json:"falloffU,omitempty"`
	FalloffV        *float64           `json:"falloffV,omitempty"`
	SmoothingFactor *float64           `json:"smoothingFactor,omitempty"`
	Iterations      *int               `json:"iterations,omitempty"`
}

// Kind reports the feature kind ProportionalCvModification creates.
func (ProportionalCvModification) Kind() string { return KindProportionalCvModification }

// SoftVertexRef names one vertex of a [SoftProportionalModification]: U and V for a CV of a
// surface, Index for a CV of a curve or a vertex of a mesh.
type SoftVertexRef struct {
	U     int `json:"u,omitempty"`
	V     int `json:"v,omitempty"`
	Index int `json:"index,omitempty"`
}

// SoftProportionalModification moves the Active vertices by Delta (three length expressions) and
// the Passive vertices by a part of it (KindSoftProportionalModification). An empty Passive list
// means all other vertices in Radius, which is then necessary. MoveMode is "xyz" (default) |
// "nuv" | "slide" | "parallel"; only "parallel" reads Direction. Method is "distance" (default) |
// "diffusion" | "volume"; MaxIterations (default 100) is for "diffusion".
//
// For "distance" the weight is s^Exponent (FalloffType "exponential", default; Exponent
// default 1) or s²·(3−2s) ("smoothStep"), with s = 1 − distance/Radius. Without a Radius, the
// farthest passive vertex gives it; AutoMinimumWeight (default true) then makes it larger, so
// that this vertex also moves.
type SoftProportionalModification struct {
	Target            SurfacingEntityRef `json:"target"`
	Active            []SoftVertexRef    `json:"active"`
	Passive           []SoftVertexRef    `json:"passive,omitempty"`
	MoveMode          string             `json:"moveMode,omitempty"`
	Delta             []string           `json:"delta"`
	Direction         []float64          `json:"direction,omitempty"`
	Radius            string             `json:"radius,omitempty"`
	FalloffType       string             `json:"falloffType,omitempty"`
	Exponent          *float64           `json:"exponent,omitempty"`
	Method            string             `json:"method,omitempty"`
	AutoMinimumWeight *bool              `json:"autoMinimumWeight,omitempty"`
	MaxIterations     *int               `json:"maxIterations,omitempty"`
}

// Kind reports the feature kind SoftProportionalModification creates.
func (SoftProportionalModification) Kind() string { return KindSoftProportionalModification }

// surfaceDirectArgs is the contribution of the direct surface edits to [All].
var surfaceDirectArgs = []Arg{
	ReverseSurfaceUV{}, ZeroTransforms{}, SymmetryPlaneAlign{},
	ProportionalCvModification{}, SoftProportionalModification{},
}
