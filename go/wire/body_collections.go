// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/types"

// Model Browser Collections / Layers DTOs (Unified UX).
// Collections organize part bodies (solids, surfaces, wires) with visibility,
// color swatches, and Reference/Template lock (visible wireframe/translucent,
// non-pickable), mapped 1:1 on .wire / .igs / .stp exchange and paired with
// Design View Representations.

const (
	// MethodCollectionsList lists all Model Browser body collections in the active part.
	MethodCollectionsList = "collections.list"
	// MethodCollectionsCreate creates a new body collection/layer in the active part.
	MethodCollectionsCreate = "collections.create"
	// MethodCollectionsRename renames an existing body collection/layer.
	MethodCollectionsRename = "collections.rename"
	// MethodCollectionsDelete deletes a body collection/layer (bodies remain in the part).
	MethodCollectionsDelete = "collections.delete"
	// MethodCollectionsAssignBodies assigns, adds, or removes body keys in a collection.
	MethodCollectionsAssignBodies = "collections.assignBodies"
	// MethodCollectionsSetProperties updates visibility, swatch color, or reference lock.
	MethodCollectionsSetProperties = "collections.setProperties"
)

// BodyCollectionInfo describes one Model Browser Collection / Layer.
//
// AppearanceID is the appearance that the bodies of the collection use when they have none; set
// it with [AssignAppearanceArgs] and the scope "collection".
type BodyCollectionInfo struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Visible       bool         `json:"visible"`
	Color         *types.Color `json:"color,omitempty"`
	ReferenceLock bool         `json:"referenceLock"`
	BodyKeys      []string     `json:"bodyKeys,omitempty"`

	AppearanceID string `json:"appearanceId,omitempty"`
}

// CollectionsListResult is the response of [MethodCollectionsList].
type CollectionsListResult struct {
	Collections []BodyCollectionInfo `json:"collections,omitempty"`
}

// CollectionResult is the single-collection response of create/rename/assignBodies/setProperties.
type CollectionResult struct {
	Collection BodyCollectionInfo `json:"collection"`
}

// CollectionsCreateArgs is the request of [MethodCollectionsCreate]. Visible
// defaults to true when nil.
type CollectionsCreateArgs struct {
	Name          string       `json:"name"`
	Visible       *bool        `json:"visible,omitempty"`
	Color         *types.Color `json:"color,omitempty"`
	ReferenceLock bool         `json:"referenceLock,omitempty"`
	BodyKeys      []string     `json:"bodyKeys,omitempty"`
}

// CollectionsRenameArgs is the request of [MethodCollectionsRename].
type CollectionsRenameArgs struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CollectionsDeleteArgs is the request of [MethodCollectionsDelete].
type CollectionsDeleteArgs struct {
	ID string `json:"id"`
}

// CollectionsDeleteResult is the response of [MethodCollectionsDelete].
type CollectionsDeleteResult struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

// CollectionsAssignBodiesArgs is the request of [MethodCollectionsAssignBodies].
// Mode is "replace" (default), "add", or "remove".
type CollectionsAssignBodiesArgs struct {
	ID       string   `json:"id"`
	BodyKeys []string `json:"bodyKeys"`
	Mode     string   `json:"mode,omitempty"`
}

// CollectionsSetPropertiesArgs is the request of [MethodCollectionsSetProperties].
// Omitted pointer fields preserve their existing values.
//
// ClearColor removes the color; it is refused together with Color.
type CollectionsSetPropertiesArgs struct {
	ID            string       `json:"id"`
	Visible       *bool        `json:"visible,omitempty"`
	Color         *types.Color `json:"color,omitempty"`
	ReferenceLock *bool        `json:"referenceLock,omitempty"`

	ClearColor bool `json:"clearColor,omitempty"`
}
