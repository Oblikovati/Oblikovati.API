// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/wire/featureargs"

const (
	// MethodObjectTransformsGet reads the stored transforms of the bodies of a part.
	MethodObjectTransformsGet = "objectTransforms.get"
	// MethodObjectTransformsSet changes the pivots or the local axes of the bodies of a part.
	MethodObjectTransformsSet = "objectTransforms.set"
)

// ObjectTransformsGetArgs is the request of [MethodObjectTransformsGet] (Document 0 ⇒ active).
// An empty BodyKeys list means all bodies.
type ObjectTransformsGetArgs struct {
	Document uint64   `json:"document,omitempty"`
	BodyKeys []string `json:"bodyKeys,omitempty"`
}

// ObjectTransformInfo is the stored transform of one body or curve since its zero position. A
// body that did not move has the identity: zero translation and rotation, and a scale of 1.
// RotationDeg is in degrees about X, then Y, then Z; the lengths and the pivots are in cm.
// Handle (cm) is the place of the manipulator, when it is not at a pivot. LocalAxesDeg are the
// angles of the local axes about X, then Y, then Z; it is absent when they are those of the part.
type ObjectTransformInfo struct {
	BodyKey     string     `json:"bodyKey"`
	Translation [3]float64 `json:"translation"`
	RotationDeg [3]float64 `json:"rotationDeg"`
	Scale       [3]float64 `json:"scale"`
	RotatePivot [3]float64 `json:"rotatePivot"`
	ScalePivot  [3]float64 `json:"scalePivot"`

	Handle       *[3]float64 `json:"handle,omitempty"`
	LocalAxesDeg *[3]float64 `json:"localAxesDeg,omitempty"`
}

// ObjectTransformsResult is the response of [MethodObjectTransformsGet] and
// [MethodObjectTransformsSet].
type ObjectTransformsResult struct {
	Transforms []ObjectTransformInfo `json:"transforms"`
}

// ObjectTransformsSetArgs is the request of [MethodObjectTransformsSet] (Document 0 ⇒ active). No
// geometry moves, and the call is one undo step. Operation is:
//
//   - "setPivot": puts the selected pivots at Point, three ScalarParameter lengths in world
//     coordinates. MoveHandle (default true) moves the manipulator too.
//   - "centerPivot": puts them at the center of each body. Method is "cvCentroid" (default) |
//     "cvBoundingBox" | "geometryBoundingBox". It is not stored, only the place.
//   - "setLocalAxes": Axes is "angles" (default; Rotation has three ScalarParameter angles about
//     X, Y, Z) | "object" (from Source, a body, or a face at SourceUV) | "reset" (the axes of the
//     part).
//
// RotatePivot and ScalePivot (default true) select the pivots, and at least one must be true.
type ObjectTransformsSetArgs struct {
	Document    uint64                          `json:"document,omitempty"`
	BodyKeys    []string                        `json:"bodyKeys"`
	Operation   string                          `json:"operation"`
	RotatePivot *bool                           `json:"rotatePivot,omitempty"`
	ScalePivot  *bool                           `json:"scalePivot,omitempty"`
	MoveHandle  *bool                           `json:"moveHandle,omitempty"`
	Point       []string                        `json:"point,omitempty"`
	Method      string                          `json:"method,omitempty"`
	Axes        string                          `json:"axes,omitempty"`
	Rotation    []string                        `json:"rotation,omitempty"`
	Source      *featureargs.SurfacingEntityRef `json:"source,omitempty"`
	SourceUV    []float64                       `json:"sourceUv,omitempty"`
}
