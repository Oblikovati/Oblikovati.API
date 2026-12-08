// SPDX-License-Identifier: Apache-2.0

package wire

import "oblikovati.org/api/types"

// ApplyUpdateArgs configures [MethodApplicationApplyUpdate] (Oblikovati/Oblikovati#4315).
// Set PrivilegedPkg to true only when opting in to a package-manager upgrade helper on
// package-managed installations (for example pkexec apt-get/dnf on Linux).
// Example: `wire.ApplyUpdateArgs{PrivilegedPkg: false}`.
type ApplyUpdateArgs struct {
	PrivilegedPkg bool `json:"privilegedPkg,omitempty"`
}

// SetUpdateChannelArgs selects the release channel for [MethodApplicationSetUpdateChannel]
// (Oblikovati/Oblikovati#4315).
// Example: `wire.SetUpdateChannelArgs{Channel: types.UpdateChannelNightly}`.
type SetUpdateChannelArgs struct {
	Channel types.UpdateChannel `json:"channel"`
}

// UpdateStatusResult is the response of [MethodApplicationUpdateStatus],
// [MethodApplicationCheckUpdates], [MethodApplicationDownloadUpdate],
// [MethodApplicationApplyUpdate], and [MethodApplicationSetUpdateChannel].
// Example: `wire.UpdateStatusResult{Status: types.UpdateStatusInfo{CurrentVersion: "0.0016900.1.0", Channel: types.UpdateChannelStable, Origin: types.InstallOriginLinuxStandalone, Phase: types.UpdatePhaseIdle}}`.
type UpdateStatusResult struct {
	Status types.UpdateStatusInfo `json:"status"`
}
