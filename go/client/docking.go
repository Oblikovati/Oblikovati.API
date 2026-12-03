// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// DockableWindows is the add-in dockable-window operation group: declare a titled
// panel the host docks into its layout, with declarative content the host renders
// (M05-F03, #247). Visibility changes come back as
// [wire.DockableWindowChangedEvent] push events; button clicks arrive as ordinary
// command-ended events for the command each button names.
type DockableWindows struct{ c *Client }

// DockableWindows returns the add-in dockable-window operation group.
func (c *Client) DockableWindows() DockableWindows { return DockableWindows{c} }

// Set creates the window or replaces its title/content if it exists.
//
//	client.DockableWindows().Set(wire.DockableWindowSpec{
//	    ID: "sim.panel", Title: "Simulation", Dock: types.DockRight, Visible: true,
//	    Controls: []wire.PanelControlSpec{
//	        {Kind: types.PanelLabel, Text: "Mesh: 12k elements"},
//	        {Kind: types.PanelButton, Text: "Run", CommandID: "Sim.Run"},
//	    },
//	})
//
// mcp:tool dockable_windows_set
// mcp:summary Creates the window or replaces its title/content if it exists.
func (d DockableWindows) Set(w wire.DockableWindowSpec) (wire.OKResult, error) {
	return call[wire.OKResult](d.c, wire.MethodDockableWindowsSet, wire.SetDockableWindowArgs{Window: w})
}

// SetVisible shows or hides the window without touching its content.
//
// mcp:tool dockable_windows_set_visible
// mcp:summary Shows or hides the window without touching its content.
func (d DockableWindows) SetVisible(id string, visible bool) (wire.OKResult, error) {
	args := wire.SetDockableWindowVisibleArgs{ID: id, Visible: visible}
	return call[wire.OKResult](d.c, wire.MethodDockableWindowsSetVisible, args)
}

// SetValue drives one editable control of the window to a value, exactly as a user edit would: the
// host updates the stored control and notifies the owning add-in, which may react (e.g. switch a
// view and re-render). Value is the control's string form — the option text for a dropdown/combo,
// "true"/"false" for a checkbox, the number for a value editor/slider, the text for a text box.
//
// mcp:tool set_panel_value
// mcp:summary Set one editable control of an add-in dockable window to a value (as a user edit would), notifying the add-in.
func (d DockableWindows) SetValue(windowID, controlID, value string) (wire.OKResult, error) {
	args := wire.SetDockableWindowValueArgs{WindowId: windowID, ControlId: controlID, Value: value}
	return call[wire.OKResult](d.c, wire.MethodDockableWindowsSetValue, args)
}

// SetReferences replaces a referenceList control's rows exactly as an Add-from-selection would:
// the host updates the stored rows and notifies the owning add-in with a
// wire.PanelReferencesChangedEvent. Refs is the full new set.
//
// mcp:tool set_panel_references
// mcp:summary Replace a reference-list control's rows (as Add-from-selection would), notifying the add-in.
func (d DockableWindows) SetReferences(windowID, controlID string, refs []string) (wire.OKResult, error) {
	args := wire.SetDockableWindowReferencesArgs{WindowId: windowID, ControlId: controlID, Refs: refs}
	return call[wire.OKResult](d.c, wire.MethodDockableWindowsSetReferences, args)
}

// Delete removes the window entirely.
//
// mcp:tool dockable_windows_delete
// mcp:summary Removes the window entirely.
func (d DockableWindows) Delete(id string) (wire.OKResult, error) {
	return call[wire.OKResult](d.c, wire.MethodDockableWindowsDelete, wire.DeleteDockableWindowArgs{ID: id})
}

// List returns every add-in dockable window in creation order.
//
// mcp:tool dockable_windows_list
// mcp:summary Returns every add-in dockable window in creation order.
func (d DockableWindows) List() (wire.ListDockableWindowsResult, error) {
	return call[wire.ListDockableWindowsResult](d.c, wire.MethodDockableWindowsList, nil)
}

// PatchControls merges updated PanelControlSpec entries into an existing dockable window by
// Control.ID (including nested accordion/tab children), refreshing values, readouts, plots,
// validation messages, or visibility without resending the full window spec.
//
//	client.DockableWindows().PatchControls("sim.panel", []wire.PanelControlSpec{{ID: "mass", Value: "1.84", Unit: "kg"}})
//
// mcp:tool dockable_windows_patch_controls
// mcp:summary Patch specific controls inside an add-in dockable window by control id without replacing the whole window.
func (d DockableWindows) PatchControls(windowID string, controls []wire.PanelControlSpec) (wire.OKResult, error) {
	args := wire.PatchDockableWindowControlsArgs{WindowId: windowID, Controls: controls}
	return call[wire.OKResult](d.c, wire.MethodDockableWindowsPatchControls, args)
}

// AppendLog appends structured log lines to a PanelLogView console inside a dockable window
// (optionally clearing prior lines first) without rebuilding the control tree.
//
//	client.DockableWindows().AppendLog(wire.AppendDockableWindowLogArgs{WindowId: "sim.monitor", ControlId: "log", Lines: []wire.LogLineSpec{{Text: "Converged"}}})
//
// mcp:tool dockable_windows_append_log
// mcp:summary Append streaming log lines to a PanelLogView console inside an add-in dockable window.
func (d DockableWindows) AppendLog(args wire.AppendDockableWindowLogArgs) (wire.OKResult, error) {
	return call[wire.OKResult](d.c, wire.MethodDockableWindowsAppendLog, args)
}
