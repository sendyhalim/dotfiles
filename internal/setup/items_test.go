package setup

import (
	"errors"
	"testing"

	"github.com/sendyhalim/dotfiles/internal/model"
)

type itemsFixtureInput struct {
	OperatingSystem model.OperatingSystem
	// Programs are the programs the fake machine has installed, for example "apt-get".
	Programs []string
}

func buildItemsForFixture(input itemsFixtureInput) []Item {
	programPathByName := map[string]string{}

	for _, program := range input.Programs {
		programPathByName[program] = "/usr/bin/" + program
	}

	fileSystem := newFakeFileSystem()

	return BuildItems(BuildItemsInput{
		Environment: Environment{
			OperatingSystem:         input.OperatingSystem,
			HomeDirectoryPath:       "/home/newjoiner",
			RepositoryDirectoryPath: "/repository",
			UserName:                fakeUserName,
		},
		Machine: Machine{
			FileSystem:         fileSystem,
			PackageManager:     &fakePackageManager{isInstalledByPackage: map[string]bool{}},
			GitClient:          &fakeGitClient{fileSystem: fileSystem},
			FileDownloader:     &fakeFileDownloader{fileSystem: fileSystem},
			LoginShells:        &fakeLoginShells{},
			Programs:           &fakePrograms{programPathByName: programPathByName},
			UserServices:       &fakeUserServices{},
			NodeVersionManager: &fakeNodeVersionManager{},
			WindowShortcuts: &fakeWindowShortcuts{
				keyCombinationsByAction: map[string][]string{},
			},
			NetworkManager: &fakeNetworkManager{fileSystem: fileSystem},
		},
		Warn: ignoreWarning,
	})
}

func findItemByName(items []Item, name string) Item {
	for _, item := range items {
		if item.Name() == name {
			return item
		}
	}

	return nil
}

func assertHasItem(t *testing.T, items []Item, name string) Item {
	t.Helper()

	item := findItemByName(items, name)

	if item == nil {
		t.Fatalf("the list has no item named %q", name)
	}

	return item
}

func assertHasNoItem(t *testing.T, items []Item, name string) {
	t.Helper()

	if findItemByName(items, name) != nil {
		t.Fatalf("the list should have no item named %q", name)
	}
}

// wantedLink is the part of a LinkItem that the item list decides.
type wantedLink struct {
	LinkPath           string
	TargetPath         string
	ShouldKeepExisting bool
}

func assertLink(t *testing.T, items []Item, wanted wantedLink) {
	t.Helper()

	item := assertHasItem(t, items, "link "+wanted.LinkPath)
	link, isLink := item.(LinkItem)

	if !isLink {
		t.Fatalf("%q is not a LinkItem", item.Name())
	}

	actual := wantedLink{
		LinkPath:           link.LinkPath,
		TargetPath:         link.TargetPath,
		ShouldKeepExisting: link.ShouldKeepExisting,
	}

	if actual != wanted {
		t.Fatalf("the link is %+v, wanted %+v", actual, wanted)
	}
}

func TestBuildItemsOnUbuntuWithGnome(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{
		OperatingSystem: model.OperatingSystemLinux,
		Programs:        []string{"apt-get", "gnome-shell"},
	})

	assertHasItem(t, items, "apt packages")
	assertHasNoItem(t, items, "Homebrew packages")
	assertHasItem(t, items, "service display-layout-watcher.service")

	assertLink(t, items, wantedLink{
		LinkPath:   "/home/newjoiner/.tmux.conf",
		TargetPath: "/repository/linux/tmux.conf",
	})
	assertLink(t, items, wantedLink{
		LinkPath:   "/home/newjoiner/.config/systemd/user/display-layout-watcher.service",
		TargetPath: "/repository/linux/display-layout-watcher/display-layout-watcher.service",
	})

	// macOS only: the slate window manager and Hammerspoon.
	assertHasNoItem(t, items, "link /home/newjoiner/.slate")
	assertHasNoItem(t, items, "link /home/newjoiner/.hammerspoon/init.lua")
}

func TestBuildItemsOnLinuxWithoutGnomeHasNoWatcher(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{
		OperatingSystem: model.OperatingSystemLinux,
		Programs:        []string{"apt-get"},
	})

	assertHasNoItem(t, items, "service display-layout-watcher.service")
	assertHasNoItem(
		t, items, "link /home/newjoiner/.config/systemd/user/display-layout-watcher.service",
	)
}

func TestBuildItemsOnLinuxWithoutAptGetHasNoPackageItem(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{OperatingSystem: model.OperatingSystemLinux})

	assertHasNoItem(t, items, "apt packages")
	assertHasItem(t, items, "link /home/newjoiner/.zshrc")
}

func TestBuildItemsOnMacos(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{
		OperatingSystem: model.OperatingSystemMacos,
		// A Mac that somehow has these two must still get no Linux items.
		Programs: []string{"apt-get", "gnome-shell"},
	})

	assertHasItem(t, items, "Homebrew")
	assertHasItem(t, items, "Homebrew packages")
	assertHasNoItem(t, items, "apt packages")
	assertHasNoItem(t, items, "service display-layout-watcher.service")

	assertLink(t, items, wantedLink{
		LinkPath:   "/home/newjoiner/.tmux.conf",
		TargetPath: "/repository/macos/tmux.conf",
	})
	assertLink(t, items, wantedLink{
		LinkPath:   "/home/newjoiner/.slate",
		TargetPath: "/repository/macos/slate",
	})
	assertLink(t, items, wantedLink{
		LinkPath:   "/home/newjoiner/.hammerspoon/init.lua",
		TargetPath: "/repository/macos/hammerspoon.lua",
	})
}

func TestBuildItemsLinksTheSharedFiles(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{OperatingSystem: model.OperatingSystemLinux})

	assertLink(t, items, wantedLink{
		LinkPath:           "/home/newjoiner/.zsh-custom",
		TargetPath:         "/repository/zsh/zsh-custom",
		ShouldKeepExisting: true,
	})
	// Neovim's folder is a link to Vim's folder, not into the repository.
	assertLink(t, items, wantedLink{
		LinkPath:   "/home/newjoiner/.config/nvim",
		TargetPath: "/home/newjoiner/.vim",
	})
	assertLink(t, items, wantedLink{
		LinkPath:   "/home/newjoiner/.config/nvim/init.vim",
		TargetPath: "/repository/vimrc/vimrc",
	})
	assertLink(t, items, wantedLink{
		LinkPath:   "/home/newjoiner/.tmux/config",
		TargetPath: "/repository/tmux",
	})
}

func TestBuildItemsPutsPackagesBeforeToolsAndLinks(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{
		OperatingSystem: model.OperatingSystemLinux,
		Programs:        []string{"apt-get", "gnome-shell"},
	})

	if items[0].Name() != "apt packages" {
		t.Errorf("the first item is %q; packages must come first", items[0].Name())
	}

	if items[len(items)-1].Name() != "service display-layout-watcher.service" {
		t.Errorf("the last item is %q; the service must come after its links", items[len(items)-1].Name())
	}
}

// The arrow key is the direction the window goes: Up moves it to the monitor above, and so on.
var moveWindowToMonitorItemNames = []string{
	"window shortcut <Super><Control><Alt>Up for move-to-monitor-up",
	"window shortcut <Super><Control><Alt>Down for move-to-monitor-down",
	"window shortcut <Super><Control><Alt>Left for move-to-monitor-left",
	"window shortcut <Super><Control><Alt>Right for move-to-monitor-right",
}

func TestBuildItemsSetsTheMacosWindowKeysOnLinuxWithGnome(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{
		OperatingSystem: model.OperatingSystemLinux,
		Programs:        []string{"gnome-shell"},
	})

	for _, itemName := range moveWindowToMonitorItemNames {
		assertHasItem(t, items, itemName)
	}
}

func TestBuildItemsSetsNoWindowKeysOnLinuxWithoutGnome(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{OperatingSystem: model.OperatingSystemLinux})

	for _, itemName := range moveWindowToMonitorItemNames {
		assertHasNoItem(t, items, itemName)
	}
}

// On macOS the keys are set by macos/hammerspoon.lua, not by GNOME settings.
func TestBuildItemsSetsNoWindowKeysOnMacos(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{
		OperatingSystem: model.OperatingSystemMacos,
		Programs:        []string{"gnome-shell"},
	})

	for _, itemName := range moveWindowToMonitorItemNames {
		assertHasNoItem(t, items, itemName)
	}
}

const noAutoConnectPhoneItemName = "NetworkManager settings " +
	"/etc/NetworkManager/conf.d/dotfiles-no-auto-connect-phone.conf"

func TestBuildItemsCopiesTheNetworkManagerSettingsOnLinuxWithNetworkManager(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{
		OperatingSystem: model.OperatingSystemLinux,
		Programs:        []string{"nmcli"},
	})

	item := assertHasItem(t, items, noAutoConnectPhoneItemName)
	settingsItem, isSettingsItem := item.(NetworkManagerSettingsItem)

	if !isSettingsItem {
		t.Fatalf("%q is not a NetworkManagerSettingsItem", item.Name())
	}

	wantedSourceFilePath := "/repository/linux/network-manager/dotfiles-no-auto-connect-phone.conf"

	if settingsItem.SourceFilePath != wantedSourceFilePath {
		t.Errorf("the source file is %q", settingsItem.SourceFilePath)
	}
}

func TestBuildItemsHasNoNetworkManagerSettingsOnLinuxWithoutNetworkManager(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{
		OperatingSystem: model.OperatingSystemLinux,
		Programs:        []string{"apt-get", "gnome-shell"},
	})

	assertHasNoItem(t, items, noAutoConnectPhoneItemName)
}

func TestBuildItemsHasNoNetworkManagerSettingsOnMacos(t *testing.T) {
	items := buildItemsForFixture(itemsFixtureInput{
		OperatingSystem: model.OperatingSystemMacos,
		Programs:        []string{"nmcli"},
	})

	assertHasNoItem(t, items, noAutoConnectPhoneItemName)
}

func TestValidateRepositoryAcceptsTheDotfilesRepository(t *testing.T) {
	fileSystem := newFakeFileSystem()
	fileSystem.addFile("/repository/zsh/zshrc")

	err := ValidateRepository(ValidateRepositoryInput{
		RepositoryDirectoryPath: "/repository",
		FileSystem:              fileSystem,
	})

	if err != nil {
		t.Fatalf("the repository should be accepted, but got %v", err)
	}
}

func TestValidateRepositoryRejectsAnotherFolder(t *testing.T) {
	err := ValidateRepository(ValidateRepositoryInput{
		RepositoryDirectoryPath: "/tmp",
		FileSystem:              newFakeFileSystem(),
	})

	var notDotfilesRepositoryError NotDotfilesRepositoryError

	if !errors.As(err, &notDotfilesRepositoryError) {
		t.Fatalf("NotDotfilesRepositoryError was expected, but got %v", err)
	}

	if notDotfilesRepositoryError.DirectoryPath != "/tmp" {
		t.Errorf("the error names %q", notDotfilesRepositoryError.DirectoryPath)
	}
}
