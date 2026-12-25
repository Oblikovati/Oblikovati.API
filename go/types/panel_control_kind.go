// SPDX-License-Identifier: Apache-2.0

package types

// PanelControlKind is the kind of one declarative control inside an add-in panel
// surface (a dockable window; also mini-toolbars, M05-F07). A panel is declared data the
// host renders, not a widget toolkit (M05-F03, #247). The editable kinds mirror a
// conventional mini-toolbar control set (check box / combo box / dropdown / value editor /
// slider / text box) so add-ins get a familiar form vocabulary. Each editable control carries an ID;
// when the user changes it the host pushes a [PanelValueChangedEvent] to the add-in.
type PanelControlKind uint8

const (
	// PanelLabel is a static text row (the zero value).
	PanelLabel PanelControlKind = 0
	// PanelButton is a clickable button that executes the command it names — the
	// add-in observes the click through the ordinary command-ended event.
	PanelButton PanelControlKind = 1
	// PanelSeparator is a horizontal rule between control groups.
	PanelSeparator PanelControlKind = 2
	// PanelTextBox is a single-line free-text input (Value = current text).
	PanelTextBox PanelControlKind = 3
	// PanelValueEditor is a unit-bearing numeric value editor for a dimension/parameter
	// (Value = a unit expression, e.g. "46.7 mm"); the natural input for parametric drivers.
	PanelValueEditor PanelControlKind = 4
	// PanelCheckBox is a boolean toggle (Value = "true"/"false").
	PanelCheckBox PanelControlKind = 5
	// PanelDropdown selects exactly one of Options (Value = the selected item).
	PanelDropdown PanelControlKind = 6
	// PanelComboBox is an editable dropdown: pick from Options or type a value (Value = text).
	PanelComboBox PanelControlKind = 7
	// PanelSlider is a bounded numeric slider (Value = number, bounded by Min/Max, step Step).
	PanelSlider PanelControlKind = 8
	// PanelGrid is a container that lays its Children out in a CSS-grid-like grid: Columns
	// declares the column tracks, each child may carry a Cell placement, otherwise children
	// auto-flow left-to-right wrapping at the column count (ADR-0019). Rows are content-height.
	PanelGrid PanelControlKind = 9
	// PanelGroup is a titled box (Title is the caption) that stacks its Children vertically —
	// the QGroupBox of this vocabulary.
	PanelGroup PanelControlKind = 10
	// PanelTabs is a tab strip: each direct child is one tab whose Title is the tab caption and
	// whose own content (typically a grid or group) is the pane.
	PanelTabs PanelControlKind = 11
	// PanelReferenceList is a list of picked host geometry references (faces/edges/
	// vertices) with host-driven Add-from-selection and per-row Remove. Rows holds the
	// current refs; Accepts limits which selection kinds may be added (empty = any).
	// Editing the rows pushes a [PanelReferencesChangedEvent] — NOT the scalar
	// PanelValueChangedEvent — because the value is a set, not one string.
	PanelReferenceList PanelControlKind = 12
	// PanelTree is a hierarchical, selectable, expandable set of nodes (a category browser).
	// The disclosure arrow toggles a node open (handled host-side, no round-trip); a click on a
	// node's label selects it and pushes a [PanelValueChangedEvent] with Value = the node's ID.
	PanelTree PanelControlKind = 13
	// PanelTable is a data grid: a header of column names over selectable rows. Clicking a row
	// pushes a [PanelValueChangedEvent] with Value = the row's Key. Scrolls in both axes.
	PanelTable PanelControlKind = 14
	// PanelAccordion is a collapsible 26px section header (Title) owning nested Children.
	PanelAccordion PanelControlKind = 15
	// PanelSegmented is a row of 2–4 equal-width mutually-exclusive choice tiles (Options + Value).
	PanelSegmented PanelControlKind = 16
	// PanelCallout is a structured diagnostic banner colored by CalloutSeverity.
	PanelCallout PanelControlKind = 17
	// PanelReadout is a read-only 40/60 row displaying a live derived metric and Unit.
	PanelReadout PanelControlKind = 18
	// PanelPlot is a host-rendered 2D scientific chart (line/scatter/step/bar/errorBand). Clicking a
	// point that has a key pushes a [PanelValueChangedEvent] with Value = that key; a click on an
	// empty area or on a point without a key pushes no event.
	PanelPlot PanelControlKind = 19
	// PanelCanvas2D is a 2D colormapped scalar grid or dual-theme SVG parametric schematic.
	PanelCanvas2D PanelControlKind = 20
	// PanelLogView is a virtualized monospace console fed via AppendLog or LogLines.
	PanelLogView PanelControlKind = 21
	// PanelProgressBar is an inline progress indicator with optional Stop command trigger.
	PanelProgressBar PanelControlKind = 22
)

var panelControlKindNames = map[PanelControlKind]string{
	PanelLabel: "label", PanelButton: "button", PanelSeparator: "separator",
	PanelTextBox: "textBox", PanelValueEditor: "valueEditor", PanelCheckBox: "checkBox",
	PanelDropdown: "dropdown", PanelComboBox: "comboBox", PanelSlider: "slider",
	PanelGrid: "grid", PanelGroup: "group", PanelTabs: "tabs",
	PanelReferenceList: "referenceList", PanelTree: "tree", PanelTable: "table",
	PanelAccordion: "accordion", PanelSegmented: "segmented", PanelCallout: "callout",
	PanelReadout: "readout", PanelPlot: "plot", PanelCanvas2D: "canvas2d",
	PanelLogView: "logView", PanelProgressBar: "progressBar",
}

// String returns the kind's stable name.
//
//	name := types.PanelPlot.String() // "plot"
func (k PanelControlKind) String() string {
	return enumName(panelControlKindNames, k, "panelControlKind(?)")
}

// IsValid reports whether k is a defined panel control kind.
//
//	ok := types.PanelAccordion.IsValid() // true
func (k PanelControlKind) IsValid() bool { return enumValid(panelControlKindNames, k) }
