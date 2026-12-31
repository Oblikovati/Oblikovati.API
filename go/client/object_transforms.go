// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// ObjectTransforms is the operation group of the stored transforms of bodies.
type ObjectTransforms struct{ c *Client }

// ObjectTransforms returns the operation group of the stored transforms.
func (c *Client) ObjectTransforms() ObjectTransforms { return ObjectTransforms{c} }

// Get reads the stored translation, rotation, scale, and pivots of the bodies of a part.
//
// mcp:tool object_transforms_get
// mcp:summary Read the stored translation, rotation (degrees), scale, and pivots of bodies since their zero position (bodyKeys empty = all).
func (o ObjectTransforms) Get(args wire.ObjectTransformsGetArgs) (wire.ObjectTransformsResult, error) {
	return call[wire.ObjectTransformsResult](o.c, wire.MethodObjectTransformsGet, args)
}
