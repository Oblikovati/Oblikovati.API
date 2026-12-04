// SPDX-License-Identifier: Apache-2.0

package wire

import (
	"encoding/json"
	"testing"

	"oblikovati.org/api/types"
)

func TestParallelEnvironmentAndLayoutRoundTrip(t *testing.T) {
	spec := RegisterParallelEnvironmentArgs{
		Environment: EnvironmentSpec{
			ID:          "com.vendor.fea",
			DisplayName: "Structural FEA",
			ExitLabel:   "Finish FEA",
			Ribbons:     []types.RibbonKey{types.PartRibbon, types.AssemblyRibbon},
			InheritTabs: []string{"View", "Tools"},
			Layout: &WorkspaceLayoutSpec{
				LeftBrowserPaneID: "com.vendor.fea.tree",
				RightWindowIDs:    []string{"com.vendor.fea.inspector"},
				RightWidthPx:      300,
				BottomWindowIDs:   []string{"com.vendor.fea.monitor"},
				BottomHeightPx:    180,
			},
		},
	}
	raw, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	var got RegisterParallelEnvironmentArgs
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Environment.ID != "com.vendor.fea" || got.Environment.Layout == nil || got.Environment.Layout.RightWidthPx != 300 {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
}

func TestDockableWindowAndAnalyticalWidgetsRoundTrip(t *testing.T) {
	vis := true
	win := DockableWindowSpec{
		ID:      "com.vendor.fea.inspector",
		Title:   "Inspector",
		Dock:    types.DockRight,
		Visible: false,
		Placement: &DockPlacementSpec{
			Slot:           types.DockRight,
			PreferredWidth: 300,
			Startup:        types.StartupWithEnvironment,
			EnvironmentID:  "com.vendor.fea",
		},
		Breadcrumbs: []BreadcrumbItem{{ID: "study1", Label: "Study 1"}, {ID: "load2", Label: "Force 2"}},
		Footer:      &PanelFooterSpec{PrimaryLabel: "Apply", PrimaryCommandID: "com.vendor.fea.apply"},
		Controls: []PanelControlSpec{
			{
				Kind: types.PanelAccordion, Title: "Convergence", Visible: &vis,
				Children: []PanelControlSpec{
					{
						Kind: types.PanelPlot, ID: "convPlot",
						Plot: &PanelPlotSpec{
							Title:  "Residual",
							YAxis:  PlotAxisSpec{Label: "||r||", Scale: types.PlotScaleLog10},
							Series: []PlotSeriesSpec{{ID: "r", Kind: types.PlotSeriesLine, X: []float64{1, 2}, Y: []float64{1e-2, 1e-6}}},
						},
					},
					{
						Kind: types.PanelCanvas2D, ID: "slice",
						Canvas: &PanelCanvas2DSpec{
							Kind: types.Canvas2DScalarGrid, Width: 2, Height: 2,
							Scalars: []float32{0, 1, 2, 3}, MapperName: types.ColormapViridis, LockAspect: true,
						},
					},
				},
			},
		},
	}
	raw, err := json.Marshal(win)
	if err != nil {
		t.Fatal(err)
	}
	var got DockableWindowSpec
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Breadcrumbs) != 2 || got.Placement == nil || got.Footer == nil {
		t.Fatalf("lost dockable metadata: %+v", got)
	}
	children := got.Controls[0].Children
	if len(children) != 2 || children[0].Plot == nil || children[1].Canvas == nil {
		t.Fatalf("lost nested analytical widgets: %+v", children)
	}
}

func TestModalDialogAndViewportLegendRoundTrip(t *testing.T) {
	modal := ModalDialogSpec{
		ID:         "com.vendor.cam.wizard",
		Title:      "Import Mesh Wizard",
		Navigation: types.ModalNavWizard,
		Pages:      []ModalPageSpec{{ID: "step1", Title: "Source", Completed: true}},
		OKLabel:    "Finish",
	}
	rawModal, err := json.Marshal(ShowModalDialogArgs{Dialog: modal})
	if err != nil {
		t.Fatal(err)
	}
	var gotModal ShowModalDialogArgs
	if err := json.Unmarshal(rawModal, &gotModal); err != nil {
		t.Fatal(err)
	}
	if gotModal.Dialog.Navigation != types.ModalNavWizard || len(gotModal.Dialog.Pages) != 1 {
		t.Fatalf("modal round-trip mismatch: %+v", gotModal.Dialog)
	}

	peak := 238.4
	legend := ViewportLegendSpec{
		ID:         "com.vendor.fea.legend",
		Title:      "Von Mises Stress",
		Unit:       "MPa",
		MapperName: types.ColormapViridis,
		Min:        0,
		Max:        238.4,
		ShowPeak:   true,
		PeakValue:  &peak,
		Placement:  types.LegendLowerRight,
	}
	rawLegend, err := json.Marshal(SetViewportLegendArgs{Legend: legend})
	if err != nil {
		t.Fatal(err)
	}
	var gotLegend SetViewportLegendArgs
	if err := json.Unmarshal(rawLegend, &gotLegend); err != nil {
		t.Fatal(err)
	}
	if gotLegend.Legend.MapperName != types.ColormapViridis || gotLegend.Legend.PeakValue == nil {
		t.Fatalf("legend round-trip mismatch: %+v", gotLegend.Legend)
	}
}
