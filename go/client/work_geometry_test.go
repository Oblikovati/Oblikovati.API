// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/types"
	"oblikovati.org/api/wire"
	"oblikovati.org/api/wire/featureargs"
)

func TestWorkGeometryCalls(t *testing.T) {
	assertCalls(t, []callCase{
		{
			wire.MethodWorkPointsCreate, `{"kind":"on-curve","attachment":{"referenceKey":"e"},"param":0,"showName":true}`, `{"index":1,"ref":"point/1","name":"P1","healthy":true}`,
			func(c *Client) (any, error) {
				return c.WorkPoints().Create(wire.CreateWorkPointArgs{Kind: string(types.WorkPointOnCurve), Attachment: &featureargs.SurfacingEntityRef{ReferenceKey: "e"}, Param: new(float64), ShowName: true})
			},
		},
		{
			wire.MethodWorkPointsList, ``, `{"points":[{"index":1,"name":"P1","ref":"point/1","position":[0,0,0],"isOrigin":false,"visible":true,"healthy":true,"kind":"on-surface","uv":[0.5,1],"outsideTrim":true,"frame":{"normal":[0,0,1],"tangentU":[1,0,0],"tangentV":[0,1,0]}}]}`,
			func(c *Client) (any, error) { return c.WorkPoints().List() },
		},
		{
			wire.MethodWorkAxesCreate, `{"kind":"line","origin":[0,0,0],"endPoint":[1,0,0]}`, `{"index":1,"ref":"axis/1","name":"V1","healthy":true}`,
			func(c *Client) (any, error) {
				return c.WorkAxes().Create(wire.CreateWorkAxisArgs{Kind: "line", Origin: []float64{0, 0, 0}, EndPoint: []float64{1, 0, 0}})
			},
		},
		{
			wire.MethodWorkAxesList, ``, `{"axes":[{"index":1,"name":"V1","ref":"axis/1","origin":[0,0,0],"direction":[1,0,0],"isOrigin":false,"healthy":true,"length":1}]}`,
			func(c *Client) (any, error) { return c.WorkAxes().List() },
		},
		{
			wire.MethodWorkPlanesCreate, `{"kind":"slice","origin":[0,0,0],"size":["10 mm","20 mm"],"name":"Slice"}`, `{"index":1,"ref":"plane/1","name":"Slice","healthy":true}`,
			func(c *Client) (any, error) {
				return c.WorkPlanes().Create(wire.CreateWorkPlaneArgs{Kind: string(types.WorkPlaneSlice), Origin: []float64{0, 0, 0}, Size: []string{"10 mm", "20 mm"}, Name: "Slice"})
			},
		},
		{
			wire.MethodWorkPlanesList, ``, `{"planes":[{"index":1,"name":"A","ref":"plane/1","origin":[0,0,0],"normal":[0,0,1],"isOrigin":false,"visible":true,"healthy":true,"xaxis":[1,0,0],"yaxis":[0,1,0],"showName":true}]}`,
			func(c *Client) (any, error) { return c.WorkPlanes().List() },
		},
		{
			wire.MethodWorkFeaturesEdit, `{"ref":"axis/1","showName":false,"length":"5 mm"}`, `{"ref":"axis/1","name":"V1","healthy":true}`,
			func(c *Client) (any, error) {
				return c.WorkFeatures().Edit(wire.EditWorkFeatureArgs{Ref: "axis/1", ShowName: new(bool), Length: "5 mm"})
			},
		},
	})
}
