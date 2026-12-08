// SPDX-License-Identifier: Apache-2.0

package client

import "oblikovati.org/api/wire"

// UpdateStatus returns the host's current updater state without network I/O
// (Oblikovati/Oblikovati#4315).
// Example: `status, err := c.Application().UpdateStatus()`.
//
// mcp:tool application_update_status
// mcp:summary Returns the host's current software updater state, channel, and install origin without network I/O.
func (a Application) UpdateStatus() (wire.UpdateStatusResult, error) {
	return call[wire.UpdateStatusResult](a.c, wire.MethodApplicationUpdateStatus, nil)
}

// CheckUpdates checks the active release channel for a cryptographically verified update
// (Oblikovati/Oblikovati#4315).
// Example: `status, err := c.Application().CheckUpdates()`.
//
// mcp:tool application_check_updates
// mcp:summary Checks the active release channel for a signed Oblikovati software update.
func (a Application) CheckUpdates() (wire.UpdateStatusResult, error) {
	return call[wire.UpdateStatusResult](a.c, wire.MethodApplicationCheckUpdates, nil)
}

// DownloadUpdate stages and verifies the payload for an available self-managed update
// (Oblikovati/Oblikovati#4315).
// Example: `status, err := c.Application().DownloadUpdate()`.
//
// mcp:tool application_download_update
// mcp:summary Downloads and verifies an available Oblikovati software update into the staging directory.
func (a Application) DownloadUpdate() (wire.UpdateStatusResult, error) {
	return call[wire.UpdateStatusResult](a.c, wire.MethodApplicationDownloadUpdate, nil)
}

// ApplyUpdate applies a staged update or invokes the OS package-manager upgrade path when
// PrivilegedPkg is set (Oblikovati/Oblikovati#4315).
// Example: `status, err := c.Application().ApplyUpdate(wire.ApplyUpdateArgs{})`.
//
// mcp:tool application_apply_update
// mcp:summary Applies a staged Oblikovati software update or runs the configured package-manager upgrade path.
func (a Application) ApplyUpdate(args wire.ApplyUpdateArgs) (wire.UpdateStatusResult, error) {
	return call[wire.UpdateStatusResult](a.c, wire.MethodApplicationApplyUpdate, args)
}

// SetUpdateChannel switches the host between stable and nightly update channels
// (Oblikovati/Oblikovati#4315).
// Example: `status, err := c.Application().SetUpdateChannel(wire.SetUpdateChannelArgs{Channel: types.UpdateChannelNightly})`.
//
// mcp:tool application_set_update_channel
// mcp:summary Switches the host software updater between the stable and nightly release channels.
func (a Application) SetUpdateChannel(args wire.SetUpdateChannelArgs) (wire.UpdateStatusResult, error) {
	return call[wire.UpdateStatusResult](a.c, wire.MethodApplicationSetUpdateChannel, args)
}
