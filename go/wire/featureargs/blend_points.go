// SPDX-License-Identifier: Apache-2.0

package featureargs

// BlendConstraint tells how a curve goes through a point. Interpolation is "location" (only the
// place) | "direction" | "geometry" (the curvature of the attached item too); the default is
// "geometry" for an attached point, or else "location". DirectionType is "free" (default) |
// "directed" (Direction, a vector) | "parallel" (DirectionRef, a curve). CurvatureType is
// "geometric" (default) | "parametric"; it is saved, but it has no effect below G2.
type BlendConstraint struct {
	Interpolation string              `json:"interpolation,omitempty"`
	DirectionType string              `json:"directionType,omitempty"`
	Direction     []float64           `json:"direction,omitempty"`
	DirectionRef  *SurfacingEntityRef `json:"directionRef,omitempty"`
	CurvatureType string              `json:"curvatureType,omitempty"`
}

// BlendCurvePoint is one point of a [BlendCurve]. ID is stable, thus a point keeps its identity
// after an insertion; the host makes an empty one. The point is at Position (three lengths), or
// on Attachment: a curve at Param, or a surface at UV, in the parameters of the geometry.
// Continuity is "g0" (default) | "g1" | "g2" | "g3" | "impliedTangent". TangentLength (more than
// 0, default "1") is a scale. Shown (default true) shows the point in the view.
type BlendCurvePoint struct {
	ID            string              `json:"id,omitempty"`
	Position      []string            `json:"position,omitempty"`
	Attachment    *SurfacingEntityRef `json:"attachment,omitempty"`
	Param         *float64            `json:"param,omitempty"`
	UV            []float64           `json:"uv,omitempty"`
	Continuity    string              `json:"continuity,omitempty"`
	Constraint    *BlendConstraint    `json:"constraint,omitempty"`
	TangentLength string              `json:"tangentLength,omitempty"`
	Shown         *bool               `json:"shown,omitempty"`
}

// EditPointOption gives the constraint of one interior point of an [EditPointCurve]. Index (from
// 0) is its place in Points. Continuity is as for [BlendCurvePoint].
type EditPointOption struct {
	Index      int              `json:"index"`
	Continuity string           `json:"continuity,omitempty"`
	Constraint *BlendConstraint `json:"constraint,omitempty"`
}
