// SPDX-License-Identifier: Apache-2.0

package wire

// A locator is a measurement that the document saves and shows in the view. It makes no geometry,
// and it measures again when its items change.

const (
	// MethodLocatorsList gives the locators of a document with their present values.
	MethodLocatorsList = "locators.list"
	// MethodLocatorsAdd makes a locator.
	MethodLocatorsAdd = "locators.add"
	// MethodLocatorsEdit changes a locator.
	MethodLocatorsEdit = "locators.edit"
	// MethodLocatorsDelete removes locators.
	MethodLocatorsDelete = "locators.delete"
)

// LocatorsListArgs is the request of [MethodLocatorsList] (Document 0 ⇒ active).
type LocatorsListArgs struct {
	Document uint64 `json:"document,omitempty"`
}

// LocatorsAddArgs is the request of [MethodLocatorsAdd] (Document 0 ⇒ active). An empty Name gets
// the kind and a number. Visible defaults to true. The sequence of Anchors has a meaning, for
// example the measured side before the reference, and "gapCheck" takes its guide curve last. An
// anchor is a text:
//
//   - "vertex:<key>".
//   - "edge:<key>" for a full edge, or "edge:<key>@<t>" for its place at the part t (0 to 1) of
//     its range.
//   - "face:<key>", or "face:<key>@<u>,<v>" (0 to 1 each).
//   - "body:<key>" for a full mesh.
//   - a work feature, such as "point/6" or "origin/point/center".
//
// Kind is:
//
//   - a measurement: "distance", "radius", "diameter", "angle", "arcLength", "closestPoint", or
//     "annotation" (only a text).
//   - a deviation: "deviation", "curveDeviation", "curveSurfaceDeviation", "surfaceDeviation",
//     "planeDeviation", "meshDeviation", "deviationMap".
//   - a check: "gapCheck", "surfaceContinuity", "curveContinuity", "angularDeviation",
//     "contactAnalysis".
//   - an evaluation: "minMaxCurvature", "curveCurvature", "patchPrecision", "curvatureCurves",
//     "horizon".
type LocatorsAddArgs struct {
	Document uint64          `json:"document,omitempty"`
	Name     string          `json:"name,omitempty"`
	Kind     string          `json:"kind"`
	Anchors  []string        `json:"anchors"`
	Options  *LocatorOptions `json:"options,omitempty"`
	Visible  *bool           `json:"visible,omitempty"`
}

// LocatorsEditArgs is the request of [MethodLocatorsEdit] (Document 0 ⇒ active). An absent field
// keeps its value, and Options replaces only the options that it has. LabelOffsets moves labels,
// by the name of their value, from their usual place (cm); it changes no value.
type LocatorsEditArgs struct {
	Document     uint64                `json:"document,omitempty"`
	ID           uint64                `json:"id"`
	Name         *string               `json:"name,omitempty"`
	Anchors      []string              `json:"anchors,omitempty"`
	Options      *LocatorOptions       `json:"options,omitempty"`
	Visible      *bool                 `json:"visible,omitempty"`
	LabelOffsets map[string][3]float64 `json:"labelOffsets,omitempty"`
}

// LocatorsDeleteArgs is the request of [MethodLocatorsDelete] (Document 0 ⇒ active). All removes
// each locator, and IDs must then be empty.
type LocatorsDeleteArgs struct {
	Document uint64   `json:"document,omitempty"`
	IDs      []uint64 `json:"ids,omitempty"`
	All      bool     `json:"all,omitempty"`
}

// LocatorValue is one measured value. Label is the name of the value, such as "min". Value is
// absent when it has no end, such as the radius of a line. Unit is "cm" | "rad" | "1/cm" |
// "1/cm2" | "percent". At and Foot are the two places (cm) of a distance; another value has only
// At. Tie tells that a different place gives the same value.
type LocatorValue struct {
	Label string      `json:"label"`
	Value *float64    `json:"value,omitempty"`
	Unit  string      `json:"unit"`
	At    [3]float64  `json:"at"`
	Foot  *[3]float64 `json:"foot,omitempty"`
	Tie   bool        `json:"tie,omitempty"`
}

// LocatorStation is one line of a comb, from At to End (cm), with its Value and if the check
// passes there.
type LocatorStation struct {
	At     [3]float64 `json:"at"`
	End    [3]float64 `json:"end"`
	Value  float64    `json:"value"`
	Passes bool       `json:"passes"`
}

// LocatorCheck is the result of a check. Level is the continuity that the items have ("none" |
// "g0" | "g1" | "g2"). Miss tells the worst difference, at the place At (cm).
type LocatorCheck struct {
	Level  string      `json:"level"`
	Passes bool        `json:"passes"`
	Miss   string      `json:"miss,omitempty"`
	At     *[3]float64 `json:"at,omitempty"`
}

// LocatorReading has the present values of a locator.
type LocatorReading struct {
	Values   []LocatorValue   `json:"values,omitempty"`
	Stations []LocatorStation `json:"stations,omitempty"`
	Checks   []LocatorCheck   `json:"checks,omitempty"`
	Notes    []string         `json:"notes,omitempty"`
}

// LocatorInfo is one locator. Healthy false means that it has no value now, and Reason tells why;
// Reading is then absent, thus an old value is never given as good. Options has only the values
// that are not the default.
type LocatorInfo struct {
	ID           uint64                `json:"id"`
	Name         string                `json:"name"`
	Kind         string                `json:"kind"`
	Anchors      []string              `json:"anchors"`
	Options      LocatorOptions        `json:"options"`
	Visible      bool                  `json:"visible"`
	LabelOffsets map[string][3]float64 `json:"labelOffsets,omitempty"`
	Healthy      bool                  `json:"healthy"`
	Reason       string                `json:"reason,omitempty"`
	Reading      *LocatorReading       `json:"reading,omitempty"`
}

// LocatorsResult is the response of [MethodLocatorsList].
type LocatorsResult struct {
	Locators []LocatorInfo `json:"locators"`
}

// LocatorResult is the response of [MethodLocatorsAdd] and [MethodLocatorsEdit].
type LocatorResult struct {
	Locator LocatorInfo `json:"locator"`
}

// LocatorsDeleteResult is the response of [MethodLocatorsDelete].
type LocatorsDeleteResult struct {
	Deleted []uint64 `json:"deleted"`
}
