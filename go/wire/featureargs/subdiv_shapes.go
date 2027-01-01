// SPDX-License-Identifier: Apache-2.0

package featureargs

// New subdivision bodies: primitives, one face, and conversions. Plane is a work plane or a
// planar face (default the XY plane). An empty size is the default of the host.

const (
	KindFreeformCylinder = "freeformCylinder"
	KindFreeformSphere   = "freeformSphere"
	KindFreeformTorus    = "freeformTorus"
	KindFreeformFace     = "freeformFace"
	KindFreeformConvert  = "freeformConvert"
	KindSubdivRevolve    = "subdivRevolve"
	KindFreeformSweep    = "freeformSweep"
	KindFreeformFromMesh = "freeformFromMesh"
)

// FreeformCylinder makes a subdivision cylinder (KindFreeformCylinder). Radius and Height default
// to "50 mm", FacesAround to 4, FacesAlong to 2. Capped closes the ends, and Symmetric puts half
// of the height on each side of Plane. SymX, SymY, and SymZ keep the cage symmetric about its
// local planes.
type FreeformCylinder struct {
	Plane       string `json:"plane,omitempty"`
	Radius      string `json:"radius,omitempty"`
	Height      string `json:"height,omitempty"`
	FacesAround int    `json:"facesAround,omitempty"`
	FacesAlong  int    `json:"facesAlong,omitempty"`
	Capped      bool   `json:"capped,omitempty"`
	Symmetric   bool   `json:"symmetric,omitempty"`
	SymX        bool   `json:"symX,omitempty"`
	SymY        bool   `json:"symY,omitempty"`
	SymZ        bool   `json:"symZ,omitempty"`
}

// Kind reports the feature kind FreeformCylinder creates.
func (FreeformCylinder) Kind() string { return KindFreeformCylinder }

// FreeformSphere makes a subdivision sphere with poles (KindFreeformSphere). Radius defaults to
// "50 mm", FacesAround and FacesAlong to 4. SymX, SymY, and SymZ keep the cage symmetric about
// its local planes.
type FreeformSphere struct {
	Plane       string `json:"plane,omitempty"`
	Radius      string `json:"radius,omitempty"`
	FacesAround int    `json:"facesAround,omitempty"`
	FacesAlong  int    `json:"facesAlong,omitempty"`
	SymX        bool   `json:"symX,omitempty"`
	SymY        bool   `json:"symY,omitempty"`
	SymZ        bool   `json:"symZ,omitempty"`
}

// Kind reports the feature kind FreeformSphere creates.
func (FreeformSphere) Kind() string { return KindFreeformSphere }

// FreeformTorus makes a subdivision torus (KindFreeformTorus). Radius (default "50 mm") is that
// of the center line, and Ring (default "12 mm") that of the section. FacesAround defaults to 8
// and FacesAlong to 4. SymX, SymY, and SymZ keep the cage symmetric about its local planes.
type FreeformTorus struct {
	Plane       string `json:"plane,omitempty"`
	Radius      string `json:"radius,omitempty"`
	Ring        string `json:"ring,omitempty"`
	FacesAround int    `json:"facesAround,omitempty"`
	FacesAlong  int    `json:"facesAlong,omitempty"`
	SymX        bool   `json:"symX,omitempty"`
	SymY        bool   `json:"symY,omitempty"`
	SymZ        bool   `json:"symZ,omitempty"`
}

// Kind reports the feature kind FreeformTorus creates.
func (FreeformTorus) Kind() string { return KindFreeformTorus }

// FreeformFace makes one face with four Corners (cm), or adds it to Target (KindFreeformFace). A
// corner in SnapDistance (default "10 mm") of a vertex of Target uses that vertex. Support is a
// surface or mesh: the new vertices go on it, and Align is "limitSurface" (default) |
// "controlCage". PersistentProjection follows the support when it changes.
//
// RegionLoop (curves on Support) replaces Corners and fills the region with Divisions (1 to 64,
// default 4) faces along each side. BlendFactor (0 to 1, default 0) makes the sizes of the faces
// equal.
type FreeformFace struct {
	Corners              [][]float64          `json:"corners,omitempty"`
	Target               string               `json:"target,omitempty"`
	SnapDistance         string               `json:"snapDistance,omitempty"`
	Support              *SurfacingEntityRef  `json:"support,omitempty"`
	Align                string               `json:"align,omitempty"`
	PersistentProjection bool                 `json:"persistentProjection,omitempty"`
	RegionLoop           []SurfacingEntityRef `json:"regionLoop,omitempty"`
	Divisions            int                  `json:"divisions,omitempty"`
	BlendFactor          float64              `json:"blendFactor,omitempty"`
}

// Kind reports the feature kind FreeformFace creates.
func (FreeformFace) Kind() string { return KindFreeformFace }

// FreeformConvert makes a subdivision body from Surface (KindFreeformConvert). FacesLength and
// FacesWidth (default 4) are the numbers of faces. DeviationLength and DeviationWidth replace
// them: the host then adds faces until the distance to the surface is in this limit.
type FreeformConvert struct {
	Surface         string `json:"surface"`
	FacesLength     int    `json:"facesLength,omitempty"`
	FacesWidth      int    `json:"facesWidth,omitempty"`
	DeviationLength string `json:"deviationLength,omitempty"`
	DeviationWidth  string `json:"deviationWidth,omitempty"`
}

// Kind reports the feature kind FreeformConvert creates.
func (FreeformConvert) Kind() string { return KindFreeformConvert }

// SubdivRevolve turns Curve about a world axis into a subdivision body (KindSubdivRevolve). Axis
// is "z" (default) | "x" | "y". SweepStart and SweepEnd default to "0 deg" and "360 deg",
// RadialSegments to 8, ProfileSegments to 6.
type SubdivRevolve struct {
	Curve           SurfacingEntityRef `json:"curve"`
	Axis            string             `json:"axis,omitempty"`
	SweepStart      string             `json:"sweepStart,omitempty"`
	SweepEnd        string             `json:"sweepEnd,omitempty"`
	RadialSegments  int                `json:"radialSegments,omitempty"`
	ProfileSegments int                `json:"profileSegments,omitempty"`
}

// Kind reports the feature kind SubdivRevolve creates.
func (SubdivRevolve) Kind() string { return KindSubdivRevolve }

// FreeformSweep moves Profiles along one or two Rails into a subdivision body
// (KindFreeformSweep). SweepMode is "parallel" (default) | "radial". ProfileDivisions and
// RailDivisions (1 to 100, default 5) are the numbers of faces. ProfileMode and RailMode are
// "uniform" (default) | "curvature", with a bias (0 to 1, default 0) that puts more faces where
// the curvature is large.
type FreeformSweep struct {
	Profiles             []SurfacingEntityRef `json:"profiles"`
	Rails                []SurfacingEntityRef `json:"rails"`
	SweepMode            string               `json:"sweepMode,omitempty"`
	ProfileDivisions     int                  `json:"profileDivisions,omitempty"`
	RailDivisions        int                  `json:"railDivisions,omitempty"`
	ProfileMode          string               `json:"profileMode,omitempty"`
	RailMode             string               `json:"railMode,omitempty"`
	ProfileCurvatureBias float64              `json:"profileCurvatureBias,omitempty"`
	RailCurvatureBias    float64              `json:"railCurvatureBias,omitempty"`
}

// Kind reports the feature kind FreeformSweep creates.
func (FreeformSweep) Kind() string { return KindFreeformSweep }

// FreeformFromMesh makes a subdivision body with the shape of Mesh (KindFreeformFromMesh). The
// mesh must be manifold. InputType is "any" (default) | "carExterior". ReducePercent (above 0 to
// 100, default 50) simplifies the mesh first. TargetFaces (10 to 100000, default 50) is the
// number of faces. Align is "limitSurface" (default) | "controlCage". Subdivisions is 0 to 4
// (default 1). CurvatureBias (0 to 1, default 1) puts more faces where the curvature is large.
// Guides are curves on the mesh that edges follow.
type FreeformFromMesh struct {
	Mesh          SurfacingEntityRef   `json:"mesh"`
	InputType     string               `json:"inputType,omitempty"`
	ReducePercent float64              `json:"reducePercent,omitempty"`
	TargetFaces   int                  `json:"targetFaces,omitempty"`
	Align         string               `json:"align,omitempty"`
	Subdivisions  *int                 `json:"subdivisions,omitempty"`
	CurvatureBias *float64             `json:"curvatureBias,omitempty"`
	Guides        []SurfacingEntityRef `json:"guides,omitempty"`
}

// Kind reports the feature kind FreeformFromMesh creates.
func (FreeformFromMesh) Kind() string { return KindFreeformFromMesh }

// subdivShapeArgs is the contribution of the subdivision shapes to [All].
var subdivShapeArgs = []Arg{
	FreeformCylinder{},
	FreeformSphere{},
	FreeformTorus{},
	FreeformFace{},
	FreeformConvert{},
	SubdivRevolve{},
	FreeformSweep{},
	FreeformFromMesh{},
}
