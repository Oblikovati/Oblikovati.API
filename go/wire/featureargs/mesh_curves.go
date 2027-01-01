// SPDX-License-Identifier: Apache-2.0

package featureargs

const (
	KindMeshCurves = "meshCurves"
	KindMeshCollar = "meshCollar"
	KindCreateMesh = "createMesh"
)

// MeshCurves makes curves from Meshes (KindMeshCurves). Operation selects the other inputs:
//
//   - "intersect": with Others, meshes or surfaces.
//   - "projectAlong": puts Others, curves or edges, on the meshes along Direction, or along rays
//     from Eye (cm).
//   - "projectNormal": puts Others on the meshes along the normals of the mesh.
//   - "borders": Borders (numbers from 0; default all).
//   - "theoreticalIntersection": the sharp edge of a rounded region. TangentLineDistance (0.1 to
//     1000 mm, default "20 mm"), SamplingFactor (0.01 to 10, default 0.1), and FeatureCurve
//     (default true).
//
// Linked lets the curves follow their inputs; the default is true for the two projections, or
// else false.
type MeshCurves struct {
	Operation           string               `json:"operation"`
	Meshes              []SurfacingEntityRef `json:"meshes"`
	Others              []SurfacingEntityRef `json:"others,omitempty"`
	Direction           []float64            `json:"direction,omitempty"`
	Eye                 []float64            `json:"eye,omitempty"`
	Borders             []int                `json:"borders,omitempty"`
	TangentLineDistance string               `json:"tangentLineDistance,omitempty"`
	SamplingFactor      *float64             `json:"samplingFactor,omitempty"`
	FeatureCurve        *bool                `json:"featureCurve,omitempty"`
	Linked              *bool                `json:"linked,omitempty"`
}

// Kind reports the feature kind MeshCurves creates.
func (MeshCurves) Kind() string { return KindMeshCurves }

// MeshCollar makes a surface strip along a border of Mesh, or along a curve on it
// (KindMeshCollar). Border (from 0) or Curve is necessary. StartVertex and EndVertex limit the
// strip; without them it has the full length. Width is 0.1 to 1000 mm (default "25 mm").
// SpansPerSegment is 1 to 20 (default 3). Periodic is for a full closed border only. Reverse uses
// the other side of a curve.
type MeshCollar struct {
	Mesh            SurfacingEntityRef  `json:"mesh"`
	Border          *int                `json:"border,omitempty"`
	Curve           *SurfacingEntityRef `json:"curve,omitempty"`
	StartVertex     *int                `json:"startVertex,omitempty"`
	EndVertex       *int                `json:"endVertex,omitempty"`
	Width           string              `json:"width,omitempty"`
	SpansPerSegment int                 `json:"spansPerSegment,omitempty"`
	Periodic        bool                `json:"periodic,omitempty"`
	Reverse         bool                `json:"reverse,omitempty"`
}

// Kind reports the feature kind MeshCollar creates.
func (MeshCollar) Kind() string { return KindMeshCollar }

// CreateMesh makes a mesh from Inputs (KindCreateMesh). Source selects the other inputs:
//
//   - "cloud": point clouds (BodyKey is an id of pointClouds.list). VertexTolerance (0 to 10 mm,
//     default "0 mm"), GroupingTolerance (0 to 100 mm, default "2 mm"), or EstimateTolerances.
//     UnifyNormals (default true), MaxEdgeLength (empty = no limit), and MaxHoleEdges (default
//     50).
//   - "displacement": surfaces with a displacement map. MeshTolerance (0.01 to 10 mm, default
//     "0.5 mm") and Detail (1 to 100, default 40).
//   - "subdivision": subdivision bodies. Level (0 to 6, default 2).
type CreateMesh struct {
	Source             string               `json:"source"`
	Inputs             []SurfacingEntityRef `json:"inputs"`
	VertexTolerance    string               `json:"vertexTolerance,omitempty"`
	GroupingTolerance  string               `json:"groupingTolerance,omitempty"`
	EstimateTolerances bool                 `json:"estimateTolerances,omitempty"`
	UnifyNormals       *bool                `json:"unifyNormals,omitempty"`
	MaxEdgeLength      string               `json:"maxEdgeLength,omitempty"`
	MaxHoleEdges       *int                 `json:"maxHoleEdges,omitempty"`
	MeshTolerance      string               `json:"meshTolerance,omitempty"`
	Detail             int                  `json:"detail,omitempty"`
	Level              *int                 `json:"level,omitempty"`
}

// Kind reports the feature kind CreateMesh creates.
func (CreateMesh) Kind() string { return KindCreateMesh }

// meshCurveArgs is the contribution of mesh_curves.go to [All].
var meshCurveArgs = []Arg{
	MeshCurves{},
	MeshCollar{},
	CreateMesh{},
}
