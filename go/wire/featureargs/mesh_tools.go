// SPDX-License-Identifier: Apache-2.0

package featureargs

// Tools that make or change triangle meshes. A mesh is a body, and a surface or mesh text is its
// reference key. Points are in cm; lengths and angles are ScalarParameter expressions.

const (
	KindEditMesh    = "editMesh"
	KindUntrim      = "untrim"
	KindFitMeshFace = "fitMeshFace"
)

// MeshPointPair tells that the point From of a mesh belongs on the point To (both cm).
type MeshPointPair struct {
	From []float64 `json:"from"`
	To   []float64 `json:"to"`
}

// EditMesh makes a changed mesh from Surface (KindEditMesh). Operation selects the other inputs,
// and an argument of another operation is refused. KeepOriginal keeps the source, for "cut" and
// "subset".
//
//   - "convert": a mesh from a surface.
//   - "fillHoles": Quality "faired" (default) | "flat"; HoleSize is the largest number of edges
//     of a hole that is filled (default 0 = all holes).
//   - "smooth": Passes (default 3), Strength (default 0.5), PreserveFeatures, FixBoundaries
//     (default true), MaxMovement, Region with Radius as the width of its soft border.
//   - "reduce": one of Triangles (default 100), Percent (1 to 99), Deviation (default "0.05 mm").
//   - "offset": Distance, and Output "offset" (default) | "solid".
//   - "weld": joins vertices in Tolerance (default "0.01 mm").
//   - "stitch": joins borders in Tolerance (default "0.5 mm").
//   - "merge": one mesh from Surfaces (2 or more).
//   - "reverse": turns Component (from 1; 0 = all), or the connected part at the point Near.
//   - "repair": CheckFolded and CheckCrossings add these checks; OnlyCheck changes nothing.
//   - "patch": fills the holes with triangles of MaxEdgeLength (default "10 mm") in Tolerance
//     (default "0.5 mm"). Borders selects holes, from 0 (empty = all).
//   - "cut": by Curve, along Direction when the curve is not on the mesh. Piece is 0 | 1, and
//     absent keeps both. KeepHistory (default true) follows the sources.
//   - "subset": the triangles of Region; Piece and KeepOriginal as for "cut".
//   - "delete": removes the triangles of Region.
//   - "position": moves the mesh to the mesh Target. PointPairs (0, or 3 and more) give the
//     start; MaxIterations (1 to 1000, default 50) and Tolerance (default "0.000001 mm") end the
//     search.
//   - "bridge": joins the border runs FirstRun and SecondRun (vertex numbers, from 0) with Spans
//     rows (1 to 20, default 1).
//   - "reconstructEdges": makes a sharp edge again in Region. EdgeDistance (default "10 mm") and
//     SamplingFactor (0.1 to 10, default 0.5) control the supports. CreateFillet makes a fillet
//     with Radius (default "1 mm") and FilletType "circular" (default) | "conic".
type EditMesh struct {
	Operation        string              `json:"operation"`
	Surface          string              `json:"surface,omitempty"`
	Surfaces         []string            `json:"surfaces,omitempty"`
	Region           *MeshRegion         `json:"region,omitempty"`
	KeepOriginal     bool                `json:"keepOriginal,omitempty"`
	KeepHistory      *bool               `json:"keepHistory,omitempty"`
	Tolerance        string              `json:"tolerance,omitempty"`
	Quality          string              `json:"quality,omitempty"`
	HoleSize         int                 `json:"holeSize,omitempty"`
	Passes           int                 `json:"passes,omitempty"`
	Strength         *float64            `json:"strength,omitempty"`
	PreserveFeatures bool                `json:"preserveFeatures,omitempty"`
	FixBoundaries    *bool               `json:"fixBoundaries,omitempty"`
	MaxMovement      string              `json:"maxMovement,omitempty"`
	Radius           string              `json:"radius,omitempty"`
	Triangles        int                 `json:"triangles,omitempty"`
	Percent          int                 `json:"percent,omitempty"`
	Deviation        string              `json:"deviation,omitempty"`
	Distance         string              `json:"distance,omitempty"`
	Output           string              `json:"output,omitempty"`
	Component        int                 `json:"component,omitempty"`
	Near             []float64           `json:"near,omitempty"`
	OnlyCheck        bool                `json:"onlyCheck,omitempty"`
	CheckFolded      bool                `json:"checkFolded,omitempty"`
	CheckCrossings   bool                `json:"checkCrossings,omitempty"`
	MaxEdgeLength    string              `json:"maxEdgeLength,omitempty"`
	Borders          []int               `json:"borders,omitempty"`
	Curve            *SurfacingEntityRef `json:"curve,omitempty"`
	Direction        []float64           `json:"direction,omitempty"`
	Piece            *int                `json:"piece,omitempty"`
	Target           string              `json:"target,omitempty"`
	PointPairs       []MeshPointPair     `json:"pointPairs,omitempty"`
	MaxIterations    int                 `json:"maxIterations,omitempty"`
	FirstRun         []int               `json:"firstRun,omitempty"`
	SecondRun        []int               `json:"secondRun,omitempty"`
	Spans            int                 `json:"spans,omitempty"`
	EdgeDistance     string              `json:"edgeDistance,omitempty"`
	SamplingFactor   float64             `json:"samplingFactor,omitempty"`
	CreateFillet     bool                `json:"createFillet,omitempty"`
	FilletType       string              `json:"filletType,omitempty"`
}

// Kind reports the feature kind EditMesh creates.
func (EditMesh) Kind() string { return KindEditMesh }

// Untrim removes the trims of Surface (KindUntrim). Stages is "all" (default) | "last" (only the
// newest trim).
type Untrim struct {
	Surface string `json:"surface"`
	Stages  string `json:"stages,omitempty"`
}

// Kind reports the feature kind Untrim creates.
func (Untrim) Kind() string { return KindUntrim }

// FitMeshFace makes a face from a region of a mesh (KindFitMeshFace). The region grows from
// FacetRefs while the triangles are in Tolerance of the face. FaceType is "automatic" (default) |
// "plane" | "cylinder" | "cone" | "sphere". BrushSize (default 1) is the number of rings of
// triangles that each reference selects.
type FitMeshFace struct {
	FacetRefs []string `json:"facetRefs"`
	FaceType  string   `json:"faceType,omitempty"`
	BrushSize int      `json:"brushSize,omitempty"`
	Tolerance string   `json:"tolerance"`
}

// Kind reports the feature kind FitMeshFace creates.
func (FitMeshFace) Kind() string { return KindFitMeshFace }

// meshToolArgs is the contribution of the mesh tools to [All].
var meshToolArgs = []Arg{
	EditMesh{},
	Untrim{},
	FitMeshFace{},
}
