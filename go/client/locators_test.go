// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/wire"
)

func TestLocatorCalls(t *testing.T) {
	assertCalls(t, []callCase{
		{
			wire.MethodLocatorsList, `{}`, `{"locators":[{"id":1,"name":"Distance1","kind":"distance","anchors":["vertex:a","vertex:b"],"options":{"showPrefix":true},"visible":true,"labelOffsets":{"distance":[0,1,0]},"healthy":true,"reading":{"values":[{"label":"distance","value":2,"unit":"cm","at":[0,0,0],"foot":[2,0,0]}]}}]}`,
			func(c *Client) (any, error) { return c.Locators().List(wire.LocatorsListArgs{}) },
		},
		{
			wire.MethodLocatorsAdd, `{"kind":"gapCheck","anchors":["face:a","face:b"],"options":{"samples":20,"showMin":false}}`, `{"locator":{"id":2,"name":"Gap1","kind":"gapCheck","anchors":["face:a","face:b"],"options":{"samples":20,"showMin":false},"visible":true,"healthy":false,"reason":"no gap"}}`,
			func(c *Client) (any, error) {
				return c.Locators().Add(wire.LocatorsAddArgs{Kind: "gapCheck", Anchors: []string{"face:a", "face:b"}, Options: &wire.LocatorOptions{Samples: 20, ShowMin: new(bool)}})
			},
		},
		{
			wire.MethodLocatorsEdit, `{"id":1,"visible":false,"labelOffsets":{"distance":[0,1,0]}}`, `{"locator":{"id":1,"name":"Distance1","kind":"distance","anchors":["vertex:a","vertex:b"],"options":{"showPrefix":true},"visible":true,"labelOffsets":{"distance":[0,1,0]},"healthy":true,"reading":{"values":[{"label":"distance","value":2,"unit":"cm","at":[0,0,0],"foot":[2,0,0]}]}}}`,
			func(c *Client) (any, error) {
				return c.Locators().Edit(wire.LocatorsEditArgs{ID: 1, Visible: new(bool), LabelOffsets: map[string][3]float64{"distance": {0, 1, 0}}})
			},
		},
		{
			wire.MethodLocatorsDelete, `{"all":true}`, `{"deleted":[1,2]}`,
			func(c *Client) (any, error) { return c.Locators().Delete(wire.LocatorsDeleteArgs{All: true}) },
		},
	})
}
