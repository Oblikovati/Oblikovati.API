// SPDX-License-Identifier: Apache-2.0

package client

import (
	"encoding/json"
	"fmt"

	"oblikovati.org/api/types"
	"oblikovati.org/api/wire"
)

// AddIns is the add-in registry operation group — the ApplicationAddIns equivalent:
// enumerate what is installed, drive the activate/deactivate lifecycle, persist load
// behavior, and reach another add-in's automation surface.
type AddIns struct{ c *Client }

// AddIns returns the add-in registry operation group.
func (c *Client) AddIns() AddIns { return AddIns{c} }

// List returns every registered add-in with its manifest identity and runtime state.
//
//	for _, a := range mustList(client.AddIns().List()).AddIns { fmt.Println(a.ID, a.Activated) }
//
// mcp:tool addins_list
// mcp:summary Returns every registered add-in with its manifest identity and runtime state.
func (a AddIns) List() (wire.ListAddInsResult, error) {
	return call[wire.ListAddInsResult](a.c, wire.MethodAddInsList, nil)
}

// Get returns one registry entry by add-in id.
//
// mcp:tool addins_get
// mcp:summary Returns one registry entry by add-in id.
func (a AddIns) Get(id string) (wire.AddInInfo, error) {
	return call[wire.AddInInfo](a.c, wire.MethodAddInsGet, wire.AddInRefArgs{ID: id})
}

// Activate runs the add-in's activation (a no-op if it is already active). It fails
// for an add-in whose load behavior is LoadDisabled.
//
// mcp:tool addins_activate
// mcp:summary Runs the add-in's activation (a no-op if it is already active).
func (a AddIns) Activate(id string) (wire.OKResult, error) {
	return call[wire.OKResult](a.c, wire.MethodAddInsActivate, wire.AddInRefArgs{ID: id})
}

// Deactivate runs the add-in's shutdown (a no-op if it is not active).
//
// mcp:tool addins_deactivate
// mcp:summary Runs the add-in's shutdown (a no-op if it is not active).
func (a AddIns) Deactivate(id string) (wire.OKResult, error) {
	return call[wire.OKResult](a.c, wire.MethodAddInsDeactivate, wire.AddInRefArgs{ID: id})
}

// SetLoadBehavior persists when the host activates the add-in on future startups.
//
// mcp:tool addins_set_load_behavior
// mcp:summary Persists when the host activates the add-in on future startups.
func (a AddIns) SetLoadBehavior(id string, b types.AddInLoadBehavior) (wire.OKResult, error) {
	args := wire.SetAddInLoadBehaviorArgs{ID: id, LoadBehavior: b}
	return call[wire.OKResult](a.c, wire.MethodAddInsSetLoadBehavior, args)
}

// CallAutomation invokes a method on another add-in's automation surface
// (ApplicationAddIn.Automation) and returns its opaque JSON reply.
//
//	out, _ := client.AddIns().CallAutomation("com.example.solver", "solve", json.RawMessage(`{"n":3}`))
//
// mcp:tool addins_call_automation
// mcp:summary Call an automation method of another add-in (id from addins_list, with hasAutomation true) and return its JSON reply. Call the method "automation.describe" without args first: it lists the methods of the add-in with a summary and a JSON Schema of the args. An add-in without it returns an error.
func (a AddIns) CallAutomation(id, method string, args json.RawMessage) (json.RawMessage, error) {
	req := wire.CallAddInAutomationArgs{ID: id, Method: method, Args: args}
	r, err := call[wire.CallAddInAutomationResult](a.c, wire.MethodAddInsCallAutomation, req)
	if err != nil {
		return nil, err
	}
	return r.Result, nil
}

// DescribeAutomation returns the automation methods that an add-in offers, for [AddIns.CallAutomation].
// It fails for an add-in that has no [wire.AutomationDescribe]. The add-in made the reply, so check
// each method with [wire.AutomationMethodInfo.Validate] before you use it.
//
//	offered, err := client.AddIns().DescribeAutomation("com.example.solver")
func (a AddIns) DescribeAutomation(id string) (wire.AutomationDescription, error) {
	reply, err := a.CallAutomation(id, wire.AutomationDescribe, nil)
	if err != nil {
		return wire.AutomationDescription{}, err
	}
	var description wire.AutomationDescription
	if err := json.Unmarshal(reply, &description); err != nil || description.Methods == nil {
		return wire.AutomationDescription{}, fmt.Errorf("add-in %q: %s replied %q, expected an object with a list of methods", id, wire.AutomationDescribe, reply)
	}
	return description, nil
}
