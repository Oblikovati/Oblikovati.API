// SPDX-License-Identifier: Apache-2.0

package wire

// TaskPanelSpec is a modal task panel that takes over the host task area (FreeCAD Task-dialog
// semantics): declarative PanelControlSpec content with OK/Cancel. Showing is asynchronous — like
// file dialogs it must never block the session goroutine — so the user's accept/cancel arrives as a
// [TaskPanelClosedEvent]. While open, edits to its controls push the same PanelValueChangedEvent /
// PanelReferencesChangedEvent keyed on this panel's ID. Unlike WebDialogSpec it is built from the
// shared control vocabulary, so a referenceList composes inside it.
type TaskPanelSpec struct {
	ID               string             `json:"id"`
	Title            string             `json:"title"`
	Controls         []PanelControlSpec `json:"controls,omitempty"`
	OKLabel          string             `json:"okLabel,omitempty"`          // default "OK"
	CancelLabel      string             `json:"cancelLabel,omitempty"`      // default "Cancel"
	ApplyNewLabel    string             `json:"applyNewLabel,omitempty"`    // e.g. "+" Apply-and-Create-New
	OKDisabled       bool               `json:"okDisabled,omitempty"`       // disables OK while inputs are incomplete/invalid
	HelpContextID    string             `json:"helpContextId,omitempty"`    // optional "?" help button
	HeaderCommandIDs []string           `json:"headerCommandIds,omitempty"` // icon-only utility buttons in 30px header
	WidthPx          int                `json:"widthPx,omitempty"`          // clamped to 264..360px (default 280px)
}

// ShowTaskPanelArgs is the request of [MethodTaskPanelShow].
type ShowTaskPanelArgs struct {
	Panel TaskPanelSpec `json:"panel"`
}

// UpdateTaskPanelArgs is the request of [MethodTaskPanelUpdate]: refresh an open task panel's
// controls, validation messages, or OKDisabled state in place without losing focus.
type UpdateTaskPanelArgs struct {
	Panel TaskPanelSpec `json:"panel"`
}

// CloseTaskPanelArgs is the request of [MethodTaskPanelClose] (programmatic dismissal).
type CloseTaskPanelArgs struct {
	ID string `json:"id"`
}

// TaskPanelClosedEvent is the push event (type [EventTaskPanelClosed]) delivering the user's
// accept/cancel. Accepted is true for OK, false for Cancel/close. Control values are NOT echoed —
// they already arrived incrementally via the value/references events while the panel was open.
type TaskPanelClosedEvent struct {
	Type     string `json:"type"` // always EventTaskPanelClosed
	ID       string `json:"id"`
	Accepted bool   `json:"accepted"`
}

// TaskPanelAppliedEvent is the push event (type [EventTaskPanelApplied]) fired when the user
// clicks the "+" (ApplyNewLabel) button to commit the current entity and start the next one
// without closing the floating task panel.
type TaskPanelAppliedEvent struct {
	Type string `json:"type"` // always EventTaskPanelApplied
	ID   string `json:"id"`
}
