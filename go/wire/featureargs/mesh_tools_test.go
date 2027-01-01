// SPDX-License-Identifier: Apache-2.0

package featureargs

import (
	"encoding/json"
	"testing"
)

// TestMeshToolFields checks the JSON keys of the mesh tools.
func TestMeshToolFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{EditMesh{}, "operation", "borders checkCrossings checkFolded component createFillet curve deviation direction " +
			"distance edgeDistance filletType firstRun fixBoundaries holeSize keepHistory " +
			"keepOriginal maxEdgeLength maxIterations maxMovement near onlyCheck operation output " +
			"passes percent piece pointPairs preserveFeatures quality radius region samplingFactor " +
			"secondRun spans strength surface surfaces target tolerance triangles"},
		{MeshRegion{}, "reach seeds", "reach seeds steps"},
		{MeshPointPair{}, "from to", "from to"},
		{Untrim{}, "surface", "stages surface"},
		{FitMeshFace{}, "facetRefs tolerance", "brushSize faceType facetRefs tolerance"},
	})
}

// TestMeshRegionReach checks the three forms of the reach, which the host saves in a file.
func TestMeshRegionReach(t *testing.T) {
	for _, reach := range []string{`"triangle"`, `{"angle":20}`, `{"radius":1.5}`} {
		region := MeshRegion{Seeds: [][]float64{{0, 0, 1}}, Reach: json.RawMessage(reach), Steps: []string{"grow"}}
		assertJSON(t, EditMesh{Operation: "subset", Surface: "m", Region: &region, Piece: ptr(0)},
			`{"operation":"subset","surface":"m","region":{"seeds":[[0,0,1]],"reach":`+reach+`,"steps":["grow"]},"piece":0}`)
	}
}
