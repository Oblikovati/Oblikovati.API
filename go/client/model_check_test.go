// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/wire"
	"oblikovati.org/api/wire/featureargs"
)

func TestModelCheckCalls(t *testing.T) {
	assertCalls(t, []callCase{
		{
			wire.MethodFreeformCheckCages, `{"checkStarPoints":true,"leastValence":5,"checkTriangles":false}`, `{"cages":1,"faults":[{"check":"starPoints","bodyKey":"b","name":"Box1","problem":"Star Point with 5 edges","at":[0,0,1],"corners":[[0,0,1]]}],"counts":[{"check":"starPoints","count":1}],"unread":["Box2: no cage"]}`,
			func(c *Client) (any, error) {
				return c.Freeform().CheckCages(wire.CageCheckArgs{CheckStarPoints: true, LeastValence: 5, CheckTriangles: new(bool)})
			},
		},
		{
			wire.MethodAnalysisCheckModel, `{"objects":"all","report":"all","checks":[{"check":"shortEdges","limit":"0.2 mm"}]}`, `{"checkedCount":2,"findings":[{"check":"shortEdges","severity":"error","bodyKey":"b","entityKey":"e","name":"Srf1","problem":"Short Edge","value":0.005,"limit":0.02,"unit":"cm","at":[0,0,1]}],"passed":[{"bodyKey":"c","name":"Srf2"}]}`,
			func(c *Client) (any, error) {
				return c.Analysis().CheckModel(wire.ModelCheckArgs{Objects: "all", Report: "all", Checks: []wire.ModelCheck{{Check: "shortEdges", Limit: "0.2 mm"}}})
			},
		},
		{
			wire.MethodAnalysisContact, `{"targets":[{"bodyKey":"b"}],"sphereRadius":"50 mm"}`, `{"compliantArea":4,"nonCompliantArea":1,"unreachableArea":0,"worst":{"at":[0,0,1],"radius":0.05},"samples":[{"at":[0,0,1],"state":"nonCompliant"}]}`,
			func(c *Client) (any, error) {
				return c.Analysis().Contact(wire.ContactAnalysisArgs{Targets: []featureargs.SurfacingEntityRef{{BodyKey: "b"}}, SphereRadius: "50 mm"})
			},
		},
	})
}
