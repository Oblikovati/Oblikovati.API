// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// Dialogs is the host-dialog operation group (M05-F08): the file open/save dialog
// and the web-view family, so add-ins never ship their own toolkit. File choices
// arrive as dialog.fileChosen push events (asynchronous, like prompts).
type Dialogs struct{ c *Client }

// Dialogs returns the host-dialog operation group.
func (c *Client) Dialogs() Dialogs { return Dialogs{c} }

// ShowFileDialog opens the host's file dialog; the user's choice arrives as a
// [wire.FileDialogChosenEvent] keyed by args.ID.
//
//	client.Dialogs().ShowFileDialog(wire.ShowFileDialogArgs{
//	    ID: "sim.report", Save: true, Title: "Save report", Filter: "HTML (*.html)|*.html",
//	})
//
// mcp:tool dialogs_show_file_dialog
// mcp:summary Opens the host's file dialog; the user's choice arrives as a [wire.FileDialogChosenEvent] keyed by args.ID.
func (d Dialogs) ShowFileDialog(args wire.ShowFileDialogArgs) (wire.OKResult, error) {
	return call[wire.OKResult](d.c, wire.MethodDialogsShowFileDialog, args)
}

// ShowWebDialog presents a web view: floating (modal or not), or docked when the
// spec carries a docking state.
//
// mcp:tool dialogs_show_web_dialog
// mcp:summary Presents a web view: floating (modal or not), or docked when the spec carries a docking state.
func (d Dialogs) ShowWebDialog(spec wire.WebDialogSpec) (wire.OKResult, error) {
	return call[wire.OKResult](d.c, wire.MethodDialogsShowWebDialog, wire.ShowWebDialogArgs{Dialog: spec})
}

// CloseWebDialog dismisses a web view.
//
// mcp:tool dialogs_close_web_dialog
// mcp:summary Dismisses a web view.
func (d Dialogs) CloseWebDialog(id string) (wire.OKResult, error) {
	return call[wire.OKResult](d.c, wire.MethodDialogsCloseWebDialog, wire.CloseWebDialogArgs{ID: id})
}

// ListWebViews returns the presented web views in creation order.
//
// mcp:tool dialogs_list_web_views
// mcp:summary Returns the presented web views in creation order.
func (d Dialogs) ListWebViews() (wire.ListWebViewsResult, error) {
	return call[wire.ListWebViewsResult](d.c, wire.MethodDialogsListWebViews, nil)
}

// ShowModal opens a centered, host-rendered declarative modal dialog (single-pane, sidebar
// categories, top tabs, or multi-step wizard). Returns immediately; completion arrives via
// [wire.ModalDialogClosedEvent] and [wire.ModalDialogActionEvent].
//
//	client.Dialogs().ShowModal(wire.ModalDialogSpec{ID: "sim.settings", Title: "Solver Settings"})
//
// mcp:tool dialogs_show_modal
// mcp:summary Open a centered declarative modal dialog or multi-step wizard (asynchronous; completion arrives via events).
func (d Dialogs) ShowModal(spec wire.ModalDialogSpec) (wire.OKResult, error) {
	return call[wire.OKResult](d.c, wire.MethodDialogsShowModal, wire.ShowModalDialogArgs{Dialog: spec})
}

// UpdateModal updates an open declarative modal dialog's pages, validation errors, or button
// states in place without closing it.
//
//	client.Dialogs().UpdateModal(wire.ModalDialogSpec{ID: "sim.settings", Title: "Solver Settings", OKDisabled: true})
//
// mcp:tool dialogs_update_modal
// mcp:summary Update an open declarative modal dialog's controls, wizard steps, or validation states in place.
func (d Dialogs) UpdateModal(spec wire.ModalDialogSpec) (wire.OKResult, error) {
	return call[wire.OKResult](d.c, wire.MethodDialogsUpdateModal, wire.UpdateModalDialogArgs{Dialog: spec})
}

// CloseModal dismisses an open declarative modal dialog programmatically.
//
//	client.Dialogs().CloseModal("sim.settings")
//
// mcp:tool dialogs_close_modal
// mcp:summary Dismiss an open declarative modal dialog by id.
func (d Dialogs) CloseModal(id string) (wire.OKResult, error) {
	return call[wire.OKResult](d.c, wire.MethodDialogsCloseModal, wire.CloseModalDialogArgs{ID: id})
}
