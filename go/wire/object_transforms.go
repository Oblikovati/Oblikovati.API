// SPDX-License-Identifier: Apache-2.0

package wire

// MethodObjectTransformsGet reads the stored transforms of the bodies of a part.
const MethodObjectTransformsGet = "objectTransforms.get"

// ObjectTransformsGetArgs is the request of [MethodObjectTransformsGet] (Document 0 ⇒ active).
// An empty BodyKeys list means all bodies.
type ObjectTransformsGetArgs struct {
	Document uint64   `json:"document,omitempty"`
	BodyKeys []string `json:"bodyKeys,omitempty"`
}

// ObjectTransformInfo is the stored transform of one body or curve since its zero position. A
// body that did not move has the identity: zero translation and rotation, and a scale of 1.
// RotationDeg is in degrees about X, then Y, then Z; the lengths and the pivots are in cm.
type ObjectTransformInfo struct {
	BodyKey     string     `json:"bodyKey"`
	Translation [3]float64 `json:"translation"`
	RotationDeg [3]float64 `json:"rotationDeg"`
	Scale       [3]float64 `json:"scale"`
	RotatePivot [3]float64 `json:"rotatePivot"`
	ScalePivot  [3]float64 `json:"scalePivot"`
}

// ObjectTransformsResult is the response of [MethodObjectTransformsGet].
type ObjectTransformsResult struct {
	Transforms []ObjectTransformInfo `json:"transforms"`
}
