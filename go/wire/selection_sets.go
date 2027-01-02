// SPDX-License-Identifier: Apache-2.0

package wire

// A selection set is a name with a list of bodies, which the document saves. A body of an
// exclusive set is in no other exclusive set: a change of an exclusive set takes its bodies from
// the others. Each change is one undo step.

const (
	// MethodSelectionSetsList lists the selection sets of the active part.
	MethodSelectionSetsList = "selectionSets.list"
	// MethodSelectionSetsCreate makes a selection set.
	MethodSelectionSetsCreate = "selectionSets.create"
	// MethodSelectionSetsSetMembers replaces the bodies of a selection set.
	MethodSelectionSetsSetMembers = "selectionSets.setMembers"
	// MethodSelectionSetsSetExclusive makes a selection set exclusive or not.
	MethodSelectionSetsSetExclusive = "selectionSets.setExclusive"
	// MethodSelectionSetsDuplicate copies a selection set; the copy is not exclusive.
	MethodSelectionSetsDuplicate = "selectionSets.duplicate"
	// MethodSelectionSetsDelete removes a selection set; the bodies stay.
	MethodSelectionSetsDelete = "selectionSets.delete"
	// MethodSelectionSetsSelect picks the bodies of a selection set; the document does not change.
	MethodSelectionSetsSelect = "selectionSets.select"
)

// SelectionSet is one set. Name is unique in the document, and Members are body keys in the
// sequence of the picks.
type SelectionSet struct {
	Name      string   `json:"name"`
	Exclusive bool     `json:"exclusive"`
	Members   []string `json:"members"`
}

// SelectionSetsResult is the response of [MethodSelectionSetsList].
type SelectionSetsResult struct {
	Sets []SelectionSet `json:"sets"`
}

// SelectionSetResult is the response of the methods that change one set.
type SelectionSetResult struct {
	Set SelectionSet `json:"set"`
}

// SelectionSetsCreateArgs is the request of [MethodSelectionSetsCreate]. An empty Name gets the
// first free "set#N". Members is not empty.
type SelectionSetsCreateArgs struct {
	Name      string   `json:"name,omitempty"`
	Members   []string `json:"members"`
	Exclusive bool     `json:"exclusive,omitempty"`
}

// SelectionSetsSetMembersArgs is the request of [MethodSelectionSetsSetMembers]. Members is not
// empty.
type SelectionSetsSetMembersArgs struct {
	Name    string   `json:"name"`
	Members []string `json:"members"`
}

// SelectionSetsSetExclusiveArgs is the request of [MethodSelectionSetsSetExclusive].
type SelectionSetsSetExclusiveArgs struct {
	Name      string `json:"name"`
	Exclusive bool   `json:"exclusive"`
}

// SelectionSetNameArgs is the request of [MethodSelectionSetsDuplicate],
// [MethodSelectionSetsDelete], and [MethodSelectionSetsSelect].
type SelectionSetNameArgs struct {
	Name string `json:"name"`
}

// SelectionSetsSelectResult is the response of [MethodSelectionSetsSelect]. Count is the number
// of picked bodies.
type SelectionSetsSelectResult struct {
	Count int `json:"count"`
}
