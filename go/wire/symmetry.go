// SPDX-License-Identifier: Apache-2.0

package wire

// Unified Work-Plane-bound Symmetric Modeling DTOs.
// Symmetry binds to any Part Work Plane (default "origin/plane/xz") on a
// SurfaceBody set or Browser Collection/Layer, rendering live GPU-mirrored
// geometry and optional centerline G1/G2 lock. Realizing symmetry commits an
// undoable associative Mirror (+ optional Stitch) feature in the feature tree.

const (
	// MethodSymmetrySet configures live Work-Plane-bound symmetric modeling.
	MethodSymmetrySet = "symmetry.set"
	// MethodSymmetryGet reads the active part's symmetric modeling state.
	MethodSymmetryGet = "symmetry.get"
	// MethodSymmetryRealize commits an associative parametric Mirror (and
	// optional Stitch) feature for the active symmetric modeling configuration.
	MethodSymmetryRealize = "symmetry.realize"
)

// SymmetrySetArgs is the request of [MethodSymmetrySet]. WorkPlaneRef names a
// Part work plane ("origin/plane/xz", "plane/N"); CenterlineContinuity is
// "none", "g1", or "g2".
type SymmetrySetArgs struct {
	Enabled              bool     `json:"enabled"`
	WorkPlaneRef         string   `json:"workPlaneRef,omitempty"`
	TargetBodyKeys       []string `json:"targetBodyKeys,omitempty"`
	CollectionID         string   `json:"collectionId,omitempty"`
	CenterlineContinuity string   `json:"centerlineContinuity,omitempty"`
	ShowZebra            bool     `json:"showZebra,omitempty"`
}

// SymmetryGetArgs is the request of [MethodSymmetryGet] (Document 0 ⇒ active).
type SymmetryGetArgs struct {
	Document uint64 `json:"document,omitempty"`
}

// SymmetryState is the response of [MethodSymmetrySet] and [MethodSymmetryGet].
type SymmetryState struct {
	Enabled              bool     `json:"enabled"`
	WorkPlaneRef         string   `json:"workPlaneRef,omitempty"`
	TargetBodyKeys       []string `json:"targetBodyKeys,omitempty"`
	CollectionID         string   `json:"collectionId,omitempty"`
	CenterlineContinuity string   `json:"centerlineContinuity,omitempty"`
	ShowZebra            bool     `json:"showZebra,omitempty"`
}

// SymmetryRealizeArgs is the request of [MethodSymmetryRealize]: commit an
// undoable Mirror (and optional Stitch) feature bound to WorkPlaneRef (defaults
// to the active symmetry state when omitted). StitchTolerance accepts a
// ScalarParameter expression (e.g. "0.01 mm").
type SymmetryRealizeArgs struct {
	WorkPlaneRef    string   `json:"workPlaneRef,omitempty"`
	TargetBodyKeys  []string `json:"targetBodyKeys,omitempty"`
	CollectionID    string   `json:"collectionId,omitempty"`
	Stitch          bool     `json:"stitch,omitempty"`
	StitchTolerance string   `json:"stitchTolerance,omitempty"`
	Name            string   `json:"name,omitempty"`
}

// SymmetryRealizeResult is the response of [MethodSymmetryRealize]: the created
// associative Mirror feature, optional Stitch feature, and resulting body keys.
type SymmetryRealizeResult struct {
	MirrorFeature FeatureDetail  `json:"mirrorFeature"`
	StitchFeature *FeatureDetail `json:"stitchFeature,omitempty"`
	Outputs       FeatureOutputs `json:"outputs"`
}
