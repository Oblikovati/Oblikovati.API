// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/wire"
	"oblikovati.org/api/wire/featureargs"
)

func TestSurfaceStateCalls(t *testing.T) {
	assertCalls(t, []callCase{
		{
			wire.MethodBodyList, `{"keys":"none"}`, `{"bodies":[{"index":0,"name":"Mesh1","solid":false,"visible":true,"faces":9,"edges":12,"vertices":5,"shells":1,"wires":0,"visualFlip":true}]}`,
			func(c *Client) (any, error) { return c.Body().ListWith(wire.BodyListArgs{Keys: "none"}) },
		},
		{
			wire.MethodBodyOwners, `{"keys":["f"]}`, `{"owners":[{"key":"f","bodyKey":"b","bodyIndex":0,"kind":"face","index":3}]}`,
			func(c *Client) (any, error) { return c.Body().Owners(wire.BodyOwnersArgs{Keys: []string{"f"}}) },
		},
		{
			wire.MethodBodyKeys, `{"bodyKey":"b","kind":"edge","count":1}`, `{"keys":["e"],"total":12}`,
			func(c *Client) (any, error) {
				return c.Body().Keys(wire.BodyKeysArgs{BodyKey: "b", Kind: "edge", Count: 1})
			},
		},
		{
			wire.MethodSurfacesSetVisualOrientation, `{"targets":[{"bodyKey":"b"}],"mode":"towardDirection","direction":[0,0,1]}`, `{"faces":[{"faceKey":"f","bodyKey":"b","visualFlip":true,"normal":[0,0,1]}],"skipped":[{"ref":{"bodyKey":"c"},"reason":"not a surface"}]}`,
			func(c *Client) (any, error) {
				return c.Surfaces().SetVisualOrientation(wire.SetVisualOrientationArgs{Targets: []featureargs.SurfacingEntityRef{{BodyKey: "b"}}, Mode: "towardDirection", Direction: []float64{0, 0, 1}})
			},
		},
		{
			wire.MethodSurfacesGetVisualOrientation, `{"targets":[{"referenceKey":"f"}]}`, `{"faces":[{"faceKey":"f","bodyKey":"b","visualFlip":false,"normal":[0,0,-1]}]}`,
			func(c *Client) (any, error) {
				return c.Surfaces().GetVisualOrientation(wire.GetVisualOrientationArgs{Targets: []featureargs.SurfacingEntityRef{{ReferenceKey: "f"}}})
			},
		},
		{
			wire.MethodFreeformSetCageVisible, `{"bodyKeys":["b"],"visible":false}`, `{"ok":true}`,
			func(c *Client) (any, error) {
				return c.Freeform().SetCageVisible(wire.SetCageVisibleArgs{BodyKeys: []string{"b"}})
			},
		},
		{
			wire.MethodBlendCurvePointAt, `{"id":4,"param":0.5}`, `{"point":{"id":"p3","position":["1 cm","0 cm","0 cm"],"continuity":"g2"},"index":1}`,
			func(c *Client) (any, error) {
				return c.BlendCurves().PointAt(wire.BlendCurvePointAtArgs{ID: 4, Param: 0.5})
			},
		},
	})
}
