package setup

import (
	"github.com/sendyhalim/dotfiles/internal/model"
)

// NetworkManagerSettingsItem keeps one settings file of NetworkManager, the Linux service that
// connects the laptop to wifi and wired networks, the same as a file in this repository.
//
// The file is copied, not linked. NetworkManager runs as root and reads its settings when the
// laptop starts, and a settings file of a system service should not change by itself whenever
// the repository changes. Because it is a copy, Check compares the two texts: a copy that
// differs from the repository is missing, and an install copies the file again.
type NetworkManagerSettingsItem struct {
	// SourceFilePath is the file in this repository.
	SourceFilePath string
	// InstalledFilePath is the copy in NetworkManager's settings folder.
	InstalledFilePath string
	FileSystem        FileSystem
	NetworkManager    NetworkManager
}

func (item NetworkManagerSettingsItem) Name() string {
	return "NetworkManager settings " + item.InstalledFilePath
}

func (item NetworkManagerSettingsItem) Check() (CheckResult, error) {
	isInstalled, err := item.FileSystem.DoesPathExist(item.InstalledFilePath)

	if err != nil {
		return CheckResult{}, err
	}

	if !isInstalled {
		return resultMissing("not copied yet from " + item.SourceFilePath), nil
	}

	sourceText, err := item.FileSystem.ReadFile(item.SourceFilePath)

	if err != nil {
		return CheckResult{}, err
	}

	installedText, err := item.FileSystem.ReadFile(item.InstalledFilePath)

	if err != nil {
		return CheckResult{}, err
	}

	if installedText != sourceText {
		return resultMissing("the copy differs from " + item.SourceFilePath), nil
	}

	return resultInPlace(), nil
}

func (item NetworkManagerSettingsItem) Apply() error {
	err := item.NetworkManager.InstallSettingsFile(
		model.FileCopyRequest{
			SourcePath:      item.SourceFilePath,
			DestinationPath: item.InstalledFilePath,
		},
	)

	if err != nil {
		return err
	}

	// Without a reload, NetworkManager keeps the settings it read when it started.
	return item.NetworkManager.ReloadSettings()
}
