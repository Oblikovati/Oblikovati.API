// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// Collections is the Model Browser Collections / Layers operation group.
type Collections struct{ c *Client }

// Collections returns the Model Browser collections operation group.
func (c *Client) Collections() Collections { return Collections{c} }

// List enumerates all Model Browser collections/layers in the active part.
//
// mcp:tool collections_list
// mcp:summary List all Model Browser body collections/layers (visibility, swatch color, referenceLock, assigned bodyKeys) in the active part.
func (c Collections) List() (wire.CollectionsListResult, error) {
	return call[wire.CollectionsListResult](c.c, wire.MethodCollectionsList, struct{}{})
}

// Create creates a new Model Browser collection/layer.
//
// mcp:tool collections_create
// mcp:summary Create a Model Browser body collection/layer with optional visibility, swatch color, referenceLock, and initial bodyKeys.
func (c Collections) Create(args wire.CollectionsCreateArgs) (wire.CollectionResult, error) {
	return call[wire.CollectionResult](c.c, wire.MethodCollectionsCreate, args)
}

// Rename changes a collection/layer's display name while preserving its id.
//
// mcp:tool collections_rename
// mcp:summary Rename a Model Browser body collection/layer by id.
func (c Collections) Rename(args wire.CollectionsRenameArgs) (wire.CollectionResult, error) {
	return call[wire.CollectionResult](c.c, wire.MethodCollectionsRename, args)
}

// Delete removes a collection/layer without deleting its member bodies.
//
// mcp:tool collections_delete
// mcp:summary Delete a Model Browser body collection/layer by id (member bodies remain in the part).
func (c Collections) Delete(args wire.CollectionsDeleteArgs) (wire.CollectionsDeleteResult, error) {
	return call[wire.CollectionsDeleteResult](c.c, wire.MethodCollectionsDelete, args)
}

// AssignBodies sets, adds, or removes body keys in a collection/layer.
//
// mcp:tool collections_assign_bodies
// mcp:summary Assign, add, or remove persistent bodyKeys in a Model Browser collection/layer (mode: "replace"|"add"|"remove").
func (c Collections) AssignBodies(args wire.CollectionsAssignBodiesArgs) (wire.CollectionResult, error) {
	return call[wire.CollectionResult](c.c, wire.MethodCollectionsAssignBodies, args)
}

// SetProperties updates a collection/layer's visibility, swatch color, or referenceLock.
//
// mcp:tool collections_set_properties
// mcp:summary Update visible, swatch color, and/or referenceLock on a Model Browser body collection/layer.
func (c Collections) SetProperties(args wire.CollectionsSetPropertiesArgs) (wire.CollectionResult, error) {
	return call[wire.CollectionResult](c.c, wire.MethodCollectionsSetProperties, args)
}
