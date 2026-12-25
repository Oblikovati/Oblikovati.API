// SPDX-License-Identifier: Apache-2.0

package client

import (
	"reflect"
	"testing"

	"oblikovati.org/api/wire"
)

const twoLevelsReply = `{"levels":[{"assembly":1,"occurrence":4,"name":"Arm:1","document":2},` +
	`{"assembly":2,"occurrence":9,"name":"Pin:1","document":3}]}`

func TestInPlaceEditRequestsAndState(t *testing.T) {
	want := wire.InPlaceEditState{Levels: []wire.InPlaceEditLevel{
		{Assembly: 1, Occurrence: 4, Name: "Arm:1", Document: 2},
		{Assembly: 2, Occurrence: 9, Name: "Pin:1", Document: 3},
	}}
	for _, tc := range []struct {
		method, request string
		call            func(a Assembly) (wire.InPlaceEditState, error)
	}{
		{"assembly.editInPlace", `{"path":[4,9]}`, func(a Assembly) (wire.InPlaceEditState, error) { return a.EditInPlace(4, 9) }},
		{"assembly.returnToParent", `{}`, Assembly.ReturnToParent},
		{"assembly.returnToTop", `{}`, Assembly.ReturnToTop},
		{"assembly.inPlaceState", `{}`, Assembly.InPlaceState},
	} {
		t.Run(tc.method, func(t *testing.T) {
			ft := &fakeTransport{reply: []byte(twoLevelsReply)}
			got, err := tc.call(New(ft).Assembly())
			if err != nil {
				t.Fatal(err)
			}
			if ft.gotMethod != tc.method || string(ft.gotReq) != tc.request {
				t.Errorf("sent %s %s, want %s %s", ft.gotMethod, ft.gotReq, tc.method, tc.request)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("state = %+v, want %+v", got, want)
			}
		})
	}
}
