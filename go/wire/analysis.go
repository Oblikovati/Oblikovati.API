// SPDX-License-Identifier: Apache-2.0

package wire

// Analysis DTOs (M18-F01 #423): engineering analysis on the model. Mass properties of the active
// part — volume, surface area, centre of mass and mass.

// MeasureArgs is the request of [MethodAnalysisMeasure]: measure an entity (or pair) of the active
// part's body BodyIndex, identified by reference key(s). Type selects the quantity: "length"
// (edge KeyA), "area" (face KeyA), "distance" (straight line between vertices KeyA and KeyB),
// "minDistance" (closest approach between the two entities KeyA and KeyB, each a vertex/edge/face),
// "angle" (between two entities KeyA and KeyB — an edge's direction or a planar face's normal —
// or, when KeyC is given, the angle at apex vertex KeyB between vertices KeyA and KeyC), or
// "loopLength" (the perimeter of face KeyA — its outer boundary loop length).
type MeasureArgs struct {
	BodyIndex int    `json:"bodyIndex,omitempty"`
	Type      string `json:"type"`
	KeyA      string `json:"keyA"`
	KeyB      string `json:"keyB,omitempty"`
	KeyC      string `json:"keyC,omitempty"`
}

// MeasureResult is the response of [MethodAnalysisMeasure]: the measured value and its unit
// ("mm" for length/distance/minDistance, "mm²" for area, "deg" for angle).
type MeasureResult struct {
	Type  string  `json:"type"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

// ModelHealthArgs is the request of [MethodAnalysisModelHealth]: aggregate the active part's
// feature health. It has no fields — it inspects the active document.
type ModelHealthArgs struct{}

// FeatureHealth is one feature's health on the wire: its Name, Status ("ok"/"warning"/"sick"/
// "suppressed", matching [oblikovati.org/api/types.HealthStatus]) and a Reason when not OK.
type FeatureHealth struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// ModelHealthResult is the response of [MethodAnalysisModelHealth]: the overall (worst) status
// across the part's features, the count of sick features, and every feature that is not OK so the
// UI can list them for repair.
type ModelHealthResult struct {
	Overall   string          `json:"overall"`
	SickCount int             `json:"sickCount"`
	Unhealthy []FeatureHealth `json:"unhealthy,omitempty"`
}

// MassOverride specifies an explicit mass, centroid, and inertia tensor for a
// virtual or lumped occurrence during assembly mass-properties rollup.
type MassOverride struct {
	OccurrenceKey string     `json:"occurrenceKey"`
	MassG         float64    `json:"massG"`
	CentroidMm    [3]float64 `json:"centroidMm,omitempty"`
	InertiaGmm2   [6]float64 `json:"inertiaGmm2,omitempty"` // [Ixx, Iyy, Izz, Ixy, Iyz, Izx]
}

// MassPropertiesArgs is the request of [MethodAnalysisMassProperties]: compute the active part's
// or assembly's mass properties. DensityGCm3 is the material density in g/cm³ used for the mass
// (0 ⇒ 1.0, so the mass equals the volume in cm³).
type MassPropertiesArgs struct {
	// DensityGCm3 overrides the material density (g/cm³). 0 ⇒ the part's assigned material density,
	// falling back to 1.0 when no material is assigned.
	DensityGCm3 float64 `json:"densityGCm3,omitempty"`
	// Accuracy is the tessellation fidelity ("low"/"medium"/"high"; empty ⇒ medium).
	Accuracy string `json:"accuracy,omitempty"`
	// IncludeAssembly rolls up all non-excluded assembly occurrences when the active document is an assembly.
	IncludeAssembly bool `json:"includeAssembly,omitempty"`
	// ShellThicknessCm assigns a uniform wall thickness (cm) for open surface bodies.
	ShellThicknessCm float64 `json:"shellThicknessCm,omitempty"`
	// Overrides supplies virtual or lumped point-mass overrides keyed by OccurrenceKey.
	Overrides []MassOverride `json:"overrides,omitempty"`
}

// MassPropertiesResult is the response of [MethodAnalysisMassProperties]: the part's combined
// geometry properties (over all its solid bodies), mass, and mass moment of inertia about the
// centroid. Lengths are millimetres; inertia is g·mm².
//
// OpenSurfaceAreaMm2 is the area of the surface bodies without a volume, and OpenBodyCount their
// number; the other values do not include them.
type MassPropertiesResult struct {
	VolumeMm3      float64 `json:"volumeMm3"`
	SurfaceAreaMm2 float64 `json:"surfaceAreaMm2"`
	MassG          float64 `json:"massG"`
	DensityGCm3    float64 `json:"densityGCm3"`
	CentroidXMm    float64 `json:"centroidXMm"`
	CentroidYMm    float64 `json:"centroidYMm"`
	CentroidZMm    float64 `json:"centroidZMm"`
	// Mass moment of inertia about the centroid (g·mm²); Ixy/Iyz/Izx are products of inertia.
	InertiaXxGmm2 float64 `json:"inertiaXxGmm2"`
	InertiaYyGmm2 float64 `json:"inertiaYyGmm2"`
	InertiaZzGmm2 float64 `json:"inertiaZzGmm2"`
	InertiaXyGmm2 float64 `json:"inertiaXyGmm2"`
	InertiaYzGmm2 float64 `json:"inertiaYzGmm2"`
	InertiaZxGmm2 float64 `json:"inertiaZxGmm2"`
	// Principal moments of inertia (g·mm²) and their axes (unit vectors, rows aligned to the
	// moments) about the centroid.
	PrincipalMomentsGmm2 [3]float64    `json:"principalMomentsGmm2"`
	PrincipalAxes        [3][3]float64 `json:"principalAxes"`

	OpenSurfaceAreaMm2 *float64 `json:"openSurfaceAreaMm2,omitempty"`
	OpenBodyCount      int      `json:"openBodyCount,omitempty"`
}

// Continuity analysis method and normalization constants (G3).
const (
	// MethodAnalysisContinuity evaluates G0/G1/G2/G3 continuity between a pair
	// of surface edges or curve endpoints on any analytic or NURBS B-Rep body.
	MethodAnalysisContinuity = "analysis.continuity"

	// CurvatureNormalization modes for [AnalysisContinuityArgs.CurvatureNormalization].
	CurvatureNormMax      = "max"      // |kA - kB| / max(|kA|, |kB|)
	CurvatureNormSum      = "sum"      // |kA - kB| / (|kA| + |kB|)
	CurvatureNormRelative = "relative" // |kA - kB| / |kA| (relative to master side A)
)

// ContinuityEntityRef addresses one side of a continuity check (either a surface
// edge via BodyKey/BodyIndex + EdgeKey/FaceKey, or a curve endpoint with Endpoint
// set to "start" or "end").
type ContinuityEntityRef struct {
	BodyIndex int    `json:"bodyIndex,omitempty"`
	BodyKey   string `json:"bodyKey,omitempty"`
	EdgeKey   string `json:"edgeKey,omitempty"`
	FaceKey   string `json:"faceKey,omitempty"`
	// Endpoint selects curve-curve endpoint mode: "start", "end", or empty (auto/surface-edge).
	Endpoint string `json:"endpoint,omitempty"`
}

// ContinuityTolerances sets the pass/fail thresholds for [MethodAnalysisContinuity].
// Position is in database units (cm); TangentDeg is in degrees; CurvatureRel is
// dimensionless under the chosen CurvatureNormalization.
//
// CurvatureRateRel (default 0.10) is the limit for the change of the curvature (G3).
type ContinuityTolerances struct {
	Position     float64 `json:"position,omitempty"`
	TangentDeg   float64 `json:"tangentDeg,omitempty"`
	CurvatureRel float64 `json:"curvatureRel,omitempty"`

	CurvatureRateRel float64 `json:"curvatureRateRel,omitempty"`
}

// AnalysisContinuityArgs is the request of [MethodAnalysisContinuity]: evaluate
// G0/G1/G2/G3 geometric continuity between two surface edges or two curve endpoints.
// Position gaps and sample points are in database units (cm).
type AnalysisContinuityArgs struct {
	A                      ContinuityEntityRef   `json:"a"`
	B                      ContinuityEntityRef   `json:"b"`
	Samples                int                   `json:"samples,omitempty"`
	Tolerances             *ContinuityTolerances `json:"tolerances,omitempty"`
	CurvatureNormalization string                `json:"curvatureNormalization,omitempty"`
}

// ContinuitySample is one evaluated station along a surface seam or at a curve
// endpoint junction. PointA/PointB and G0Gap are in database units (cm).
type ContinuitySample struct {
	T          float64    `json:"t"`
	PointA     [3]float64 `json:"pointA"`
	PointB     [3]float64 `json:"pointB"`
	G0Gap      float64    `json:"g0Gap"`
	G1AngleDeg float64    `json:"g1AngleDeg"`
	G2CurvDiff float64    `json:"g2CurvDiff"`
	G3RateDiff float64    `json:"g3RateDiff,omitempty"`
}

// AnalysisContinuityResult is the response of [MethodAnalysisContinuity]: worst-case
// and per-sample G0/G1/G2/G3 deviations plus pass flags. MaxG0Gap and sample points
// are in database units (cm).
type AnalysisContinuityResult struct {
	Mode                   string             `json:"mode"`
	CurvatureNormalization string             `json:"curvatureNormalization"`
	MaxG0Gap               float64            `json:"maxG0Gap"`
	MaxG1AngleDeg          float64            `json:"maxG1AngleDeg"`
	MaxG2CurvDiff          float64            `json:"maxG2CurvDiff"`
	MaxG3RateDiff          float64            `json:"maxG3RateDiff,omitempty"`
	PassG0                 bool               `json:"passG0"`
	PassG1                 bool               `json:"passG1"`
	PassG2                 bool               `json:"passG2"`
	PassG3                 bool               `json:"passG3,omitempty"`
	Achieved               string             `json:"achieved"`
	Samples                []ContinuitySample `json:"samples,omitempty"`
}
