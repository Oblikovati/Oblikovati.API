// SPDX-License-Identifier: Apache-2.0

package featureargs

const (
	KindAcceleratedSurface = "acceleratedSurface"
	KindProfileBlend       = "profileBlend"
	KindTubularOffset      = "tubularOffset"
	KindCurveBevel         = "curveBevel"
)

// AcceleratedCurve is one input of an [AcceleratedSurface]: an edge or a curve on a surface. Flip
// uses the other side. Only curves with the same Set (from 0) connect.
type AcceleratedCurve struct {
	Ref  SurfacingEntityRef `json:"ref"`
	Flip bool               `json:"flip,omitempty"`
	Set  int                `json:"set,omitempty"`
}

// AcceleratedSurface continues a surface from Curves with a curvature that increases
// (KindAcceleratedSurface). Length is 0.001 to 10000 mm (default "20 mm"), and NormalDistance is
// the distance from the tangent plane (-10000 to 10000 mm, default "5 mm"). Continuity is "g2"
// (default) | "g1" | "g3". FormFactor is 0.1 to 10 (default "5"). FlowControl also takes
// "connect". The short edge tolerance of Structure defaults to "0.1 mm". TrimType is "off"
// (default) | "auto" | "curvesOnSurface". The panel uses ContinuityCheck.
type AcceleratedSurface struct {
	Curves          []AcceleratedCurve `json:"curves"`
	Length          string             `json:"length,omitempty"`
	NormalDistance  string             `json:"normalDistance,omitempty"`
	Continuity      string             `json:"continuity,omitempty"`
	FormFactor      string             `json:"formFactor,omitempty"`
	FlowControl     *FilletFlowControl `json:"flowControl,omitempty"`
	Structure       *SurfaceStructure  `json:"structure,omitempty"`
	TrimType        string             `json:"trimType,omitempty"`
	ContinuityCheck bool               `json:"continuityCheck,omitempty"`
}

// Kind reports the feature kind AcceleratedSurface creates.
func (AcceleratedSurface) Kind() string { return KindAcceleratedSurface }

// ProfileBlend makes a surface between Side1 and Side2 that goes through Profiles
// (KindProfileBlend). The sides are chains of edges, curves on a surface, or free curves. Each
// profile is an open curve from one side to the other. Continuity1 and Continuity2 are "g1"
// (default) | "g0" | "g2" | "g3"; a free curve permits only "g0". InteriorEdgeAlign aligns the
// edges between the surfaces of the result. Structure defaults to degree 5. The panel uses
// ChainSelect.
type ProfileBlend struct {
	Side1             []SurfacingEntityRef `json:"side1"`
	Side2             []SurfacingEntityRef `json:"side2"`
	Profiles          []SurfacingEntityRef `json:"profiles"`
	Continuity1       string               `json:"continuity1,omitempty"`
	Continuity2       string               `json:"continuity2,omitempty"`
	Structure         *SurfaceStructure    `json:"structure,omitempty"`
	InteriorEdgeAlign bool                 `json:"interiorEdgeAlign,omitempty"`
	ChainSelect       bool                 `json:"chainSelect,omitempty"`
}

// Kind reports the feature kind ProfileBlend creates.
func (ProfileBlend) Kind() string { return KindProfileBlend }

// TubularOffset makes a tube or a groove along PathCurves (KindTubularOffset). Surface is "tube"
// (default) | "groove" | "none". A free path needs IntersectingSurfaces, unless it makes only a
// tube and TrimType is "off".
//
// Radius is 0.01 to 1000 mm (default "100 mm"). RadiusStations replace it, with a C1 cubic
// interpolation between them. TangentOffset and NormalOffset move the tube (-1000 to 1000 mm,
// default "0 mm"); Flip uses the other side. Periodic makes a closed tube without a seam break,
// which starts at PeriodicAngle. DegreeU and SpansU of Structure are across the tube (default 3).
// TrimType is "curvesOnSurface" (default; makes only the curves) | "auto" (trims the surfaces) |
// "off".
type TubularOffset struct {
	PathCurves           []SurfacingEntityRef  `json:"pathCurves"`
	IntersectingSurfaces []SurfacingEntityRef  `json:"intersectingSurfaces,omitempty"`
	Surface              string                `json:"surface,omitempty"`
	Radius               string                `json:"radius,omitempty"`
	RadiusStations       []FilletRadiusStation `json:"radiusStations,omitempty"`
	TangentOffset        string                `json:"tangentOffset,omitempty"`
	NormalOffset         string                `json:"normalOffset,omitempty"`
	Flip                 bool                  `json:"flip,omitempty"`
	Periodic             bool                  `json:"periodic,omitempty"`
	PeriodicAngle        string                `json:"periodicAngle,omitempty"`
	Structure            *SurfaceStructure     `json:"structure,omitempty"`
	TrimType             string                `json:"trimType,omitempty"`
}

// Kind reports the feature kind TubularOffset creates.
func (TubularOffset) Kind() string { return KindTubularOffset }

// CurveBevel makes a beveled border along Curves, which are curves or edges (KindCurveBevel).
// Width and Depth (more than 0, default "1 mm") are the size of the bevel, and ExtrusionDepth
// (default "1 mm") that of the straight part. Sides is "single" (default) | "double". Corners is
// "arc" (default) | "line". Caps is "none" (default) | "start" | "end" | "both", for closed
// planar curves.
type CurveBevel struct {
	Curves         []SurfacingEntityRef `json:"curves"`
	Width          string               `json:"width,omitempty"`
	Depth          string               `json:"depth,omitempty"`
	ExtrusionDepth string               `json:"extrusionDepth,omitempty"`
	Sides          string               `json:"sides,omitempty"`
	Corners        string               `json:"corners,omitempty"`
	Caps           string               `json:"caps,omitempty"`
}

// Kind reports the feature kind CurveBevel creates.
func (CurveBevel) Kind() string { return KindCurveBevel }

// boundarySurfaceArgs is the contribution of boundary_surfaces.go to [All].
var boundarySurfaceArgs = []Arg{
	AcceleratedSurface{},
	ProfileBlend{},
	TubularOffset{},
	CurveBevel{},
}
