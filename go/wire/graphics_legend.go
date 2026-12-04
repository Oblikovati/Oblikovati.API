// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/types"

// ViewportLegendSpec declares a screen-space 2D scalar colorbar HUD card ([MethodClientGraphicsSetLegend])
// anchored in a safe viewport slot (default lower-right, clear of the Navigation Bar, ViewCube,
// and XYZ Triad). Add-ins must use ViewportLegendSpec rather than building legends from 3D
// world-space triangles and text.
type ViewportLegendSpec struct {
	ID            string                `json:"id"`
	ClientID      string                `json:"clientId,omitempty"`
	Title         string                `json:"title"`
	Unit          string                `json:"unit,omitempty"`
	MapperName    string                `json:"mapperName,omitempty"`
	Mapper        *GraphicsColorMapper  `json:"mapper,omitempty"`
	Min           float64               `json:"min"`
	Max           float64               `json:"max"`
	TickCount     int                   `json:"tickCount,omitempty"`
	DiscreteBands int                   `json:"discreteBands,omitempty"`
	LogScale      bool                  `json:"logScale,omitempty"`
	ShowPeak      bool                  `json:"showPeak,omitempty"`
	PeakValue     *float64              `json:"peakValue,omitempty"`
	MinValue      *float64              `json:"minValue,omitempty"`
	Placement     types.LegendPlacement `json:"placement,omitempty"`
	Visible       *bool                 `json:"visible,omitempty"`
}

// SetViewportLegendArgs is the request of [MethodClientGraphicsSetLegend].
type SetViewportLegendArgs struct {
	Legend ViewportLegendSpec `json:"legend"`
}

// DeleteViewportLegendArgs is the request of [MethodClientGraphicsDeleteLegend].
type DeleteViewportLegendArgs struct {
	ID string `json:"id"`
}

// ListViewportLegendsResult is the response of [MethodClientGraphicsListLegends].
type ListViewportLegendsResult struct {
	Legends []ViewportLegendSpec `json:"legends"`
}

// UpdateClientGraphicsScalarsArgs is the request of [MethodClientGraphicsUpdateScalars]:
// replace a primitive's per-vertex scalar array (and optionally MapperName) for fast time-step,
// eigenmode, or wavefield scrubbing without resending mesh coordinates or indices.
type UpdateClientGraphicsScalarsArgs struct {
	ClientId       string    `json:"clientId"`
	NodeId         string    `json:"nodeId,omitempty"`
	PrimitiveIndex int       `json:"primitiveIndex,omitempty"`
	Scalars        []float64 `json:"scalars"`
	MapperName     string    `json:"mapperName,omitempty"`
}
