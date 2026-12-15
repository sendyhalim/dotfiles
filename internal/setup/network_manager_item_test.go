package setup

import (
	"testing"
)

const (
	fakeSettingsSourcePath    = "/repository/linux/network-manager/phone.conf"
	fakeSettingsInstalledPath = "/etc/NetworkManager/conf.d/phone.conf"
	fakeSettingsText          = "[main]\nno-auto-default+=driver:ipheth\n"
)

type networkManagerSettingsFixture struct {
	fileSystem     *fakeFileSystem
	networkManager *fakeNetworkManager
	item           NetworkManagerSettingsItem
}

// newNetworkManagerSettingsFixture makes a machine whose repository has the settings file and
// whose NetworkManager does not have the copy yet.
func newNetworkManagerSettingsFixture() networkManagerSettingsFixture {
	fileSystem := newFakeFileSystem()
	fileSystem.addFileWithText(fakeSettingsSourcePath, fakeSettingsText)
	networkManager := &fakeNetworkManager{fileSystem: fileSystem}

	return networkManagerSettingsFixture{
		fileSystem:     fileSystem,
		networkManager: networkManager,
		item: NetworkManagerSettingsItem{
			SourceFilePath:    fakeSettingsSourcePath,
			InstalledFilePath: fakeSettingsInstalledPath,
			FileSystem:        fileSystem,
			NetworkManager:    networkManager,
		},
	}
}

func TestNetworkManagerSettingsItemCopiesTheFileAndReloads(t *testing.T) {
	fixture := newNetworkManagerSettingsFixture()

	checkResult := assertStatus(t, fixture.item, StatusMissing)

	if checkResult.Detail != "not copied yet from "+fakeSettingsSourcePath {
		t.Errorf("detail is %q", checkResult.Detail)
	}

	assertApplySucceeds(t, fixture.item)
	assertStatus(t, fixture.item, StatusInPlace)

	if fixture.networkManager.reloadCount != 1 {
		t.Errorf("NetworkManager was reloaded %d times, wanted 1", fixture.networkManager.reloadCount)
	}
}

func TestNetworkManagerSettingsItemCopiesAgainWhenTheCopyDiffers(t *testing.T) {
	fixture := newNetworkManagerSettingsFixture()
	fixture.fileSystem.addFileWithText(fakeSettingsInstalledPath, "[main]\n")

	checkResult := assertStatus(t, fixture.item, StatusMissing)

	if checkResult.Detail != "the copy differs from "+fakeSettingsSourcePath {
		t.Errorf("detail is %q", checkResult.Detail)
	}

	assertApplySucceeds(t, fixture.item)
	assertStatus(t, fixture.item, StatusInPlace)

	installedText, _ := fixture.fileSystem.ReadFile(fakeSettingsInstalledPath)

	if installedText != fakeSettingsText {
		t.Errorf("the copy holds %q", installedText)
	}
}

func TestNetworkManagerSettingsItemDoesNothingWhenTheCopyMatches(t *testing.T) {
	fixture := newNetworkManagerSettingsFixture()
	fixture.fileSystem.addFileWithText(fakeSettingsInstalledPath, fakeSettingsText)

	assertStatus(t, fixture.item, StatusInPlace)

	Install(
		InstallInput{
			Items:                 []Item{fixture.item},
			OnItemInstallStarting: ignoreItemInstallStarting,
		},
	)

	if fixture.networkManager.reloadCount != 0 {
		t.Errorf("NetworkManager was reloaded %d times, wanted 0", fixture.networkManager.reloadCount)
	}
}
