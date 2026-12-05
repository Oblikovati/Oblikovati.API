// SPDX-License-Identifier: Apache-2.0

package wire

// Freeform cage editing (M10-F03 PBI-114, Oblikovati#699): edit a placed
// freeform (sub-D) feature's control cage after placement. The feature is
// addressed by the stable id from [FeatureInfo] (model.tree), like the
// features.* lifecycle methods; every edit recomputes the part and returns the
// refreshed [FeatureDetailResult].

// SetFreeformLevelArgs is the request of [MethodFreeformSetLevel]: change the
// Catmull–Clark subdivision level the cage is evaluated at (clamped at 0 by the
// host — higher levels refine the limit-surface approximation).
type SetFreeformLevelArgs struct {
	ID    uint64 `json:"id"`
	Level int    `json:"level"`
}

// MoveFreeformVerticesArgs is the request of [MethodFreeformMoveVertices]:
// translate the selected cage vertices (by cage index) by [dx,dy,dz] in
// document units. Indices outside the cage are rejected with the offending
// index and the cage size.
type MoveFreeformVerticesArgs struct {
	ID          uint64     `json:"id"`
	Vertices    []int      `json:"vertices"`
	Translation [3]float64 `json:"translation"`
}

// CreaseFreeformEdgesArgs is the request of [MethodFreeformCreaseEdges]: set
// the crease sharpness on the selected cage edges, each addressed by its two
// cage vertex indices. Sharpness runs 0 (smooth) to 1 (fully sharp).
type CreaseFreeformEdgesArgs struct {
	ID        uint64   `json:"id"`
	Edges     [][2]int `json:"edges"`
	Sharpness float64  `json:"sharpness"`
}

const (
	// MethodFreeformConvertToNurbs converts a placed Freeform (SubD) cage feature
	// into exact NURBS SurfaceBody patches ready for Trim, Surface Fillet, Align,
	// and Project Cut Edges (Unified UX Freeform ↔ NURBS bridge).
	MethodFreeformConvertToNurbs = "freeform.convertToNurbs"
	// MethodFreeformGetCage reads back the persistent control cage (vertices in cm,
	// faces, creased edges, and subdivision level) of a placed Freeform feature.
	MethodFreeformGetCage = "freeform.getCage"
)

// FreeformConvertToNurbsArgs is the request of [MethodFreeformConvertToNurbs].
// ID names the placed Freeform feature; Replace (default false) suppresses the
// source cage body in favor of the NURBS patches; Name optionally names the
// resulting feature.
type FreeformConvertToNurbsArgs struct {
	ID      uint64 `json:"id"`
	Replace bool   `json:"replace,omitempty"`
	Name    string `json:"name,omitempty"`
}

// FreeformConvertToNurbsResult is the response of [MethodFreeformConvertToNurbs].
type FreeformConvertToNurbsResult struct {
	Feature FeatureDetail  `json:"feature"`
	Outputs FeatureOutputs `json:"outputs"`
}

// FreeformGetCageArgs is the request of [MethodFreeformGetCage].
type FreeformGetCageArgs struct {
	ID uint64 `json:"id"`
}

// FreeformCageEdge describes one creased edge of a Freeform control cage.
type FreeformCageEdge struct {
	A         int     `json:"a"`
	B         int     `json:"b"`
	Sharpness float64 `json:"sharpness"`
}

// FreeformCageFace describes one polygonal face of a Freeform control cage by
// ordered vertex indices.
type FreeformCageFace struct {
	Vertices []int `json:"vertices"`
}

// FreeformGetCageResult is the response of [MethodFreeformGetCage]. Vertex
// coordinates are [x, y, z] in database units (cm).
type FreeformGetCageResult struct {
	ID           uint64             `json:"id"`
	Level        int                `json:"level"`
	Vertices     [][3]float64       `json:"vertices"`
	Faces        []FreeformCageFace `json:"faces"`
	CreasedEdges []FreeformCageEdge `json:"creasedEdges,omitempty"`
}
