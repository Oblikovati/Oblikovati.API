// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// Symmetry is the Work-Plane-bound Symmetric Modeling operation group.
type Symmetry struct{ c *Client }

// Symmetry returns the symmetric modeling operation group.
func (c *Client) Symmetry() Symmetry { return Symmetry{c} }

// Set configures live Work-Plane-bound symmetric modeling for the active part.
//
// mcp:tool symmetry_set
// mcp:summary Configure live Work-Plane-bound symmetric modeling (workPlaneRef, targetBodyKeys or collectionId, centerlineContinuity "none"|"g1"|"g2", showZebra).
func (s Symmetry) Set(args wire.SymmetrySetArgs) (wire.SymmetryState, error) {
	return call[wire.SymmetryState](s.c, wire.MethodSymmetrySet, args)
}

// Get reads the active part's symmetric modeling configuration.
//
// mcp:tool symmetry_get
// mcp:summary Read the active part's Work-Plane-bound symmetric modeling configuration.
func (s Symmetry) Get(args wire.SymmetryGetArgs) (wire.SymmetryState, error) {
	return call[wire.SymmetryState](s.c, wire.MethodSymmetryGet, args)
}

// Realize commits an undoable associative Mirror (and optional Stitch) feature
// for the configured symmetric modeling bodies or collection.
//
// mcp:tool symmetry_realize
// mcp:summary Commit an undoable associative Mirror (and optional Stitch with ScalarParameter stitchTolerance) feature from Work-Plane-bound symmetric modeling.
func (s Symmetry) Realize(args wire.SymmetryRealizeArgs) (wire.SymmetryRealizeResult, error) {
	return call[wire.SymmetryRealizeResult](s.c, wire.MethodSymmetryRealize, args)
}
