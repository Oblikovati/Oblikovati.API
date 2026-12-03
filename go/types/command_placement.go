// SPDX-License-Identifier: Apache-2.0

package types

// CommandPlacement declares where the host surfaces a registered command so flyout items,
// panel/dialog action targets, and headless automation commands never spill onto default
// ribbon panels when Tab is omitted.
type CommandPlacement uint8

const (
	// PlacementRibbon places the command onto its target Ribbon/Tab/Category (the zero-value default).
	PlacementRibbon CommandPlacement = 0
	// PlacementPopupItem scopes the command exclusively to a parent PopupControl's Items menu.
	PlacementPopupItem CommandPlacement = 1
	// PlacementPanelAction scopes the command to PanelButton, modal footer, context-menu, or MiniToolbar triggers.
	PlacementPanelAction CommandPlacement = 2
	// PlacementHeadless registers the command for programmatic/CLI execution without adding a ribbon button.
	PlacementHeadless CommandPlacement = 3
)

var commandPlacementNames = map[CommandPlacement]string{
	PlacementRibbon:      "ribbon",
	PlacementPopupItem:   "popupItem",
	PlacementPanelAction: "panelAction",
	PlacementHeadless:    "headless",
}

// String returns the placement's stable wire name.
//
//	name := types.PlacementPopupItem.String() // "popupItem"
func (p CommandPlacement) String() string {
	return enumName(commandPlacementNames, p, "commandPlacement(?)")
}

// IsValid reports whether p is a defined command placement.
//
//	ok := types.PlacementPanelAction.IsValid() // true
func (p CommandPlacement) IsValid() bool { return enumValid(commandPlacementNames, p) }

// ShowsInRibbon reports whether p creates a direct control on a ribbon panel.
//
//	vis := types.PlacementHeadless.ShowsInRibbon() // false
func (p CommandPlacement) ShowsInRibbon() bool { return p == PlacementRibbon }
