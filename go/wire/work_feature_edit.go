// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/wire/featureargs"

// MethodWorkFeaturesEdit changes the name or the inputs of a datum point or axis in place.
const MethodWorkFeaturesEdit = "workFeatures.edit"

// EditWorkFeatureArgs is the request of [MethodWorkFeaturesEdit]. Ref is a user datum, such as
// "axis/2". An absent field keeps its value. Name and ShowName are for all datums. At (cm),
// Attachment, Param, and UV are for a point: At makes the point free. Origin (cm), Direction, and
// Length are for an axis of the kind "line"; "" keeps the length, and "0" removes the end. A
// plane has [MethodWorkPlanesRedefine] for its inputs.
type EditWorkFeatureArgs struct {
	Ref        string                          `json:"ref"`
	Name       *string                         `json:"name,omitempty"`
	ShowName   *bool                           `json:"showName,omitempty"`
	At         []float64                       `json:"at,omitempty"`
	Attachment *featureargs.SurfacingEntityRef `json:"attachment,omitempty"`
	Param      *float64                        `json:"param,omitempty"`
	UV         []float64                       `json:"uv,omitempty"`
	Origin     []float64                       `json:"origin,omitempty"`
	Direction  []float64                       `json:"direction,omitempty"`
	Length     string                          `json:"length,omitempty"`
}

// EditWorkFeatureResult is the response of [MethodWorkFeaturesEdit]. Healthy and Reason are as
// for [CreateWorkPointResult].
type EditWorkFeatureResult struct {
	Ref     string `json:"ref"`
	Name    string `json:"name"`
	Healthy bool   `json:"healthy"`
	Reason  string `json:"reason,omitempty"`
}
