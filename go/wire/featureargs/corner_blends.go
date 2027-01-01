// SPDX-License-Identifier: Apache-2.0

package featureargs

const (
	KindCornerBlend  = "cornerBlend"
	KindBallCorner   = "ballCorner"
	KindBridgeFillet = "bridgeFillet"
)

// CornerBlend fills the corner where 3 or 4 Blends meet (KindCornerBlend). With 3 blends,
// BaseSurface is necessary; with 4 it is refused. The blends must meet within 0.01 mm. To delete
// the feature gives the blends their own trims again.
//
// Continuity is "g1" (default) | "g2". The base curve is BaseCurveType "freeform" (default) |
// "fillet" (BaseRadius, 0.001 to 10000 mm, default "10 mm"). A free base curve starts at
// SideAParam and ends at SideBParam (0 to 1, default 0.5). BaseBlendControl is "formFactor"
// (default; FormFactor, 0.1 to 10, default "1") | "shape" (SideAShape and SideBShape, more than
// 0, default "1"; LockShape, default true, changes the two together). AlignBaseEdge and
// PlanarizeUHull make the base regular. EdgeShapes are the scales at the 4 sides of 4 blends
// (default 1). Structure defaults to degree 5 and one span. TrimType is "auto" (default) |
// "curvesOnSurface" | "off".
type CornerBlend struct {
	Blends           []SurfacingEntityRef `json:"blends"`
	BaseSurface      *SurfacingEntityRef  `json:"baseSurface,omitempty"`
	Continuity       string               `json:"continuity,omitempty"`
	BaseCurveType    string               `json:"baseCurveType,omitempty"`
	BaseBlendControl string               `json:"baseBlendControl,omitempty"`
	FormFactor       string               `json:"formFactor,omitempty"`
	SideAParam       *float64             `json:"sideAParam,omitempty"`
	SideBParam       *float64             `json:"sideBParam,omitempty"`
	SideAShape       string               `json:"sideAShape,omitempty"`
	SideBShape       string               `json:"sideBShape,omitempty"`
	LockShape        *bool                `json:"lockShape,omitempty"`
	BaseRadius       string               `json:"baseRadius,omitempty"`
	AlignBaseEdge    bool                 `json:"alignBaseEdge,omitempty"`
	PlanarizeUHull   bool                 `json:"planarizeUHull,omitempty"`
	EdgeShapes       []float64            `json:"edgeShapes,omitempty"`
	Structure        *SurfaceStructure    `json:"structure,omitempty"`
	TrimType         string               `json:"trimType,omitempty"`
	Tolerances       *BuildTolerances     `json:"tolerances,omitempty"`
}

// Kind reports the feature kind CornerBlend creates.
func (CornerBlend) Kind() string { return KindCornerBlend }

// BallCorner makes a smooth corner between three fillets and a primary surface (KindBallCorner).
// Fillets are exactly 3, in the sequence of the edges. PrimarySurface has two edges on two of
// them.
//
// StartEdgeRatio and EndEdgeRatio (0 to 1, default 0.7) tell where the corner starts on the
// fillets. LockFourthEdge (default true) uses them for the fourth edge too; false reads
// FourthStartRatio and FourthEndRatio. BuildSurface false makes only the trims. Continuity is
// "g1" (default) | "g0" | "g2". MaxNewSpans is 1 to 100 (default 10). CenterAdjust moves the
// center by CenterHeight. Structure defaults to degree 3 and one span; U goes along the sides.
// TrimType is "auto" (default) | "curvesOnSurface" | "off". The panel uses ShowHelperCurves and
// ContinuityCheck.
type BallCorner struct {
	Fillets          []SurfacingEntityRef `json:"fillets"`
	PrimarySurface   SurfacingEntityRef   `json:"primarySurface"`
	StartEdgeRatio   *float64             `json:"startEdgeRatio,omitempty"`
	EndEdgeRatio     *float64             `json:"endEdgeRatio,omitempty"`
	LockFourthEdge   *bool                `json:"lockFourthEdge,omitempty"`
	FourthStartRatio *float64             `json:"fourthStartRatio,omitempty"`
	FourthEndRatio   *float64             `json:"fourthEndRatio,omitempty"`
	BuildSurface     *bool                `json:"buildSurface,omitempty"`
	Continuity       string               `json:"continuity,omitempty"`
	MaxNewSpans      int                  `json:"maxNewSpans,omitempty"`
	CenterAdjust     bool                 `json:"centerAdjust,omitempty"`
	CenterHeight     string               `json:"centerHeight,omitempty"`
	Structure        *SurfaceStructure    `json:"structure,omitempty"`
	TrimType         string               `json:"trimType,omitempty"`
	ShowHelperCurves bool                 `json:"showHelperCurves,omitempty"`
	ContinuityCheck  bool                 `json:"continuityCheck,omitempty"`
}

// Kind reports the feature kind BallCorner creates.
func (BallCorner) Kind() string { return KindBallCorner }

// BridgeFillet makes a fillet that touches SetA, SetB, and Bridge; the geometry gives its radius
// (KindBridgeFillet). FlipFillet uses the other solution. BridgeCurve adds the contact curve on
// the bridge. BridgeTreatment is "none" (default) | "invisible" | "template" (visible, but a pick
// does not find it). TrimType is "off" (default) | "auto" | "curvesOnSurface". ContinuityA and
// ContinuityB are "g1" (default) | "g2"; BezierAcross makes one span across the fillet and needs
// "g2". RangeStart and RangeEnd are the used part (default 0 and 1). Structure defaults to degree
// 5.
type BridgeFillet struct {
	SetA            []SurfacingEntityRef `json:"setA"`
	SetB            []SurfacingEntityRef `json:"setB"`
	Bridge          []SurfacingEntityRef `json:"bridge"`
	FlipFillet      bool                 `json:"flipFillet,omitempty"`
	BridgeCurve     bool                 `json:"bridgeCurve,omitempty"`
	BridgeTreatment string               `json:"bridgeTreatment,omitempty"`
	TrimType        string               `json:"trimType,omitempty"`
	ContinuityA     string               `json:"continuityA,omitempty"`
	ContinuityB     string               `json:"continuityB,omitempty"`
	BezierAcross    bool                 `json:"bezierAcross,omitempty"`
	FlowControl     *FilletFlowControl   `json:"flowControl,omitempty"`
	RangeStart      *float64             `json:"rangeStart,omitempty"`
	RangeEnd        *float64             `json:"rangeEnd,omitempty"`
	Structure       *SurfaceStructure    `json:"structure,omitempty"`
}

// Kind reports the feature kind BridgeFillet creates.
func (BridgeFillet) Kind() string { return KindBridgeFillet }

// cornerBlendArgs is the contribution of corner_blends.go to [All].
var cornerBlendArgs = []Arg{
	CornerBlend{},
	BallCorner{},
	BridgeFillet{},
}
