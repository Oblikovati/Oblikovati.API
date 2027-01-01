// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// Freeform is the freeform (sub-D) cage-editing operation group (M10-F03
// PBI-114, Oblikovati#699). Every edit recomputes the part and returns the
// refreshed feature detail.
type Freeform struct{ c *Client }

// Freeform returns the freeform cage-editing operation group.
func (c *Client) Freeform() Freeform { return Freeform{c} }

// SetLevel changes the subdivision level a placed freeform feature's cage is
// evaluated at, e.g. SetLevel(7, 2).
//
// mcp:tool freeform_set_level
// mcp:summary Changes the subdivision level a placed freeform feature's cage is evaluated at, e.g.
func (f Freeform) SetLevel(id uint64, level int) (wire.FeatureDetailResult, error) {
	args := wire.SetFreeformLevelArgs{ID: id, Level: level}
	return call[wire.FeatureDetailResult](f.c, wire.MethodFreeformSetLevel, args)
}

// MoveVertices translates the selected cage vertices (by cage index) by
// [dx,dy,dz] in document units, e.g.
// MoveVertices(wire.MoveFreeformVerticesArgs{ID: 7, Vertices: []int{0}, Translation: [3]float64{1, 0, 0}}).
//
// mcp:tool freeform_move_vertices
// mcp:summary Translates the selected cage vertices (by cage index) by [dx,dy,dz] in document units, e.g.
func (f Freeform) MoveVertices(args wire.MoveFreeformVerticesArgs) (wire.FeatureDetailResult, error) {
	return call[wire.FeatureDetailResult](f.c, wire.MethodFreeformMoveVertices, args)
}

// CreaseEdges sets the crease sharpness (0 smooth … 1 fully sharp) on the
// selected cage edges, each addressed by its two cage vertex indices, e.g.
// CreaseEdges(wire.CreaseFreeformEdgesArgs{ID: 7, Edges: [][2]int{{0, 1}}, Sharpness: 1}).
//
// mcp:tool freeform_crease_edges
// mcp:summary Sets the crease sharpness (0 smooth … 1 fully sharp) on the selected cage edges, each addressed by its two cage vertex indices, e.g.
func (f Freeform) CreaseEdges(args wire.CreaseFreeformEdgesArgs) (wire.FeatureDetailResult, error) {
	return call[wire.FeatureDetailResult](f.c, wire.MethodFreeformCreaseEdges, args)
}

// ConvertToNurbs converts a placed Freeform (SubD) feature into exact NURBS
// SurfaceBody patches ready for Trim, Surface Fillet, Align, and Project Cut Edges.
//
// mcp:tool freeform_convert_to_nurbs
// mcp:summary Converts a Freeform (SubD) feature into exact NURBS SurfaceBody patches ready for surfacing and parametric workflows.
func (f Freeform) ConvertToNurbs(args wire.FreeformConvertToNurbsArgs) (wire.FreeformConvertToNurbsResult, error) {
	return call[wire.FreeformConvertToNurbsResult](f.c, wire.MethodFreeformConvertToNurbs, args)
}

// GetCage reads back the persistent control cage (vertices in cm, faces, creased
// edges, and subdivision level) of a placed Freeform feature.
//
// mcp:tool freeform_get_cage
// mcp:summary Reads back the control cage (vertices in cm, faces, creased edges, subdivision level) of a Freeform (SubD) feature.
func (f Freeform) GetCage(id uint64) (wire.FreeformGetCageResult, error) {
	return call[wire.FreeformGetCageResult](f.c, wire.MethodFreeformGetCage, wire.FreeformGetCageArgs{ID: id})
}

// CheckCages finds star points, triangles, large faces, and other parts of control cages that make the surface worse.
//
// mcp:tool freeform_check_cages
// mcp:summary Check the control cages of subdivision bodies (star points, triangles, faces by sides, overlapping vertices, short edges) and give each fault with its place in cm.
func (f Freeform) CheckCages(args wire.CageCheckArgs) (wire.CageCheckResult, error) {
	return call[wire.CageCheckResult](f.c, wire.MethodFreeformCheckCages, args)
}

// SetCageVisible shows or hides the control cages of subdivision bodies; the document saves the state.
//
// mcp:tool freeform_set_cage_visible
// mcp:summary Show or hide the control cages of subdivision bodies (bodyKeys empty = all).
func (f Freeform) SetCageVisible(args wire.SetCageVisibleArgs) (wire.OKResult, error) {
	return call[wire.OKResult](f.c, wire.MethodFreeformSetCageVisible, args)
}
