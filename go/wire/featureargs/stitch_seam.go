// SPDX-License-Identifier: Apache-2.0

package featureargs

const (
	KindStitchAndSeam = "stitchAndSeam"
	KindUnstitch      = "unstitch"
)

// SeamSide switches the parts of one side of a [StitchAndSeam]. Each is true by default.
type SeamSide struct {
	Bulge  *bool `json:"bulge,omitempty"`
	Groove *bool `json:"groove,omitempty"`
	Stitch *bool `json:"stitch,omitempty"`
}

// StitchAndSeam makes a sewn seam along Curves, which are shared edges or curves on a surface
// (KindStitchAndSeam). It does not join bodies; see [Stitch].
//
// SeamType is "french" (default) | "single" | "double" | "piped". SeamOffset is -100 to 100 mm
// (default "10 mm"), SeamDepth 0 to 50 mm (default "1 mm"), SeamShape 0 to 2 (default 1), and
// SeamGap 0 to 100 mm (default "0 mm"). BulgeSize (0 to 50 mm, default "1 mm") and GrooveSize
// (0.1 to 50 mm, default "2 mm") are for the two sides. FlipSeamSide, FlipSurfaceSide,
// FlipDirection, and FlipStitch use the other side or direction.
//
// StitchLength (default "10 mm"), StitchSpacing (default "1 mm"), StitchAngle (-90 to 90 deg,
// default "0 deg"), StitchTautness (0 to 1, default 0.5), and StitchDiameter (default "1 mm")
// shape the stitches. QuickStitch (default true) shows simple stitches, and TrimStitches (default
// true) cuts them at the surfaces. Jitter moves them by JitterAmount (0 to 1); the same
// JitterSeed always gives the same result.
//
// RangeStart and RangeEnd are the used part (default 0 and 1); on a closed curve the start can be
// after the end. FlowControl also takes "stop" and "taper", with ExtensionLength and TaperLength
// (default "10 mm"). FlowInterior applies it between the curves too. TrimType is "auto" (default)
// | "curvesOnSurface" | "off".
type StitchAndSeam struct {
	Curves          []SurfacingEntityRef `json:"curves"`
	SeamType        string               `json:"seamType,omitempty"`
	SeamOffset      string               `json:"seamOffset,omitempty"`
	SeamDepth       string               `json:"seamDepth,omitempty"`
	SeamShape       *float64             `json:"seamShape,omitempty"`
	SeamGap         string               `json:"seamGap,omitempty"`
	FlipSeamSide    bool                 `json:"flipSeamSide,omitempty"`
	FlipSurfaceSide bool                 `json:"flipSurfaceSide,omitempty"`
	FlipDirection   bool                 `json:"flipDirection,omitempty"`
	FlipStitch      bool                 `json:"flipStitch,omitempty"`
	BulgeSize       string               `json:"bulgeSize,omitempty"`
	GrooveSize      string               `json:"grooveSize,omitempty"`
	SideA           *SeamSide            `json:"sideA,omitempty"`
	SideB           *SeamSide            `json:"sideB,omitempty"`
	StitchLength    string               `json:"stitchLength,omitempty"`
	StitchSpacing   string               `json:"stitchSpacing,omitempty"`
	StitchAngle     string               `json:"stitchAngle,omitempty"`
	StitchTautness  *float64             `json:"stitchTautness,omitempty"`
	StitchDiameter  string               `json:"stitchDiameter,omitempty"`
	QuickStitch     *bool                `json:"quickStitch,omitempty"`
	TrimStitches    *bool                `json:"trimStitches,omitempty"`
	Jitter          bool                 `json:"jitter,omitempty"`
	JitterAmount    float64              `json:"jitterAmount,omitempty"`
	JitterSeed      int                  `json:"jitterSeed,omitempty"`
	RangeStart      *float64             `json:"rangeStart,omitempty"`
	RangeEnd        *float64             `json:"rangeEnd,omitempty"`
	FlowControl     *FilletFlowControl   `json:"flowControl,omitempty"`
	FlowInterior    bool                 `json:"flowInterior,omitempty"`
	ExtensionLength string               `json:"extensionLength,omitempty"`
	TaperLength     string               `json:"taperLength,omitempty"`
	TrimType        string               `json:"trimType,omitempty"`
}

// Kind reports the feature kind StitchAndSeam creates.
func (StitchAndSeam) Kind() string { return KindStitchAndSeam }

// Unstitch makes one surface from each face of Targets, which are shells or solids
// (KindUnstitch). Each surface keeps its trims. KeepOriginals keeps the targets.
type Unstitch struct {
	Targets       []SurfacingEntityRef `json:"targets"`
	KeepOriginals bool                 `json:"keepOriginals,omitempty"`
}

// Kind reports the feature kind Unstitch creates.
func (Unstitch) Kind() string { return KindUnstitch }

// seamArgs is the contribution of stitch_seam.go to [All].
var seamArgs = []Arg{
	StitchAndSeam{},
	Unstitch{},
}
