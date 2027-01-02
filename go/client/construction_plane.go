// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// ConstructionPlane is the operation group of the construction plane of a document.
type ConstructionPlane struct{ c *Client }

// ConstructionPlane returns the operation group of the construction plane of a document.
func (c *Client) ConstructionPlane() ConstructionPlane { return ConstructionPlane{c} }

// Get reads the construction plane; an empty reference means the world axes.
//
// mcp:tool construction_plane_get
// mcp:summary Read the construction plane of a document (reference, name, origin in cm, axes).
func (c ConstructionPlane) Get(args wire.ConstructionPlaneGetArgs) (wire.ConstructionPlaneState, error) {
	return call[wire.ConstructionPlaneState](c.c, wire.MethodConstructionPlaneGet, args)
}

// Set makes a work plane the construction plane; an empty reference goes back to the world axes.
//
// mcp:tool construction_plane_set
// mcp:summary Make a work plane the construction plane of a document (workPlaneRef, such as "plane/4"; empty = world axes).
func (c ConstructionPlane) Set(args wire.ConstructionPlaneSetArgs) (wire.ConstructionPlaneState, error) {
	return call[wire.ConstructionPlaneState](c.c, wire.MethodConstructionPlaneSet, args)
}
