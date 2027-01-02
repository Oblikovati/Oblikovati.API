// SPDX-License-Identifier: Apache-2.0

package wire

// The construction plane of a document: the work plane on which new geometry goes, and whose axes
// a tool can use. The document saves it.

const (
	// MethodConstructionPlaneGet reads the construction plane of a document.
	MethodConstructionPlaneGet = "constructionPlane.get"
	// MethodConstructionPlaneSet selects the construction plane of a document.
	MethodConstructionPlaneSet = "constructionPlane.set"
)

// ConstructionPlaneGetArgs is the request of [MethodConstructionPlaneGet] (Document 0 ⇒ active).
type ConstructionPlaneGetArgs struct {
	Document uint64 `json:"document,omitempty"`
}

// ConstructionPlaneSetArgs is the request of [MethodConstructionPlaneSet] (Document 0 ⇒ active).
// WorkPlaneRef is a work plane, such as "plane/4"; empty selects the world axes again. An item
// that is not a work plane is refused.
type ConstructionPlaneSetArgs struct {
	Document     uint64 `json:"document,omitempty"`
	WorkPlaneRef string `json:"workPlaneRef"`
}

// ConstructionPlaneState is the response of the two methods. WorkPlaneRef and Name are empty for
// the world axes. Origin is in cm, and the axes are unit vectors.
type ConstructionPlaneState struct {
	WorkPlaneRef string     `json:"workPlaneRef"`
	Name         string     `json:"name"`
	Origin       [3]float64 `json:"origin"`
	XAxis        [3]float64 `json:"xAxis"`
	YAxis        [3]float64 `json:"yAxis"`
}
