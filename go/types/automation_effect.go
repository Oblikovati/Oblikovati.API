// SPDX-License-Identifier: Apache-2.0

package types

// AutomationEffect tells what an automation method of an add-in can do to the documents, the files,
// and the state of the add-in. A client uses it to decide if it must ask the user before the call.
type AutomationEffect string

const (
	// AutomationEffectUnspecified means that the add-in did not declare the effect. A client must
	// then use the rules for [AutomationDestructive].
	AutomationEffectUnspecified AutomationEffect = ""
	// AutomationReadOnly means that the method changes nothing.
	AutomationReadOnly AutomationEffect = "readOnly"
	// AutomationAdditive means that the method only adds, and keeps all that exists.
	AutomationAdditive AutomationEffect = "additive"
	// AutomationDestructive means that the method can change or delete what exists.
	AutomationDestructive AutomationEffect = "destructive"
)

// Valid reports whether e is a declared effect or unspecified.
//
//	ok := types.AutomationReadOnly.Valid() // true
func (e AutomationEffect) Valid() bool {
	switch e {
	case AutomationEffectUnspecified, AutomationReadOnly, AutomationAdditive, AutomationDestructive:
		return true
	default:
		return false
	}
}
