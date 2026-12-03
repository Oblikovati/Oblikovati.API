// SPDX-License-Identifier: Apache-2.0

package types

// Built-in perceptual colormaps shipped by the host for 3D scalar fields, 2D ViewportLegend
// HUD colorbars, and PanelCanvas2D rasters. Pass these constants in MapperName.
const (
	// ColormapViridis is the default perceptually uniform sequential LUT for magnitude fields.
	ColormapViridis = "obk.viridis"
	// ColormapCividis is the color-vision-deficiency-optimized sequential LUT.
	ColormapCividis = "obk.cividis"
	// ColormapPlasma is the high-luminance sequential LUT for thermal and energy density fields.
	ColormapPlasma = "obk.plasma"
	// ColormapCoolWarm is the diverging zero-centered LUT for signed fields (±pressure, ±voltage).
	ColormapCoolWarm = "obk.coolwarm"
	// ColormapTurbo is an explicit smooth rainbow LUT when legacy engineering comparison is needed.
	ColormapTurbo = "obk.turbo"
	// ColormapCategorical is a discrete qualitative LUT for material domains and segmented regions.
	ColormapCategorical = "obk.categorical"
)

// BuiltInColormaps lists the canonical perceptual colormap names guaranteed by the host.
//
//	names := types.BuiltInColormaps() // ["obk.viridis", ...]
func BuiltInColormaps() []string {
	return []string{
		ColormapViridis, ColormapCividis, ColormapPlasma,
		ColormapCoolWarm, ColormapTurbo, ColormapCategorical,
	}
}

// IsBuiltInColormap reports whether name names one of the host's built-in perceptual LUTs.
//
//	ok := types.IsBuiltInColormap(types.ColormapViridis) // true
func IsBuiltInColormap(name string) bool {
	for _, builtIn := range BuiltInColormaps() {
		if builtIn == name {
			return true
		}
	}
	return false
}

// LegendPlacement anchors a 2D ViewportLegend HUD card outside ViewCube and XYZ Triad safe zones.
type LegendPlacement string

const (
	// LegendLowerRight places the colorbar at (right-46px, bottom-14px), clear of the Navigation Bar.
	LegendLowerRight LegendPlacement = "lowerRight"
	// LegendUpperLeft places the colorbar in the upper-left HUD slot when no TaskPanel occupies it.
	LegendUpperLeft LegendPlacement = "upperLeft"
)

// Valid reports whether p is a supported HUD legend anchor (including empty default).
//
//	ok := types.LegendLowerRight.Valid() // true
func (p LegendPlacement) Valid() bool {
	return p == "" || p == LegendLowerRight || p == LegendUpperLeft
}

// OverlayColorRole names a theme-synced semantic color role for non-scalar 3D add-in overlays
// (boundary-condition symbols, excitation arrows, domain boxes, and CAM toolpaths).
type OverlayColorRole string

const (
	OverlayRoleSupport         OverlayColorRole = "overlay.support"
	OverlayRoleLoad            OverlayColorRole = "overlay.load"
	OverlayRoleDomain          OverlayColorRole = "overlay.domain"
	OverlayRoleToolpathFeed    OverlayColorRole = "overlay.toolpath_feed"
	OverlayRoleToolpathLead    OverlayColorRole = "overlay.toolpath_lead"
	OverlayRoleToolpathRetract OverlayColorRole = "overlay.toolpath_retract"
	OverlayRoleToolpathRapid   OverlayColorRole = "overlay.toolpath_rapid"
	OverlayRoleStock           OverlayColorRole = "overlay.stock"
)

type overlayPair struct{ dark, light string }

var overlayRoleDefaults = map[OverlayColorRole]overlayPair{
	OverlayRoleSupport:         {"#14b8a6", "#0d9488"},
	OverlayRoleLoad:            {"#f43f5e", "#e11d48"},
	OverlayRoleDomain:          {"#f59e0b", "#d97706"},
	OverlayRoleToolpathFeed:    {"#22c55e", "#16a34a"},
	OverlayRoleToolpathLead:    {"#38bdf8", "#0284c7"},
	OverlayRoleToolpathRetract: {"#f59e0b", "#d97706"},
	OverlayRoleToolpathRapid:   {"#7c8496", "#636b7e"},
	OverlayRoleStock:           {"#b4bcc8", "#c8d0dc"},
}

// Valid reports whether r is a defined semantic 3D overlay color role.
//
//	ok := types.OverlayRoleLoad.Valid() // true
func (r OverlayColorRole) Valid() bool {
	_, ok := overlayRoleDefaults[r]
	return ok
}

// DefaultColor returns the calibrated Dark or Light RGBA color for r (custom themes fall back
// to Dark unless kind == ThemeLight). Returns false when r is unknown.
//
//	rgba, ok := types.OverlayRoleSupport.DefaultColor(types.ThemeLight)
func (r OverlayColorRole) DefaultColor(kind ThemeKind) (Rgba, bool) {
	pair, ok := overlayRoleDefaults[r]
	if !ok {
		return Rgba{}, false
	}
	hex := pair.dark
	if kind == ThemeLight {
		hex = pair.light
	}
	c, err := ParseHex(hex)
	return c, err == nil
}
