// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// Locators is the operation group of the saved measurements of a document.
type Locators struct{ c *Client }

// Locators returns the operation group of the saved measurements of a document.
func (c *Client) Locators() Locators { return Locators{c} }

// List gives the locators with their present values.
//
// mcp:tool locators_list
// mcp:summary List the saved measurements (locators) of a document with their anchors, options, and present values.
func (l Locators) List(args wire.LocatorsListArgs) (wire.LocatorsResult, error) {
	return call[wire.LocatorsResult](l.c, wire.MethodLocatorsList, args)
}

// Add makes a locator on vertices, edges, faces, meshes, or work features.
//
// mcp:tool locators_add
// mcp:summary Add a saved measurement (kind such as "distance"|"radius"|"angle"|"gapCheck"|"surfaceContinuity"|"curveDeviation"; anchors such as "vertex:<key>", "edge:<key>@0.5", "face:<key>").
func (l Locators) Add(args wire.LocatorsAddArgs) (wire.LocatorResult, error) {
	return call[wire.LocatorResult](l.c, wire.MethodLocatorsAdd, args)
}

// Edit changes the name, the anchors, the options, the visibility, or the places of the labels of a locator.
//
// mcp:tool locators_edit
// mcp:summary Change a locator (name, anchors, options, visible, labelOffsets in cm); absent fields keep their value.
func (l Locators) Edit(args wire.LocatorsEditArgs) (wire.LocatorResult, error) {
	return call[wire.LocatorResult](l.c, wire.MethodLocatorsEdit, args)
}

// Delete removes locators by id, or all of them.
//
// mcp:tool locators_delete
// mcp:summary Delete locators by ids, or all of them with all=true.
func (l Locators) Delete(args wire.LocatorsDeleteArgs) (wire.LocatorsDeleteResult, error) {
	return call[wire.LocatorsDeleteResult](l.c, wire.MethodLocatorsDelete, args)
}
