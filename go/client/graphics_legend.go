// SPDX-License-Identifier: Apache-2.0

package client

import (
	"oblikovati.org/api/types"
	"oblikovati.org/api/wire"
)

// SetLegend creates or updates a 2D screen-space ViewportLegend colorbar HUD card anchored in
// a safe viewport slot (default lower-right, clear of ViewCube, Navigation Bar, and XYZ Triad).
//
//	client.Graphics().SetLegend(wire.ViewportLegendSpec{
//	    ID: "fea.stress", Title: "Von Mises Stress", Unit: "MPa",
//	    MapperName: types.ColormapViridis, Min: 0, Max: 238.4, ShowPeak: true,
//	})
//
// mcp:tool set_viewport_legend
// mcp:summary Create or update a 2D screen-space scalar colorbar legend in the viewport HUD.
func (g Graphics) SetLegend(legend wire.ViewportLegendSpec) (wire.OKResult, error) {
	return call[wire.OKResult](g.c, wire.MethodClientGraphicsSetLegend, wire.SetViewportLegendArgs{Legend: legend})
}

// DeleteLegend removes a 2D ViewportLegend HUD card by id.
//
//	client.Graphics().DeleteLegend("fea.stress")
//
// mcp:tool delete_viewport_legend
// mcp:summary Remove a 2D viewport scalar colorbar legend by id.
func (g Graphics) DeleteLegend(id string) (wire.OKResult, error) {
	return call[wire.OKResult](g.c, wire.MethodClientGraphicsDeleteLegend, wire.DeleteViewportLegendArgs{ID: id})
}

// Legends lists the active 2D ViewportLegend HUD cards in creation order.
//
//	res, _ := client.Graphics().Legends()
//
// mcp:tool list_viewport_legends
// mcp:summary List all active 2D scalar colorbar legends in the viewport HUD.
func (g Graphics) Legends() (wire.ListViewportLegendsResult, error) {
	return call[wire.ListViewportLegendsResult](g.c, wire.MethodClientGraphicsListLegends, nil)
}

// UpdateScalars replaces per-vertex scalar values on an existing client-graphics primitive
// (for example scrubbing transient time steps, eigenmodes, or wavefields) without resending
// mesh coordinates or triangle indices.
//
//	client.Graphics().UpdateScalars(wire.UpdateClientGraphicsScalarsArgs{ClientId: "fea.mesh", Scalars: nextFrame})
//
// mcp:tool update_client_graphics_scalars
// mcp:summary Update per-vertex scalar values on an existing client-graphics mesh without resending geometry.
func (g Graphics) UpdateScalars(args wire.UpdateClientGraphicsScalarsArgs) (wire.OKResult, error) {
	return call[wire.OKResult](g.c, wire.MethodClientGraphicsUpdateScalars, args)
}

// AddNamedFloodPlot submits a scalar-mapped flood-plot mesh referencing a built-in perceptual
// colormap (such as [types.ColormapViridis] or [types.ColormapCoolWarm]) or registered mapper
// by name instead of shipping inline RGBA stops.
//
//	client.Graphics().AddNamedFloodPlot("fea.stress", coords, indices, scalars, types.ColormapViridis, 1.0)
func (g Graphics) AddNamedFloodPlot(clientID string, coords []float64, indices []int, scalars []float64, mapperName string, opacity float32) (wire.SetClientGraphicsResult, error) {
	return g.Set(oneShot(clientID, wire.GraphicsPrimitive{
		Kind: string(types.GraphicsTriangles), Coordinates: coords, Indices: indices,
		Scalars: scalars, MapperName: mapperName, ColorBinding: string(types.GraphicsColorPerVertex),
		OnTop: true, Opacity: opacity,
	}))
}
