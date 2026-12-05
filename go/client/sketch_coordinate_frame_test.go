// SPDX-License-Identifier: Apache-2.0

package client

import (
	"encoding/json"
	"reflect"
	"testing"

	"oblikovati.org/api/wire"
)

func TestCoordinateFrameClientRoutesReadPreviewAndCommit(t *testing.T) {
	reply := `{"sketchIndex":2,"generation":42,"origin":[1,2,3],"xAxis":[1,0,0],"yAxis":[0,1,0],"normal":[0,0,1]}`
	transport := &fakeTransport{reply: []byte(reply)}
	sketch := New(transport).Sketch()
	generation := uint64(42)
	edit := wire.SketchCoordinateFrameEdit{ExpectedGeneration: &generation, SketchIndex: 2, Origin: &wire.SketchFrameOrigin{Position: []float64{1, 2, 3}}, Alignment: &wire.SketchAxisAlignment{Axis: "origin/axis/x", AxisIsX: true}}
	preview, err := sketch.PreviewCoordinateFrame(edit)
	if err != nil || transport.gotMethod != wire.MethodSketchPreviewCoordinateFrame {
		t.Fatalf("preview %+v method %q error %v: expected preview response", preview, transport.gotMethod, err)
	}
	var sent wire.SketchCoordinateFrameEdit
	if err := json.Unmarshal(transport.gotReq, &sent); err != nil || !reflect.DeepEqual(sent, edit) {
		t.Fatalf("request %+v error %v: expected %+v", sent, err, edit)
	}
	commit, err := sketch.SetCoordinateFrame(edit)
	if err != nil || transport.gotMethod != wire.MethodSketchSetCoordinateFrame || !reflect.DeepEqual(commit, preview) {
		t.Fatalf("commit %+v method %q error %v: expected preview frame", commit, transport.gotMethod, err)
	}
	read, err := sketch.CoordinateFrame(2)
	if err != nil || transport.gotMethod != wire.MethodSketchGetCoordinateFrame || !reflect.DeepEqual(read, preview) {
		t.Fatalf("read %+v method %q error %v: expected current frame", read, transport.gotMethod, err)
	}
}
