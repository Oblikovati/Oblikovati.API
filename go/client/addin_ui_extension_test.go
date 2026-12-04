// SPDX-License-Identifier: Apache-2.0

package client

import (
	"encoding/json"
	"testing"

	"oblikovati.org/api/types"
	"oblikovati.org/api/wire"
)

type recordedUIExchange struct {
	method string
	req    []byte
}

// fakeUIExtensionCaller records outbound wire calls and returns canned JSON payloads.
type fakeUIExtensionCaller struct {
	calls []recordedUIExchange
	reply string
}

func (f *fakeUIExtensionCaller) Call(method string, req []byte) ([]byte, error) {
	f.calls = append(f.calls, recordedUIExchange{method: method, req: req})
	if f.reply != "" {
		return []byte(f.reply), nil
	}
	return []byte(`{"ok":true}`), nil
}

func TestParallelEnvironmentAndLayoutClientMethods(t *testing.T) {
	fake := &fakeUIExtensionCaller{}
	c := New(fake)

	spec := wire.EnvironmentSpec{ID: "com.vendor.fea", DisplayName: "Structural FEA"}
	if _, err := c.UI().RegisterParallelEnvironment(spec); err != nil {
		t.Fatal(err)
	}
	if _, err := c.UI().ActivateParallelEnvironment("com.vendor.fea"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.UI().SetWorkspaceLayout(wire.WorkspaceLayoutSpec{RightWidthPx: 310}); err != nil {
		t.Fatal(err)
	}
	fake.reply = `{"rightWidthPx":310}`
	gotLayout, err := c.UI().WorkspaceLayout()
	if err != nil || gotLayout.RightWidthPx != 310 {
		t.Fatalf("WorkspaceLayout = %+v, err=%v", gotLayout, err)
	}
	fake.reply = ""
	if _, err := c.UI().ExitParallelEnvironment(); err != nil {
		t.Fatal(err)
	}
	wantMethods := []string{
		wire.MethodUIRegisterParallelEnvironment,
		wire.MethodUIActivateParallelEnvironment,
		wire.MethodUISetWorkspaceLayout,
		wire.MethodUIGetWorkspaceLayout,
		wire.MethodUIExitParallelEnvironment,
	}
	assertRecordedMethods(t, fake.calls, wantMethods)
}

func TestDockingTaskPanelAndModalClientMethods(t *testing.T) {
	fake := &fakeUIExtensionCaller{}
	c := New(fake)

	if _, err := c.DockableWindows().PatchControls("w1", []wire.PanelControlSpec{{ID: "c1", Value: "42"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DockableWindows().AppendLog(wire.AppendDockableWindowLogArgs{WindowId: "w1", ControlId: "log"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.TaskPanels().Update(wire.TaskPanelSpec{ID: "tp1", Title: "Setup"}); err != nil {
		t.Fatal(err)
	}
	modal := wire.ModalDialogSpec{ID: "m1", Title: "Settings", Navigation: types.ModalNavSidebar}
	if _, err := c.Dialogs().ShowModal(modal); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Dialogs().UpdateModal(modal); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Dialogs().CloseModal("m1"); err != nil {
		t.Fatal(err)
	}
	wantMethods := []string{
		wire.MethodDockableWindowsPatchControls,
		wire.MethodDockableWindowsAppendLog,
		wire.MethodTaskPanelUpdate,
		wire.MethodDialogsShowModal,
		wire.MethodDialogsUpdateModal,
		wire.MethodDialogsCloseModal,
	}
	assertRecordedMethods(t, fake.calls, wantMethods)
}

func TestViewportLegendAndScalarUpdateClientMethods(t *testing.T) {
	fake := &fakeUIExtensionCaller{}
	c := New(fake)

	legend := wire.ViewportLegendSpec{ID: "leg1", Title: "Stress", MapperName: types.ColormapViridis, Max: 100}
	if _, err := c.Graphics().SetLegend(legend); err != nil {
		t.Fatal(err)
	}
	fake.reply = `{"legends":[{"id":"leg1","title":"Stress","min":0,"max":100}]}`
	listRes, err := c.Graphics().Legends()
	if err != nil || len(listRes.Legends) != 1 {
		t.Fatalf("Legends = %+v, err=%v", listRes, err)
	}
	fake.reply = ""
	if _, err := c.Graphics().UpdateScalars(wire.UpdateClientGraphicsScalarsArgs{ClientId: "g1", Scalars: []float64{1, 2, 3}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Graphics().DeleteLegend("leg1"); err != nil {
		t.Fatal(err)
	}
	fake.reply = `{"clientId":"g1","nodeCount":1,"primitiveCount":1}`
	if _, err := c.Graphics().AddNamedFloodPlot("g1", []float64{0, 0, 0, 1, 0, 0, 0, 1, 0}, []int{0, 1, 2}, []float64{1, 2, 3}, types.ColormapViridis, 0.8); err != nil {
		t.Fatal(err)
	}
	var setArgs wire.SetClientGraphicsArgs
	if err := json.Unmarshal(fake.calls[len(fake.calls)-1].req, &setArgs); err != nil {
		t.Fatal(err)
	}
	if setArgs.Nodes[0].Primitives[0].MapperName != types.ColormapViridis {
		t.Fatalf("MapperName = %q, want %q", setArgs.Nodes[0].Primitives[0].MapperName, types.ColormapViridis)
	}
	wantMethods := []string{
		wire.MethodClientGraphicsSetLegend,
		wire.MethodClientGraphicsListLegends,
		wire.MethodClientGraphicsUpdateScalars,
		wire.MethodClientGraphicsDeleteLegend,
		wire.MethodClientGraphicsSet,
	}
	assertRecordedMethods(t, fake.calls, wantMethods)
}

func assertRecordedMethods(t *testing.T, got []recordedUIExchange, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("call count = %d, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i].method != w {
			t.Errorf("call[%d].method = %q, want %q", i, got[i].method, w)
		}
	}
}
