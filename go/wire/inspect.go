// SPDX-License-Identifier: Apache-2.0

package wire

// Non-modal Viewport Inspection & Diagnostic Shading DTOs (Unified UX).
// Evaluates mixed analytic and NURBS models non-modally without detached panel
// chrome; all coordinates and deviation distances are in database units (cm).

const (
	// MethodInspectSetDiagnosticShading activates or disables non-modal viewport
	// diagnostic shading (zebra, isophotes, curvature, draft).
	MethodInspectSetDiagnosticShading = "inspect.setDiagnosticShading"
	// MethodInspectDeviationMap computes surface-to-surface or face-to-face
	// deviation statistics and optional viewport overlay samples (in cm).
	MethodInspectDeviationMap = "inspect.deviationMap"
)

// DiagnosticShadingArgs is the request of [MethodInspectSetDiagnosticShading].
// Mode is "off" | "zebra" | "isophotes" | "gaussianCurvature" | "meanCurvature" |
// "minRadius" | "draft". BodyKeys/FaceKeys optionally scope shading to a subset
// of geometry (empty applies to all visible bodies).
type DiagnosticShadingArgs struct {
	Mode            string    `json:"mode"`
	BodyKeys        []string  `json:"bodyKeys,omitempty"`
	FaceKeys        []string  `json:"faceKeys,omitempty"`
	StripeCount     int       `json:"stripeCount,omitempty"`
	StripeDirection []float64 `json:"stripeDirection,omitempty"`
	PullDirection   []float64 `json:"pullDirection,omitempty"`
	DraftAngleDeg   float64   `json:"draftAngleDeg,omitempty"`
	MinValue        *float64  `json:"minValue,omitempty"`
	MaxValue        *float64  `json:"maxValue,omitempty"`
}

// DiagnosticShadingResult is the response of [MethodInspectSetDiagnosticShading].
type DiagnosticShadingResult struct {
	Mode   string `json:"mode"`
	Active bool   `json:"active"`
}

// DeviationMapArgs is the request of [MethodInspectDeviationMap]: measure
// surface/face deviation between Source and Target geometry. MaxDisplayDistance
// is in database units (cm).
//
// Ramp (default "10 mm") is the deviation with the last color of the overlay, and Acceptable
// (default "1 mm", less than Ramp) is the deviation without a color; both are ScalarParameter
// lengths. Absolute ignores the side of a deviation. Bands shows 7 colors without a transition.
type DeviationMapArgs struct {
	SourceBodyKey      string   `json:"sourceBodyKey,omitempty"`
	SourceFaceKeys     []string `json:"sourceFaceKeys,omitempty"`
	TargetBodyKey      string   `json:"targetBodyKey,omitempty"`
	TargetFaceKeys     []string `json:"targetFaceKeys,omitempty"`
	SampleDensity      int      `json:"sampleDensity,omitempty"`
	MaxDisplayDistance float64  `json:"maxDisplayDistance,omitempty"`
	ShowOverlay        bool     `json:"showOverlay,omitempty"`
	Ramp               string   `json:"ramp,omitempty"`
	Acceptable         string   `json:"acceptable,omitempty"`
	Absolute           bool     `json:"absolute,omitempty"`
	Bands              bool     `json:"bands,omitempty"`
}

// DeviationSample is one evaluated deviation station. Point, Distance, and
// SignedDistance are in database units (cm).
type DeviationSample struct {
	Point          [3]float64 `json:"point"`
	Distance       float64    `json:"distance"`
	SignedDistance float64    `json:"signedDistance,omitempty"`
}

// DeviationMapResult is the response of [MethodInspectDeviationMap]. Unit is
// explicitly reported ("cm"); MaxDeviation, MeanDeviation, RmsDeviation, and
// sample points/distances are in that unit.
type DeviationMapResult struct {
	Unit          string            `json:"unit"`
	MaxDeviation  float64           `json:"maxDeviation"`
	MeanDeviation float64           `json:"meanDeviation"`
	RmsDeviation  float64           `json:"rmsDeviation"`
	SampleCount   int               `json:"sampleCount"`
	Samples       []DeviationSample `json:"samples,omitempty"`
}
