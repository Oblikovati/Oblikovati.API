// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// Inspect is the non-modal viewport diagnostic shading and deviation inspection
// operation group.
type Inspect struct{ c *Client }

// Inspect returns the inspection operation group.
func (c *Client) Inspect() Inspect { return Inspect{c} }

// SetDiagnosticShading toggles non-modal viewport diagnostic shading (zebra,
// isophotes, curvature, draft, or off) on analytic and NURBS geometry.
//
// mcp:tool inspect_set_diagnostic_shading
// mcp:summary Toggle non-modal viewport diagnostic shading ("off"|"zebra"|"isophotes"|"gaussianCurvature"|"meanCurvature"|"minRadius"|"draft") scoped optionally by bodyKeys/faceKeys.
func (i Inspect) SetDiagnosticShading(args wire.DiagnosticShadingArgs) (wire.DiagnosticShadingResult, error) {
	return call[wire.DiagnosticShadingResult](i.c, wire.MethodInspectSetDiagnosticShading, args)
}

// DeviationMap computes surface-to-surface or face-to-face deviation statistics
// and optional viewport overlay samples (all coordinates and distances in cm).
//
// mcp:tool inspect_deviation_map
// mcp:summary Compute deviation statistics (max, mean, RMS) and optional overlay samples in cm between source and target bodies/faces.
func (i Inspect) DeviationMap(args wire.DeviationMapArgs) (wire.DeviationMapResult, error) {
	return call[wire.DeviationMapResult](i.c, wire.MethodInspectDeviationMap, args)
}
