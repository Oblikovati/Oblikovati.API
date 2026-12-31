// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/wire/featureargs"

// A dynamic section shows the section curves and the curvature of surfaces at parallel planes.
// The document keeps it, but it makes no geometry; see [featureargs.ContourSections] for that.

const (
	// MethodDynamicSectionSet starts or changes the dynamic section of a part.
	MethodDynamicSectionSet = "dynamicSection.set"
	// MethodDynamicSectionGet reads the dynamic section of a part.
	MethodDynamicSectionGet = "dynamicSection.get"
	// MethodDynamicSectionClear removes the dynamic section of a part.
	MethodDynamicSectionClear = "dynamicSection.clear"
)

// DynamicSectionConfig has the inputs of a dynamic section. The planes follow the rules of
// [featureargs.ContourSections]. CurvatureScale (default 1) and CurvatureSamples (2 to 1000 for
// each curve, default 50) form the curvature comb, which ShowComb (default true) shows.
// PersistentSections makes a contourSections feature when the tool ends. VisualClip hides one
// side of the plane; ClipFlip, ClipOffset (ScalarParameter expression), and PersistentClip are
// for it.
type DynamicSectionConfig struct {
	Surfaces           []featureargs.SurfacingEntityRef `json:"surfaces"`
	PlaneRef           string                           `json:"planeRef,omitempty"`
	Origin             []float64                        `json:"origin,omitempty"`
	Normal             []float64                        `json:"normal,omitempty"`
	PlaneCount         *int                             `json:"planeCount,omitempty"`
	StepSize           string                           `json:"stepSize,omitempty"`
	CurvatureScale     *float64                         `json:"curvatureScale,omitempty"`
	CurvatureSamples   *int                             `json:"curvatureSamples,omitempty"`
	ShowComb           *bool                            `json:"showComb,omitempty"`
	PersistentSections bool                             `json:"persistentSections,omitempty"`
	VisualClip         bool                             `json:"visualClip,omitempty"`
	ClipFlip           bool                             `json:"clipFlip,omitempty"`
	ClipOffset         string                           `json:"clipOffset,omitempty"`
	PersistentClip     bool                             `json:"persistentClip,omitempty"`
}

// DynamicSectionSetArgs is the request of [MethodDynamicSectionSet] (Document 0 ⇒ active). It
// replaces the full state.
type DynamicSectionSetArgs struct {
	Document uint64 `json:"document,omitempty"`
	DynamicSectionConfig
}

// DynamicSectionArgs is the request of [MethodDynamicSectionGet] and
// [MethodDynamicSectionClear] (Document 0 ⇒ active).
type DynamicSectionArgs struct {
	Document uint64 `json:"document,omitempty"`
}

// DynamicSectionCurve is one shown section curve: its plane and its surface (both from 0), its
// length (cm), the number of comb lines, and the largest curvature (1/cm).
type DynamicSectionCurve struct {
	PlaneIndex   int     `json:"planeIndex"`
	SurfaceIndex int     `json:"surfaceIndex"`
	Length       float64 `json:"length"`
	QuillCount   int     `json:"quillCount"`
	MaxCurvature float64 `json:"maxCurvature"`
}

// DynamicSectionState is the response of the three dynamic section methods. Active is false
// when the part has no dynamic section. Curves is empty when no plane cuts a surface.
type DynamicSectionState struct {
	Active bool `json:"active"`
	DynamicSectionConfig
	Curves []DynamicSectionCurve `json:"curves,omitempty"`
}
