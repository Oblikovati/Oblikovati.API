// SPDX-License-Identifier: Apache-2.0

package wire

// MethodBodyEdgeEvaluate batch-evaluates one edge's 3D curve (points, tangents,
// second derivatives, curvature, or closest-point projection) in database units (cm).
const MethodBodyEdgeEvaluate = "body.edgeEvaluate"

// Face-evaluation modes for [FaceEvaluateArgs.Mode]. They select which query the host runs
// over the supplied inputs and which result arrays come back. pointAtParam, normalAtParam,
// tangents, curvature, and secondDerivatives take (u, v) parameter pairs; closestPoint takes
// (x, y, z) points (cm) and projects each onto the face.
const (
	FaceEvalPointAtParam      = "pointAtParam"      // (u,v) → Points
	FaceEvalNormalAtParam     = "normalAtParam"     // (u,v) → Points + Normals
	FaceEvalTangents          = "tangents"          // (u,v) → Points + UTangents + VTangents
	FaceEvalClosestPoint      = "closestPoint"      // (x,y,z) → Points + UVs (the projected params)
	FaceEvalCurvature         = "curvature"         // (u,v) → Points + Normals + Curvature (k1, k2, dir1, dir2, gaussian, mean)
	FaceEvalSecondDerivatives = "secondDerivatives" // (u,v) → Points + UTangents + VTangents + SecondDerivatives (duu, duv, dvv)
)

// Edge-evaluation modes for [BodyEdgeEvaluateArgs.Mode]. point, tangent, secondDerivative,
// and curvature take 1D parameter values t; closestPoint takes flattened (x, y, z) points in
// database units (cm).
const (
	EdgeEvalPoint            = "point"            // t → Points
	EdgeEvalTangent          = "tangent"          // t → Points + Tangents (1st derivatives)
	EdgeEvalSecondDerivative = "secondDerivative" // t → Points + Tangents + SecondDerivatives
	EdgeEvalCurvature        = "curvature"        // t → Points + Tangents + Curvatures + CurvatureNormals
	EdgeEvalClosestPoint     = "closestPoint"     // (x,y,z) → Points + Params
)

// FaceCurvatureSample holds principal, Gaussian, and mean curvature at one (u, v)
// sample point on a face. K1/K2/Mean are in 1/cm; Gaussian is in 1/cm²; Dir1/Dir2
// are unit principal curvature direction vectors.
type FaceCurvatureSample struct {
	K1       float64    `json:"k1"`
	K2       float64    `json:"k2"`
	Dir1     [3]float64 `json:"dir1"`
	Dir2     [3]float64 `json:"dir2"`
	Gaussian float64    `json:"gaussian"`
	Mean     float64    `json:"mean"`
}

// FaceSecondDerivativeSample holds the second partial derivatives ∂²S/∂u²,
// ∂²S/∂u∂v, and ∂²S/∂v² at one (u, v) sample point (in cm per unit parameter²).
type FaceSecondDerivativeSample struct {
	Duu [3]float64 `json:"duu"`
	Duv [3]float64 `json:"duv"`
	Dvv [3]float64 `json:"dvv"`
}

// FaceEvaluateArgs is the request of [MethodBodyFaceEvaluate]: a batched evaluation of one
// face's surface, addressed by reference key. BodyKey (preferred when non-empty) or BodyIndex
// selects the body. Inputs is a flat array — (u, v) parameter pairs for the parametric modes,
// or (x, y, z) point triples (database units, cm) for closestPoint.
// Batching matters: callers that sample a surface densely (surface-following toolpaths,
// drop-cutter projection) issue one request, not one per point.
type FaceEvaluateArgs struct {
	BodyIndex int       `json:"bodyIndex"`
	BodyKey   string    `json:"bodyKey,omitempty"`
	FaceKey   string    `json:"faceKey"`
	Mode      string    `json:"mode"`
	Inputs    []float64 `json:"inputs,omitempty"`
}

// FaceEvaluateResult is the response of [MethodBodyFaceEvaluate]. Only the arrays relevant to
// the requested mode are populated; each is parallel to the inputs (flat xyz triples for
// points/normals/tangents, uv pairs for UVs, per-sample structs for curvature/secondDerivatives).
// ParamRange is always returned as [uMin, vMin, uMax, vMax] (infinite surface domains are clamped
// to a finite window). Points and tangents are in database units (cm); normals are unit vectors.
type FaceEvaluateResult struct {
	Points            []float64                    `json:"points,omitempty"`
	Normals           []float64                    `json:"normals,omitempty"`
	UTangents         []float64                    `json:"uTangents,omitempty"`
	VTangents         []float64                    `json:"vTangents,omitempty"`
	UVs               []float64                    `json:"uvs,omitempty"`
	Curvature         []FaceCurvatureSample        `json:"curvature,omitempty"`
	SecondDerivatives []FaceSecondDerivativeSample `json:"secondDerivatives,omitempty"`
	ParamRange        []float64                    `json:"paramRange"`
}

// BodyEdgeEvaluateArgs is the request of [MethodBodyEdgeEvaluate]: single or batched
// evaluation of one edge's 3D curve on the body addressed by BodyKey (preferred when
// non-empty) or BodyIndex. Inputs is a flat list of parameter values [t0, t1, ...]
// for parametric modes, or flattened [x0, y0, z0, ...] coordinates (database units, cm)
// for closestPoint.
type BodyEdgeEvaluateArgs struct {
	BodyIndex int       `json:"bodyIndex,omitempty"`
	BodyKey   string    `json:"bodyKey,omitempty"`
	EdgeKey   string    `json:"edgeKey"`
	Mode      string    `json:"mode"`
	Inputs    []float64 `json:"inputs,omitempty"`
}

// BodyEdgeEvaluateResult is the response of [MethodBodyEdgeEvaluate]. Coordinates
// and derivatives are in database units (cm); Curvatures are in 1/cm; CurvatureNormals
// are flattened unit principal normal triples. ParamRange is [tMin, tMax].
type BodyEdgeEvaluateResult struct {
	Points            []float64  `json:"points,omitempty"`
	Tangents          []float64  `json:"tangents,omitempty"`
	SecondDerivatives []float64  `json:"secondDerivatives,omitempty"`
	Curvatures        []float64  `json:"curvatures,omitempty"`
	CurvatureNormals  []float64  `json:"curvatureNormals,omitempty"`
	Params            []float64  `json:"params,omitempty"`
	ParamRange        [2]float64 `json:"paramRange"`
}
