// SPDX-License-Identifier: Apache-2.0

package wire

// InteractionState is the JSON shape of the host's current interaction status — whether
// the local user is mid-action — the response of [MethodInteractionState].
//
// It exists so a collaboration add-in can gate incoming remote edits: applying a remote
// mutation while the local user is dragging a handle or running a tool risks a race in
// the host's recompute/undo state, so the add-in buffers remote operations while Busy is
// true (oblikovati-meeting ADR-0005).
//
// Busy is the single predicate add-ins should branch on (true when an interactive tool or
// command is active, or an explicit transaction is open). ActiveCommand/ActiveTool name
// what is running, for diagnostics/UI; they are empty when nothing is active.
type InteractionState struct {
	Busy          bool   `json:"busy"`
	ActiveCommand string `json:"activeCommand,omitempty"`
	ActiveTool    string `json:"activeTool,omitempty"`
	InTransaction bool   `json:"inTransaction"`
}

// SetNoticeArgs is the request of [MethodInteractionSetNotice]: a short, transient
// user-facing message for the host status bar. An add-in uses it to surface state the user
// would otherwise not see — e.g. a collaboration add-in reporting connection progress or a
// connection failure (oblikovati-meeting). The host clears the notice on the next user
// input, so it is for transient status, not persistent UI.
type SetNoticeArgs struct {
	Message string `json:"message"`
}

// BeginPickArgs is the request of [MethodInteractionBeginPick]: start an async
// 3D viewport picking session for surfaces (with UV coordinates), ClientGraphics
// nodes, or point clouds. Results arrive asynchronously as [ViewportPickedEvent].
type BeginPickArgs struct {
	PickID  string   `json:"pickId"`
	Prompt  string   `json:"prompt,omitempty"`
	Accepts []string `json:"accepts,omitempty"`
	Multi   bool     `json:"multi,omitempty"`
}

// CancelPickArgs is the request of [MethodInteractionCancelPick]: cancel an
// active viewport picking session by PickID.
type CancelPickArgs struct {
	PickID string `json:"pickId"`
}

// ViewportPickedEvent is the push event (type [EventViewportPicked]) delivered
// when the user picks a 3D surface, ClientGraphics node, or point-cloud region
// (or cancels the pick session).
type ViewportPickedEvent struct {
	Type             string     `json:"type"` // always EventViewportPicked
	PickID           string     `json:"pickId"`
	Cancelled        bool       `json:"cancelled,omitempty"`
	Point            [3]float64 `json:"point,omitempty"`
	Normal           [3]float64 `json:"normal,omitempty"`
	BodyKey          string     `json:"bodyKey,omitempty"`
	FaceKey          string     `json:"faceKey,omitempty"`
	UV               [2]float64 `json:"uv,omitempty"`
	ClientGraphicsID string     `json:"clientGraphicsId,omitempty"`
	NodeID           string     `json:"nodeId,omitempty"`
	PointCloud       string     `json:"pointCloud,omitempty"`
	PointIndices     []int      `json:"pointIndices,omitempty"`
}
