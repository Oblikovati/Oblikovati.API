// SPDX-License-Identifier: Apache-2.0

package featureargs

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// fillValue sets each field of v to a value that is not the zero value.
func fillValue(v reflect.Value) {
	if v.Type() == reflect.TypeFor[json.RawMessage]() {
		v.SetBytes([]byte(`{"angle":20}`))
		return
	}
	switch v.Kind() {
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fillValue(v.Elem())
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fillValue(v.Index(0))
	case reflect.Struct, reflect.Array:
		fillParts(v)
	default:
		fillScalar(v)
	}
}

func fillParts(v reflect.Value) {
	if v.Kind() == reflect.Struct {
		for i := range v.NumField() {
			fillValue(v.Field(i))
		}
		return
	}
	for i := range v.Len() {
		fillValue(v.Index(i))
	}
}

func fillScalar(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int:
		v.SetInt(2)
	case reflect.Uint64:
		v.SetUint(3)
	case reflect.Float64:
		v.SetFloat(0.5)
	default:
		panic("no test value for " + v.Type().String())
	}
}

// jsonKeys gives the sorted keys of the JSON object of val.
func jsonKeys(t *testing.T, val any) string {
	t.Helper()
	raw, err := json.Marshal(val)
	if err != nil {
		t.Fatalf("marshal %T: %v", val, err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return strings.Join(keys, " ")
}

// fieldCase has the JSON keys that a host reads: those of an empty value, and all of them.
type fieldCase struct {
	val           any
	required, all string
}

// assertFields checks the keys of each case, and that a full value survives a round trip.
func assertFields(t *testing.T, cases []fieldCase) {
	t.Helper()
	for _, c := range cases {
		if got := jsonKeys(t, c.val); got != c.required {
			t.Errorf("%T: required keys %q, want %q", c.val, got, c.required)
		}
		full := reflect.New(reflect.TypeOf(c.val))
		fillValue(full.Elem())
		if got := jsonKeys(t, full.Interface()); got != c.all {
			t.Errorf("%T: keys %q, want %q", c.val, got, c.all)
		}
		raw, _ := json.Marshal(full.Interface())
		back := reflect.New(reflect.TypeOf(c.val))
		if err := json.Unmarshal(raw, back.Interface()); err != nil || !reflect.DeepEqual(full.Interface(), back.Interface()) {
			t.Errorf("%T: round trip of %s failed: %v", c.val, raw, err)
		}
	}
}
