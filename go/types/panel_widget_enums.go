// SPDX-License-Identifier: Apache-2.0

package types

// CalloutSeverity grades an inline PanelCallout banner or field validation state,
// extending MessageSeverity with a positive ready/converged state.
type CalloutSeverity uint8

const (
	// CalloutInfo renders a neutral informational banner (the zero value).
	CalloutInfo CalloutSeverity = 0
	// CalloutSuccess renders an emerald ready/converged confirmation banner.
	CalloutSuccess CalloutSeverity = 1
	// CalloutWarning renders an amber advisory banner (e.g. coarse mesh or Nyquist warning).
	CalloutWarning CalloutSeverity = 2
	// CalloutError renders a rose-red blocking diagnostic banner.
	CalloutError CalloutSeverity = 3
)

var calloutSeverityNames = map[CalloutSeverity]string{
	CalloutInfo: "info", CalloutSuccess: "success",
	CalloutWarning: "warning", CalloutError: "error",
}

// String returns the callout severity's stable wire name.
//
//	name := types.CalloutWarning.String() // "warning"
func (s CalloutSeverity) String() string {
	return enumName(calloutSeverityNames, s, "calloutSeverity(?)")
}

// IsValid reports whether s is a defined callout severity.
//
//	ok := types.CalloutSuccess.IsValid() // true
func (s CalloutSeverity) IsValid() bool { return enumValid(calloutSeverityNames, s) }

// PlotSeriesKind selects how one data series renders inside a PanelPlot 2D chart.
type PlotSeriesKind string

const (
	PlotSeriesLine      PlotSeriesKind = "line"
	PlotSeriesScatter   PlotSeriesKind = "scatter"
	PlotSeriesStep      PlotSeriesKind = "step"
	PlotSeriesBar       PlotSeriesKind = "bar"
	PlotSeriesErrorBand PlotSeriesKind = "errorBand"
)

// Valid reports whether k is a supported 2D plot series kind.
//
//	ok := types.PlotSeriesLine.Valid() // true
func (k PlotSeriesKind) Valid() bool {
	switch k {
	case PlotSeriesLine, PlotSeriesScatter, PlotSeriesStep, PlotSeriesBar, PlotSeriesErrorBand:
		return true
	default:
		return false
	}
}

// PlotAxisScale selects linear or base-10 logarithmic scaling on a PanelPlot axis.
type PlotAxisScale string

const (
	PlotScaleLinear PlotAxisScale = "linear"
	PlotScaleLog10  PlotAxisScale = "log10"
)

// Valid reports whether s is a supported axis scale (empty defaults to linear).
//
//	ok := types.PlotScaleLog10.Valid() // true
func (s PlotAxisScale) Valid() bool {
	return s == "" || s == PlotScaleLinear || s == PlotScaleLog10
}

// Canvas2DKind selects the payload rendered inside a PanelCanvas2D control.
type Canvas2DKind string

const (
	// Canvas2DScalarGrid renders a colormapped 2D WxH scalar field (tomogram, sinogram, flux map).
	Canvas2DScalarGrid Canvas2DKind = "scalarGrid"
	// Canvas2DSchematicSVG renders a dual-theme Pure SVG 1.1 parametric dimension diagram.
	Canvas2DSchematicSVG Canvas2DKind = "schematicSvg"
)

// Valid reports whether k is a supported 2D canvas kind.
//
//	ok := types.Canvas2DScalarGrid.Valid() // true
func (k Canvas2DKind) Valid() bool {
	return k == Canvas2DScalarGrid || k == Canvas2DSchematicSVG
}

// BrowserNodeStatus decorates an add-in BrowserNodeSpec with a standardized health/state badge.
type BrowserNodeStatus string

const (
	BrowserStatusNone       BrowserNodeStatus = ""
	BrowserStatusActive     BrowserNodeStatus = "active"
	BrowserStatusValid      BrowserNodeStatus = "valid"
	BrowserStatusStale      BrowserNodeStatus = "stale"
	BrowserStatusWarning    BrowserNodeStatus = "warning"
	BrowserStatusError      BrowserNodeStatus = "error"
	BrowserStatusSuppressed BrowserNodeStatus = "suppressed"
)

// Valid reports whether s is a recognized browser-node status (including empty).
//
//	ok := types.BrowserStatusStale.Valid() // true
func (s BrowserNodeStatus) Valid() bool {
	switch s {
	case BrowserStatusNone, BrowserStatusActive, BrowserStatusValid,
		BrowserStatusStale, BrowserStatusWarning, BrowserStatusError, BrowserStatusSuppressed:
		return true
	default:
		return false
	}
}
