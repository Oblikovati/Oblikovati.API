// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/wire"
)

func TestConstructionPlaneCalls(t *testing.T) {
	assertCalls(t, []callCase{
		{
			wire.MethodConstructionPlaneGet, `{"document":7}`, `{"workPlaneRef":"plane/4","name":"Work Plane1","origin":[0,0,1],"xAxis":[1,0,0],"yAxis":[0,1,0]}`,
			func(c *Client) (any, error) {
				return c.ConstructionPlane().Get(wire.ConstructionPlaneGetArgs{Document: 7})
			},
		},
		{
			wire.MethodConstructionPlaneSet, `{"workPlaneRef":""}`, `{"workPlaneRef":"","name":"","origin":[0,0,0],"xAxis":[1,0,0],"yAxis":[0,1,0]}`,
			func(c *Client) (any, error) { return c.ConstructionPlane().Set(wire.ConstructionPlaneSetArgs{}) },
		},
	})
}
