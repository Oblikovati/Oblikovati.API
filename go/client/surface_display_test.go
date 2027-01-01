// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/wire"
)

func TestSurfaceDisplayCalls(t *testing.T) {
	assertCalls(t, []callCase{
		{
			wire.MethodSurfacesSetPatchPrecision, `{"bodyKeys":["b"],"u":-1,"v":0,"mode":"relative"}`, `{"surfaces":[{"bodyKey":"b","u":1,"v":2}]}`,
			func(c *Client) (any, error) {
				return c.Surfaces().SetPatchPrecision(wire.SetPatchPrecisionArgs{BodyKeys: []string{"b"}, U: -1, Mode: "relative"})
			},
		},
		{
			wire.MethodSurfacesGetPatchPrecision, `{}`, `{"surfaces":[{"bodyKey":"b","u":1,"v":1}]}`,
			func(c *Client) (any, error) { return c.Surfaces().GetPatchPrecision(wire.GetPatchPrecisionArgs{}) },
		},
		{
			wire.MethodObjectTransformsSet, `{"bodyKeys":["b"],"operation":"setPivot","scalePivot":false,"point":["10 mm","0","0"]}`, `{"transforms":[{"bodyKey":"b","translation":[0,0,0],"rotationDeg":[0,0,0],"scale":[1,1,1],"rotatePivot":[1,0,0],"scalePivot":[0,0,0],"handle":[1,0,0],"localAxesDeg":[0,0,90]}]}`,
			func(c *Client) (any, error) {
				return c.ObjectTransforms().Set(wire.ObjectTransformsSetArgs{BodyKeys: []string{"b"}, Operation: "setPivot", ScalePivot: new(bool), Point: []string{"10 mm", "0", "0"}})
			},
		},
		{
			wire.MethodInspectDeviationMap, `{"sourceBodyKey":"a","targetBodyKey":"b"}`, `{"unit":"cm","maxDeviation":0,"meanDeviation":0,"rmsDeviation":0,"sampleCount":0}`,
			func(c *Client) (any, error) {
				return c.Inspect().DeviationMap(wire.DeviationMapArgs{SourceBodyKey: "a", TargetBodyKey: "b"})
			},
		},
		{
			wire.MethodDocumentGetModelingSettings, `{"document":7}`, `{"rationalPrimitives":false}`,
			func(c *Client) (any, error) {
				return c.Documents().GetModelingSettings(wire.GetModelingSettingsArgs{Document: 7})
			},
		},
		{
			wire.MethodDocumentSetModelingSettings, `{"rationalPrimitives":false}`, `{"rationalPrimitives":false}`,
			func(c *Client) (any, error) {
				return c.Documents().SetModelingSettings(wire.SetModelingSettingsArgs{RationalPrimitives: new(bool)})
			},
		},
	})
}
