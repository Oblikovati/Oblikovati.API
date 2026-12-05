// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// CoordinateFrame reads the evaluated frame of a planar sketch.
// Example: `frame, err := c.Sketch().CoordinateFrame(0)`.
//
// mcp:tool sketch_get_coordinate_frame
// mcp:summary Reads the evaluated world-space coordinate frame of a planar sketch.
func (s Sketch) CoordinateFrame(sketchIndex int) (wire.SketchCoordinateFrameView, error) {
	return call[wire.SketchCoordinateFrameView](s.c, wire.MethodSketchGetCoordinateFrame, wire.SketchCoordinateFrameArgs{SketchIndex: sketchIndex})
}

// PreviewCoordinateFrame evaluates an edit without mutating the document.
// Example: `frame, err := c.Sketch().PreviewCoordinateFrame(edit)`.
//
// mcp:tool sketch_preview_coordinate_frame
// mcp:summary Previews a planar sketch coordinate-frame edit without changing the document.
func (s Sketch) PreviewCoordinateFrame(edit wire.SketchCoordinateFrameEdit) (wire.SketchCoordinateFrameView, error) {
	return call[wire.SketchCoordinateFrameView](s.c, wire.MethodSketchPreviewCoordinateFrame, edit)
}

// SetCoordinateFrame commits an evaluated edit as one document transaction.
// Example: `frame, err := c.Sketch().SetCoordinateFrame(edit)`.
//
// mcp:tool sketch_set_coordinate_frame
// mcp:summary Commits a planar sketch coordinate-frame edit as one undoable transaction.
func (s Sketch) SetCoordinateFrame(edit wire.SketchCoordinateFrameEdit) (wire.SketchCoordinateFrameView, error) {
	return call[wire.SketchCoordinateFrameView](s.c, wire.MethodSketchSetCoordinateFrame, edit)
}
