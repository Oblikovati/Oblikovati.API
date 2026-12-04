// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/types"

// ModalPageSpec is one category pane, tab pane, or wizard step inside a [ModalDialogSpec].
type ModalPageSpec struct {
	ID          string             `json:"id"`
	Title       string             `json:"title"`
	Completed   bool               `json:"completed,omitempty"`
	NextEnabled *bool              `json:"nextEnabled,omitempty"`
	Controls    []PanelControlSpec `json:"controls,omitempty"`
}

// ModalDialogSpec declares a centered, workspace-blocking modal dialog ([MethodDialogsShowModal])
// rendered natively by the host at z.modal (radius.lg 8px, Dark/Light/High-Contrast parity,
// single pinned 48px footer). Like TaskPanelSpec and ShowFileDialogArgs, showing is asynchronous:
// the wire call returns immediately, field edits push [PanelValueChangedEvent] keyed on ID, and
// completion arrives via [ModalDialogClosedEvent] / [ModalDialogActionEvent].
type ModalDialogSpec struct {
	ID            string                    `json:"id"`
	Title         string                    `json:"title"`
	Navigation    types.ModalNavigationKind `json:"navigation,omitempty"`
	ActivePageID  string                    `json:"activePageId,omitempty"`
	Pages         []ModalPageSpec           `json:"pages,omitempty"`
	Controls      []PanelControlSpec        `json:"controls,omitempty"`
	OKLabel       string                    `json:"okLabel,omitempty"`
	ApplyLabel    string                    `json:"applyLabel,omitempty"`
	CancelLabel   string                    `json:"cancelLabel,omitempty"`
	ResetLabel    string                    `json:"resetLabel,omitempty"`
	HelpContextID string                    `json:"helpContextId,omitempty"`
	OKDisabled    bool                      `json:"okDisabled,omitempty"`
	WidthPx       int                       `json:"widthPx,omitempty"`
	HeightPx      int                       `json:"heightPx,omitempty"`
}

// ShowModalDialogArgs is the request of [MethodDialogsShowModal].
type ShowModalDialogArgs struct {
	Dialog ModalDialogSpec `json:"dialog"`
}

// UpdateModalDialogArgs is the request of [MethodDialogsUpdateModal]: refresh an open modal's
// pages, validation errors, or button enablement in place.
type UpdateModalDialogArgs struct {
	Dialog ModalDialogSpec `json:"dialog"`
}

// CloseModalDialogArgs is the request of [MethodDialogsCloseModal].
type CloseModalDialogArgs struct {
	ID string `json:"id"`
}

// ModalDialogClosedEvent is the push event (type [EventModalDialogClosed]) delivering the
// user's final OK/Finish (Accepted: true) or Cancel/Escape/close (Accepted: false).
type ModalDialogClosedEvent struct {
	Type     string `json:"type"` // always EventModalDialogClosed
	ID       string `json:"id"`
	Accepted bool   `json:"accepted"`
}

// ModalDialogActionEvent is the push event (type [EventModalDialogAction]) fired for non-closing
// modal footer or navigation actions ("apply", "reset", or "pageChanged" with PageID).
type ModalDialogActionEvent struct {
	Type   string `json:"type"` // always EventModalDialogAction
	ID     string `json:"id"`
	Action string `json:"action"`
	PageID string `json:"pageId,omitempty"`
}
