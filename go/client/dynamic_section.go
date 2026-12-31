// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// DynamicSection is the operation group of the live section curves of surfaces.
type DynamicSection struct{ c *Client }

// DynamicSection returns the dynamic section operation group.
func (c *Client) DynamicSection() DynamicSection { return DynamicSection{c} }

// Set starts or replaces the dynamic section of a part.
//
// mcp:tool dynamic_section_set
// mcp:summary Show live section curves of surfaces at parallel planes with a curvature comb (surfaces, planeRef or origin/normal, planeCount, stepSize, curvatureScale, curvatureSamples, visualClip).
func (s DynamicSection) Set(args wire.DynamicSectionSetArgs) (wire.DynamicSectionState, error) {
	return call[wire.DynamicSectionState](s.c, wire.MethodDynamicSectionSet, args)
}

// Get reads the dynamic section of a part; Active is false when there is none.
//
// mcp:tool dynamic_section_get
// mcp:summary Read the dynamic section of a part with the length and the largest curvature of each curve.
func (s DynamicSection) Get(args wire.DynamicSectionArgs) (wire.DynamicSectionState, error) {
	return call[wire.DynamicSectionState](s.c, wire.MethodDynamicSectionGet, args)
}

// Clear removes the dynamic section of a part.
//
// mcp:tool dynamic_section_clear
// mcp:summary Remove the dynamic section of a part.
func (s DynamicSection) Clear(args wire.DynamicSectionArgs) (wire.DynamicSectionState, error) {
	return call[wire.DynamicSectionState](s.c, wire.MethodDynamicSectionClear, args)
}
