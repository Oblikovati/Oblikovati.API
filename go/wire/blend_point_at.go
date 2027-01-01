// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/wire/featureargs"

// MethodBlendCurvePointAt calculates a blend point that does not change the shape of a blend curve.
const MethodBlendCurvePointAt = "blendCurve.pointAt"

// BlendCurvePointAtArgs is the request of [MethodBlendCurvePointAt]: the curve feature ID, and
// Param, a parameter of the curve (0 to 1). A point within 0.01 mm of a present point is refused.
type BlendCurvePointAtArgs struct {
	ID    uint64  `json:"id"`
	Param float64 `json:"param"`
}

// BlendCurvePointAtResult is the response of [MethodBlendCurvePointAt]. Point keeps the shape of
// the curve within 0.01 mm when the caller puts it in Points at the place Index.
type BlendCurvePointAtResult struct {
	Point featureargs.BlendCurvePoint `json:"point"`
	Index int                         `json:"index"`
}
