// SPDX-License-Identifier: Apache-2.0

package client

import (
	"testing"

	"oblikovati.org/api/types"
	"oblikovati.org/api/wire"
)

func TestApplicationUpdaterClientCalls(t *testing.T) {
	reply := []byte(`{"status":{"currentVersion":"0.0016900.1.0","channel":"stable","origin":"linux_standalone","phase":"up_to_date"}}`)

	ft := &fakeTransport{reply: reply}
	c := New(ft)
	got, err := c.Application().UpdateStatus()
	if err != nil || ft.gotMethod != wire.MethodApplicationUpdateStatus || got.Status.Phase != types.UpdatePhaseUpToDate {
		t.Fatalf("UpdateStatus: got=%+v method=%q err=%v", got, ft.gotMethod, err)
	}

	ft = &fakeTransport{reply: reply}
	c = New(ft)
	if _, err := c.Application().CheckUpdates(); err != nil || ft.gotMethod != wire.MethodApplicationCheckUpdates {
		t.Fatalf("CheckUpdates: method=%q err=%v", ft.gotMethod, err)
	}

	ft = &fakeTransport{reply: reply}
	c = New(ft)
	if _, err := c.Application().DownloadUpdate(); err != nil || ft.gotMethod != wire.MethodApplicationDownloadUpdate {
		t.Fatalf("DownloadUpdate: method=%q err=%v", ft.gotMethod, err)
	}

	ft = &fakeTransport{reply: reply}
	c = New(ft)
	if _, err := c.Application().ApplyUpdate(wire.ApplyUpdateArgs{PrivilegedPkg: true}); err != nil || ft.gotMethod != wire.MethodApplicationApplyUpdate {
		t.Fatalf("ApplyUpdate: method=%q err=%v", ft.gotMethod, err)
	}

	ft = &fakeTransport{reply: reply}
	c = New(ft)
	if _, err := c.Application().SetUpdateChannel(wire.SetUpdateChannelArgs{Channel: types.UpdateChannelNightly}); err != nil || ft.gotMethod != wire.MethodApplicationSetUpdateChannel {
		t.Fatalf("SetUpdateChannel: method=%q err=%v", ft.gotMethod, err)
	}
}
