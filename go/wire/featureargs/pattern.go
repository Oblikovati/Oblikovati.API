// SPDX-License-Identifier: Apache-2.0

package featureargs

// The pattern feature kinds (#1709): rectangular grid, circular array, mirror, and sketch-driven.
// Source features are named as shown in model.tree; the layout is numeric (counts, steps, axis,
// plane normal). Counts have both a numeric and a parameter-expression form (the Expr form wins).

const (
	KindPatternRectangular  = "patternRectangular"
	KindPatternCircular     = "patternCircular"
	KindMirror              = "mirror"
	KindPatternSketchDriven = "patternSketchDriven"
)

// PatternBoundary is the optional pattern-clipping boundary (M20-F18): a closed loop of 3D points
// (cm) projected into the plane through PlaneOrigin with PlaneNormal; an occurrence is dropped when
// its Inclusion point falls outside the loop.
type PatternBoundary struct {
	PlaneOrigin []float64   `json:"planeOrigin,omitempty"`
	PlaneNormal []float64   `json:"planeNormal"`
	Polygon     [][]float64 `json:"polygon"`
	Inclusion   string      `json:"inclusion,omitempty"`
}

// PatternPlacement is the shared occurrence-placement option set of the rectangular and circular
// patterns (spacing/compute/orientation/positioning + an optional clipping boundary). It is
// embedded so its fields stay flat on the wire.
type PatternPlacement struct {
	SpacingType       string           `json:"spacingType,omitempty"`
	ComputeType       string           `json:"computeType,omitempty"`
	Orientation       string           `json:"orientation,omitempty"`
	PositioningMethod string           `json:"positioningMethod,omitempty"`
	Boundary          *PatternBoundary `json:"boundary,omitempty"`
	// SuppressedElements drops individual occurrences from the pattern by element index
	// (#1889). Element 0 is the seed — the source features' own material, which the recipe
	// already applied before the pattern ran — so it cannot be suppressed here; suppress the
	// source feature instead. Indices survive a count change, so an occurrence stays dropped
	// while the pattern is resized.
	SuppressedElements []int `json:"suppressedElements,omitempty"`
}

// PatternRectangular replicates features on a rectangular grid (KindPatternRectangular).
//
// Sources (bodies, surfaces, or curves) replaces SourceFeatures, which is then empty. StepX and
// StepY are then in PlaneRef: "xy" | "xz" | "yz" or a work plane; empty is the construction
// plane. OffsetX and OffsetY are a length that each step adds. ScaleX and ScaleY (0.01 to 100,
// default "1") are the scale of each step, and ScalePosition also applies it to the distance.
// StaggerX and StaggerY shift each second row by half a step. MirrorX and MirrorY mirror each
// second copy.
type PatternRectangular struct {
	SourceFeatures []string  `json:"sourceFeatures"`
	CountX         int       `json:"countX,omitempty"`
	CountY         int       `json:"countY,omitempty"`
	CountXExpr     string    `json:"countXExpr,omitempty"`
	CountYExpr     string    `json:"countYExpr,omitempty"`
	StepX          []float64 `json:"stepX,omitempty"`
	StepY          []float64 `json:"stepY,omitempty"`
	// MidPlaneX/MidPlaneY spread that direction's occurrences to BOTH sides of the seed
	// instead of running one way from it (#1889). The seed does not move. With an even
	// count the two sides cannot match, and the extra occurrence goes on the step's own
	// side — reverse the step to put it on the other.
	MidPlaneX bool `json:"midPlaneX,omitempty"`
	MidPlaneY bool `json:"midPlaneY,omitempty"`
	PatternPlacement

	Sources       []SurfacingEntityRef `json:"sources,omitempty"`
	PlaneRef      string               `json:"planeRef,omitempty"`
	OffsetX       string               `json:"offsetX,omitempty"`
	OffsetY       string               `json:"offsetY,omitempty"`
	ScaleX        string               `json:"scaleX,omitempty"`
	ScaleY        string               `json:"scaleY,omitempty"`
	ScalePosition bool                 `json:"scalePosition,omitempty"`
	StaggerX      bool                 `json:"staggerX,omitempty"`
	StaggerY      bool                 `json:"staggerY,omitempty"`
	MirrorX       bool                 `json:"mirrorX,omitempty"`
	MirrorY       bool                 `json:"mirrorY,omitempty"`
}

// Kind reports the feature kind PatternRectangular creates.
func (PatternRectangular) Kind() string { return KindPatternRectangular }

// PatternCircular replicates features in a circular array about an axis (KindPatternCircular).
//
// Sources (bodies, surfaces, or curves) replaces SourceFeatures, which is then empty. The feature
// keeps RotateDuplicates, FitToCircle, GrowRadially, and CenterOriginal (default true), but a
// host that does not know their effect must give a warning.
type PatternCircular struct {
	SourceFeatures []string  `json:"sourceFeatures"`
	Count          int       `json:"count,omitempty"`
	CountExpr      string    `json:"countExpr,omitempty"`
	Angle          string    `json:"angle,omitempty"`
	AxisPoint      []float64 `json:"axisPoint,omitempty"`
	AxisDir        []float64 `json:"axisDir,omitempty"`
	// MidPlane sweeps the occurrences to both sides of the seed rather than all one way
	// round the axis (#1889); see [PatternRectangular.MidPlaneX] for the even-count rule.
	MidPlane bool `json:"midPlane,omitempty"`
	PatternPlacement

	Sources          []SurfacingEntityRef `json:"sources,omitempty"`
	RotateDuplicates bool                 `json:"rotateDuplicates,omitempty"`
	FitToCircle      bool                 `json:"fitToCircle,omitempty"`
	GrowRadially     bool                 `json:"growRadially,omitempty"`
	CenterOriginal   *bool                `json:"centerOriginal,omitempty"`
}

// Kind reports the feature kind PatternCircular creates.
func (PatternCircular) Kind() string { return KindPatternCircular }

// Mirror mirrors features, solid bodies, or surface bodies across a plane (KindMirror).
// WorkPlaneRef binds the mirror plane associatively to a Part work plane ("plane/N" or
// "origin/plane/xz"); Origin/Normal remain supported for explicit planes. SourceFeatureIDs
// addresses source features by immutable id (preferred over mutable SourceFeatures names);
// IncludedSurfaceKeys lists persistent surface body keys mirrored alongside or instead of solids.
type Mirror struct {
	SourceFeatures      []string  `json:"sourceFeatures"`
	SourceFeatureIDs    []uint64  `json:"sourceFeatureIds,omitempty"`
	WorkPlaneRef        string    `json:"workPlaneRef,omitempty"`
	IncludedSurfaceKeys []string  `json:"includedSurfaceKeys,omitempty"`
	Origin              []float64 `json:"origin,omitempty"`
	Normal              []float64 `json:"normal,omitempty"`
	// Mode picks what is reflected: "features" (default) re-applies the source features'
	// own tools on the far side of the plane; "body" reflects the whole running solid,
	// which is how a symmetric part is usually built (#1890). The reference CAD API spells the same
	// choice MirrorFeature.MirrorOfBody.
	Mode string `json:"mode,omitempty"`
	// RemoveOriginal keeps only the reflected half, discarding the source — how a handed
	// variant is made. Body mode only, matching the reference CAD API, where RemoveOriginal "only
	// applies if MirrorOfBody is True".
	RemoveOriginal bool `json:"removeOriginal,omitempty"`
	// Operation is how the reflection joins the model: "newBody" (default) leaves it a
	// separate solid, "join" unions it with the original into one. Body mode only, again
	// matching the reference CAD API's restriction to kNewBodyOperation / kJoinOperation.
	Operation string `json:"operation,omitempty"`
}

// Kind reports the feature kind Mirror creates.
func (Mirror) Kind() string { return KindMirror }

// PatternSketchDriven replicates features at a set of placement points (KindPatternSketchDriven).
type PatternSketchDriven struct {
	SourceFeatures []string    `json:"sourceFeatures"`
	Points         [][]float64 `json:"points"`
}

// Kind reports the feature kind PatternSketchDriven creates.
func (PatternSketchDriven) Kind() string { return KindPatternSketchDriven }

// patternArgs is the pattern family's contribution to [All].
var patternArgs = []Arg{
	PatternRectangular{}, PatternCircular{}, Mirror{}, PatternSketchDriven{},
}
