// SPDX-License-Identifier: Apache-2.0

package types

// DockMergeMode specifies how a dockable window joins an occupied dock slot.
type DockMergeMode uint8

const (
	// DockMergeTabbed merges the window as a tab in the target slot's tab group (the default).
	DockMergeTabbed DockMergeMode = 0
	// DockMergeSplitHorizontal splits the target dock region side-by-side.
	DockMergeSplitHorizontal DockMergeMode = 1
	// DockMergeSplitVertical splits the target dock region top-to-bottom.
	DockMergeSplitVertical DockMergeMode = 2
)

var dockMergeModeNames = map[DockMergeMode]string{
	DockMergeTabbed:          "tabbed",
	DockMergeSplitHorizontal: "splitHorizontal",
	DockMergeSplitVertical:   "splitVertical",
}

// String returns the merge mode's stable wire name.
//
//	name := types.DockMergeTabbed.String() // "tabbed"
func (m DockMergeMode) String() string {
	return enumName(dockMergeModeNames, m, "dockMergeMode(?)")
}

// IsValid reports whether m is a defined dock merge mode.
//
//	ok := types.DockMergeSplitVertical.IsValid() // true
func (m DockMergeMode) IsValid() bool { return enumValid(dockMergeModeNames, m) }

// WindowStartupPolicy governs when an add-in dockable window becomes visible without
// cold-startup dock clutter.
type WindowStartupPolicy uint8

const (
	// StartupOnDemand keeps the window hidden until invoked by a user command or View menu toggle.
	StartupOnDemand WindowStartupPolicy = 0
	// StartupWithEnvironment opens the window upon entering its Parallel Environment and hides it on exit.
	StartupWithEnvironment WindowStartupPolicy = 1
	// StartupRestoreDocument reopens the window when activating a document carrying saved add-in state.
	StartupRestoreDocument WindowStartupPolicy = 2
)

var windowStartupPolicyNames = map[WindowStartupPolicy]string{
	StartupOnDemand:        "onDemand",
	StartupWithEnvironment: "withEnvironment",
	StartupRestoreDocument: "restoreDocument",
}

// String returns the startup policy's stable wire name.
//
//	name := types.StartupWithEnvironment.String() // "withEnvironment"
func (p WindowStartupPolicy) String() string {
	return enumName(windowStartupPolicyNames, p, "windowStartupPolicy(?)")
}

// IsValid reports whether p is a defined window startup policy.
//
//	ok := types.StartupOnDemand.IsValid() // true
func (p WindowStartupPolicy) IsValid() bool { return enumValid(windowStartupPolicyNames, p) }

// ModalNavigationKind selects the page-switching chrome of a centered declarative modal dialog.
type ModalNavigationKind string

const (
	// ModalNavSingle renders a single body pane of Controls with no category rail or tab strip.
	ModalNavSingle ModalNavigationKind = ""
	// ModalNavSidebar renders a 140px left category rail beside the active page pane.
	ModalNavSidebar ModalNavigationKind = "sidebar"
	// ModalNavTabs renders a 30px top horizontal tab bar over the active page pane.
	ModalNavTabs ModalNavigationKind = "tabs"
	// ModalNavWizard renders a numbered multi-step header bar with Back/Next/Finish navigation.
	ModalNavWizard ModalNavigationKind = "wizard"
)

// Valid reports whether k is a supported modal navigation style (including empty single-page).
//
//	ok := types.ModalNavWizard.Valid() // true
func (k ModalNavigationKind) Valid() bool {
	switch k {
	case ModalNavSingle, ModalNavSidebar, ModalNavTabs, ModalNavWizard:
		return true
	default:
		return false
	}
}
