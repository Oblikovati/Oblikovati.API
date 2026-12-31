// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// Transform applies an editing operation (move/copy/rotate/mirror/delete) to a 3D-sketch
// selection; prefer the typed helpers below.
//
// mcp:tool transform_sketch3d
// mcp:summary Transform selected 3D-sketch entities (move/copy/rotate/mirror) by a vector/axis/angle/plane.
func (s Sketch3D) Transform(args wire.Transform3DArgs) (wire.Transform3DResult, error) {
	return call[wire.Transform3DResult](s.c, wire.MethodSketch3DTransform, args)
}

// Move translates the entities by vector [x,y,z] (cm); Copy duplicates them translated.
func (s Sketch3D) Move(index int, entities []uint64, vector []float64) (wire.Transform3DResult, error) {
	return s.Transform(wire.Transform3DArgs{SketchIndex: index, Op: "move", Entities: entities, Vector: vector})
}

func (s Sketch3D) Copy(index int, entities []uint64, vector []float64) (wire.Transform3DResult, error) {
	return s.Transform(wire.Transform3DArgs{SketchIndex: index, Op: "copy", Entities: entities, Vector: vector})
}

// Rotate rotates the entities by a unit-bearing angle about the axis through center in
// direction axis (empty axis ⇒ +Z).
func (s Sketch3D) Rotate(index int, entities []uint64, center, axis []float64, angle string) (wire.Transform3DResult, error) {
	return s.Transform(wire.Transform3DArgs{SketchIndex: index, Op: "rotate", Entities: entities, Center: center, Axis: axis, Angle: angle})
}

// Mirror adds a copy of the entities on the other side of the plane through point [x,y,z] (cm)
// with the given normal [x,y,z]. The originals stay, and Created names the copies.
func (s Sketch3D) Mirror(index int, entities []uint64, point, normal []float64) (wire.Transform3DResult, error) {
	return s.Transform(wire.Transform3DArgs{SketchIndex: index, Op: "mirror", Entities: entities, Center: point, Axis: normal})
}

// DeleteEntities removes the given entities from the 3D sketch.
func (s Sketch3D) DeleteEntities(index int, entities []uint64) (wire.Transform3DResult, error) {
	return s.Transform(wire.Transform3DArgs{SketchIndex: index, Op: "delete", Entities: entities})
}
