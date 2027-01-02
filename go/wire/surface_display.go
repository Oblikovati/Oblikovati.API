// SPDX-License-Identifier: Apache-2.0

package wire

// The display properties of surfaces. They are not features: a rebuild keeps them, the document
// saves them, and each call is one undo step.

const (
	// MethodSurfacesSetPatchPrecision sets the number of isoparametric curves that a surface shows.
	MethodSurfacesSetPatchPrecision = "surfaces.setPatchPrecision"
	// MethodSurfacesGetPatchPrecision reads the number of isoparametric curves that a surface shows.
	MethodSurfacesGetPatchPrecision = "surfaces.getPatchPrecision"
)

// SetPatchPrecisionArgs is the request of [MethodSurfacesSetPatchPrecision] (Document 0 ⇒
// active). U and V are the numbers of isoparametric curves for each span. Mode is "absolute"
// (default; the numbers must be above 0) | "relative" (they are added to the present numbers).
// The result stays in 1 to 64.
type SetPatchPrecisionArgs struct {
	Document uint64   `json:"document,omitempty"`
	BodyKeys []string `json:"bodyKeys"`
	U        int      `json:"u"`
	V        int      `json:"v"`
	Mode     string   `json:"mode,omitempty"`
}

// GetPatchPrecisionArgs is the request of [MethodSurfacesGetPatchPrecision] (Document 0 ⇒
// active). Empty BodyKeys means all bodies.
type GetPatchPrecisionArgs struct {
	Document uint64   `json:"document,omitempty"`
	BodyKeys []string `json:"bodyKeys,omitempty"`
}

// PatchPrecisionInfo is the number of isoparametric curves for each span of one body.
type PatchPrecisionInfo struct {
	BodyKey string `json:"bodyKey"`
	U       int    `json:"u"`
	V       int    `json:"v"`
}

// PatchPrecisionResult is the response of the two patch precision methods.
type PatchPrecisionResult struct {
	Surfaces []PatchPrecisionInfo `json:"surfaces"`
}
