// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/wire"
)

func TestDocumentLightCalls(t *testing.T) {
	assertCalls(t, []callCase{
		{
			wire.MethodLightingListLights, `{"document":7}`, `{"lights":[{"index":1,"lightType":0,"definitionType":0,"on":true,"color":{"R":0,"G":0,"B":0,"A":0},"intensity":1,"direction":[0,0,1],"position":[0,0,0],"spotInnerAngle":0,"spotOuterAngle":0,"attenuation":[0,0,0],"name":"Key","fromStyle":true}]}`,
			func(c *Client) (any, error) { return c.Lighting().LightsIn(7) },
		},
		{
			wire.MethodLightingAddLight, `{"definitionType":0,"document":7}`, `{"index":1,"lightType":0,"definitionType":0,"on":true,"color":{"R":0,"G":0,"B":0,"A":0},"intensity":1,"direction":[0,0,1],"position":[0,0,0],"spotInnerAngle":0,"spotOuterAngle":0,"attenuation":[0,0,0],"name":"Key","fromStyle":true}`,
			func(c *Client) (any, error) { return c.Lighting().AddLightIn(7, 0) },
		},
		{
			wire.MethodLightingDeleteLight, `{"indexes":[0,2]}`, `{"lights":[]}`,
			func(c *Client) (any, error) {
				return c.Lighting().DeleteLights(wire.DeleteLightsArgs{Indexes: []int{0, 2}})
			},
		},
	})
}
