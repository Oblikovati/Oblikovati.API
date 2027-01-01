// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// CollectionFolders is the operation group of the folders of body collections.
type CollectionFolders struct{ c *Client }

// CollectionFolders returns the operation group of the folders of body collections.
func (c *Client) CollectionFolders() CollectionFolders { return CollectionFolders{c} }

// List gives the folders of body collections.
//
// mcp:tool collection_folders_list
// mcp:summary List the folders of body collections (id, name, color, members).
func (c CollectionFolders) List() (wire.CollectionFoldersResult, error) {
	return call[wire.CollectionFoldersResult](c.c, wire.MethodCollectionFoldersList, struct{}{})
}

// Create makes a folder for collections and other folders.
//
// mcp:tool collection_folders_create
// mcp:summary Make a folder of body collections (name, members = ids of collections or folders).
func (c CollectionFolders) Create(args wire.CollectionFoldersCreateArgs) (wire.CollectionFolderResult, error) {
	return call[wire.CollectionFolderResult](c.c, wire.MethodCollectionFoldersCreate, args)
}

// SetProperties changes the name or the color of a folder.
//
// mcp:tool collection_folders_set_properties
// mcp:summary Change the name or the color of a folder of body collections; clearColor removes the color.
func (c CollectionFolders) SetProperties(args wire.CollectionFoldersSetPropertiesArgs) (wire.CollectionFolderResult, error) {
	return call[wire.CollectionFolderResult](c.c, wire.MethodCollectionFoldersSetProperties, args)
}

// Move puts collections and folders into a folder, or to the top level.
//
// mcp:tool collection_folders_move
// mcp:summary Move collections and folders (ids) into a folder; an empty folder is the top level.
func (c CollectionFolders) Move(args wire.CollectionFoldersMoveArgs) (wire.CollectionFoldersResult, error) {
	return call[wire.CollectionFoldersResult](c.c, wire.MethodCollectionFoldersMove, args)
}

// Delete removes a folder; its members go to its place.
//
// mcp:tool collection_folders_delete
// mcp:summary Delete a folder of body collections; its members stay and go to its place.
func (c CollectionFolders) Delete(args wire.CollectionFoldersDeleteArgs) (wire.OKResult, error) {
	return call[wire.OKResult](c.c, wire.MethodCollectionFoldersDelete, args)
}
