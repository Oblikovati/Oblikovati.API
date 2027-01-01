// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// BlendCurves is the operation group of the points of blend curves.
type BlendCurves struct{ c *Client }

// BlendCurves returns the operation group of the points of blend curves.
func (c *Client) BlendCurves() BlendCurves { return BlendCurves{c} }

// PointAt calculates the point, the tangent, and the curvature of a blend curve at a parameter, for an insertion with features.edit.
//
// mcp:tool blend_curve_point_at
// mcp:summary Calculate a blend point at a parameter of a blendCurve feature; insert it in points with features.edit and the shape stays.
func (b BlendCurves) PointAt(args wire.BlendCurvePointAtArgs) (wire.BlendCurvePointAtResult, error) {
	return call[wire.BlendCurvePointAtResult](b.c, wire.MethodBlendCurvePointAt, args)
}
