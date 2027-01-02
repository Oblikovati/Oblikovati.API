// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestMeshCurveFields checks the JSON keys of the curves and surfaces from meshes.
func TestMeshCurveFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{MeshCurves{}, "meshes operation", "borders direction eye featureCurve linked meshes operation others samplingFactor " +
			"tangentLineDistance"},
		{MeshCollar{}, "mesh", "border curve endVertex mesh periodic reverse spansPerSegment startVertex width"},
		{CreateMesh{}, "inputs source", "detail estimateTolerances groupingTolerance inputs level maxEdgeLength maxHoleEdges " +
			"meshTolerance source unifyNormals vertexTolerance"},
	})
}

func TestMeshCurvesJSON(t *testing.T) {
	assertJSON(t, CreateMesh{Source: "subdivision", Inputs: []SurfacingEntityRef{{BodyKey: "b"}}, Level: ptr(0)},
		`{"source":"subdivision","inputs":[{"bodyKey":"b"}],"level":0}`)
}
