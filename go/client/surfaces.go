// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// Surfaces is the operation group of the display properties of surfaces.
type Surfaces struct{ c *Client }

// Surfaces returns the operation group of the display properties of surfaces.
func (c *Client) Surfaces() Surfaces { return Surfaces{c} }

// SetPatchPrecision sets the number of isoparametric curves that each surface shows for a span.
//
// mcp:tool surfaces_set_patch_precision
// mcp:summary Set how many isoparametric curves (u, v, 1 to 64 for each span) surfaces show; mode "absolute" or "relative".
func (s Surfaces) SetPatchPrecision(args wire.SetPatchPrecisionArgs) (wire.PatchPrecisionResult, error) {
	return call[wire.PatchPrecisionResult](s.c, wire.MethodSurfacesSetPatchPrecision, args)
}

// GetPatchPrecision reads the number of isoparametric curves that each surface shows for a span.
//
// mcp:tool surfaces_get_patch_precision
// mcp:summary Read how many isoparametric curves surfaces show for each span (bodyKeys empty = all).
func (s Surfaces) GetPatchPrecision(args wire.GetPatchPrecisionArgs) (wire.PatchPrecisionResult, error) {
	return call[wire.PatchPrecisionResult](s.c, wire.MethodSurfacesGetPatchPrecision, args)
}
