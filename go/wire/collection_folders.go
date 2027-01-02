// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/types"

// Folders group body collections in the Model Browser. A collection or a folder is in one folder
// at most. Each call is one undo step. A folder has no visibility of its own: it follows from the
// collections in it.

const (
	// MethodCollectionFoldersList lists the folders of body collections.
	MethodCollectionFoldersList = "collectionFolders.list"
	// MethodCollectionFoldersCreate makes a folder at the place of its first member.
	MethodCollectionFoldersCreate = "collectionFolders.create"
	// MethodCollectionFoldersSetProperties changes the name or the color of a folder.
	MethodCollectionFoldersSetProperties = "collectionFolders.setProperties"
	// MethodCollectionFoldersMove puts collections and folders into a folder.
	MethodCollectionFoldersMove = "collectionFolders.move"
	// MethodCollectionFoldersDelete removes a folder; its members go to its place.
	MethodCollectionFoldersDelete = "collectionFolders.delete"
)

// CollectionFolder is one folder. ID stays when the name changes. Members are the ids of
// collections and folders in the sequence of the browser.
type CollectionFolder struct {
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Color   *types.Color `json:"color,omitempty"`
	Members []string     `json:"members"`
}

// CollectionFoldersResult is the response of the methods that give all folders.
type CollectionFoldersResult struct {
	Folders []CollectionFolder `json:"folders"`
}

// CollectionFolderResult is the response of the methods that change one folder.
type CollectionFolderResult struct {
	Folder CollectionFolder `json:"folder"`
}

// CollectionFoldersCreateArgs is the request of [MethodCollectionFoldersCreate]. Name is not
// empty, and no folder has it.
type CollectionFoldersCreateArgs struct {
	Name    string   `json:"name"`
	Members []string `json:"members,omitempty"`
}

// CollectionFoldersSetPropertiesArgs is the request of [MethodCollectionFoldersSetProperties]. An
// absent field keeps its value. ClearColor is refused together with Color.
type CollectionFoldersSetPropertiesArgs struct {
	ID         string       `json:"id"`
	Name       *string      `json:"name,omitempty"`
	Color      *types.Color `json:"color,omitempty"`
	ClearColor bool         `json:"clearColor,omitempty"`
}

// CollectionFoldersMoveArgs is the request of [MethodCollectionFoldersMove]. An empty Folder is
// the top level. A folder cannot go into itself or into one of its members.
type CollectionFoldersMoveArgs struct {
	IDs    []string `json:"ids"`
	Folder string   `json:"folder,omitempty"`
}

// CollectionFoldersDeleteArgs is the request of [MethodCollectionFoldersDelete].
type CollectionFoldersDeleteArgs struct {
	ID string `json:"id"`
}
