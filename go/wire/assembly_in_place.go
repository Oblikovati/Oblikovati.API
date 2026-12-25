// SPDX-License-Identifier: Apache-2.0

package wire

// The edit-in-place surface (Oblikovati/Oblikovati#4438): edit a component in its assembly while the
// other components stay visible, and return to the assembly around it. The edited component becomes
// the active document, so each method for the active part or assembly then works on it.

// EditInPlaceArgs is the request of [MethodAssemblyEditInPlace]: edit the component at Path. Path has
// the occurrence session id at each level, from the active assembly down to the component, so [4]
// edits a component of the active assembly and [4,9] a component of its subassembly 4. When a
// subassembly is edited in place already, Path starts there and adds levels. The host refuses an
// empty Path, a suppressed or virtual component, and a component that is not a loaded part or assembly.
type EditInPlaceArgs struct {
	Path []uint64 `json:"path"`
}

// InPlaceEditLevel is one step from the top assembly to the edited component: the document id of the
// Assembly that contains the component, the component's Occurrence session id and Name there, and the
// Document id of the component itself.
type InPlaceEditLevel struct {
	Assembly   uint64 `json:"assembly"`
	Occurrence uint64 `json:"occurrence"`
	Name       string `json:"name"`
	Document   uint64 `json:"document"`
}

// InPlaceEditState is the reply of the edit-in-place methods: the Levels from the top assembly to the
// edited component, which is the last one. Levels is empty when the active document is not edited in
// place. [MethodAssemblyReturnToParent] needs one level or more, and [MethodAssemblyReturnToTop] needs
// two or more, because the parent of the first level is the top.
type InPlaceEditState struct {
	Levels []InPlaceEditLevel `json:"levels"`
}
