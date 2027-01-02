// SPDX-License-Identifier: Apache-2.0

package wire

// SurfaceReport has the values that a surface or curve feature measured on its own result. A
// field is absent when the feature did not measure it; absent is not zero. Lengths are in cm.
//
// Members lists all objects of the feature. ToleranceMet false means that the result is good, but
// MaxDeviation is above the requested tolerance. MinimumGap and UsedWidth are in cm. Corners (cm)
// are those of the outline of a combined surface. MissedStations are the numbers of the stations
// without a result. Clipped tells that a part was outside of the range, and WrappedAxes ("u",
// "v") that a closed axis was used more than one time. SkippedCount is the number of copies that
// are left out.
type SurfaceReport struct {
	// MaxDeviation is the largest distance (cm) between the result and its source.
	MaxDeviation     *float64                `json:"maxDeviation,omitempty"`
	Alignment        *SurfaceAlignmentReport `json:"alignment,omitempty"`
	Sides            []FilletSideReport      `json:"sides,omitempty"`
	RadiusStations   []RadiusStationReport   `json:"radiusStations,omitempty"`
	Sections         []SurfaceSectionReport  `json:"sections,omitempty"`
	CurveOnSurface   *CurveOnSurfaceReport   `json:"curveOnSurface,omitempty"`
	UVDirections     *UVDirectionsReport     `json:"uvDirections,omitempty"`
	ObjectTransforms []ObjectTransformInfo   `json:"objectTransforms,omitempty"`
	MovedVertices    []MovedVertexReport     `json:"movedVertices,omitempty"`

	Members             []ReportMember        `json:"members,omitempty"`
	Deviation           *DeviationReport      `json:"deviation,omitempty"`
	ToleranceMet        *bool                 `json:"toleranceMet,omitempty"`
	BuiltTolerances     *BuiltTolerances      `json:"builtTolerances,omitempty"`
	MeshCheck           *MeshCheckReport      `json:"meshCheck,omitempty"`
	Keypoints           []KeypointReport      `json:"keypoints,omitempty"`
	BlendPoints         []BlendPointReport    `json:"blendPoints,omitempty"`
	ProjectTangent      *ProjectTangentReport `json:"projectTangent,omitempty"`
	GapCheck            *GapCheckReport       `json:"gapCheck,omitempty"`
	MinimumGap          *float64              `json:"minimumGap,omitempty"`
	FreeEdgeKeys        []string              `json:"freeEdgeKeys,omitempty"`
	NonManifoldEdgeKeys []string              `json:"nonManifoldEdgeKeys,omitempty"`
	Corners             [][3]float64          `json:"corners,omitempty"`
	Form                *FormReport           `json:"form,omitempty"`
	StitchCount         *int                  `json:"stitchCount,omitempty"`
	SkippedCount        *int                  `json:"skippedCount,omitempty"`
	UsedWidth           *float64              `json:"usedWidth,omitempty"`
	Samples             *ScanSampleReport     `json:"samples,omitempty"`
	Curves              []StationCurveReport  `json:"curves,omitempty"`
	MissedStations      []int                 `json:"missedStations,omitempty"`
	LabelPlace          *[3]float64           `json:"labelPlace,omitempty"`
	Clipped             bool                  `json:"clipped,omitempty"`
	WrappedAxes         []string              `json:"wrappedAxes,omitempty"`
}

// SurfaceAlignmentReport compares the requested continuity of an aligned edge with the achieved
// one ("none" | "g0" | "g1" | "g2" | "g3"). The measured values have the names and the units of
// [AnalysisContinuityResult]. UsedEdgeKey and UsedCurveEnd tell what the host selected.
type SurfaceAlignmentReport struct {
	Requested     string  `json:"requested"`
	Achieved      string  `json:"achieved"`
	MaxG0Gap      float64 `json:"maxG0Gap"`
	MaxG1AngleDeg float64 `json:"maxG1AngleDeg"`
	MaxG2CurvDiff float64 `json:"maxG2CurvDiff"`
	// MaxG3RateDiff is absent when the host did not measure the curvature rate.
	MaxG3RateDiff *float64 `json:"maxG3RateDiff,omitempty"`
	UsedEdgeKey   string   `json:"usedEdgeKey,omitempty"`
	UsedCurveEnd  string   `json:"usedCurveEnd,omitempty"`
}

// FilletSideReport is the continuity of a fillet at one surface set (Side 1 or 2).
//
// The gap and the curvature rate are absent when the host did not measure them.
type FilletSideReport struct {
	Side          int     `json:"side"`
	Requested     string  `json:"requested"`
	Achieved      string  `json:"achieved"`
	MaxG1AngleDeg float64 `json:"maxG1AngleDeg"`
	MaxG2CurvDiff float64 `json:"maxG2CurvDiff"`

	MaxG0Gap      *float64 `json:"maxG0Gap,omitempty"`
	MaxG3RateDiff *float64 `json:"maxG3RateDiff,omitempty"`
}

// RadiusStationReport is the radius (cm) at one Position, a fraction (0 to 1) of the length.
type RadiusStationReport struct {
	Position float64 `json:"position"`
	Radius   float64 `json:"radius"`
}

// SurfaceSectionReport has the curves of one plane on one surface. PlaneIndex starts at 0,
// Offset (cm) is the distance of the plane along the normal, and SurfaceIndex is the place in
// the request. CurveKeys is empty when the plane does not cut the surface.
type SurfaceSectionReport struct {
	PlaneIndex   int      `json:"planeIndex"`
	Offset       float64  `json:"offset"`
	SurfaceIndex int      `json:"surfaceIndex"`
	CurveKeys    []string `json:"curveKeys,omitempty"`
}

// CurveOnSurfaceReport tells the state of a curve on a surface. Usage is "geometry" or
// "visual", and MaxDistance (cm) is the largest distance between the curve and the surface.
type CurveOnSurfaceReport struct {
	SurfaceKey  string  `json:"surfaceKey"`
	Usage       string  `json:"usage"`
	Visible     bool    `json:"visible"`
	UsedByTrim  bool    `json:"usedByTrim"`
	MaxDistance float64 `json:"maxDistance"`
}

// UVDirectionsReport has the unit tangents of a surface at the middle of its domain.
type UVDirectionsReport struct {
	U [3]float64 `json:"u"`
	V [3]float64 `json:"v"`
}

// MovedVertexReport is one vertex that a proportional modification moved. U and V name a CV of a
// surface, and Index names a CV of a curve or a vertex of a mesh. Weight is the part of the full
// movement, and Distance (cm) is the result.
type MovedVertexReport struct {
	U        int     `json:"u,omitempty"`
	V        int     `json:"v,omitempty"`
	Index    int     `json:"index,omitempty"`
	Weight   float64 `json:"weight"`
	Distance float64 `json:"distance"`
}
