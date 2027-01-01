// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// SelectionSets is the operation group of the saved selection sets.
type SelectionSets struct{ c *Client }

// SelectionSets returns the operation group of the saved selection sets.
func (c *Client) SelectionSets() SelectionSets { return SelectionSets{c} }

// List gives the selection sets of the active part.
//
// mcp:tool selection_sets_list
// mcp:summary List the saved selection sets (name, exclusive, member body keys).
func (s SelectionSets) List() (wire.SelectionSetsResult, error) {
	return call[wire.SelectionSetsResult](s.c, wire.MethodSelectionSetsList, struct{}{})
}

// Create makes a selection set from bodies.
//
// mcp:tool selection_sets_create
// mcp:summary Make a saved selection set from body keys (members), optionally exclusive.
func (s SelectionSets) Create(args wire.SelectionSetsCreateArgs) (wire.SelectionSetResult, error) {
	return call[wire.SelectionSetResult](s.c, wire.MethodSelectionSetsCreate, args)
}

// SetMembers replaces the bodies of a selection set.
//
// mcp:tool selection_sets_set_members
// mcp:summary Replace the member body keys of a saved selection set.
func (s SelectionSets) SetMembers(args wire.SelectionSetsSetMembersArgs) (wire.SelectionSetResult, error) {
	return call[wire.SelectionSetResult](s.c, wire.MethodSelectionSetsSetMembers, args)
}

// SetExclusive makes a selection set exclusive or not.
//
// mcp:tool selection_sets_set_exclusive
// mcp:summary Make a saved selection set exclusive: its bodies leave the other exclusive sets.
func (s SelectionSets) SetExclusive(args wire.SelectionSetsSetExclusiveArgs) (wire.SelectionSetResult, error) {
	return call[wire.SelectionSetResult](s.c, wire.MethodSelectionSetsSetExclusive, args)
}

// Duplicate copies a selection set and gives the copy.
//
// mcp:tool selection_sets_duplicate
// mcp:summary Copy a saved selection set; the copy gets a free name and is not exclusive.
func (s SelectionSets) Duplicate(args wire.SelectionSetNameArgs) (wire.SelectionSetResult, error) {
	return call[wire.SelectionSetResult](s.c, wire.MethodSelectionSetsDuplicate, args)
}

// Delete removes a selection set; the bodies stay.
//
// mcp:tool selection_sets_delete
// mcp:summary Delete a saved selection set by name; the bodies stay.
func (s SelectionSets) Delete(args wire.SelectionSetNameArgs) (wire.OKResult, error) {
	return call[wire.OKResult](s.c, wire.MethodSelectionSetsDelete, args)
}

// Select picks the bodies of a selection set.
//
// mcp:tool selection_sets_select
// mcp:summary Select the bodies of a saved selection set in the application.
func (s SelectionSets) Select(args wire.SelectionSetNameArgs) (wire.SelectionSetsSelectResult, error) {
	return call[wire.SelectionSetsSelectResult](s.c, wire.MethodSelectionSetsSelect, args)
}
