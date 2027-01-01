// SPDX-License-Identifier: Apache-2.0

package featureargs

import "encoding/json"

// MeshRegion is a connected part of a mesh that the host finds again when the mesh changes.
// Each of Seeds is a point (cm) on a triangle. Reach tells how far the region goes from there:
// the text "triangle" is only that triangle, {"angle": 20} continues while adjacent triangles
// differ by not more than that angle (degrees), and {"radius": 1.5} is the distance from the
// seed (cm); the two numbers must be above 0. Steps then change the region in their order:
// "grow" adds one ring of triangles, "growAll" takes the full connected part, and "invert" takes
// the other triangles.
type MeshRegion struct {
	Seeds [][]float64     `json:"seeds"`
	Reach json.RawMessage `json:"reach"`
	Steps []string        `json:"steps,omitempty"`
}
