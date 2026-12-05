// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/types"
	"oblikovati.org/api/wire"
)

func TestUnifiedSurfacingClientDispatch(t *testing.T) {
	vis := true
	col := types.NewColor(40, 120, 220)
	cases := []struct {
		name   string
		method string
		reply  string
		invoke func(*Client) error
	}{
		{"edgeGeometry", wire.MethodBodyEdgeGeometry, `{"curve":{"kind":"bspline"},"paramRange":[0,1],"reversed":false,"form":"open"}`, func(c *Client) error {
			r, err := c.Body().EdgeGeometry(wire.BodyEdgeGeometryArgs{BodyKey: "b1", EdgeKey: "e1", AsNurbs: true})
			if err == nil && r.Curve.Kind != "bspline" {
				t.Errorf("curve kind = %q", r.Curve.Kind)
			}
			return err
		}},
		{"faceGeometry", wire.MethodBodyFaceGeometry, `{"surface":{"kind":"bspline"},"trimmed":true}`, func(c *Client) error {
			r, err := c.Body().FaceGeometry(wire.BodyFaceGeometryArgs{BodyKey: "b1", FaceKey: "f1", AsNurbs: true})
			if err == nil && (!r.Trimmed || r.Surface.Kind != "bspline") {
				t.Errorf("face geometry = %+v", r)
			}
			return err
		}},
		{"toDefinition", wire.MethodBrepToDefinition, `{"definition":{"solid":false}}`, func(c *Client) error {
			_, err := c.TransientBRep().ToDefinition(wire.BrepToDefinitionArgs{BodyKey: "b1", AsNurbs: true})
			return err
		}},
		{"edgeEvaluate", wire.MethodBodyEdgeEvaluate, `{"points":[0,0,0],"curvatures":[0.1],"paramRange":[0,1]}`, func(c *Client) error {
			r, err := c.Body().EdgeEvaluate(wire.BodyEdgeEvaluateArgs{BodyKey: "b1", EdgeKey: "e1", Mode: wire.EdgeEvalCurvature, Inputs: []float64{0.5}})
			if err == nil && len(r.Curvatures) != 1 {
				t.Errorf("curvatures = %v", r.Curvatures)
			}
			return err
		}},
		{"continuity", wire.MethodAnalysisContinuity, `{"mode":"surfaceEdge","curvatureNormalization":"max","passG0":true,"passG1":true,"achieved":"g1"}`, func(c *Client) error {
			r, err := c.Analysis().Continuity(wire.AnalysisContinuityArgs{
				A:                      wire.ContinuityEntityRef{BodyKey: "b1", EdgeKey: "e1"},
				B:                      wire.ContinuityEntityRef{BodyKey: "b2", EdgeKey: "e2"},
				CurvatureNormalization: wire.CurvatureNormMax,
			})
			if err == nil && r.Achieved != "g1" {
				t.Errorf("achieved = %q", r.Achieved)
			}
			return err
		}},
		{"dependencies", wire.MethodFeaturesDependencies, `{"id":5,"featureIds":[1,2],"parameterIds":[9]}`, func(c *Client) error {
			r, err := c.Features().Dependencies(wire.FeatureDependenciesArgs{ID: 5})
			if err == nil && len(r.FeatureIDs) != 2 {
				t.Errorf("deps = %+v", r)
			}
			return err
		}},
		{"freeformConvert", wire.MethodFreeformConvertToNurbs, `{"feature":{"id":8,"kind":"nonParametricBaseFeature"},"outputs":{"bodyKey":"b8"}}`, func(c *Client) error {
			r, err := c.Freeform().ConvertToNurbs(wire.FreeformConvertToNurbsArgs{ID: 4, Replace: true})
			if err == nil && r.Outputs.BodyKey != "b8" {
				t.Errorf("outputs = %+v", r.Outputs)
			}
			return err
		}},
		{"freeformCage", wire.MethodFreeformGetCage, `{"id":4,"level":2,"vertices":[[0,0,0]],"faces":[{"vertices":[0]}]}`, func(c *Client) error {
			r, err := c.Freeform().GetCage(4)
			if err == nil && r.Level != 2 {
				t.Errorf("cage = %+v", r)
			}
			return err
		}},
		{"symmetrySet", wire.MethodSymmetrySet, `{"enabled":true,"workPlaneRef":"origin/plane/xz"}`, func(c *Client) error {
			_, err := c.Symmetry().Set(wire.SymmetrySetArgs{Enabled: true, WorkPlaneRef: "origin/plane/xz", CenterlineContinuity: "g2"})
			return err
		}},
		{"symmetryGet", wire.MethodSymmetryGet, `{"enabled":true}`, func(c *Client) error {
			_, err := c.Symmetry().Get(wire.SymmetryGetArgs{})
			return err
		}},
		{"symmetryRealize", wire.MethodSymmetryRealize, `{"mirrorFeature":{"id":10,"kind":"mirror"},"outputs":{"bodyKey":"b10"}}`, func(c *Client) error {
			_, err := c.Symmetry().Realize(wire.SymmetryRealizeArgs{Stitch: true, StitchTolerance: "0.01 mm"})
			return err
		}},
		{"collectionsList", wire.MethodCollectionsList, `{"collections":[{"id":"c1","name":"ClassA","visible":true}]}`, func(c *Client) error {
			_, err := c.Collections().List()
			return err
		}},
		{"collectionsCreate", wire.MethodCollectionsCreate, `{"collection":{"id":"c1","name":"ClassA","visible":true}}`, func(c *Client) error {
			_, err := c.Collections().Create(wire.CollectionsCreateArgs{Name: "ClassA", Visible: &vis, Color: &col})
			return err
		}},
		{"collectionsRename", wire.MethodCollectionsRename, `{"collection":{"id":"c1","name":"Hood"}}`, func(c *Client) error {
			_, err := c.Collections().Rename(wire.CollectionsRenameArgs{ID: "c1", Name: "Hood"})
			return err
		}},
		{"collectionsDelete", wire.MethodCollectionsDelete, `{"id":"c1","deleted":true}`, func(c *Client) error {
			_, err := c.Collections().Delete(wire.CollectionsDeleteArgs{ID: "c1"})
			return err
		}},
		{"collectionsAssign", wire.MethodCollectionsAssignBodies, `{"collection":{"id":"c1","bodyKeys":["b1"]}}`, func(c *Client) error {
			_, err := c.Collections().AssignBodies(wire.CollectionsAssignBodiesArgs{ID: "c1", BodyKeys: []string{"b1"}, Mode: "add"})
			return err
		}},
		{"collectionsProps", wire.MethodCollectionsSetProperties, `{"collection":{"id":"c1","referenceLock":true}}`, func(c *Client) error {
			_, err := c.Collections().SetProperties(wire.CollectionsSetPropertiesArgs{ID: "c1", ReferenceLock: &vis})
			return err
		}},
		{"viewRepsList", wire.MethodViewRepsList, `{"viewReps":[{"id":1,"name":"Primary","active":true}]}`, func(c *Client) error {
			_, err := c.ViewReps().List()
			return err
		}},
		{"viewRepsCreate", wire.MethodViewRepsCreate, `{"viewRep":{"id":2,"name":"Surfacing"}}`, func(c *Client) error {
			_, err := c.ViewReps().Create(wire.ViewRepsCreateArgs{Name: "Surfacing", CopyFromID: 1})
			return err
		}},
		{"viewRepsActivate", wire.MethodViewRepsActivate, `{"viewRep":{"id":2,"active":true}}`, func(c *Client) error {
			_, err := c.ViewReps().Activate(wire.ViewRepsActivateArgs{ID: 2})
			return err
		}},
		{"viewRepsVisibility", wire.MethodViewRepsSetVisibility, `{"viewRep":{"id":2,"hiddenBodyKeys":["b1"]}}`, func(c *Client) error {
			_, err := c.ViewReps().SetVisibility(wire.ViewRepsSetVisibilityArgs{ID: 2, BodyKeys: []string{"b1"}, Visible: false})
			return err
		}},
		{"inspectShading", wire.MethodInspectSetDiagnosticShading, `{"mode":"zebra","active":true}`, func(c *Client) error {
			_, err := c.Inspect().SetDiagnosticShading(wire.DiagnosticShadingArgs{Mode: "zebra", StripeCount: 16})
			return err
		}},
		{"inspectDeviation", wire.MethodInspectDeviationMap, `{"unit":"cm","maxDeviation":0.02,"sampleCount":64}`, func(c *Client) error {
			r, err := c.Inspect().DeviationMap(wire.DeviationMapArgs{SourceBodyKey: "b1", TargetBodyKey: "b2", SampleDensity: 64})
			if err == nil && r.Unit != "cm" {
				t.Errorf("unit = %q", r.Unit)
			}
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ft := &fakeTransport{reply: []byte(tc.reply)}
			if err := tc.invoke(New(ft)); err != nil {
				t.Fatalf("invoke failed: %v", err)
			}
			if ft.gotMethod != tc.method {
				t.Errorf("method = %q, want %q", ft.gotMethod, tc.method)
			}
		})
	}
}
