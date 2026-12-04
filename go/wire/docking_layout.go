// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/types"

// DockPlacementSpec gives an add-in fine-grained, host-clamped control over where a
// dockable window lands, how it tabs or splits relative to existing panels, its preferred
// logical pixel bounds, and its startup visibility policy.
type DockPlacementSpec struct {
	Slot            types.DockingState        `json:"slot,omitempty"`
	Merge           types.DockMergeMode       `json:"merge,omitempty"`
	TabGroup        string                    `json:"tabGroup,omitempty"`
	AnchorWindowID  string                    `json:"anchorWindowId,omitempty"`
	PreferredWidth  int                       `json:"preferredWidth,omitempty"`
	PreferredHeight int                       `json:"preferredHeight,omitempty"`
	MinWidth        int                       `json:"minWidth,omitempty"`
	MaxWidth        int                       `json:"maxWidth,omitempty"`
	MinHeight       int                       `json:"minHeight,omitempty"`
	MaxHeight       int                       `json:"maxHeight,omitempty"`
	SplitRatio      float64                   `json:"splitRatio,omitempty"`
	Startup         types.WindowStartupPolicy `json:"startup,omitempty"`
	EnvironmentID   string                    `json:"environmentId,omitempty"`
}

// BreadcrumbItem is one clickable segment in a dockable inspector's 30px header trail
// (e.g. "Job 1 › Pocket 2 › Tool T4"), allowing in-place sub-entity navigation inside a
// single Right Dock inspector without spawning extra windows.
type BreadcrumbItem struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// PanelFooterSpec declares the pinned 44px bottom action bar of a dockable inspector
// (Primary CTA, Secondary Reset/Cancel, optional "+" Apply-and-New, and "?" Help).
type PanelFooterSpec struct {
	PrimaryLabel       string `json:"primaryLabel,omitempty"`
	PrimaryCommandID   string `json:"primaryCommandId,omitempty"`
	PrimaryDisabled    bool   `json:"primaryDisabled,omitempty"`
	SecondaryLabel     string `json:"secondaryLabel,omitempty"`
	SecondaryCommandID string `json:"secondaryCommandId,omitempty"`
	ApplyNewCommandID  string `json:"applyNewCommandId,omitempty"`
	HelpContextID      string `json:"helpContextId,omitempty"`
}

// PatchDockableWindowControlsArgs is the request of [MethodDockableWindowsPatchControls]:
// merge updated control specs into WindowId by Control.ID anywhere in its nested tree
// (updating values, readouts, plots, validation messages, or visibility without resending
// the whole window).
type PatchDockableWindowControlsArgs struct {
	WindowId string             `json:"windowId"`
	Controls []PanelControlSpec `json:"controls"`
}

// LogLineSpec is one structured entry in a PanelLogView streaming solver console.
type LogLineSpec struct {
	Text      string                `json:"text"`
	Severity  types.MessageSeverity `json:"severity,omitempty"`
	Timestamp string                `json:"timestamp,omitempty"`
}

// AppendDockableWindowLogArgs is the request of [MethodDockableWindowsAppendLog]: stream
// incremental solver/process log lines into a PanelLogView control without rebuilding the
// window's control tree. Set Clear to discard prior lines before appending.
type AppendDockableWindowLogArgs struct {
	WindowId  string        `json:"windowId"`
	ControlId string        `json:"controlId"`
	Lines     []LogLineSpec `json:"lines,omitempty"`
	Clear     bool          `json:"clear,omitempty"`
}

// PanelBreadcrumbClickedEvent is the push event (type [EventPanelBreadcrumbClicked])
// fired when the user clicks an ancestor segment in a dockable window's breadcrumb bar.
type PanelBreadcrumbClickedEvent struct {
	Type         string `json:"type"` // always EventPanelBreadcrumbClicked
	WindowId     string `json:"windowId"`
	BreadcrumbId string `json:"breadcrumbId"`
}
