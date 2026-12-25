// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// The edit-in-place operations (Oblikovati/Oblikovati#4438) extend the Assembly group: edit a
// component in its assembly, and return to the assembly around it. Each one returns the levels from
// the top assembly to the component that is edited after the call.

// EditInPlace edits the component at the end of a path of occurrence ids, from the active assembly
// down, e.g. EditInPlace(armID) or, for a component of that subassembly, EditInPlace(armID, pinID).
//
// mcp:tool edit_component_in_place
// mcp:summary Edit a component in its assembly: path is the occurrence id at each level, from the active assembly down to the component. The component becomes the active document and the other components stay visible. Returns the levels from the top assembly to the edited component.
func (a Assembly) EditInPlace(path ...uint64) (wire.InPlaceEditState, error) {
	return call[wire.InPlaceEditState](a.c, wire.MethodAssemblyEditInPlace, wire.EditInPlaceArgs{Path: path})
}

// ReturnToParent goes from the component that is edited in place to the assembly that contains it,
// e.g. ReturnToParent().
//
// mcp:tool return_to_parent_assembly
// mcp:summary Go from the component that is edited in place to the assembly that contains it. Refused when no component is edited in place. Returns the remaining levels.
func (a Assembly) ReturnToParent() (wire.InPlaceEditState, error) {
	return call[wire.InPlaceEditState](a.c, wire.MethodAssemblyReturnToParent, struct{}{})
}

// ReturnToTop goes from a component that is edited in place two or more levels down to the assembly
// where the edit started, e.g. ReturnToTop().
//
// mcp:tool return_to_top_assembly
// mcp:summary Go from a component that is edited in place two or more levels down to the assembly where the edit started; use return_to_parent_assembly for one level. Returns the remaining levels (none).
func (a Assembly) ReturnToTop() (wire.InPlaceEditState, error) {
	return call[wire.InPlaceEditState](a.c, wire.MethodAssemblyReturnToTop, struct{}{})
}

// InPlaceState returns the levels of the current edit in place, e.g. InPlaceState(). It has no levels
// when the active document is not edited in place.
//
// mcp:tool get_in_place_edit_state
// mcp:summary Read the current edit in place: the levels (assembly, occurrence, name, document) from the top assembly to the edited component; empty when the active document is not edited in place.
func (a Assembly) InPlaceState() (wire.InPlaceEditState, error) {
	return call[wire.InPlaceEditState](a.c, wire.MethodAssemblyInPlaceState, struct{}{})
}
