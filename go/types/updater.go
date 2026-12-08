// SPDX-License-Identifier: Apache-2.0

package types

// InstallOriginKind identifies how the running Oblikovati installation was deployed
// so the updater respects package-manager ownership (Oblikovati/Oblikovati#4314, #4315).
// Example: `origin := types.InstallOriginLinuxDeb`.
type InstallOriginKind string

const (
	// InstallOriginLinuxDeb indicates a Debian/Ubuntu APT (.deb) installation.
	InstallOriginLinuxDeb InstallOriginKind = "linux_deb"
	// InstallOriginLinuxRpm indicates a Fedora/RHEL/openSUSE DNF/RPM (.rpm) installation.
	InstallOriginLinuxRpm InstallOriginKind = "linux_rpm"
	// InstallOriginLinuxPacmanAur indicates an Arch Linux pacman/AUR installation.
	InstallOriginLinuxPacmanAur InstallOriginKind = "linux_pacman_aur"
	// InstallOriginLinuxAppImage indicates a self-contained Linux AppImage installation.
	InstallOriginLinuxAppImage InstallOriginKind = "linux_appimage"
	// InstallOriginLinuxStandalone indicates a standalone Linux tarball/binary installation.
	InstallOriginLinuxStandalone InstallOriginKind = "linux_standalone"
	// InstallOriginWindowsMsiPerUser indicates a per-user zero-UAC Windows WiX MSI installation.
	InstallOriginWindowsMsiPerUser InstallOriginKind = "windows_msi_per_user"
	// InstallOriginWindowsMsiPerMachine indicates a per-machine enterprise Windows WiX MSI installation.
	InstallOriginWindowsMsiPerMachine InstallOriginKind = "windows_msi_per_machine"
	// InstallOriginWindowsPortable indicates a portable Windows zip/directory installation.
	InstallOriginWindowsPortable InstallOriginKind = "windows_portable"
	// InstallOriginMacOsAppBundle indicates a standalone macOS .app bundle (.dmg/.pkg) installation.
	InstallOriginMacOsAppBundle InstallOriginKind = "macos_app_bundle"
	// InstallOriginMacOsHomebrewCask indicates a Homebrew Cask managed macOS installation.
	InstallOriginMacOsHomebrewCask InstallOriginKind = "macos_homebrew_cask"
)

// UpdateChannel selects the release stream checked by the updater (Oblikovati/Oblikovati#4313, #4315).
// Example: `channel := types.UpdateChannelStable`.
type UpdateChannel string

const (
	// UpdateChannelStable selects tagged production releases.
	UpdateChannelStable UpdateChannel = "stable"
	// UpdateChannelNightly selects preview/nightly releases installed side-by-side.
	UpdateChannelNightly UpdateChannel = "nightly"
)

// UpdatePhase reports the current lifecycle stage of the application updater (Oblikovati/Oblikovati#4315).
// Example: `phase := types.UpdatePhaseUpToDate`.
type UpdatePhase string

const (
	// UpdatePhaseIdle indicates no update check has run in this session yet.
	UpdatePhaseIdle UpdatePhase = "idle"
	// UpdatePhaseChecking indicates a manifest fetch and signature verification is in progress.
	UpdatePhaseChecking UpdatePhase = "checking"
	// UpdatePhaseUpToDate indicates the installed version matches the latest verified release.
	UpdatePhaseUpToDate UpdatePhase = "up_to_date"
	// UpdatePhaseUpdateAvailable indicates a newer verified release is available.
	UpdatePhaseUpdateAvailable UpdatePhase = "update_available"
	// UpdatePhaseDownloading indicates the verified payload is being staged to disk.
	UpdatePhaseDownloading UpdatePhase = "downloading"
	// UpdatePhaseReadyToApply indicates the payload is staged and dual-verified for swap.
	UpdatePhaseReadyToApply UpdatePhase = "ready_to_apply"
	// UpdatePhaseApplying indicates an atomic swap or package-manager upgrade is running.
	UpdatePhaseApplying UpdatePhase = "applying"
	// UpdatePhaseFailed indicates the most recent update operation failed; see LastError.
	UpdatePhaseFailed UpdatePhase = "failed"
)

// AvailableUpdateInfo summarizes a cryptographically verified release available for installation.
// Example: `info := types.AvailableUpdateInfo{ProductVersion: "0.0017000.1.0", Channel: types.UpdateChannelStable}`.
type AvailableUpdateInfo struct {
	ProductVersion        string        `json:"productVersion"`
	Channel               UpdateChannel `json:"channel"`
	PublishedAtUnix       uint64        `json:"publishedAtUnix"`
	ReleaseNotesSha256    string        `json:"releaseNotesSha256"`
	PackageManagerCommand string        `json:"packageManagerCommand,omitempty"`
}

// UpdateStatusInfo is the canonical snapshot of the host's updater state.
// Example: `status := types.UpdateStatusInfo{CurrentVersion: "0.0016900.1.0", Channel: types.UpdateChannelStable, Origin: types.InstallOriginLinuxStandalone, Phase: types.UpdatePhaseIdle}`.
type UpdateStatusInfo struct {
	CurrentVersion  string               `json:"currentVersion"`
	Channel         UpdateChannel        `json:"channel"`
	Origin          InstallOriginKind    `json:"origin"`
	Phase           UpdatePhase          `json:"phase"`
	Available       *AvailableUpdateInfo `json:"available,omitempty"`
	StagedPath      string               `json:"stagedPath,omitempty"`
	LastCheckedUnix *uint64              `json:"lastCheckedUnix,omitempty"`
	LastError       string               `json:"lastError,omitempty"`
}
