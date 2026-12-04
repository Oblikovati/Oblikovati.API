// SPDX-License-Identifier: Apache-2.0

package wire

// ThemeView is the JSON shape of one theme: its name, kind (light/dark/custom), and
// every semantic color as "#RRGGBBAA" hex keyed by the token string. Hex (not floats)
// keeps the payload compact and human-readable, matching the on-disk theme files.
type ThemeView struct {
	Name   string            `json:"name"`
	Kind   string            `json:"kind"`
	Colors map[string]string `json:"colors"`
}

// ThemeSummary is the lightweight entry of [MethodThemeList]: enough to populate a
// theme picker without sending every color.
type ThemeSummary struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Active bool   `json:"active"`
}

// ListThemesResult is the response of [MethodThemeList].
type ListThemesResult struct {
	Themes []ThemeSummary `json:"themes"`
}

// ThemeChangedEvent is the push event (type [EventThemeChanged]) fired when the active UI
// theme switches (e.g. Dark ↔ Light ↔ High-Contrast) or is edited, carrying the resolved
// ThemeView so add-ins can re-sync styling without an extra query.
type ThemeChangedEvent struct {
	Type  string    `json:"type"` // always EventThemeChanged
	Theme ThemeView `json:"theme"`
}
