// SPDX-License-Identifier: Apache-2.0

package wire

// MethodLightingDeleteLight deletes lights of a document.
const MethodLightingDeleteLight = "lighting.deleteLight"

// ListLightsArgs is the optional request of [MethodLightingListLights] (Document 0 ⇒ active).
type ListLightsArgs struct {
	Document uint64 `json:"document,omitempty"`
}

// DeleteLightsArgs is the request of [MethodLightingDeleteLight] (Document 0 ⇒ active). Indexes
// are those of [LightInfo] before the call. All lights go in one undo step; an index without a
// light is refused, and then no light goes.
type DeleteLightsArgs struct {
	Document uint64 `json:"document,omitempty"`
	Indexes  []int  `json:"indexes"`
}
