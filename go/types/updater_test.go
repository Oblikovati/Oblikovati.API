// SPDX-License-Identifier: Apache-2.0

package types

import (
	"encoding/json"
	"testing"
)

func TestUpdaterEnumsAndStatusJSONRoundTrip(t *testing.T) {
	checked := uint64(1796700000)
	want := UpdateStatusInfo{
		CurrentVersion: "0.0016900.1.0",
		Channel:        UpdateChannelStable,
		Origin:         InstallOriginLinuxDeb,
		Phase:          UpdatePhaseUpdateAvailable,
		Available: &AvailableUpdateInfo{
			ProductVersion:        "0.0017000.1.0",
			Channel:               UpdateChannelStable,
			PublishedAtUnix:       checked,
			ReleaseNotesSha256:    "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			PackageManagerCommand: "sudo apt-get update && sudo apt-get install --only-upgrade oblikovati",
		},
		LastCheckedUnix: &checked,
	}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal UpdateStatusInfo: %v", err)
	}
	var got UpdateStatusInfo
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal UpdateStatusInfo: %v", err)
	}
	if got.Origin != want.Origin || got.Phase != want.Phase || got.Available == nil {
		t.Fatalf("round-trip mismatch: got=%+v want=%+v", got, want)
	}
	if got.Available.ProductVersion != want.Available.ProductVersion {
		t.Fatalf("productVersion = %q, want %q", got.Available.ProductVersion, want.Available.ProductVersion)
	}
}
