// SPDX-License-Identifier: Apache-2.0

package wire

// ReportMember is one object that a feature with more results owns. Role is its function in the
// feature, such as "surface", "fillet", "flange", "trim", "copy", or "seam". SourceKey is the
// input that it comes from, Group (from 0) is its set, and Index (from 0) its place in the set.
type ReportMember struct {
	Role      string `json:"role"`
	Key       string `json:"key"`
	SourceKey string `json:"sourceKey,omitempty"`
	Group     int    `json:"group"`
	Index     int    `json:"index"`
}

// DeviationReport has the distances (cm) between a result and its source. Place is where the
// largest one is.
type DeviationReport struct {
	Maximum           float64     `json:"maximum"`
	Mean              float64     `json:"mean"`
	StandardDeviation float64     `json:"standardDeviation"`
	Place             *[3]float64 `json:"place,omitempty"`
}

// BuiltTolerances are the tolerances that the document had at the build. Position is in cm, and
// Curvature is relative.
type BuiltTolerances struct {
	Position   float64 `json:"position"`
	TangentDeg float64 `json:"tangentDeg"`
	Curvature  float64 `json:"curvature"`
}

// MeshCheckReport counts the parts and the faults of a mesh.
type MeshCheckReport struct {
	Triangles         int `json:"triangles"`
	Vertices          int `json:"vertices"`
	Borders           int `json:"borders"`
	Components        int `json:"components"`
	Degenerate        int `json:"degenerate"`
	NonManifoldEdges  int `json:"nonManifoldEdges"`
	OrientationErrors int `json:"orientationErrors"`
	SelfIntersections int `json:"selfIntersections"`
}

// KeypointReport is one keypoint of a curve (cm). Role is "start" | "middle" | "end" | "center".
type KeypointReport struct {
	Index    int        `json:"index"`
	Role     string     `json:"role"`
	Position [3]float64 `json:"position"`
}

// BlendPointReport is the state of one point of a blend curve. Param is its parameter on the
// curve, and Achieved the continuity there.
type BlendPointReport struct {
	ID       string     `json:"id"`
	Position [3]float64 `json:"position"`
	Param    float64    `json:"param"`
	Achieved string     `json:"achieved"`
}

// ProjectTangentReport is the result of the curve operation "projectTangent". Position and
// Tangent are in cm.
type ProjectTangentReport struct {
	Position        [3]float64 `json:"position"`
	Tangent         [3]float64 `json:"tangent"`
	TargetUV        []float64  `json:"targetUv,omitempty"`
	Degree          int        `json:"degree"`
	ControlPoints   int        `json:"controlPoints"`
	TangentErrorDeg float64    `json:"tangentErrorDeg"`
	CurvatureError  float64    `json:"curvatureError"`
}

// GapCheckReport has the largest error (cm) of a gap, and the places (cm) where the error is
// above the limit.
type GapCheckReport struct {
	MaximumError float64      `json:"maximumError"`
	Places       [][3]float64 `json:"places,omitempty"`
}

// FormReport tells the form in each direction: "open" | "closed" | "periodic". A curve has only
// the values of U.
type FormReport struct {
	U            string `json:"u"`
	V            string `json:"v,omitempty"`
	SpansU       int    `json:"spansU"`
	SpansV       int    `json:"spansV,omitempty"`
	DistinctCvsU int    `json:"distinctCvsU"`
	DistinctCvsV int    `json:"distinctCvsV,omitempty"`
}

// ScanSampleReport compares the scan points that a fit used with the number that it needs.
type ScanSampleReport struct {
	Used     int `json:"used"`
	Required int `json:"required"`
}

// StationCurveReport is one curve through the results of stations. A station without a result
// divides the curve.
type StationCurveReport struct {
	EdgeKey      string `json:"edgeKey"`
	FirstStation int    `json:"firstStation"`
	LastStation  int    `json:"lastStation"`
}
