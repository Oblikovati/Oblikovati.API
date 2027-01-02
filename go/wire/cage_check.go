// SPDX-License-Identifier: Apache-2.0

package wire

// MethodFreeformCheckCages finds the parts of control cages that make the surface worse.
const MethodFreeformCheckCages = "freeform.checkCages"

// CageCheckArgs is the request of [MethodFreeformCheckCages] (Document 0 ⇒ active). Empty
// BodyKeys means all visible subdivision bodies. Only the check of triangles is on by default.
//
//   - CheckStarPoints finds vertices with an irregular number of edges, from LeastValence (2 to
//     20, default 2).
//   - CheckTriangles (default true) finds faces with three sides.
//   - CheckFaceSides finds faces with LeastSides (3 to 64, default 5) or more sides.
//   - CheckOverlappingCvs finds vertices that are nearer than CvTolerance (default "0.8 mm").
//   - CheckCageEdges finds edges that are shorter than CageEdgeTolerance (default "10 mm").
type CageCheckArgs struct {
	Document            uint64   `json:"document,omitempty"`
	BodyKeys            []string `json:"bodyKeys,omitempty"`
	CheckStarPoints     bool     `json:"checkStarPoints,omitempty"`
	LeastValence        int      `json:"leastValence,omitempty"`
	CheckTriangles      *bool    `json:"checkTriangles,omitempty"`
	CheckFaceSides      bool     `json:"checkFaceSides,omitempty"`
	LeastSides          int      `json:"leastSides,omitempty"`
	CheckOverlappingCvs bool     `json:"checkOverlappingCvs,omitempty"`
	CvTolerance         string   `json:"cvTolerance,omitempty"`
	CheckCageEdges      bool     `json:"checkCageEdges,omitempty"`
	CageEdgeTolerance   string   `json:"cageEdgeTolerance,omitempty"`
}

// CageFault is one part of a cage that a check found. Check is "starPoints" | "triangles" |
// "facesBySides" | "overlappingCvs" | "shortEdges". Problem is a text for the user. At is the
// middle of the part, and Corners has its vertices (all cm): one for a vertex, two for an edge,
// and all of a face.
type CageFault struct {
	Check   string       `json:"check"`
	BodyKey string       `json:"bodyKey"`
	Name    string       `json:"name"`
	Problem string       `json:"problem"`
	At      [3]float64   `json:"at"`
	Corners [][3]float64 `json:"corners"`
}

// CageCheckCount is the number of all faults of one check.
type CageCheckCount struct {
	Check string `json:"check"`
	Count int    `json:"count"`
}

// CageCheckResult is the response of [MethodFreeformCheckCages]. Cages is the number of cages
// that were checked. Faults has the first 1000 of each check, and Counts has all. Unread has a
// text for each cage that the host could not read.
type CageCheckResult struct {
	Cages  int              `json:"cages"`
	Faults []CageFault      `json:"faults"`
	Counts []CageCheckCount `json:"counts"`
	Unread []string         `json:"unread,omitempty"`
}
