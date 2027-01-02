// SPDX-License-Identifier: Apache-2.0

package featureargs

// The direct-edit / modify feature kinds (#1709): combine, thicken, trim, the face direct edits
// (move/offset/delete/split), simplify, and unwrap. Body inputs are indices (model.tree body
// order); face inputs are reference keys (get_reference_keys).

const (
	KindCombine    = "combine"
	KindThicken    = "thicken"
	KindTrim       = "trim"
	KindMoveFace   = "moveFace"
	KindFaceOffset = "faceOffset"
	KindDeleteFace = "deleteFace"
	KindSplit      = "split"
	KindSimplify   = "simplify"
	KindUnwrap     = "unwrap"
)

// Combine booleans a base solid body against one or more tool bodies (KindCombine).
type Combine struct {
	TargetIndex int `json:"targetIndex"`
	ToolIndex   int `json:"toolIndex"`
	// ToolIndices booleans the base against SEVERAL tool bodies in one feature (#1894), the way
	// the reference CAD API's CombineDefinition takes a collection. Splitting them into N features instead
	// changes both the tree and the boolean order, which a cut against overlapping tools can see.
	// Takes precedence over ToolIndex; give one or the other.
	ToolIndices []int  `json:"toolIndices,omitempty"`
	Operation   string `json:"operation"`
	// KeepToolBodies leaves the tool bodies in the part after the boolean instead of consuming
	// them (the reference CAD API's KeepToolBodies), so one tool can go on to cut something else. Default
	// false, which is the ordinary consuming combine.
	KeepToolBodies bool `json:"keepToolBodies,omitempty"`
}

// Kind reports the feature kind Combine creates.
func (Combine) Kind() string { return KindCombine }

// Thicken thickens a surface body into a solid — or, with Operation surface, offsets it as a
// surface (KindThicken). Direction (positive|negative|symmetric, default positive per the reference CAD API)
// picks the offset side(s); Operation (join|cut|intersect|surface) picks the output; FaceRefs
// thickens a subset (empty = whole body); CreateVerticalSurfaces (default true) closes subset
// boundaries with side walls. AutomaticFaceChain / AutomaticBlending are accepted for parity but,
// since selection is explicit, are not geometrically applied. Approximation is accepted for #331
// parity; the kernel computes the exact offset (#1876).
type Thicken struct {
	Thickness              string   `json:"thickness"`
	Approximation          string   `json:"approximation,omitempty"`
	Direction              string   `json:"direction,omitempty"`
	Operation              string   `json:"operation,omitempty"`
	FaceRefs               []string `json:"faceRefs,omitempty"`
	CreateVerticalSurfaces *bool    `json:"createVerticalSurfaces,omitempty"`
	AutomaticFaceChain     bool     `json:"automaticFaceChain,omitempty"`
	AutomaticBlending      bool     `json:"automaticBlending,omitempty"`
}

// Kind reports the feature kind Thicken creates.
func (Thicken) Kind() string { return KindThicken }

// Trim trims a surface body with a cutting tool, keeping one side or dividing regions (KindTrim).
// The target is addressed by TargetFaceKey/TargetBodyKey (preferred) or the running surface body.
// The tool is one of: an explicit plane (Origin+Normal), a work plane / planar face / curve-on-surface
// (ToolRef), a surface body (ToolBodyIndex), or a sketch curve (ToolSketchIndex+ToolLineIndex).
// TrimMode selects "keepInside", "keepOutside", or "divide" (superseding KeepPositive when set);
// ProjectionDirection (optional vector) projects 3D curve tools onto the target face; Extend
// extrapolates open trim curves to the face boundary.
//
// RegionPins select regions by a point in each and replace TrimMode. Stages are more trims, in
// sequence. LimitProjection is how far a curve is projected (default "0 mm" = no limit).
type Trim struct {
	TargetBodyKey       string    `json:"targetBodyKey,omitempty"`
	TargetFaceKey       string    `json:"targetFaceKey,omitempty"`
	Origin              []float64 `json:"origin,omitempty"`
	Normal              []float64 `json:"normal,omitempty"`
	KeepPositive        bool      `json:"keepPositive,omitempty"`
	ToolRef             string    `json:"toolRef,omitempty"`
	ToolBodyIndex       *int      `json:"toolBodyIndex,omitempty"`
	ToolSketchIndex     *int      `json:"toolSketchIndex,omitempty"`
	ToolLineIndex       int       `json:"toolLineIndex,omitempty"`
	TrimMode            string    `json:"trimMode,omitempty"`
	ProjectionDirection []float64 `json:"projectionDirection,omitempty"`
	Extend              bool      `json:"extend,omitempty"`

	RegionPins      []RegionPin `json:"regionPins,omitempty"`
	Stages          []TrimStage `json:"stages,omitempty"`
	LimitProjection string      `json:"limitProjection,omitempty"`
}

// Kind reports the feature kind Trim creates.
func (Trim) Kind() string { return KindTrim }

// MoveFace moves picked faces by a translation, or rotates them about an axis (#331) (KindMoveFace).
type MoveFace struct {
	FaceRefs    []string  `json:"faceRefs"`
	Translation []float64 `json:"translation,omitempty"`
	AxisPoint   []float64 `json:"axisPoint,omitempty"`
	AxisDir     []float64 `json:"axisDir,omitempty"`
	Angle       string    `json:"angle,omitempty"`
}

// Kind reports the feature kind MoveFace creates.
func (MoveFace) Kind() string { return KindMoveFace }

// FaceOffset offsets picked faces by a distance (KindFaceOffset). Approximation is accepted for
// #331 parity; the kernel computes the exact offset.
type FaceOffset struct {
	FaceRefs      []string `json:"faceRefs"`
	Distance      string   `json:"distance,omitempty"`
	Approximation string   `json:"approximation,omitempty"`
}

// Kind reports the feature kind FaceOffset creates.
func (FaceOffset) Kind() string { return KindFaceOffset }

// DeleteFace deletes picked faces (KindDeleteFace). Heal (default false, matching the reference CAD API's
// DeleteFaceFeatures.Add) extends the neighbouring faces to close the opening; when false the
// faces are removed leaving an open surface body. Selecting the faces of an internal void shell
// instead removes that void and restores mass (the FaceShell arm) (#1884).
type DeleteFace struct {
	FaceRefs []string `json:"faceRefs"`
	Heal     bool     `json:"heal,omitempty"`
}

// Kind reports the feature kind DeleteFace creates.
func (DeleteFace) Kind() string { return KindDeleteFace }

// Split splits picked faces along their intersections (KindSplit).
type Split struct {
	FaceRefs []string `json:"faceRefs"`
}

// Kind reports the feature kind Split creates.
func (Split) Kind() string { return KindSplit }

// Simplify removes and heals selected faces and/or fills internal voids (KindSimplify).
type Simplify struct {
	FaceRefs  []string `json:"faceRefs,omitempty"`
	FillVoids bool     `json:"fillVoids,omitempty"`
}

// Kind reports the feature kind Simplify creates.
func (Simplify) Kind() string { return KindSimplify }

// Unwrap flattens a cylindrical face into a flat sheet patch (KindUnwrap).
type Unwrap struct {
	FaceRef string `json:"faceRef"`
}

// Kind reports the feature kind Unwrap creates.
func (Unwrap) Kind() string { return KindUnwrap }

// modifyArgs is the modify family's contribution to [All].
var modifyArgs = []Arg{
	Combine{}, Thicken{}, Trim{}, MoveFace{}, FaceOffset{},
	DeleteFace{}, Split{}, Simplify{}, Unwrap{},
}
