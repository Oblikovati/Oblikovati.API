// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/wire"
)

func TestCollectionFolderCalls(t *testing.T) {
	assertCalls(t, []callCase{
		{
			wire.MethodCollectionFoldersList, `{}`, `{"folders":[{"id":"f1","name":"Body","members":["l1","f2"]}]}`,
			func(c *Client) (any, error) { return c.CollectionFolders().List() },
		},
		{
			wire.MethodCollectionFoldersCreate, `{"name":"Body","members":["l1","f2"]}`, `{"folder":{"id":"f1","name":"Body","members":["l1","f2"]}}`,
			func(c *Client) (any, error) {
				return c.CollectionFolders().Create(wire.CollectionFoldersCreateArgs{Name: "Body", Members: []string{"l1", "f2"}})
			},
		},
		{
			wire.MethodCollectionFoldersSetProperties, `{"id":"f1","clearColor":true}`, `{"folder":{"id":"f1","name":"Body","members":["l1","f2"]}}`,
			func(c *Client) (any, error) {
				return c.CollectionFolders().SetProperties(wire.CollectionFoldersSetPropertiesArgs{ID: "f1", ClearColor: true})
			},
		},
		{
			wire.MethodCollectionFoldersMove, `{"ids":["l1"],"folder":"f1"}`, `{"folders":[{"id":"f1","name":"Body","members":["l1","f2"]}]}`,
			func(c *Client) (any, error) {
				return c.CollectionFolders().Move(wire.CollectionFoldersMoveArgs{IDs: []string{"l1"}, Folder: "f1"})
			},
		},
		{
			wire.MethodCollectionFoldersDelete, `{"id":"f1"}`, `{"ok":true}`,
			func(c *Client) (any, error) {
				return c.CollectionFolders().Delete(wire.CollectionFoldersDeleteArgs{ID: "f1"})
			},
		},
		{
			wire.MethodCollectionsSetProperties, `{"id":"l1","clearColor":true}`, `{"collection":{"id":"l1","name":"L","visible":true,"referenceLock":false,"appearanceId":"steel"}}`,
			func(c *Client) (any, error) {
				return c.Collections().SetProperties(wire.CollectionsSetPropertiesArgs{ID: "l1", ClearColor: true})
			},
		},
	})
}

func TestSelectionSetCalls(t *testing.T) {
	assertCalls(t, []callCase{
		{
			wire.MethodSelectionSetsList, `{}`, `{"sets":[{"name":"set#1","exclusive":true,"members":["b"]}]}`,
			func(c *Client) (any, error) { return c.SelectionSets().List() },
		},
		{
			wire.MethodSelectionSetsCreate, `{"members":["b"],"exclusive":true}`, `{"set":{"name":"set#1","exclusive":true,"members":["b"]}}`,
			func(c *Client) (any, error) {
				return c.SelectionSets().Create(wire.SelectionSetsCreateArgs{Members: []string{"b"}, Exclusive: true})
			},
		},
		{
			wire.MethodSelectionSetsSetMembers, `{"name":"a","members":["b"]}`, `{"set":{"name":"set#1","exclusive":true,"members":["b"]}}`,
			func(c *Client) (any, error) {
				return c.SelectionSets().SetMembers(wire.SelectionSetsSetMembersArgs{Name: "a", Members: []string{"b"}})
			},
		},
		{
			wire.MethodSelectionSetsSetExclusive, `{"name":"a","exclusive":false}`, `{"set":{"name":"set#1","exclusive":true,"members":["b"]}}`,
			func(c *Client) (any, error) {
				return c.SelectionSets().SetExclusive(wire.SelectionSetsSetExclusiveArgs{Name: "a"})
			},
		},
		{
			wire.MethodSelectionSetsDuplicate, `{"name":"a"}`, `{"set":{"name":"set#1","exclusive":true,"members":["b"]}}`,
			func(c *Client) (any, error) { return c.SelectionSets().Duplicate(wire.SelectionSetNameArgs{Name: "a"}) },
		},
		{
			wire.MethodSelectionSetsDelete, `{"name":"a"}`, `{"ok":true}`,
			func(c *Client) (any, error) { return c.SelectionSets().Delete(wire.SelectionSetNameArgs{Name: "a"}) },
		},
		{
			wire.MethodSelectionSetsSelect, `{"name":"a"}`, `{"count":3}`,
			func(c *Client) (any, error) { return c.SelectionSets().Select(wire.SelectionSetNameArgs{Name: "a"}) },
		},
	})
}
