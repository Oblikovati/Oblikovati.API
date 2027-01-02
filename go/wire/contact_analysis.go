// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/wire/featureargs"

// MethodAnalysisContact finds the places of surfaces that a sphere can touch and that are too sharp there.
const MethodAnalysisContact = "analysis.contact"

// ContactAnalysisArgs is the request of [MethodAnalysisContact] (Document 0 ⇒ active). A place is
// relevant when a sphere with SphereRadius (default "100 mm") can touch it. It is compliant when
// its radius is not less than Radius (default "1 mm"). The two lengths are 0.001 to 10000 mm.
// AngleTolerance (0.05 to 5 deg, default "0.2 deg") is the largest angle between adjacent
// triangles of the analysis mesh. IncludeSamples adds the places to the result.
type ContactAnalysisArgs struct {
	Document       uint64                           `json:"document,omitempty"`
	Targets        []featureargs.SurfacingEntityRef `json:"targets"`
	SphereRadius   string                           `json:"sphereRadius,omitempty"`
	Radius         string                           `json:"radius,omitempty"`
	AngleTolerance string                           `json:"angleTolerance,omitempty"`
	IncludeSamples bool                             `json:"includeSamples,omitempty"`
}

// ContactSample is one place (cm). State is "compliant" | "nonCompliant" | "unreachable".
type ContactSample struct {
	At    [3]float64 `json:"at"`
	State string     `json:"state"`
}

// ContactPlace is the place with the smallest Radius that the sphere can touch (cm).
type ContactPlace struct {
	At     [3]float64 `json:"at"`
	Radius float64    `json:"radius"`
}

// ContactAnalysisResult is the response of [MethodAnalysisContact]. The three areas are in cm².
// Worst is absent when the sphere touches no curved place.
type ContactAnalysisResult struct {
	CompliantArea    float64         `json:"compliantArea"`
	NonCompliantArea float64         `json:"nonCompliantArea"`
	UnreachableArea  float64         `json:"unreachableArea"`
	Worst            *ContactPlace   `json:"worst,omitempty"`
	Samples          []ContactSample `json:"samples,omitempty"`
}
