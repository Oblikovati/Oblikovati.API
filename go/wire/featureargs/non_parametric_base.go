// SPDX-License-Identifier: Apache-2.0

package featureargs

import "oblikovati.org/api/types"

// KindNonParametricBaseFeature promotes a transient B-Rep body or inline
// BrepBodyDefinition into a persistent Part base feature (ADR-0044,
// Oblikovati/Oblikovati#4246).
const KindNonParametricBaseFeature = "nonParametricBaseFeature"

// NonParametricBaseFeature promotes a transient B-Rep handle or an inline
// BrepBodyDefinition into a persistent Part NonParametricBaseFeature
// (mirroring Inventor NonParametricBaseFeatures.AddByDefinition). All coordinates
// in Definition are in database units (cm).
type NonParametricBaseFeature struct {
	// BodyHandle is a transient B-Rep handle returned by brep.createFromDefinition
	// or any brep.* method. Mutually exclusive with Definition.
	BodyHandle uint64 `json:"bodyHandle,omitempty"`
	// Definition is an inline bottom-up B-Rep body definition for one-step authoring.
	// Mutually exclusive with BodyHandle.
	Definition *types.BrepBodyDefinition `json:"definition,omitempty"`
	// OutputType is "surface", "solid", or "composite" (defaults to "surface" when
	// solid is false and "solid" when solid is true).
	OutputType string `json:"outputType,omitempty"`
	// Name is the optional feature display name (defaults to "Base1", "Base2", ...).
	Name string `json:"name,omitempty"`
}

// Kind reports the feature kind NonParametricBaseFeature creates.
func (NonParametricBaseFeature) Kind() string { return KindNonParametricBaseFeature }

// nonParametricBaseArgs is the base-feature contribution to [All].
var nonParametricBaseArgs = []Arg{NonParametricBaseFeature{}}
