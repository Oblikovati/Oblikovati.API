// SPDX-License-Identifier: Apache-2.0

package contract

import "oblikovati.org/api/types"

// ApplicationUpdater exposes host software update inspection, channel switching,
// staged downloading, and origin-aware update application (Oblikovati/Oblikovati#4315).
// Package-manager installs never mutate managed system paths behind the OS package manager;
// standalone and native-installer origins perform dual-verified atomic swaps with rollback.
type ApplicationUpdater interface {
	// UpdateStatus returns the host's current updater state without network I/O.
	UpdateStatus() (types.UpdateStatusInfo, error)
	// CheckForUpdates fetches and verifies the signed release manifest for the active channel.
	CheckForUpdates() (types.UpdateStatusInfo, error)
	// DownloadUpdate stages and verifies the payload for an available self-managed update.
	DownloadUpdate() (types.UpdateStatusInfo, error)
	// ApplyUpdate applies a staged self-managed update or, when privilegedPkg is true on a
	// package-managed origin, requests the native OS package manager upgrade command.
	ApplyUpdate(privilegedPkg bool) (types.UpdateStatusInfo, error)
	// SetUpdateChannel switches between stable and nightly update feeds and returns updated status.
	SetUpdateChannel(channel types.UpdateChannel) (types.UpdateStatusInfo, error)
}
