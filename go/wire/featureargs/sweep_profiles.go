// SPDX-License-Identifier: Apache-2.0

package featureargs

// SweepProfile is one profile of a [Sweep] with references. Position is its place, a fraction of
// the path; without it the nearest place is used, and the profile must be within 0.01 mm of the
// path. ScaleX and ScaleY (default "1") and Rotation (default "0 deg") change it there. Flip
// turns its direction.
type SweepProfile struct {
	Ref      SurfacingEntityRef `json:"ref"`
	Position *float64           `json:"position,omitempty"`
	ScaleX   string             `json:"scaleX,omitempty"`
	ScaleY   string             `json:"scaleY,omitempty"`
	Rotation string             `json:"rotation,omitempty"`
	Flip     bool               `json:"flip,omitempty"`
}

// OrientationVector is a direction: Vector, or the direction of Ref, a work axis or a straight
// edge.
type OrientationVector struct {
	Vector []float64           `json:"vector,omitempty"`
	Ref    *SurfacingEntityRef `json:"ref,omitempty"`
}
