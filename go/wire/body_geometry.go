// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/types"

// Exact B-Rep & NURBS geometry read-back DTOs (ADR-0044, G1).
// All geometry coordinates, control points, radii, and tolerances are in
// database units (cm). Reuses the canonical types.BrepCurveDef,
// types.BrepSurfaceDef, types.BrepLoopDef, and types.BrepBodyDefinition shapes
// so read-back round-trips directly into brep.createFromDefinition and
// nonParametricBaseFeature.

const (
	// MethodBodyEdgeGeometry reads the exact analytic or NURBS curve definition
	// of one B-Rep edge (in cm).
	MethodBodyEdgeGeometry = "body.edgeGeometry"
	// MethodBodyFaceGeometry reads the exact analytic or NURBS surface definition
	// and trim loops of one B-Rep face (in cm).
	MethodBodyFaceGeometry = "body.faceGeometry"
	// MethodBrepToDefinition exports an entire body as a round-trippable
	// types.BrepBodyDefinition (in cm), the inverse of brep.createFromDefinition.
	MethodBrepToDefinition = "brep.toDefinition"
)

// BodyEdgeGeometryArgs is the request of [MethodBodyEdgeGeometry]: read exact
// curve geometry for EdgeKey on the body addressed by BodyKey (preferred when
// non-empty) or BodyIndex. When AsNurbs is true, analytic curves (line, arc,
// circle) are losslessly promoted to rational NURBS (kind "bspline").
type BodyEdgeGeometryArgs struct {
	BodyIndex int    `json:"bodyIndex,omitempty"`
	BodyKey   string `json:"bodyKey,omitempty"`
	EdgeKey   string `json:"edgeKey"`
	AsNurbs   bool   `json:"asNurbs,omitempty"`
}

// BodyEdgeGeometryResult is the response of [MethodBodyEdgeGeometry]. Curve
// coordinates and poles are in database units (cm). Form is "open", "closed",
// or "periodic" when applicable.
type BodyEdgeGeometryResult struct {
	Curve      types.BrepCurveDef `json:"curve"`
	ParamRange [2]float64         `json:"paramRange"`
	Reversed   bool               `json:"reversed"`
	Form       string             `json:"form,omitempty"`
}

// BodyFaceGeometryArgs is the request of [MethodBodyFaceGeometry]: read exact
// surface geometry and optional trim loops for FaceKey on the body addressed by
// BodyKey (preferred when non-empty) or BodyIndex. When AsNurbs is true,
// analytic surfaces (plane, cylinder, cone, sphere, torus) are losslessly
// promoted to rational NURBS (kind "bspline").
type BodyFaceGeometryArgs struct {
	BodyIndex int    `json:"bodyIndex,omitempty"`
	BodyKey   string `json:"bodyKey,omitempty"`
	FaceKey   string `json:"faceKey"`
	AsNurbs   bool   `json:"asNurbs,omitempty"`
}

// BodyFaceGeometryResult is the response of [MethodBodyFaceGeometry]. Surface
// coordinates and poles are in database units (cm). Trimmed reports whether the
// face is bounded by explicit trim loops rather than its natural UV domain.
type BodyFaceGeometryResult struct {
	Surface types.BrepSurfaceDef `json:"surface"`
	Trimmed bool                 `json:"trimmed"`
	Loops   []types.BrepLoopDef  `json:"loops,omitempty"`
}

// BrepToDefinitionArgs is the request of [MethodBrepToDefinition]: export the
// body addressed by BodyKey (preferred when non-empty) or BodyIndex into a
// round-trippable [types.BrepBodyDefinition] (coordinates in cm). When AsNurbs
// is true, analytic faces and edges are promoted to exact rational NURBS.
type BrepToDefinitionArgs struct {
	BodyIndex int    `json:"bodyIndex,omitempty"`
	BodyKey   string `json:"bodyKey,omitempty"`
	AsNurbs   bool   `json:"asNurbs,omitempty"`
}

// BrepToDefinitionResult is the response of [MethodBrepToDefinition]. All
// coordinates and control points in Definition are in database units (cm).
type BrepToDefinitionResult struct {
	Definition types.BrepBodyDefinition `json:"definition"`
}
