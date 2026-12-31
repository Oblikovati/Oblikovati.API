// SPDX-License-Identifier: Apache-2.0

package featureargs

// Curves that lie on a surface: parallel plane sections, and a curve drawn on one face.
// Expression fields accept a ScalarParameter expression string (e.g. "10 mm").

const (
	KindContourSections = "contourSections"
	KindCurveOnSurface  = "curveOnSurface"
)

// ContourSections makes the section curves of surfaces at parallel planes as one feature
// (KindContourSections). The planes come from PlaneRef (a work plane or a planar face), or from
// Origin [x,y,z] cm (default the origin) and Normal (default +Z); do not give both. The planes
// are StepSize (default "10 mm") apart along the normal. PlaneCount (default 1) starts at the
// origin; RangeStart with RangeEnd replaces it, and both ends of the range can have a plane.
// The curves of each plane are in SurfaceReport.Sections of the outputs.
type ContourSections struct {
	Surfaces   []SurfacingEntityRef `json:"surfaces"`
	PlaneRef   string               `json:"planeRef,omitempty"`
	Origin     []float64            `json:"origin,omitempty"`
	Normal     []float64            `json:"normal,omitempty"`
	PlaneCount *int                 `json:"planeCount,omitempty"`
	StepSize   string               `json:"stepSize,omitempty"`
	RangeStart string               `json:"rangeStart,omitempty"`
	RangeEnd   string               `json:"rangeEnd,omitempty"`
}

// Kind reports the feature kind ContourSections creates.
func (ContourSections) Kind() string { return KindContourSections }

// CurveOnSurface draws a curve on one face (KindCurveOnSurface). Give UVPoints (surface
// parameters) or Points ([x,y,z] cm, on the surface), not both. Mode is "editPoints" (default,
// the curve goes through the points) or "controlPoints". Degree is 1 to 9 (default 3). Usage is
// "geometry" (default) or "visual"; a visual curve cannot trim.
type CurveOnSurface struct {
	Surface  SurfacingEntityRef `json:"surface"`
	UVPoints [][]float64        `json:"uvPoints,omitempty"`
	Points   [][]float64        `json:"points,omitempty"`
	Mode     string             `json:"mode,omitempty"`
	Degree   *int               `json:"degree,omitempty"`
	Closed   bool               `json:"closed,omitempty"`
	Usage    string             `json:"usage,omitempty"`
}

// Kind reports the feature kind CurveOnSurface creates.
func (CurveOnSurface) Kind() string { return KindCurveOnSurface }

// surfaceSectionArgs is the contribution of the curves on surfaces to [All].
var surfaceSectionArgs = []Arg{ContourSections{}, CurveOnSurface{}}
