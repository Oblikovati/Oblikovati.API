// SPDX-License-Identifier: Apache-2.0

package wire

// Part Design View Representation shorthand DTOs (Unified UX).
// Controls named visibility states across bodies and Browser Collections/Layers
// inside a Part document.

const (
	// MethodViewRepsList enumerates the active part's Design View Representations.
	MethodViewRepsList = "viewReps.list"
	// MethodViewRepsCreate creates a new Design View Representation.
	MethodViewRepsCreate = "viewReps.create"
	// MethodViewRepsActivate activates a Design View Representation by ID.
	MethodViewRepsActivate = "viewReps.activate"
	// MethodViewRepsSetVisibility sets body and/or collection visibility inside a view rep.
	MethodViewRepsSetVisibility = "viewReps.setVisibility"
)

// ViewRepInfo summarizes one Part Design View Representation.
type ViewRepInfo struct {
	ID                  uint64   `json:"id"`
	Name                string   `json:"name"`
	Active              bool     `json:"active"`
	BuiltIn             bool     `json:"builtIn,omitempty"`
	HiddenBodyKeys      []string `json:"hiddenBodyKeys,omitempty"`
	HiddenCollectionIDs []string `json:"hiddenCollectionIds,omitempty"`
}

// ViewRepsListResult is the response of [MethodViewRepsList].
type ViewRepsListResult struct {
	ViewReps []ViewRepInfo `json:"viewReps,omitempty"`
}

// ViewRepResult is the response of [MethodViewRepsCreate], [MethodViewRepsActivate],
// and [MethodViewRepsSetVisibility].
type ViewRepResult struct {
	ViewRep ViewRepInfo `json:"viewRep"`
}

// ViewRepsCreateArgs is the request of [MethodViewRepsCreate]. CopyFromID
// optionally copies visibility overrides from an existing view representation.
type ViewRepsCreateArgs struct {
	Name       string `json:"name"`
	CopyFromID uint64 `json:"copyFromId,omitempty"`
}

// ViewRepsActivateArgs is the request of [MethodViewRepsActivate].
type ViewRepsActivateArgs struct {
	ID uint64 `json:"id"`
}

// ViewRepsSetVisibilityArgs is the request of [MethodViewRepsSetVisibility]:
// show or hide the named BodyKeys and/or CollectionIDs within view rep ID.
type ViewRepsSetVisibilityArgs struct {
	ID            uint64   `json:"id"`
	BodyKeys      []string `json:"bodyKeys,omitempty"`
	CollectionIDs []string `json:"collectionIds,omitempty"`
	Visible       bool     `json:"visible"`
}
