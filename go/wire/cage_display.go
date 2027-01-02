// SPDX-License-Identifier: Apache-2.0

package wire

// MethodFreeformSetCageVisible shows or hides the control cages of subdivision bodies.
const MethodFreeformSetCageVisible = "freeform.setCageVisible"

// SetCageVisibleArgs is the request of [MethodFreeformSetCageVisible] (Document 0 ⇒ active).
// BodyKeys are subdivision bodies; empty means all of them. Visible false hides the control cage,
// but not the surface.
type SetCageVisibleArgs struct {
	Document uint64   `json:"document,omitempty"`
	BodyKeys []string `json:"bodyKeys,omitempty"`
	Visible  bool     `json:"visible"`
}
