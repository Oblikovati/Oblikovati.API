// SPDX-License-Identifier: Apache-2.0

package featureargs

import "testing"

// TestObjectToolFields checks the JSON keys of the object tools.
func TestObjectToolFields(t *testing.T) {
	assertFields(t, []fieldCase{
		{Attach{}, "", "blendBias curve insertSpans keepOriginals position secondCurve secondSurface surface " +
			"type"},
		{Detach{}, "", "at atPoint curve direction keepOriginals surface"},
		{DuplicateObject{}, "source", "geometry rotation scale source stored times translation"},
		{DuplicateMirror{}, "source", "mirrorPlane normals source stored"},
		{ScaleNonProportional{}, "source", "axisPlane pivot scale source"},
		{RotationalScale{}, "source", "angle divisions factor pivot plane rotatePivot source step"},
		{CopyObject{}, "bodyKeys", "bodyKeys deleteOriginal output targetBodyKey"},
		{RepairBodies{}, "operation", "bodyKey operation tolerance"},
	})
}

func TestObjectToolJSON(t *testing.T) {
	body := SurfacingEntityRef{BodyKey: "body/1"}
	assertJSON(t, DuplicateObject{Source: body, Times: 2, Translation: []string{"10 mm", "0", "0"}},
		`{"source":{"bodyKey":"body/1"},"times":2,"translation":["10 mm","0","0"]}`)
	assertJSON(t, Detach{Surface: "face/1", At: ptr(0.0), KeepOriginals: ptr(false)}, `{"surface":"face/1","at":0,"keepOriginals":false}`)
}
