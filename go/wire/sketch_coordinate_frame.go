// SPDX-License-Identifier: Apache-2.0

package wire

// SketchCoordinateFrameArgs addresses one planar sketch by zero-based index.
// Example: `wire.SketchCoordinateFrameArgs{SketchIndex: 0}`.
type SketchCoordinateFrameArgs struct {
	SketchIndex int `json:"sketchIndex"`
}

// SketchAxisAlignment assigns the in-plane projection of a referenced axis to
// either sketch X or sketch Y. Axis uses the same reference keys as
// [SketchOrientation], or a persistent sketch-line reference key. Reverse
// changes the chosen direction. A reference whose
// projection cannot define an in-plane direction is rejected.
// Example: `wire.SketchAxisAlignment{Axis: "origin/axis/x", AxisIsX: true}`.
type SketchAxisAlignment struct {
	Axis    string `json:"axis"`
	AxisIsX bool   `json:"axisIsX"`
	Reverse bool   `json:"reverse"`
}

// SketchFrameOrigin chooses one origin source. Exactly one field is supplied:
// Position is a fixed world point in cm; DatumRef is a work-point reference;
// TopologyKey is the hexadecimal persistent key of a model vertex or circular
// edge (the latter means its center); SketchEntityKey is the persistent key of
// a sketch point. References are re-resolved on recompute. Dependency cycles,
// unsupported entity kinds, and unresolved references are rejected.
// Example: `wire.SketchFrameOrigin{Position: []float64{1, 2, 0}}`.
type SketchFrameOrigin struct {
	Position        []float64 `json:"position,omitempty"`
	DatumRef        string    `json:"datumRef,omitempty"`
	TopologyKey     string    `json:"topologyKey,omitempty"`
	SketchEntityKey string    `json:"sketchEntityKey,omitempty"`
}

// SketchCoordinateFrameEdit changes one or both aspects of a finished planar
// sketch frame. Origin nil leaves the current origin unchanged. Alignment nil
// leaves the current axes unchanged. At least one aspect must be supplied.
// Geometry retains its sketch-local coordinates, so changing the frame moves
// or rotates the sketch in world space. Preview never changes the document;
// commit applies the edit to the current model as one undoable document edit.
// ExpectedGeneration, when supplied, must match the current document
// generation or the host rejects the edit before mutation; clients can pass
// the generation returned by preview. Invalid sketch, reference, or frame inputs are
// rejected atomically. Dependent feature failures follow the host's normal
// feature-health and quarantine rules.
// Example: `wire.SketchCoordinateFrameEdit{SketchIndex: 0, Origin: &wire.SketchFrameOrigin{Position: []float64{1, 2, 0}}}`.
type SketchCoordinateFrameEdit struct {
	SketchIndex        int                  `json:"sketchIndex"`
	ExpectedGeneration *uint64              `json:"expectedGeneration,omitempty"`
	Origin             *SketchFrameOrigin   `json:"origin,omitempty"`
	Alignment          *SketchAxisAlignment `json:"alignment,omitempty"`
}

// SketchCoordinateFrameView is the evaluated right-handed world-space frame.
// Generation is the sampled document generation for read or preview, and the
// adopted document generation for commit. Origin is in cm; XAxis, YAxis, and Normal are unit directions. Each contains
// exactly three finite values. It is returned by read, preview, and commit.
// Example: `wire.SketchCoordinateFrameView{SketchIndex: 0, Origin: []float64{0, 0, 0}, XAxis: []float64{1, 0, 0}, YAxis: []float64{0, 1, 0}, Normal: []float64{0, 0, 1}}`.
type SketchCoordinateFrameView struct {
	SketchIndex int       `json:"sketchIndex"`
	Generation  uint64    `json:"generation"`
	Origin      []float64 `json:"origin"`
	XAxis       []float64 `json:"xAxis"`
	YAxis       []float64 `json:"yAxis"`
	Normal      []float64 `json:"normal"`
}
