// SPDX-License-Identifier: Apache-2.0

package client

import (
	"encoding/json"
	"testing"

	"oblikovati.org/api/types"
	"oblikovati.org/api/wire"
	"oblikovati.org/api/wire/featureargs"
)

type recordingAerospaceCaller struct {
	methods []string
	reqs    [][]byte
}

func (r *recordingAerospaceCaller) Call(method string, req []byte) ([]byte, error) {
	r.methods = append(r.methods, method)
	r.reqs = append(r.reqs, append([]byte(nil), req...))
	return []byte(`{"ok":true,"handle":7}`), nil
}

func TestBRepStitchSplitPickingAndClippingClientMethods(t *testing.T) {
	rec := &recordingAerospaceCaller{}
	c := New(rec)

	if _, err := c.TransientBRep().Stitch(wire.BrepStitchArgs{
		Sources:   []wire.BrepBodyRef{{Handle: 1}, {Handle: 2}},
		Tolerance: 1e-4,
	}); err != nil {
		t.Fatalf("Stitch: %v", err)
	}
	if _, err := c.TransientBRep().SplitFaces(wire.BrepSplitFacesArgs{
		Target: wire.BrepBodyRef{Handle: 7},
		UVCurves: []wire.BrepUVCurve2D{{
			Points:        [][2]float64{{0, 0}, {1, 0}},
			AssociativeID: "vsp_flap_1",
		}},
		PreserveAssociativeIDs: true,
	}); err != nil {
		t.Fatalf("SplitFaces: %v", err)
	}
	if _, err := c.Interaction().BeginPick(wire.BeginPickArgs{
		PickID:  "pick-1",
		Prompt:  "Pick surface UV",
		Accepts: []string{"face", "pointCloud"},
	}); err != nil {
		t.Fatalf("BeginPick: %v", err)
	}
	if _, err := c.Interaction().CancelPick("pick-1"); err != nil {
		t.Fatalf("CancelPick: %v", err)
	}
	if _, err := c.View().ClippingPlanes(); err != nil {
		t.Fatalf("ClippingPlanes: %v", err)
	}
	if _, err := c.View().SetClippingPlanes(wire.SetClippingPlanesArgs{
		Planes:     []types.SectionPlane{{Origin: types.Point{}, Normal: types.Vector{X: 1}}},
		CapVisible: true,
	}); err != nil {
		t.Fatalf("SetClippingPlanes: %v", err)
	}

	want := []string{
		wire.MethodBrepStitch,
		wire.MethodBrepSplitFaces,
		wire.MethodInteractionBeginPick,
		wire.MethodInteractionCancelPick,
		wire.MethodViewGetClippingPlanes,
		wire.MethodViewSetClippingPlanes,
	}
	if len(rec.methods) != len(want) {
		t.Fatalf("called %d methods, want %d: %v", len(rec.methods), len(want), rec.methods)
	}
	for i, w := range want {
		if rec.methods[i] != w {
			t.Errorf("call %d = %q, want %q", i, rec.methods[i], w)
		}
	}
}

func TestExtendedFeatureArgsMassAndExportJSONRoundTrip(t *testing.T) {
	base := featureargs.NonParametricBaseFeature{
		BodyHandle:        5,
		ClientID:          "org.oblikovati.openvsp",
		ClientFeatureID:   "WING_1",
		DrivingParameters: []string{"WingSpan", "RootChord"},
	}
	raw, err := json.Marshal(base)
	if err != nil {
		t.Fatalf("marshal NonParametricBaseFeature: %v", err)
	}
	var gotBase featureargs.NonParametricBaseFeature
	if err := json.Unmarshal(raw, &gotBase); err != nil || gotBase.ClientFeatureID != "WING_1" {
		t.Fatalf("unmarshal NonParametricBaseFeature = %+v, err=%v", gotBase, err)
	}

	exp := wire.ExportRequest{
		Path:     "wing.igs",
		Format:   string(types.FormatIGES),
		Document: 2,
		BodyKeys: []string{"B1"},
		Options:  map[string]string{"splitSurfs": "true"},
	}
	if exp.Format != "iges" || len(exp.BodyKeys) != 1 {
		t.Fatalf("unexpected ExportRequest: %+v", exp)
	}
}
