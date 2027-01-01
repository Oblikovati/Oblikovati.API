// SPDX-License-Identifier: Apache-2.0

package featureargs

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// TestPresentRequestsKeepTheirJSON checks each kind of contract 0.173.0: a request with all its
// fields must decode and encode to the same text. The file has one full request for each kind, made
// with the types of that version.
func TestPresentRequestsKeepTheirJSON(t *testing.T) {
	raw, err := os.ReadFile("testdata/requests_0_173_0.json")
	if err != nil {
		t.Fatal(err)
	}
	var requests map[string]json.RawMessage
	if err := json.Unmarshal(raw, &requests); err != nil {
		t.Fatal(err)
	}
	for _, arg := range All() {
		request, isPresent := requests[arg.Kind()]
		if isPresent {
			assertSameJSON(t, arg, request)
			delete(requests, arg.Kind())
		}
	}
	for kind := range requests {
		t.Errorf("the kind %q is not in All", kind)
	}
}

// assertSameJSON checks that the type of arg keeps the JSON text of request.
func assertSameJSON(t *testing.T, arg Arg, request json.RawMessage) {
	t.Helper()
	back := reflect.New(reflect.TypeOf(arg))
	if err := json.Unmarshal(request, back.Interface()); err != nil {
		t.Errorf("decode %q: %v", arg.Kind(), err)
		return
	}
	var want bytes.Buffer
	_ = json.Compact(&want, request)
	if got, _ := json.Marshal(back.Interface()); string(got) != want.String() {
		t.Errorf("%s: got %s, want %s", arg.Kind(), got, want.String())
	}
}
