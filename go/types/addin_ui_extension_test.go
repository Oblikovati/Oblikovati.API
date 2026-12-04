// SPDX-License-Identifier: Apache-2.0

package types

import "testing"

func TestAddInUITierValidation(t *testing.T) {
	if UITierUnspecified.Valid() || AddInUITier("bogus").Valid() {
		t.Fatal("expected empty and unknown UI tiers to be invalid")
	}
	for _, tier := range AllAddInUITiers() {
		if !tier.Valid() {
			t.Errorf("tier %q reported invalid", tier)
		}
	}
}

func TestCommandPlacementOrdinalsAndRibbonVisibility(t *testing.T) {
	if PlacementRibbon != 0 || PlacementPopupItem != 1 || PlacementPanelAction != 2 || PlacementHeadless != 3 {
		t.Fatalf("unexpected CommandPlacement ordinals")
	}
	if !PlacementRibbon.ShowsInRibbon() || PlacementPopupItem.ShowsInRibbon() || PlacementHeadless.ShowsInRibbon() {
		t.Fatalf("ShowsInRibbon mismatch")
	}
	if !PlacementPanelAction.IsValid() || CommandPlacement(99).IsValid() {
		t.Fatalf("IsValid mismatch")
	}
	if got := PlacementPopupItem.String(); got != "popupItem" {
		t.Fatalf("PlacementPopupItem.String() = %q, want popupItem", got)
	}
}

func TestWindowLayoutAndModalEnums(t *testing.T) {
	if !DockViewportSplit.IsValid() || DockViewportSplit != 4 || DockViewportSplit.String() != "viewportSplit" {
		t.Fatalf("DockViewportSplit mismatch: %d %q", DockViewportSplit, DockViewportSplit.String())
	}
	if !DockMergeSplitHorizontal.IsValid() || DockMergeMode(9).IsValid() || DockMergeTabbed.String() != "tabbed" {
		t.Fatalf("DockMergeMode mismatch")
	}
	if !StartupWithEnvironment.IsValid() || WindowStartupPolicy(9).IsValid() || StartupRestoreDocument.String() != "restoreDocument" {
		t.Fatalf("WindowStartupPolicy mismatch")
	}
	if !ModalNavSingle.Valid() || !ModalNavSidebar.Valid() || !ModalNavTabs.Valid() || !ModalNavWizard.Valid() || ModalNavigationKind("bad").Valid() {
		t.Fatalf("ModalNavigationKind validation mismatch")
	}
}

func TestExtendedPanelControlKindsAndWidgets(t *testing.T) {
	if PanelAccordion != 15 || PanelProgressBar != 22 {
		t.Fatalf("ordinals = %d..%d, want 15..22", PanelAccordion, PanelProgressBar)
	}
	for k := PanelLabel; k <= PanelProgressBar; k++ {
		if !k.IsValid() {
			t.Errorf("PanelControlKind(%d) should be valid", k)
		}
	}
	if PanelControlKind(99).IsValid() {
		t.Error("PanelControlKind(99) should be invalid")
	}
	if !CalloutSuccess.IsValid() || CalloutSeverity(9).IsValid() || CalloutError.String() != "error" {
		t.Error("CalloutSeverity mismatch")
	}
	if !PlotSeriesErrorBand.Valid() || PlotSeriesKind("pie").Valid() {
		t.Error("PlotSeriesKind mismatch")
	}
	if !PlotScaleLog10.Valid() || PlotAxisScale("ln").Valid() {
		t.Error("PlotAxisScale mismatch")
	}
	if !Canvas2DScalarGrid.Valid() || !Canvas2DSchematicSVG.Valid() || Canvas2DKind("webgl").Valid() {
		t.Error("Canvas2DKind mismatch")
	}
	if !BrowserStatusStale.Valid() || !BrowserStatusSuppressed.Valid() || BrowserNodeStatus("unknown").Valid() {
		t.Error("BrowserNodeStatus mismatch")
	}
}

func TestColormapsLegendAndOverlayColorRoles(t *testing.T) {
	if len(BuiltInColormaps()) != 6 || !IsBuiltInColormap(ColormapViridis) || IsBuiltInColormap("jet") {
		t.Fatal("BuiltInColormaps mismatch")
	}
	if !LegendLowerRight.Valid() || !LegendUpperLeft.Valid() || LegendPlacement("center").Valid() {
		t.Fatal("LegendPlacement mismatch")
	}
	dark, ok := OverlayRoleSupport.DefaultColor(ThemeDark)
	if !ok || dark.Hex() != "#14b8a6ff" {
		t.Fatalf("OverlayRoleSupport dark = %q (ok=%v), want #14b8a6ff", dark.Hex(), ok)
	}
	light, ok := OverlayRoleSupport.DefaultColor(ThemeLight)
	if !ok || light.Hex() != "#0d9488ff" {
		t.Fatalf("OverlayRoleSupport light = %q (ok=%v), want #0d9488ff", light.Hex(), ok)
	}
	if OverlayColorRole("invalid").Valid() {
		t.Fatal("expected invalid role to fail Valid()")
	}
	if _, ok := OverlayColorRole("invalid").DefaultColor(ThemeDark); ok {
		t.Fatal("expected invalid role DefaultColor to return ok=false")
	}
}
