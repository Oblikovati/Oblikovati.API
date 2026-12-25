// SPDX-License-Identifier: Apache-2.0

package wire

import (
	"encoding/json"
	"strings"
	"testing"

	"oblikovati.org/api/types"
)

func describedMethod() AutomationMethodInfo {
	return AutomationMethodInfo{
		Name:    "tfstudio.create_design",
		Summary: "Adds a design and makes it active.",
		Schema:  json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}}}`),
		Effect:  types.AutomationAdditive,
	}
}

func TestAutomationDescriptionJSON(t *testing.T) {
	description := AutomationDescription{Methods: []AutomationMethodInfo{
		describedMethod(), {Name: "tfstudio.status", Summary: "Gives the state."}}}
	got, err := json.Marshal(description)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"methods":[{"name":"tfstudio.create_design","summary":"Adds a design and makes it active.",` +
		`"schema":{"type":"object","properties":{"name":{"type":"string"}}},"effect":"additive"},` +
		`{"name":"tfstudio.status","summary":"Gives the state."}]}`
	if string(got) != want {
		t.Errorf("description = %s, want %s", got, want)
	}
	if err := description.Validate(); err != nil {
		t.Errorf("valid description refused: %v", err)
	}
}

func TestAutomationMethodValidateNamesTheProblem(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		change     func(m *AutomationMethodInfo)
	}{
		{"no name", "name", func(m *AutomationMethodInfo) { m.Name = " " }},
		{"reserved name", AutomationDescribe, func(m *AutomationMethodInfo) { m.Name = AutomationDescribe }},
		{"no summary", "summary", func(m *AutomationMethodInfo) { m.Summary = "" }},
		{"schema is no JSON", "schema", func(m *AutomationMethodInfo) { m.Schema = json.RawMessage(`{"type"`) }},
		{"schema is no object", "schema", func(m *AutomationMethodInfo) { m.Schema = json.RawMessage(`[]`) }},
		{"schema of a different type", "schema", func(m *AutomationMethodInfo) { m.Schema = json.RawMessage(`{"type":"array"}`) }},
		{"unknown effect", `"explodes"`, func(m *AutomationMethodInfo) { m.Effect = "explodes" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			method := describedMethod()
			tc.change(&method)
			if err := method.Validate(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Validate() = %v, want an error with %q", err, tc.want)
			}
		})
	}
}

func TestAutomationDescriptionRefusesABadOrRepeatedMethod(t *testing.T) {
	repeated := AutomationDescription{Methods: []AutomationMethodInfo{describedMethod(), describedMethod()}}
	if err := repeated.Validate(); err == nil || !strings.Contains(err.Error(), "tfstudio.create_design") {
		t.Errorf("repeated method: Validate() = %v, want an error with its name", err)
	}
	bad := AutomationDescription{Methods: []AutomationMethodInfo{{Name: "tfstudio.status"}}}
	if err := bad.Validate(); err == nil || !strings.Contains(err.Error(), "tfstudio.status") {
		t.Errorf("method without a summary: Validate() = %v, want an error with its name", err)
	}
	if err := (AutomationDescription{}).Validate(); err != nil {
		t.Errorf("no methods: Validate() = %v, want nil", err)
	}
}

func TestAddInsChangedEventJSON(t *testing.T) {
	got, err := json.Marshal(AddInsChangedEvent{Type: EventAddInsChanged, ID: "com.x.a"})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"type":"addins.changed","id":"com.x.a","activated":false}`
	if string(got) != want {
		t.Errorf("event = %s, want %s", got, want)
	}
}
