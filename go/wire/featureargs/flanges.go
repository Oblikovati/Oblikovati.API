// SPDX-License-Identifier: Apache-2.0

package featureargs

const (
	KindFilletFlange = "filletFlange"
	KindTubeFlange   = "tubeFlange"
	KindPanelGap     = "panelGap"
)

// FilletFlange makes a round surface and a flange along ContactCurves, a chain of edges or curves
// on a surface (KindFilletFlange). Section has the radius (0.01 to 1000 mm) and Flange the
// straight end.
//
// WallType is "normal" (default) | "draft". WallDirection, or WallDirectionRef (a work axis), is
// necessary for "draft". WallAngle is -89 to 89 deg (default "0 deg"), or WallAngleStations;
// FlipWall uses the other side. ShiftMethod is "flangeAndFillet" (default) | "filletOnly".
// RangeStart and RangeEnd are the used part of the curves (default 0 and 1). TrimType is "off"
// (default) | "auto" | "curvesOnSurface". Variable is the law that the panel edits: "" | "radius"
// | "length" | "angle" | "wallAngle". The panel uses ShowWall and ChainSelect.
type FilletFlange struct {
	ContactCurves     []SurfacingEntityRef `json:"contactCurves"`
	WallType          string               `json:"wallType,omitempty"`
	WallDirection     []float64            `json:"wallDirection,omitempty"`
	WallDirectionRef  *SurfacingEntityRef  `json:"wallDirectionRef,omitempty"`
	WallAngle         string               `json:"wallAngle,omitempty"`
	WallAngleStations []LawStation         `json:"wallAngleStations,omitempty"`
	FlipWall          bool                 `json:"flipWall,omitempty"`
	ShiftMethod       string               `json:"shiftMethod,omitempty"`
	Section           *RollSection         `json:"section,omitempty"`
	Flange            *FlangeSection       `json:"flange,omitempty"`
	Variable          string               `json:"variable,omitempty"`
	RangeStart        *float64             `json:"rangeStart,omitempty"`
	RangeEnd          *float64             `json:"rangeEnd,omitempty"`
	Structure         *SurfaceStructure    `json:"structure,omitempty"`
	TrimType          string               `json:"trimType,omitempty"`
	ShowWall          bool                 `json:"showWall,omitempty"`
	ChainSelect       bool                 `json:"chainSelect,omitempty"`
}

// Kind reports the feature kind FilletFlange creates.
func (FilletFlange) Kind() string { return KindFilletFlange }

// TubeFlange makes a round surface that starts on ContactCurves, and a flange (KindTubeFlange).
// The contact curves, Section, Structure, and TrimType are as for [FilletFlange], but there is no
// wall. The angles of Flange are -180 to 180 deg, and its type "draftAngle" needs PullDirection.
// RangeStart and RangeEnd are the used part of the curves (default 0 and 1). Variable is the law
// that the panel edits: "" | "radius" | "length" | "angle".
type TubeFlange struct {
	ContactCurves []SurfacingEntityRef `json:"contactCurves"`
	Section       *RollSection         `json:"section,omitempty"`
	Flange        *FlangeSection       `json:"flange,omitempty"`
	PullDirection []float64            `json:"pullDirection,omitempty"`
	Variable      string               `json:"variable,omitempty"`
	RangeStart    *float64             `json:"rangeStart,omitempty"`
	RangeEnd      *float64             `json:"rangeEnd,omitempty"`
	Structure     *SurfaceStructure    `json:"structure,omitempty"`
	TrimType      string               `json:"trimType,omitempty"`
}

// Kind reports the feature kind TubeFlange creates.
func (TubeFlange) Kind() string { return KindTubeFlange }

// PanelGap makes a gap with round edges and flanges between two panels (KindPanelGap).
// PrimaryCurves and SecondaryCurves are the edges of the two sides; without SecondaryCurves the
// tool splits one panel along PrimaryCurves. The curves are tangent continuous.
//
// GapDistance is 0.001 to 1000 mm (default "5 mm"), or GapStations. GapPosition is "primarySide"
// (default) | "centerLine". FlipSurfaceSide and FlipGapSide use the other sides. The sections
// default to the mode "g1Tangent", a center radius of "5 mm", and a form factor of "0.5"; a
// radius is 0.1 to 100 mm. CloseoutFlanges closes the gap and needs the two flanges. The four
// range fields are the used parts of the two sides (default 0 and 1). TrimType is "auto"
// (default) | "curvesOnSurface" | "off". GapCheck measures the gap at GapCheckSamples places (2
// to 1000, default 50) and reports errors above GapCheckThreshold (default "0.01 mm").
type PanelGap struct {
	PrimaryCurves       []SurfacingEntityRef `json:"primaryCurves"`
	SecondaryCurves     []SurfacingEntityRef `json:"secondaryCurves,omitempty"`
	GapPosition         string               `json:"gapPosition,omitempty"`
	GapDistance         string               `json:"gapDistance,omitempty"`
	GapStations         []LawStation         `json:"gapStations,omitempty"`
	FlipSurfaceSide     bool                 `json:"flipSurfaceSide,omitempty"`
	FlipGapSide         bool                 `json:"flipGapSide,omitempty"`
	PrimarySection      *RollSection         `json:"primarySection,omitempty"`
	SecondarySection    *RollSection         `json:"secondarySection,omitempty"`
	PrimaryFlange       *FlangeSection       `json:"primaryFlange,omitempty"`
	SecondaryFlange     *FlangeSection       `json:"secondaryFlange,omitempty"`
	CloseoutFlanges     bool                 `json:"closeoutFlanges,omitempty"`
	PrimaryRangeStart   *float64             `json:"primaryRangeStart,omitempty"`
	PrimaryRangeEnd     *float64             `json:"primaryRangeEnd,omitempty"`
	SecondaryRangeStart *float64             `json:"secondaryRangeStart,omitempty"`
	SecondaryRangeEnd   *float64             `json:"secondaryRangeEnd,omitempty"`
	GapCheck            bool                 `json:"gapCheck,omitempty"`
	GapCheckSamples     int                  `json:"gapCheckSamples,omitempty"`
	GapCheckThreshold   string               `json:"gapCheckThreshold,omitempty"`
	Structure           *SurfaceStructure    `json:"structure,omitempty"`
	TrimType            string               `json:"trimType,omitempty"`
}

// Kind reports the feature kind PanelGap creates.
func (PanelGap) Kind() string { return KindPanelGap }

// flangeToolArgs is the contribution of flanges.go to [All].
var flangeToolArgs = []Arg{
	FilletFlange{},
	TubeFlange{},
	PanelGap{},
}
