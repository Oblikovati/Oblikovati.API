// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// The analysis operation group (M18-F01 #423): engineering analysis on the model — mass properties
// of the active part.

// Analysis is the analysis operation group.
type Analysis struct{ c *Client }

// Analysis returns the analysis operation group.
func (c *Client) Analysis() Analysis { return Analysis{c} }

// MassProperties computes the active part's mass properties (volume, surface area, centre of mass,
// mass) for the given material density.
//
// mcp:tool analysis_mass_properties
// mcp:summary Compute the active part's mass properties over all its solid bodies — volume (mm³), surface area (mm²), centre of mass (mm), mass (g), and mass moment of inertia about the centroid (g·mm²) with principal moments/axes. densityGCm3 overrides the material density (0 ⇒ the assigned material's, else 1.0); accuracy is low|medium|high.
func (a Analysis) MassProperties(args wire.MassPropertiesArgs) (wire.MassPropertiesResult, error) {
	return call[wire.MassPropertiesResult](a.c, wire.MethodAnalysisMassProperties, args)
}

// ModelHealth aggregates the active part's feature health — the overall status, the sick count, and
// every feature that is not OK.
//
// mcp:tool analysis_model_health
// mcp:summary Aggregate the active part's model health: the overall (worst) status across its features, the count of sick features, and every feature that is not "ok" (with its status and reason) so they can be listed for repair.
func (a Analysis) ModelHealth(args wire.ModelHealthArgs) (wire.ModelHealthResult, error) {
	return call[wire.ModelHealthResult](a.c, wire.MethodAnalysisModelHealth, args)
}

// Measure reports a geometric quantity of one or two of the active part's entities.
//
// mcp:tool analysis_measure
// mcp:summary Measure an entity of the active part's body (bodyIndex) by reference key: type "length" (edge keyA), "area" (face keyA), "distance" (between vertices keyA and keyB), "minDistance" (closest approach between two entities keyA and keyB, each a vertex/edge/face), "angle" (between two entities keyA and keyB, an edge direction or planar-face normal; or with keyC, the angle at apex vertex keyB between vertices keyA and keyC), or "loopLength" (the perimeter of face keyA). Returns the value with its explicit unit ("mm", "mm²", or "deg"; note low-level geometry tools use cm).
func (a Analysis) Measure(args wire.MeasureArgs) (wire.MeasureResult, error) {
	return call[wire.MeasureResult](a.c, wire.MethodAnalysisMeasure, args)
}

// Continuity evaluates G0/G1/G2/G3 geometric continuity between two surface edges
// or two curve endpoints on any analytic or NURBS B-Rep body. Position gaps and
// coordinates are in database units (cm); angles are in degrees.
//
// mcp:tool analysis_continuity
// mcp:summary Evaluate G0/G1/G2/G3 continuity between surface-edge pairs or curve-curve endpoints (by bodyKey/bodyIndex + edgeKey/faceKey + optional endpoint). Position gaps and points are in cm; supports explicit curvatureNormalization ("max"|"sum"|"relative") and tolerances.
func (a Analysis) Continuity(args wire.AnalysisContinuityArgs) (wire.AnalysisContinuityResult, error) {
	return call[wire.AnalysisContinuityResult](a.c, wire.MethodAnalysisContinuity, args)
}

// CheckModel finds surfaces and curves that break a rule of data quality, such as short edges, multiple knots, or duplicates.
//
// mcp:tool analysis_check_model
// mcp:summary Check the data quality of surfaces and curves (short edges, tiny spans, multiple knots, tangent breaks, degree, spans, duplicates, boundaries) and give each finding with its value, limit, and place.
func (a Analysis) CheckModel(args wire.ModelCheckArgs) (wire.ModelCheckResult, error) {
	return call[wire.ModelCheckResult](a.c, wire.MethodAnalysisCheckModel, args)
}

// Contact finds the places of surfaces that a sphere can touch and whose radius is too small.
//
// mcp:tool analysis_contact
// mcp:summary Find where a sphere (sphereRadius) can touch surfaces and where the edge radius there is less than radius; gives the areas in cm2 and the worst place.
func (a Analysis) Contact(args wire.ContactAnalysisArgs) (wire.ContactAnalysisResult, error) {
	return call[wire.ContactAnalysisResult](a.c, wire.MethodAnalysisContact, args)
}
