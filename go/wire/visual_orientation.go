// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/wire/featureargs"

// The visual orientation of a surface tells which side the view and an export use as its front.
// It is a property of the document, not a feature: the control points, the knots, and the
// directions U and V do not change. [featureargs.ReverseSurfaceUV] changes the geometric
// orientation.

const (
	// MethodSurfacesSetVisualOrientation turns the shown front of faces.
	MethodSurfacesSetVisualOrientation = "surfaces.setVisualOrientation"
	// MethodSurfacesGetVisualOrientation reads the shown front of faces.
	MethodSurfacesGetVisualOrientation = "surfaces.getVisualOrientation"
)

// SetVisualOrientationArgs is the request of [MethodSurfacesSetVisualOrientation] (Document 0 ⇒
// active). Targets are faces, or bodies with all their faces. The call is one undo step. Mode is:
//
//   - "reverse": turns each face.
//   - "clear": gives each face its geometric side again.
//   - "towardDirection" | "awayFromDirection": compares the front at the middle of each face with
//     Direction, which goes to the viewer, or with the direction to EyePoint (cm) for a
//     perspective view.
//   - "unify": in each group of connected faces, makes the sides agree with the face of the group
//     that is in Seeds, or else with the first one of Targets.
type SetVisualOrientationArgs struct {
	Document  uint64                           `json:"document,omitempty"`
	Targets   []featureargs.SurfacingEntityRef `json:"targets"`
	Mode      string                           `json:"mode"`
	Direction []float64                        `json:"direction,omitempty"`
	EyePoint  []float64                        `json:"eyePoint,omitempty"`
	Seeds     []featureargs.SurfacingEntityRef `json:"seeds,omitempty"`
}

// GetVisualOrientationArgs is the request of [MethodSurfacesGetVisualOrientation] (Document 0 ⇒
// active).
type GetVisualOrientationArgs struct {
	Document uint64                           `json:"document,omitempty"`
	Targets  []featureargs.SurfacingEntityRef `json:"targets"`
}

// VisualOrientationInfo is the state of one face. VisualFlip tells that the shown front is not
// the geometric one. Normal is the unit normal of the shown front at the middle of the face.
type VisualOrientationInfo struct {
	FaceKey    string     `json:"faceKey"`
	BodyKey    string     `json:"bodyKey"`
	VisualFlip bool       `json:"visualFlip"`
	Normal     [3]float64 `json:"normal"`
}

// SkippedSurface is a target that the call did not change, with the reason.
type SkippedSurface struct {
	Ref    featureargs.SurfacingEntityRef `json:"ref"`
	Reason string                         `json:"reason"`
}

// VisualOrientationResult is the response of the two methods, with the state after the call.
type VisualOrientationResult struct {
	Faces   []VisualOrientationInfo `json:"faces"`
	Skipped []SkippedSurface        `json:"skipped,omitempty"`
}
