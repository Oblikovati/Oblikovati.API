// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/wire"
)

func TestAssemblyCopyKeepsItsEarlierRequest(t *testing.T) {
	ft := &fakeTransport{reply: []byte(`{"created":[]}`)}
	if _, err := New(ft).Assembly().Copy(3, 4); err != nil {
		t.Fatalf("Copy: %v", err)
	}
	if ft.gotMethod != wire.MethodAssemblyCopy || string(ft.gotReq) != `{"sources":[3,4]}` {
		t.Errorf("sent %s %s, want assembly.copy with only the sources", ft.gotMethod, ft.gotReq)
	}
}

func TestAssemblyCopyComponentsSendsSuffixAndRelationships(t *testing.T) {
	ft := &fakeTransport{reply: []byte(`{"created":[{"id":9,"name":"Bolt_CPY:1"}]}`)}
	r, err := New(ft).Assembly().CopyComponents(wire.CopyComponentsArgs{
		Sources: []uint64{3}, NameSuffix: "_CPY", CopyRelationships: true,
	})
	if err != nil {
		t.Fatalf("CopyComponents: %v", err)
	}
	const want = `{"sources":[3],"nameSuffix":"_CPY","copyRelationships":true}`
	if ft.gotMethod != wire.MethodAssemblyCopy || string(ft.gotReq) != want {
		t.Errorf("sent %s %s, want assembly.copy %s", ft.gotMethod, ft.gotReq, want)
	}
	if len(r.Created) != 1 || r.Created[0].Name != "Bolt_CPY:1" {
		t.Errorf("created = %+v, want Bolt_CPY:1", r.Created)
	}
}
