// SPDX-License-Identifier: Apache-2.0

package wire

const (
	// MethodDocumentGetModelingSettings reads the modeling settings of a document.
	MethodDocumentGetModelingSettings = "document.getModelingSettings"
	// MethodDocumentSetModelingSettings changes the modeling settings of a document.
	MethodDocumentSetModelingSettings = "document.setModelingSettings"
)

// GetModelingSettingsArgs is the request of [MethodDocumentGetModelingSettings] (Document 0 ⇒
// active).
type GetModelingSettingsArgs struct {
	Document uint64 `json:"document,omitempty"`
}

// SetModelingSettingsArgs is the request of [MethodDocumentSetModelingSettings] (Document 0 ⇒
// active). An absent setting keeps its value. RationalPrimitives tells if a new
// [featureargs.SurfacePrimitive] is exact, with weights.
type SetModelingSettingsArgs struct {
	Document           uint64 `json:"document,omitempty"`
	RationalPrimitives *bool  `json:"rationalPrimitives,omitempty"`
}

// ModelingSettingsResult is the response of the two methods. RationalPrimitives is false in a new
// document.
type ModelingSettingsResult struct {
	RationalPrimitives bool `json:"rationalPrimitives"`
}
