// SPDX-License-Identifier: Apache-2.0

package featureargs

// Tools that change or make subdivision bodies. A body text is a reference key, or "#<feature
// id>" for the body of a feature. The number of a vertex, edge, or face is its place in the cage,
// from 0, as freeform.getCage gives it.

const (
	KindEditSubdiv           = "editSubdiv"
	KindFreeformBridge       = "freeformBridge"
	KindFreeformThicken      = "freeformThicken"
	KindFreeformMirror       = "freeformMirror"
	KindFreeformSubdivide    = "freeformSubdivide"
	KindFreeformInsertEdge   = "freeformInsertEdge"
	KindFreeformMakeUniform  = "freeformMakeUniform"
	KindFreeformWeldVertices = "freeformWeldVertices"
)

// CagePathPoint is the part At (0 to 1) of the cage edge Edge.
type CagePathPoint struct {
	Edge int     `json:"edge"`
	At   float64 `json:"at"`
}

// EditSubdiv changes subdivision bodies (KindEditSubdiv). The result takes the place of all
// Bodies; KeepOriginal keeps them. Each of Picks is [body, part]: the place in Bodies and the
// number of a vertex, edge, or face, both from 0. OtherPicks is the second side. EdgeLoop takes
// the complete loop of each picked edge. Piece (from 0) keeps only one separate part of the
// result. Operation selects the other inputs:
//
//   - "bevel": edges; Distance, or Share (default 0.25) of the adjacent edges; Divisions (default
//     1); Crown (0 to 2, default 1).
//   - "bridge": edges, or faces with BridgesFaces, and OtherPicks; Divisions (1 to 64, default
//     1). Rotation (-180 to 180 deg, default "0 deg") shifts the vertices, Flip1 and Flip2 turn a
//     side, BridgeProfile is "linear" (default) | "blend", and Path is a curve that the bridge
//     follows.
//   - "crease": edges; Sharpness (0 to 10, default 1).
//   - "cut": CutPath, the places where new edges go through the faces.
//   - "delete", "extract": faces.
//   - "extrude": faces or edges; Distance. DirectionType is "normal" (default) | "vector"
//     (Direction). WeldTogether (default true) keeps adjacent faces together. EdgesAsNewBodies
//     makes separate bodies.
//   - "fillHole": one edge of each hole; SingleFace (default false) makes one face.
//   - "insertEdge": edges; Share (default 0.5) or Distance; BothSides, EdgeFlow, Crosses,
//     OneFace.
//   - "planarize": edges; Normal (default the best-fit plane), Adaptive, LockEnds (default true).
//   - "smooth": vertices; Mode "smooth" (default) | "relax"; Strength (0 to 1, default 0.1).
//   - "thicken": Distance, CreaseEdges.
//   - "unweld": edges.
//   - "weld": vertices or edges, and OtherPicks; Mode "target" (default) | "midpoint" |
//     "tolerance" with Tolerance.
//   - "alignToCurve": 3 or more adjacent vertices, to the curve AlignTarget. Projection is
//     "closest" (default) | "normal" | "view" (Direction); Distribution "parameter" (default) |
//     "arcLength" is for the last two; RangeStart and RangeEnd (default 0 and 1) are the used
//     part of the curve.
//   - "alignToSurface": 3 or more border vertices, to the surface AlignTarget. Projection is
//     "closest" (default) | "x" | "y" | "z".
//   - "symmetryAlign": puts the vertices in Tolerance (default "1 mm") of the plane on that
//     plane. Plane is a work plane (default the symmetry plane of the document).
//
// For the two align tools, Align is "controlCage" (default) | "limitSurface", and Approximation
// is the degree 2 | 3 (default) | 5.
type EditSubdiv struct {
	Operation        string              `json:"operation"`
	Bodies           []string            `json:"bodies"`
	Picks            [][2]int            `json:"picks,omitempty"`
	OtherPicks       [][2]int            `json:"otherPicks,omitempty"`
	KeepOriginal     bool                `json:"keepOriginal,omitempty"`
	EdgeLoop         bool                `json:"edgeLoop,omitempty"`
	Piece            *int                `json:"piece,omitempty"`
	Distance         string              `json:"distance,omitempty"`
	Share            *float64            `json:"share,omitempty"`
	Divisions        int                 `json:"divisions,omitempty"`
	Crown            *float64            `json:"crown,omitempty"`
	BridgesFaces     bool                `json:"bridgesFaces,omitempty"`
	Rotation         string              `json:"rotation,omitempty"`
	Flip1            bool                `json:"flip1,omitempty"`
	Flip2            bool                `json:"flip2,omitempty"`
	BridgeProfile    string              `json:"bridgeProfile,omitempty"`
	Path             *SurfacingEntityRef `json:"path,omitempty"`
	Sharpness        *float64            `json:"sharpness,omitempty"`
	CutPath          []CagePathPoint     `json:"cutPath,omitempty"`
	DirectionType    string              `json:"directionType,omitempty"`
	Direction        []float64           `json:"direction,omitempty"`
	WeldTogether     *bool               `json:"weldTogether,omitempty"`
	EdgesAsNewBodies bool                `json:"edgesAsNewBodies,omitempty"`
	SingleFace       bool                `json:"singleFace,omitempty"`
	BothSides        bool                `json:"bothSides,omitempty"`
	EdgeFlow         bool                `json:"edgeFlow,omitempty"`
	Crosses          bool                `json:"crosses,omitempty"`
	OneFace          bool                `json:"oneFace,omitempty"`
	Normal           []float64           `json:"normal,omitempty"`
	Adaptive         bool                `json:"adaptive,omitempty"`
	LockEnds         *bool               `json:"lockEnds,omitempty"`
	Mode             string              `json:"mode,omitempty"`
	Strength         *float64            `json:"strength,omitempty"`
	CreaseEdges      bool                `json:"creaseEdges,omitempty"`
	Tolerance        string              `json:"tolerance,omitempty"`
	AlignTarget      *SurfacingEntityRef `json:"alignTarget,omitempty"`
	Align            string              `json:"align,omitempty"`
	Approximation    int                 `json:"approximation,omitempty"`
	Projection       string              `json:"projection,omitempty"`
	Distribution     string              `json:"distribution,omitempty"`
	RangeStart       *float64            `json:"rangeStart,omitempty"`
	RangeEnd         *float64            `json:"rangeEnd,omitempty"`
	Plane            string              `json:"plane,omitempty"`
}

// Kind reports the feature kind EditSubdiv creates.
func (EditSubdiv) Kind() string { return KindEditSubdiv }

// FreeformBridge connects two sides of Body with rows of faces (KindFreeformBridge). Side1 and
// Side2 are lists of edges. Faces (default 2) is the number of rows, and Twists (default 0) the
// number of full turns.
type FreeformBridge struct {
	Body   string  `json:"body"`
	Side1  []int   `json:"side1"`
	Side2  []int   `json:"side2"`
	Faces  int     `json:"faces,omitempty"`
	Twists float64 `json:"twists,omitempty"`
}

// Kind reports the feature kind FreeformBridge creates.
func (FreeformBridge) Kind() string { return KindFreeformBridge }

// FreeformThicken gives Body a Thickness (KindFreeformThicken). Type of the border is "sharp"
// (default) | "soft" | "noEdge". Axis is the direction (default the normal at each vertex), and
// Flip turns it.
type FreeformThicken struct {
	Body      string    `json:"body"`
	Thickness string    `json:"thickness"`
	Type      string    `json:"type,omitempty"`
	Axis      []float64 `json:"axis,omitempty"`
	Flip      bool      `json:"flip,omitempty"`
}

// Kind reports the feature kind FreeformThicken creates.
func (FreeformThicken) Kind() string { return KindFreeformThicken }

// FreeformMirror adds the mirror image of Body about Plane (KindFreeformMirror). Weld (default
// true) joins the vertices on the plane in WeldTolerance (default "0.01 mm").
type FreeformMirror struct {
	Body          string `json:"body"`
	Plane         string `json:"plane"`
	Weld          *bool  `json:"weld,omitempty"`
	WeldTolerance string `json:"weldTolerance,omitempty"`
}

// Kind reports the feature kind FreeformMirror creates.
func (FreeformMirror) Kind() string { return KindFreeformMirror }

// FreeformSubdivide divides Faces of Body into Width by Length faces (default 2 each)
// (KindFreeformSubdivide). Exact keeps the shape.
type FreeformSubdivide struct {
	Body   string `json:"body"`
	Faces  []int  `json:"faces"`
	Width  int    `json:"width,omitempty"`
	Length int    `json:"length,omitempty"`
	Exact  bool   `json:"exact,omitempty"`
}

// Kind reports the feature kind FreeformSubdivide creates.
func (FreeformSubdivide) Kind() string { return KindFreeformSubdivide }

// FreeformInsertEdge adds edges beside Edges of Body (KindFreeformInsertEdge). Location (0 to 1,
// default 0.5) is the part of the way to the next edge. BothSides adds edges on the two sides.
// Exact keeps the shape.
type FreeformInsertEdge struct {
	Body      string   `json:"body"`
	Edges     []int    `json:"edges"`
	Location  *float64 `json:"location,omitempty"`
	BothSides bool     `json:"bothSides,omitempty"`
	Exact     bool     `json:"exact,omitempty"`
}

// Kind reports the feature kind FreeformInsertEdge creates.
func (FreeformInsertEdge) Kind() string { return KindFreeformInsertEdge }

// FreeformMakeUniform gives all edges of Body the same parameter length
// (KindFreeformMakeUniform).
type FreeformMakeUniform struct {
	Body string `json:"body"`
}

// Kind reports the feature kind FreeformMakeUniform creates.
func (FreeformMakeUniform) Kind() string { return KindFreeformMakeUniform }

// FreeformWeldVertices joins Vertices of Body (KindFreeformWeldVertices). Mode is "vertex"
// (default; to the last one) | "midpoint" | "tolerance" (the vertices in Tolerance, default "0.01
// mm").
type FreeformWeldVertices struct {
	Body      string `json:"body"`
	Vertices  []int  `json:"vertices"`
	Mode      string `json:"mode,omitempty"`
	Tolerance string `json:"tolerance,omitempty"`
}

// Kind reports the feature kind FreeformWeldVertices creates.
func (FreeformWeldVertices) Kind() string { return KindFreeformWeldVertices }

// subdivToolArgs is the contribution of the subdivision tools to [All].
var subdivToolArgs = []Arg{
	EditSubdiv{},
	FreeformBridge{},
	FreeformThicken{},
	FreeformMirror{},
	FreeformSubdivide{},
	FreeformInsertEdge{},
	FreeformMakeUniform{},
	FreeformWeldVertices{},
}
