// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/wire"
	"oblikovati.org/api/wire/featureargs"
)

func TestDynamicSectionSendsTheConfigInOneObject(t *testing.T) {
	ft := &fakeTransport{reply: []byte(`{"active":true,"surfaces":[{"referenceKey":"face/1"}],"curves":[{"planeIndex":0,"surfaceIndex":0,"length":4,"quillCount":50,"maxCurvature":0.5}]}`)}
	hidden := false
	args := wire.DynamicSectionSetArgs{Document: 7, DynamicSectionConfig: wire.DynamicSectionConfig{
		Surfaces: []featureargs.SurfacingEntityRef{{ReferenceKey: "face/1"}}, ShowComb: &hidden,
	}}
	state, err := New(ft).DynamicSection().Set(args)
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	if want := `{"document":7,"surfaces":[{"referenceKey":"face/1"}],"showComb":false}`; ft.gotMethod != wire.MethodDynamicSectionSet || string(ft.gotReq) != want {
		t.Errorf("sent %s %s, want %s %s", ft.gotMethod, ft.gotReq, wire.MethodDynamicSectionSet, want)
	}
	if !state.Active || len(state.Surfaces) != 1 || len(state.Curves) != 1 || state.Curves[0].QuillCount != 50 {
		t.Errorf("state = %+v, want one surface and one curve with 50 comb lines", state)
	}
}

func TestDynamicSectionGetAndClearSelectTheirMethod(t *testing.T) {
	ft := &fakeTransport{reply: []byte(`{"active":false,"surfaces":null}`)}
	section := New(ft).DynamicSection()
	for method, call := range map[string]func(wire.DynamicSectionArgs) (wire.DynamicSectionState, error){
		wire.MethodDynamicSectionGet: section.Get, wire.MethodDynamicSectionClear: section.Clear,
	} {
		state, err := call(wire.DynamicSectionArgs{Document: 7})
		if err != nil || state.Active || ft.gotMethod != method || string(ft.gotReq) != `{"document":7}` {
			t.Errorf("%s: state %+v, error %v, sent %s %s", method, state, err, ft.gotMethod, ft.gotReq)
		}
	}
}

func TestObjectTransformsGetDecodesTheTransform(t *testing.T) {
	ft := &fakeTransport{reply: []byte(`{"transforms":[{"bodyKey":"body/1","translation":[1,0,0],"rotationDeg":[0,0,90],"scale":[1,1,1],"rotatePivot":[0,0,0],"scalePivot":[0,0,0]}]}`)}
	got, err := New(ft).ObjectTransforms().Get(wire.ObjectTransformsGetArgs{BodyKeys: []string{"body/1"}})
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if ft.gotMethod != wire.MethodObjectTransformsGet || string(ft.gotReq) != `{"bodyKeys":["body/1"]}` {
		t.Errorf("sent %s %s", ft.gotMethod, ft.gotReq)
	}
	if len(got.Transforms) != 1 || got.Transforms[0].RotationDeg[2] != 90 {
		t.Errorf("transforms = %+v, want one with 90 degrees about Z", got.Transforms)
	}
}
