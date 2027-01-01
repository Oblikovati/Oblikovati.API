// SPDX-License-Identifier: Apache-2.0

package featureargs

const (
	KindIntersectSurfaces    = "intersectSurfaces"
	KindMapCurves            = "mapCurves"
	KindPedestrianProtection = "pedestrianProtection"
	KindHighlightLines       = "highlightLines"
	KindTextCurves           = "textCurves"
)

// IntersectSurfaces makes the curves where SetA and SetB meet (KindIntersectSurfaces). The sets
// have surfaces, subdivision bodies, or work planes, with one surface or body at least. Output is
// "bothSurfaces" (default) | "firstSurface"; the curves are curves on a surface, which [Trim]
// accepts. Tolerance defaults to "0.01 mm". Subdivision (default true) false refuses subdivision
// bodies. After an edit, an empty result is not an error: the curves come back when the surfaces
// meet again.
type IntersectSurfaces struct {
	SetA        []SurfacingEntityRef `json:"setA"`
	SetB        []SurfacingEntityRef `json:"setB"`
	Output      string               `json:"output,omitempty"`
	Tolerance   string               `json:"tolerance,omitempty"`
	Subdivision *bool                `json:"subdivision,omitempty"`
}

// Kind reports the feature kind IntersectSurfaces creates.
func (IntersectSurfaces) Kind() string { return KindIntersectSurfaces }

// MapCurves puts flat Curves onto Surfaces through the parameters of each surface
// (KindMapCurves). UAxis (default "x") and VAxis (default "y") are the world axes that go to U
// and V: "x" | "y" | "z". MappingType is "parameter" (default) | "arcLength". The range from
// UMin, VMin (default "0 mm") to UMax, VMax (default "10 mm") covers the surface. CreateHistory
// (default true) false gives curves that do not follow their inputs.
type MapCurves struct {
	Curves        []SurfacingEntityRef `json:"curves"`
	Surfaces      []SurfacingEntityRef `json:"surfaces"`
	UAxis         string               `json:"uAxis,omitempty"`
	VAxis         string               `json:"vAxis,omitempty"`
	MappingType   string               `json:"mappingType,omitempty"`
	UMin          string               `json:"uMin,omitempty"`
	VMin          string               `json:"vMin,omitempty"`
	UMax          string               `json:"uMax,omitempty"`
	VMax          string               `json:"vMax,omitempty"`
	CreateHistory *bool                `json:"createHistory,omitempty"`
}

// Kind reports the feature kind MapCurves creates.
func (MapCurves) Kind() string { return KindMapCurves }

// PedestrianProtection makes the curves at the height where a pedestrian touches the front of a
// vehicle (KindPedestrianProtection). Surfaces are surfaces or meshes. GroundPoint (three
// lengths) is on the ground, -1000 to 5000 mm high. PedestrianHeight is up to 2500 mm (default
// "250 mm"), and ImpactZone, the width, up to 1000 mm (default "600 mm"). Samples is 2 to 500
// (default 50). UpDirection (default [0, 0, 1]) and ImpactDirection (default [1, 0, 0]) are not
// parallel. AutoUpdate (default false) lets the curves follow the surfaces. An empty Label is the
// height.
type PedestrianProtection struct {
	Surfaces         []SurfacingEntityRef `json:"surfaces"`
	GroundPoint      []string             `json:"groundPoint,omitempty"`
	PedestrianHeight string               `json:"pedestrianHeight,omitempty"`
	ImpactZone       string               `json:"impactZone,omitempty"`
	Samples          int                  `json:"samples,omitempty"`
	UpDirection      []float64            `json:"upDirection,omitempty"`
	ImpactDirection  []float64            `json:"impactDirection,omitempty"`
	AutoUpdate       bool                 `json:"autoUpdate,omitempty"`
	Label            string               `json:"label,omitempty"`
}

// Kind reports the feature kind PedestrianProtection creates.
func (PedestrianProtection) Kind() string { return KindPedestrianProtection }

// HighlightLines makes the curves where Surfaces show the reflection of straight lights
// (KindHighlightLines). LightOrigin (three lengths, default 100 mm above the origin) and
// LightDirection (default [0, 0, 1]) place the first light. Count is 1 to 1000 (default 1). One
// light can have LightWidth, and more lights have LightSpacing (default "10 mm"). Subdivisions (1
// to 6, default 4) is the density of the search. VisualOnly shows the lines, but makes no curves.
type HighlightLines struct {
	Surfaces       []SurfacingEntityRef `json:"surfaces"`
	LightOrigin    []string             `json:"lightOrigin,omitempty"`
	LightDirection []float64            `json:"lightDirection,omitempty"`
	Count          int                  `json:"count,omitempty"`
	LightWidth     string               `json:"lightWidth,omitempty"`
	LightSpacing   string               `json:"lightSpacing,omitempty"`
	Subdivisions   int                  `json:"subdivisions,omitempty"`
	VisualOnly     bool                 `json:"visualOnly,omitempty"`
}

// Kind reports the feature kind HighlightLines creates.
func (HighlightLines) Kind() string { return KindHighlightLines }

// TextCurves makes the outlines of Text, with one body for each closed contour (KindTextCurves).
// Font (default "Arial") and Style (default "Regular") select the characters. PointSize is an
// expression (default "24"). Tracking adds space between characters (-100 to 500, in 1/1000 em).
// Origin (cm) is the start of the base line, XAxis (default [1, 0, 0]) its direction, and Normal
// (default [0, 0, 1]) that of the plane.
type TextCurves struct {
	Text      string    `json:"text"`
	Font      string    `json:"font,omitempty"`
	Style     string    `json:"style,omitempty"`
	PointSize string    `json:"pointSize,omitempty"`
	Tracking  float64   `json:"tracking,omitempty"`
	Origin    []float64 `json:"origin"`
	XAxis     []float64 `json:"xAxis,omitempty"`
	Normal    []float64 `json:"normal,omitempty"`
}

// Kind reports the feature kind TextCurves creates.
func (TextCurves) Kind() string { return KindTextCurves }

// surfaceCurveArgs is the contribution of surface_curves.go to [All].
var surfaceCurveArgs = []Arg{
	IntersectSurfaces{},
	MapCurves{},
	PedestrianProtection{},
	HighlightLines{},
	TextCurves{},
}
