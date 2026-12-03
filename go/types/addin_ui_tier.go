// SPDX-License-Identifier: Apache-2.0

package types

// AddInUITier classifies an add-in's UI surface budget in its manifest so the host and
// catalog can enforce proportional UI footprints across headless bridges, compact utilities,
// single-panel inspectors, and full Parallel Environment workbenches.
type AddInUITier string

const (
	// UITierUnspecified means the manifest omitted uiTier.
	UITierUnspecified AddInUITier = ""
	// UITierHeadless is Tier 1: background/RPC services with zero ribbon controls and at most a status-bar pill.
	UITierHeadless AddInUITier = "headless"
	// UITierUtility is Tier 2: 1–4 controls on an existing host tab plus an optional compact popover.
	UITierUtility AddInUITier = "utility"
	// UITierInspector is Tier 3: a single launcher button and one on-demand Right Dock inspector.
	UITierInspector AddInUITier = "inspector"
	// UITierWorkbench is Tier 4: a Parallel Environment contextual ribbon with up to a 1+1+1 dock layout.
	UITierWorkbench AddInUITier = "workbench"
)

// AllAddInUITiers returns the four explicit UI tiers in ascending footprint order.
//
//	tiers := types.AllAddInUITiers() // [headless utility inspector workbench]
func AllAddInUITiers() []AddInUITier {
	return []AddInUITier{UITierHeadless, UITierUtility, UITierInspector, UITierWorkbench}
}

// Valid reports whether t is one of the four declared UI tiers.
//
//	ok := types.UITierWorkbench.Valid() // true
func (t AddInUITier) Valid() bool {
	switch t {
	case UITierHeadless, UITierUtility, UITierInspector, UITierWorkbench:
		return true
	default:
		return false
	}
}
