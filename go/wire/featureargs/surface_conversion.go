// SPDX-License-Identifier: Apache-2.0

package featureargs

const (
	KindCombineSurfaces = "combineSurfaces"
	KindConvertSurface  = "convertSurface"
	KindCloseObject     = "closeObject"
)

// CombineSurfaces replaces 2 or more Surfaces by one fitted surface (KindCombineSurfaces). It is
// not [Combine], the boolean of solids. The outline of the surfaces has four sides; a turn of
// more than 30 deg is a corner. Edge 1 is the one at the smallest U, and the next edges go
// counter-clockwise.
//
// DegreeU, DegreeV (1 to 11, default 3), SpansU, and SpansV (1 to 100, default 3) divide the
// result. CVGuideEdge (1 to 4, 0 = none) is the edge that the rows of control points follow.
// SmoothU and SmoothV are 0 to 1. AutoSmoothU and AutoSmoothV use the largest smoothing with a
// deviation up to MaxSmoothingDeviation (0.0001 to 10 mm, default "1 mm"). Extend has a length
// for each edge (-100 to 100 mm). LockU and LockV keep the parameters of the inputs. BezierStrips
// makes one surface for each span. NormalFlipped turns the normal. HideInputs defaults to true.
// UseConstructionOptions (default true) uses the tolerances of the document; false needs
// Tolerances. The panel uses ShowDeviation.
type CombineSurfaces struct {
	Surfaces               []SurfacingEntityRef `json:"surfaces"`
	DegreeU                int                  `json:"degreeU,omitempty"`
	DegreeV                int                  `json:"degreeV,omitempty"`
	SpansU                 int                  `json:"spansU,omitempty"`
	SpansV                 int                  `json:"spansV,omitempty"`
	CVGuideEdge            int                  `json:"cvGuideEdge,omitempty"`
	SmoothU                float64              `json:"smoothU,omitempty"`
	SmoothV                float64              `json:"smoothV,omitempty"`
	AutoSmoothU            bool                 `json:"autoSmoothU,omitempty"`
	AutoSmoothV            bool                 `json:"autoSmoothV,omitempty"`
	MaxSmoothingDeviation  string               `json:"maxSmoothingDeviation,omitempty"`
	Extend                 []string             `json:"extend,omitempty"`
	LockU                  bool                 `json:"lockU,omitempty"`
	LockV                  bool                 `json:"lockV,omitempty"`
	BezierStrips           bool                 `json:"bezierStrips,omitempty"`
	NormalFlipped          bool                 `json:"normalFlipped,omitempty"`
	HideInputs             *bool                `json:"hideInputs,omitempty"`
	UseConstructionOptions *bool                `json:"useConstructionOptions,omitempty"`
	Tolerances             *BuildTolerances     `json:"tolerances,omitempty"`
	ShowDeviation          bool                 `json:"showDeviation,omitempty"`
}

// Kind reports the feature kind CombineSurfaces creates.
func (CombineSurfaces) Kind() string { return KindCombineSurfaces }

// ConvertSurface changes the form of Targets, which are surfaces (KindConvertSurface). Operation
// selects the other inputs. KeepOriginals (default true) is not for "planarizeHull".
//
//   - "toBezier": makes one surface for each span, and keeps the trims.
//   - "trimConvert": makes a surface without trims from a region with four sides and no hole.
//     DegreeU, DegreeV (1 to 9, default 3), SpansU, SpansV (1 to 100, default 5), SwapUV, and
//     Extend.
//   - "planarizeHull": puts rows of control points into a plane. HullType is "single" (default;
//     the row Row of RowDirection "u", default, or "v") | "uAndV" (Iterations, 1 to 20, default
//     3) | "allU" | "allV". Plane is "direction" (default; PlaneNormal) | "bestFit" | "workPlane"
//     (PlaneRef). Projection is "adaptive" (default) | "closestPoint" | "closestBoundary".
//     IncludeEdges also moves the rows at the edges.
type ConvertSurface struct {
	Operation     string               `json:"operation"`
	Targets       []SurfacingEntityRef `json:"targets"`
	KeepOriginals *bool                `json:"keepOriginals,omitempty"`
	DegreeU       int                  `json:"degreeU,omitempty"`
	DegreeV       int                  `json:"degreeV,omitempty"`
	SpansU        int                  `json:"spansU,omitempty"`
	SpansV        int                  `json:"spansV,omitempty"`
	SwapUV        bool                 `json:"swapUv,omitempty"`
	Extend        bool                 `json:"extend,omitempty"`
	HullType      string               `json:"hullType,omitempty"`
	RowDirection  string               `json:"rowDirection,omitempty"`
	Row           int                  `json:"row,omitempty"`
	Plane         string               `json:"plane,omitempty"`
	PlaneNormal   []float64            `json:"planeNormal,omitempty"`
	PlaneRef      string               `json:"planeRef,omitempty"`
	Projection    string               `json:"projection,omitempty"`
	Iterations    int                  `json:"iterations,omitempty"`
	IncludeEdges  bool                 `json:"includeEdges,omitempty"`
}

// Kind reports the feature kind ConvertSurface creates.
func (ConvertSurface) Kind() string { return KindConvertSurface }

// CloseObject closes or opens Target, a curve with 3 or more control points or a surface without
// trims (KindCloseObject). Direction is "u" | "v", and is necessary for a surface. Operation is
// "auto" (default; an open object closes, and a periodic one opens) | "close" | "open".
// PreserveShape adds a span with a G2 joint, thus the old part keeps its shape.
type CloseObject struct {
	Target        SurfacingEntityRef `json:"target"`
	Direction     string             `json:"direction,omitempty"`
	Operation     string             `json:"operation,omitempty"`
	PreserveShape bool               `json:"preserveShape,omitempty"`
}

// Kind reports the feature kind CloseObject creates.
func (CloseObject) Kind() string { return KindCloseObject }

// conversionArgs is the contribution of surface_conversion.go to [All].
var conversionArgs = []Arg{
	CombineSurfaces{},
	ConvertSurface{},
	CloseObject{},
}
