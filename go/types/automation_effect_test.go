// SPDX-License-Identifier: Apache-2.0

package types

import "testing"

func TestAutomationEffectValid(t *testing.T) {
	for effect, want := range map[AutomationEffect]bool{
		AutomationReadOnly: true, AutomationAdditive: true, AutomationDestructive: true,
		AutomationEffectUnspecified: true, "explodes": false,
	} {
		if got := effect.Valid(); got != want {
			t.Errorf("AutomationEffect(%q).Valid() = %v, want %v", effect, got, want)
		}
	}
}
