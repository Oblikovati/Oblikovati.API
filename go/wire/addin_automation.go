// SPDX-License-Identifier: Apache-2.0

package wire

import (
	"encoding/json"
	"fmt"
	"strings"

	"oblikovati.org/api/types"
)

// The self-description of an add-in's automation surface (Oblikovati/Oblikovati.API#333): which
// methods [MethodAddInsCallAutomation] can call, and with which arguments. A client such as the MCP
// bridge offers them to its users without code for each add-in.

// AutomationDescribe is the reserved automation method that lists the other methods of an add-in. It
// is the Method of [CallAddInAutomationArgs], not a method of the host. It has no arguments, and the
// result is an [AutomationDescription]. An add-in that does not have it refuses it as each unknown
// method; a client must then continue without a description.
const AutomationDescribe = "automation.describe"

// AutomationDescription is the result of [AutomationDescribe]: the automation methods that a client
// can call now, without [AutomationDescribe] itself. The add-in must answer from its own memory and
// without a host call, because the call has the limits of each automation call.
type AutomationDescription struct {
	Methods []AutomationMethodInfo `json:"methods"`
}

// AutomationMethodInfo describes one automation method. Name is the exact Method for
// [CallAddInAutomationArgs]; start it with the name of the add-in ("tfstudio.create_design"), because
// a client can show the methods of many add-ins together. Summary tells a person or an LLM what the
// method does and what it returns, with the units. Schema is the JSON Schema of Args with the type
// "object"; absent ⇒ the add-in does not tell which arguments the method has. Effect tells what the
// method can change; absent ⇒ a client must expect the worst.
type AutomationMethodInfo struct {
	Name    string                 `json:"name"`
	Summary string                 `json:"summary"`
	Schema  json.RawMessage        `json:"schema,omitempty"`
	Effect  types.AutomationEffect `json:"effect,omitempty"`
}

// AddInsChangedEvent is the [EventAddInsChanged] push payload: the add-in ID started (Activated true)
// or stopped. The host sends it when the change is complete, so the automation of a started add-in
// can be called. A receiver must not call the host before its notification returns.
type AddInsChangedEvent struct {
	Type      string `json:"type"` // always EventAddInsChanged
	ID        string `json:"id"`
	Activated bool   `json:"activated"`
}

// Validate refuses a description with an invalid method or with two methods of the same name. Use it
// in the tests of an add-in. A client that must keep the good methods checks each one instead.
//
//	err := wire.AutomationDescription{Methods: methods}.Validate()
func (d AutomationDescription) Validate() error {
	seen := make(map[string]bool, len(d.Methods))
	for _, method := range d.Methods {
		if err := method.Validate(); err != nil {
			return err
		}
		if seen[method.Name] {
			return fmt.Errorf("automation method %q: got it two times, expected one description for each name", method.Name)
		}
		seen[method.Name] = true
	}
	return nil
}

// Validate refuses a method without a name or a summary, the reserved name, a schema that is not for
// a JSON object, and an unknown effect.
//
//	err := wire.AutomationMethodInfo{Name: "calc.add", Summary: "Adds two numbers."}.Validate()
func (m AutomationMethodInfo) Validate() error {
	if strings.TrimSpace(m.Name) == "" {
		return fmt.Errorf("automation method name %q: expected a name that is not empty", m.Name)
	}
	if m.Name == AutomationDescribe {
		return fmt.Errorf("automation method %q: expected a name that is not reserved", m.Name)
	}
	if strings.TrimSpace(m.Summary) == "" {
		return fmt.Errorf("automation method %q: got the summary %q, expected a text that is not empty", m.Name, m.Summary)
	}
	if !m.Effect.Valid() {
		return fmt.Errorf("automation method %q: got the effect %q, expected readOnly, additive, destructive, or no effect", m.Name, m.Effect)
	}
	return m.validateSchema()
}

func (m AutomationMethodInfo) validateSchema() error {
	if len(m.Schema) == 0 {
		return nil
	}
	var schema struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(m.Schema, &schema); err != nil {
		return fmt.Errorf("automation method %q: got the schema %s, expected a JSON Schema object: %w", m.Name, m.Schema, err)
	}
	if schema.Type != "object" {
		return fmt.Errorf("automation method %q: got a schema of type %q, expected \"object\"", m.Name, schema.Type)
	}
	return nil
}
