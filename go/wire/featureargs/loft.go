// SPDX-License-Identifier: Apache-2.0

package featureargs

// The loft feature and its nested wire helpers (#1709 promotes the composite loft kind from the
// host's opaque json.RawMessage path to a typed struct an add-in can build with compile checks).

const KindLoft = "loft"

// LoftSection is one cross-section the loft blends through: a sketch profile, an apex point
// ([x,y] on the sketch plane), a body-face section (FaceRef), an open curve/edge addressed
// by (FeatureID, EdgeRef), or a closed loop of a 3D sketch. For the loop, Sketch3DIndex names
// the 3D sketch, ProfileIndex is the index that sketch3d.profiles gives, and the host ignores
// SketchIndex.
type LoftSection struct {
	SketchIndex  int       `json:"sketchIndex"`
	ProfileIndex int       `json:"profileIndex"`
	Point        []float64 `json:"point,omitempty"`     // [x,y] on the sketch plane → an apex (point) section
	FaceRef      string    `json:"faceRef,omitempty"`   // a body-face reference key → a face section (Tangent/Smooth)
	FeatureID    uint64    `json:"featureId,omitempty"` // optional producer feature id for open curve/edge sections
	EdgeRef      string    `json:"edgeRef,omitempty"`   // optional B-Rep edge or 3D curve reference key
	// Sketch3DIndex is a pointer because 0 is the first 3D sketch.
	Sketch3DIndex *int `json:"sketch3dIndex,omitempty"`
}

// LoftEnd is a loft end-section condition: how the surface leaves the first (or arrives at the
// last) section. "angle"/"direction" tilt the takeoff by Angle, weighted by Impact.
type LoftEnd struct {
	Condition string  `json:"condition,omitempty"`
	Angle     string  `json:"angle,omitempty"`
	Impact    float64 `json:"impact,omitempty"`
	Reversed  bool    `json:"reversed,omitempty"`
}

// LoftRail identifies a loft guide polyline (rail, centerline, or map curve): either an open path
// in a sketch, or an explicit model-space [x,y,z] point list (Points overrides the path).
type LoftRail struct {
	PathSketchIndex int         `json:"pathSketchIndex"`
	PathIndex       int         `json:"pathIndex"`
	Points          [][]float64 `json:"points,omitempty"`
}

// LoftAreaStop is one area-graph control point: at fraction t (0..1 along the loft) the
// cross-section area is scaled by Scale.
type LoftAreaStop struct {
	T     float64 `json:"t"`
	Scale float64 `json:"scale"`
}

// Loft blends two or more cross-sections into a solid or Class-A surface, optionally guided
// by rails, a centerline, map curves, an area graph, end conditions, and Class-A crown/flow/
// structure controls (KindLoft). Dimensional and scalar fields accept ScalarParameter expressions.
type Loft struct {
	Sections        []LoftSection  `json:"sections"`
	Closed          bool           `json:"closed,omitempty"`
	Operation       string         `json:"operation,omitempty"`
	First           *LoftEnd       `json:"first,omitempty"`
	Last            *LoftEnd       `json:"last,omitempty"`
	Rails           []LoftRail     `json:"rails,omitempty"`
	Centerline      *LoftRail      `json:"centerline,omitempty"`
	AreaGraph       []LoftAreaStop `json:"areaGraph,omitempty"`
	MapCurves       []LoftRail     `json:"mapCurves,omitempty"`
	CrownMode       string         `json:"crownMode,omitempty"`       // "none" | "proportional" | "constant" | "tangent"
	CrownValue      string         `json:"crownValue,omitempty"`      // ScalarParameter expression (e.g. "5 mm", "0.1 * d0")
	CrownShape      string         `json:"crownShape,omitempty"`      // "smooth" | "linear" | "peak"
	CrownPosition   string         `json:"crownPosition,omitempty"`   // ScalarParameter expression in [0, 1]
	CrownFlip       bool           `json:"crownFlip,omitempty"`       // flip crown normal direction
	FlowStart       string         `json:"flowStart,omitempty"`       // "default" | "extend" | "connectEnds"
	FlowEnd         string         `json:"flowEnd,omitempty"`         // "default" | "extend" | "connectEnds"
	ExplicitControl bool           `json:"explicitControl,omitempty"` // enable explicit NURBS degree/span controls
	DegreeU         int            `json:"degreeU,omitempty"`         // explicit U degree (1..7)
	DegreeV         int            `json:"degreeV,omitempty"`         // explicit V degree (1..7)
	Rebuild         bool           `json:"rebuild,omitempty"`         // rebuild sections uniformly before lofting
	RebuildSpans    int            `json:"rebuildSpans,omitempty"`    // target span count when Rebuild is true
	Topology        string         `json:"topology,omitempty"`        // "single" | "bezierPatches"
	MinSpanLength   string         `json:"minSpanLength,omitempty"`   // ScalarParameter expression (minimum span length)
}

// Kind reports the feature kind Loft creates.
func (Loft) Kind() string { return KindLoft }

// loftArgs is the loft family's contribution to [All].
var loftArgs = []Arg{Loft{}}
