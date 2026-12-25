// SPDX-License-Identifier: Apache-2.0

package wire

import (
	"fmt"

	"oblikovati.org/api/types"
)

// PlotAxisSpec configures one axis of a [PanelPlotSpec] 2D scientific chart.
type PlotAxisSpec struct {
	Label string              `json:"label,omitempty"`
	Unit  string              `json:"unit,omitempty"`
	Scale types.PlotAxisScale `json:"scale,omitempty"`
	Min   *float64            `json:"min,omitempty"`
	Max   *float64            `json:"max,omitempty"`
}

// PlotSeriesSpec is one 2D data series inside a [PanelPlotSpec]. YLow and YHigh supply the
// lower and upper bounds when Kind is [types.PlotSeriesErrorBand] (e.g. UQ confidence bands).
//
// Keys makes the points selectable (Oblikovati/Oblikovati#4412). It has one stable identifier for
// each point of X, or it is empty. A click on a point with a key pushes a [PanelValueChangedEvent]
// whose Value is that key, as for a table row. A point with an empty key, or a series without Keys,
// is not selectable. The same key in two series names the same item, and the host shows both points
// as selected. The host refuses a series that [PlotSeriesSpec.Validate] refuses.
type PlotSeriesSpec struct {
	ID    string               `json:"id"`
	Label string               `json:"label,omitempty"`
	Kind  types.PlotSeriesKind `json:"kind,omitempty"`
	X     []float64            `json:"x,omitempty"`
	Y     []float64            `json:"y,omitempty"`
	YLow  []float64            `json:"yLow,omitempty"`
	YHigh []float64            `json:"yHigh,omitempty"`
	Keys  []string             `json:"keys,omitempty"`
}

// Validate refuses a number of Keys that is different from the number of points, because the host
// could not tell which key a point has. For example, check a series before you show its panel:
//
//	err := wire.PlotSeriesSpec{ID: "s", X: []float64{1, 2}, Keys: []string{"a"}}.Validate() // refused
func (s PlotSeriesSpec) Validate() error {
	if len(s.Keys) == 0 || len(s.Keys) == len(s.X) {
		return nil
	}
	return fmt.Errorf("plot series %q: got %d keys for %d points, expected no keys or one key for each point",
		s.ID, len(s.Keys), len(s.X))
}

// PlotReferenceLine draws a dashed threshold or target marker across a 2D plot ("x" or "y").
type PlotReferenceLine struct {
	Axis  string  `json:"axis"`
	Value float64 `json:"value"`
	Label string  `json:"label,omitempty"`
}

// PanelPlotSpec declares a host-rendered 2D scientific chart ([types.PanelPlot]) for
// solver convergence histories, frequency responses, RF waveforms, B-H curves, and sweeps.
// The Value of the plot control is the key of the selected point ("" ⇒ no selection); see
// [PlotSeriesSpec] for the keys.
type PanelPlotSpec struct {
	Title          string              `json:"title,omitempty"`
	XAxis          PlotAxisSpec        `json:"xAxis,omitempty"`
	YAxis          PlotAxisSpec        `json:"yAxis,omitempty"`
	Series         []PlotSeriesSpec    `json:"series,omitempty"`
	ReferenceLines []PlotReferenceLine `json:"referenceLines,omitempty"`
	HeightPx       int                 `json:"heightPx,omitempty"`
	AllowExport    bool                `json:"allowExport,omitempty"`
}

// CanvasCalloutHotspot links an editable panel control (ParameterID) to an SVG element ID
// inside a [types.Canvas2DSchematicSVG] diagram so focusing the input highlights its callout.
type CanvasCalloutHotspot struct {
	ParameterID string `json:"parameterId"`
	ElementID   string `json:"elementId"`
}

// PanelCanvas2DSpec declares a 2D field or schematic view ([types.PanelCanvas2D]): either a
// colormapped WxH float32 scalar grid (tomograms, sinograms, 2D field slices) or a dual-theme
// Pure SVG 1.1 parametric callout diagram.
type PanelCanvas2DSpec struct {
	Kind       types.Canvas2DKind     `json:"kind"`
	Title      string                 `json:"title,omitempty"`
	Width      int                    `json:"width,omitempty"`
	Height     int                    `json:"height,omitempty"`
	Scalars    []float32              `json:"scalars,omitempty"`
	MapperName string                 `json:"mapperName,omitempty"`
	Min        *float64               `json:"min,omitempty"`
	Max        *float64               `json:"max,omitempty"`
	Unit       string                 `json:"unit,omitempty"`
	LockAspect bool                   `json:"lockAspect,omitempty"`
	SVG        string                 `json:"svg,omitempty"`
	Hotspots   []CanvasCalloutHotspot `json:"hotspots,omitempty"`
	HeightPx   int                    `json:"heightPx,omitempty"`
}
