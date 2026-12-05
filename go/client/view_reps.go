// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// ViewReps is the Part Design View Representations operation group.
type ViewReps struct{ c *Client }

// ViewReps returns the Part Design View Representations operation group.
func (c *Client) ViewReps() ViewReps { return ViewReps{c} }

// List enumerates all Design View Representations in the active part.
//
// mcp:tool view_reps_list
// mcp:summary List all Design View Representations (id, name, active, hiddenBodyKeys, hiddenCollectionIds) in the active part.
func (v ViewReps) List() (wire.ViewRepsListResult, error) {
	return call[wire.ViewRepsListResult](v.c, wire.MethodViewRepsList, struct{}{})
}

// Create creates a new Design View Representation, optionally copying an existing one.
//
// mcp:tool view_reps_create
// mcp:summary Create a Part Design View Representation (optionally copying overrides from copyFromId).
func (v ViewReps) Create(args wire.ViewRepsCreateArgs) (wire.ViewRepResult, error) {
	return call[wire.ViewRepResult](v.c, wire.MethodViewRepsCreate, args)
}

// Activate activates a Design View Representation by ID.
//
// mcp:tool view_reps_activate
// mcp:summary Activate a Part Design View Representation by id, applying its body and collection visibility state.
func (v ViewReps) Activate(args wire.ViewRepsActivateArgs) (wire.ViewRepResult, error) {
	return call[wire.ViewRepResult](v.c, wire.MethodViewRepsActivate, args)
}

// SetVisibility shows or hides bodies and/or collections in a Design View Representation.
//
// mcp:tool view_reps_set_visibility
// mcp:summary Set visibility for bodyKeys and/or collectionIds within a Part Design View Representation.
func (v ViewReps) SetVisibility(args wire.ViewRepsSetVisibilityArgs) (wire.ViewRepResult, error) {
	return call[wire.ViewRepResult](v.c, wire.MethodViewRepsSetVisibility, args)
}
