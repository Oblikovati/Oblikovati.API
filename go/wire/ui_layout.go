// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/types"

// WorkspaceLayoutSpec declares an add-in's requested dock arrangement across the host's
// 1+1+1 surface budget (Left Browser Pane + Right Inspector group + Bottom Monitor/Plot
// group, plus optional ViewportSplit and multi-view tiling). The host clamps requested
// dimensions so side docks never exceed 45% of window width and the bottom dock never
// exceeds 35% of workspace height.
type WorkspaceLayoutSpec struct {
	EnvironmentID         string           `json:"environmentId,omitempty"`
	LeftBrowserPaneID     string           `json:"leftBrowserPaneId,omitempty"`
	LeftWidthPx           int              `json:"leftWidthPx,omitempty"`
	RightWindowIDs        []string         `json:"rightWindowIds,omitempty"`
	RightActiveID         string           `json:"rightActiveId,omitempty"`
	RightWidthPx          int              `json:"rightWidthPx,omitempty"`
	BottomWindowIDs       []string         `json:"bottomWindowIds,omitempty"`
	BottomActiveID        string           `json:"bottomActiveId,omitempty"`
	BottomHeightPx        int              `json:"bottomHeightPx,omitempty"`
	ViewportSplitWindowID string           `json:"viewportSplitWindowId,omitempty"`
	ViewportSplitRatio    float64          `json:"viewportSplitRatio,omitempty"`
	ViewLayout            types.ViewLayout `json:"viewLayout,omitempty"`
}

// EnvironmentSpec registers a string-keyed Tier 4 Parallel Environment (CAM, FEA, CFD,
// Electromagnetics, Imaging). Unlike numeric [types.Environment] values, reverse-DNS IDs
// avoid collisions across independent add-ins. Entering the environment from the
// Environments gallery activates its contextual ribbon tab(s) (with a 2px Teal top bar and
// rightmost Finish command) and applies Layout; exiting restores the prior workspace layout.
type EnvironmentSpec struct {
	ID           string               `json:"id"`
	DisplayName  string               `json:"displayName"`
	Description  string               `json:"description,omitempty"`
	ExitLabel    string               `json:"exitLabel,omitempty"`
	IconSVG      string               `json:"iconSvg,omitempty"`
	IconSmallSVG string               `json:"iconSmallSvg,omitempty"`
	Ribbons      []types.RibbonKey    `json:"ribbons,omitempty"`
	InheritTabs  []string             `json:"inheritTabs,omitempty"`
	Layout       *WorkspaceLayoutSpec `json:"layout,omitempty"`
}

// RegisterParallelEnvironmentArgs is the request of [MethodUIRegisterParallelEnvironment].
type RegisterParallelEnvironmentArgs struct {
	Environment EnvironmentSpec `json:"environment"`
}

// ActivateParallelEnvironmentArgs is the request of [MethodUIActivateParallelEnvironment]:
// enter the Parallel Environment named by ID (empty exits to the base modeling environment).
type ActivateParallelEnvironmentArgs struct {
	ID string `json:"id"`
}

// SetWorkspaceLayoutArgs is the request of [MethodUISetWorkspaceLayout].
type SetWorkspaceLayoutArgs struct {
	Layout WorkspaceLayoutSpec `json:"layout"`
}
