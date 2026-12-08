// SPDX-License-Identifier: Apache-2.0

package wire

import (
	"encoding/json"
	"testing"

	"oblikovati.org/api/types"
)

func TestApplicationUpdaterWireRoundTrip(t *testing.T) {
	args := ApplyUpdateArgs{PrivilegedPkg: true}
	rawArgs, err := json.Marshal(args)
	if err != nil {
		t.Fatalf("marshal ApplyUpdateArgs: %v", err)
	}
	var gotArgs ApplyUpdateArgs
	if err := json.Unmarshal(rawArgs, &gotArgs); err != nil || !gotArgs.PrivilegedPkg {
		t.Fatalf("unmarshal ApplyUpdateArgs = %+v, err=%v", gotArgs, err)
	}

	chArgs := SetUpdateChannelArgs{Channel: types.UpdateChannelNightly}
	rawCh, err := json.Marshal(chArgs)
	if err != nil {
		t.Fatalf("marshal SetUpdateChannelArgs: %v", err)
	}
	var gotCh SetUpdateChannelArgs
	if err := json.Unmarshal(rawCh, &gotCh); err != nil || gotCh.Channel != types.UpdateChannelNightly {
		t.Fatalf("unmarshal SetUpdateChannelArgs = %+v, err=%v", gotCh, err)
	}

	res := UpdateStatusResult{
		Status: types.UpdateStatusInfo{
			CurrentVersion: "0.0016900.1.0",
			Channel:        types.UpdateChannelStable,
			Origin:         types.InstallOriginMacOsAppBundle,
			Phase:          types.UpdatePhaseReadyToApply,
			StagedPath:     "/tmp/Oblikovati.Staged.app",
		},
	}
	rawRes, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal UpdateStatusResult: %v", err)
	}
	var gotRes UpdateStatusResult
	if err := json.Unmarshal(rawRes, &gotRes); err != nil || gotRes.Status.Phase != types.UpdatePhaseReadyToApply {
		t.Fatalf("unmarshal UpdateStatusResult = %+v, err=%v", gotRes, err)
	}
}
