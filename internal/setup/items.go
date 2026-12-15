package setup

import (
	"path/filepath"

	"github.com/sendyhalim/dotfiles/internal/model"
)

const (
	ohMyZshRepositoryURL  = "https://github.com/ohmyzsh/ohmyzsh.git"
	antidoteRepositoryURL = "https://github.com/mattmc3/antidote.git"
	nvmRepositoryURL      = "https://github.com/nvm-sh/nvm.git"
	vimPlugURL            = "https://raw.githubusercontent.com/junegunn/vim-plug/master/plug.vim"

	displayLayoutWatcherFolder  = "display-layout-watcher"
	displayLayoutWatcherService = "display-layout-watcher.service"

	// networkManagerSettingsFolderPath is where NetworkManager reads extra settings files. It
	// reads every "*.conf" file there, in the order of their names.
	networkManagerSettingsFolderPath = "/etc/NetworkManager/conf.d"
	// noAutoConnectPhoneSettingsFileName keeps a phone plugged in with a USB cable from becoming
	// the laptop's internet by itself. The file has the same name in the repository and in
	// NetworkManager's folder, so the copy in /etc is easy to trace back here.
	noAutoConnectPhoneSettingsFileName = "dotfiles-no-auto-connect-phone.conf"

	// GNOME's own names for "move the window to the monitor above", "... below", "... on the
	// left" and "... on the right".
	moveWindowToMonitorAboveAction = "move-to-monitor-up"
	moveWindowToMonitorBelowAction = "move-to-monitor-down"
	moveWindowToMonitorLeftAction  = "move-to-monitor-left"
	moveWindowToMonitorRightAction = "move-to-monitor-right"
	// The keys macos/hammerspoon.lua uses to move a window to another monitor, with Super (the
	// Windows key) in the place of Cmd. The arrow key is the direction the window goes.
	moveWindowToMonitorAboveKeys = "<Super><Control><Alt>Up"
	moveWindowToMonitorBelowKeys = "<Super><Control><Alt>Down"
	moveWindowToMonitorLeftKeys  = "<Super><Control><Alt>Left"
	moveWindowToMonitorRightKeys = "<Super><Control><Alt>Right"

	// NvmFolderName is the folder in the home folder where nvm is cloned. It is exported
	// because cmd/dotfilesctl needs the same folder to build the data layer's nvm client.
	NvmFolderName = ".nvm"
)

// Environment holds the facts about one laptop that decide which items it gets and where they
// go. It is plain data: no dependency on the machine.
type Environment struct {
	OperatingSystem model.OperatingSystem
	// HomeDirectoryPath is the user's home folder, where the links are created.
	HomeDirectoryPath string
	// RepositoryDirectoryPath is the folder of this dotfiles repository, where the links point.
	RepositoryDirectoryPath string
	UserName                string
}

func (environment Environment) homePath(parts ...string) string {
	return filepath.Join(append([]string{environment.HomeDirectoryPath}, parts...)...)
}

func (environment Environment) repositoryPath(parts ...string) string {
	return filepath.Join(append([]string{environment.RepositoryDirectoryPath}, parts...)...)
}

// ValidateRepositoryInput is what ValidateRepository needs.
type ValidateRepositoryInput struct {
	RepositoryDirectoryPath string
	FileSystem              FileSystem
}

// ValidateRepository returns NotDotfilesRepositoryError when the folder is not this dotfiles
// repository. zsh/zshrc is a file only this repository has. Without this check, a wrong folder
// would make every link point at a path that does not exist.
func ValidateRepository(input ValidateRepositoryInput) error {
	zshrcPath := filepath.Join(input.RepositoryDirectoryPath, "zsh", "zshrc")
	isZshrcPresent, err := input.FileSystem.DoesPathExist(zshrcPath)

	if err != nil {
		return err
	}

	if !isZshrcPresent {
		return NotDotfilesRepositoryError{DirectoryPath: input.RepositoryDirectoryPath}
	}

	return nil
}

// BuildItemsInput is what BuildItems needs.
type BuildItemsInput struct {
	Environment Environment
	Machine     Machine
	// Warn receives a message when an item hits a problem it can continue past.
	Warn func(message string)
}

// BuildItems returns every item for this machine, in the order they must be installed.
// The order matters: packages come first because later items use git and curl, and a link's
// parent folder comes before the link.
func BuildItems(input BuildItemsInput) []Item {
	items := []Item{}
	items = append(items, buildPackageItems(input)...)
	items = append(items, buildToolItems(input)...)
	items = append(items, buildLinkItems(input)...)
	items = append(items, buildWindowShortcutItems(input)...)
	items = append(items, buildDisplayLayoutWatcherItems(input)...)
	items = append(items, buildNetworkManagerItems(input)...)

	return items
}

func buildPackageItems(input BuildItemsInput) []Item {
	if input.Environment.OperatingSystem == model.OperatingSystemMacos {
		return buildMacosPackageItems(input)
	}

	_, hasAptGet := input.Machine.Programs.FindProgram("apt-get")

	// A Linux that is not Debian or Ubuntu has no apt-get. Its packages are left to the person.
	if !hasAptGet {
		return []Item{}
	}

	return []Item{
		PackagesItem{
			Label: "apt packages",
			Packages: []string{
				"build-essential", "git", "curl",
				"zsh", "tmux", "xclip", "neovim",
				// The git pager and the git difftool named in git/gitconfig.
				"git-delta", "icdiff",
				// Search tools used by the Vim plugins fzf, ack.vim and nvim-spectre.
				"silversearcher-ag", "ripgrep",
				// Used by the Vim plugin tagbar.
				"universal-ctags",
			},
			PackageManager: input.Machine.PackageManager,
			Warn:           input.Warn,
		},
	}
}

func buildMacosPackageItems(input BuildItemsInput) []Item {
	programs := input.Machine.Programs

	return []Item{
		ManualStepItem{
			StepName:    "Xcode command line tools (compilers, make, git)",
			IsDone:      programs.IsXcodeCommandLineToolsInstalled,
			Instruction: "run `xcode-select --install`, finish its window, then run this again",
		},
		ManualStepItem{
			StepName: "Homebrew",
			IsDone: func() (bool, error) {
				_, hasBrew := programs.FindProgram("brew")

				return hasBrew, nil
			},
			Instruction: "install it from https://brew.sh, then run this again",
		},
		PackagesItem{
			Label: "Homebrew packages",
			Packages: []string{
				"git", "curl", "zsh", "tmux", "neovim",
				"git-delta", "icdiff",
				"the_silver_searcher", "ripgrep",
				"universal-ctags",
			},
			PackageManager: input.Machine.PackageManager,
			Warn:           input.Warn,
		},
	}
}

func buildToolItems(input BuildItemsInput) []Item {
	environment := input.Environment
	machine := input.Machine

	return []Item{
		// oh-my-zsh is loaded by zsh/zshrc. It is cloned directly, because its own installer
		// would replace the ~/.zshrc link with its own file.
		GitCloneItem{
			RepositoryURL: ohMyZshRepositoryURL,
			DirectoryPath: environment.homePath(".oh-my-zsh"),
			IsShallow:     true,
			FileSystem:    machine.FileSystem,
			GitClient:     machine.GitClient,
		},
		LoginShellItem{
			UserName:    environment.UserName,
			LoginShells: machine.LoginShells,
			Programs:    machine.Programs,
		},
		// Antidote is the zsh plugin manager used by zsh/plugins.zsh.
		GitCloneItem{
			RepositoryURL: antidoteRepositoryURL,
			DirectoryPath: environment.homePath(".antidote"),
			IsShallow:     true,
			FileSystem:    machine.FileSystem,
			GitClient:     machine.GitClient,
		},
		GitCloneItem{
			RepositoryURL:           nvmRepositoryURL,
			DirectoryPath:           environment.homePath(NvmFolderName),
			ShouldCheckOutLatestTag: true,
			FileSystem:              machine.FileSystem,
			GitClient:               machine.GitClient,
		},
		NodeDefaultVersionItem{NodeVersionManager: machine.NodeVersionManager},
		// vim-plug is the plugin manager of both Vim and Neovim. Each looks in its own folder.
		DownloadFileItem{
			URL:            vimPlugURL,
			FilePath:       environment.homePath(".vim", "autoload", "plug.vim"),
			FileSystem:     machine.FileSystem,
			FileDownloader: machine.FileDownloader,
		},
		DownloadFileItem{
			URL: vimPlugURL,
			FilePath: environment.homePath(
				".local", "share", "nvim", "site", "autoload", "plug.vim",
			),
			FileSystem:     machine.FileSystem,
			FileDownloader: machine.FileDownloader,
		},
	}
}

func buildLinkItems(input BuildItemsInput) []Item {
	environment := input.Environment
	fileSystem := input.Machine.FileSystem
	operatingSystemFolder := string(environment.OperatingSystem)
	items := []Item{}

	// Files that differ per operating system: ~/.<name> points at <linux or macos>/<name>.
	for _, fileName := range listOperatingSystemDotfiles(environment.OperatingSystem) {
		items = append(items, LinkItem{
			LinkPath:   environment.homePath("." + fileName),
			TargetPath: environment.repositoryPath(operatingSystemFolder, fileName),
			FileSystem: fileSystem,
		})
	}

	vimDirectoryPath := environment.homePath(".vim")
	neovimDirectoryPath := environment.homePath(".config", "nvim")
	vimrcPath := environment.repositoryPath("vimrc", "vimrc")

	items = append(items,
		LinkItem{
			LinkPath:           environment.homePath(".zsh-custom"),
			TargetPath:         environment.repositoryPath("zsh", "zsh-custom"),
			ShouldKeepExisting: true,
			FileSystem:         fileSystem,
		},
		LinkItem{
			LinkPath:   environment.homePath(".zsh"),
			TargetPath: environment.repositoryPath("zsh"),
			FileSystem: fileSystem,
		},
		LinkItem{
			LinkPath:   environment.homePath(".zshrc"),
			TargetPath: environment.repositoryPath("zsh", "zshrc"),
			FileSystem: fileSystem,
		},
		LinkItem{
			LinkPath:   environment.homePath(".gitconfig"),
			TargetPath: environment.repositoryPath("git", "gitconfig"),
			FileSystem: fileSystem,
		},
		LinkItem{
			LinkPath:   environment.homePath(".gitignore"),
			TargetPath: environment.repositoryPath("git", "gitignore"),
			FileSystem: fileSystem,
		},
		LinkItem{
			LinkPath:   environment.homePath(".tmux", "config"),
			TargetPath: environment.repositoryPath("tmux"),
			FileSystem: fileSystem,
		},
		// Neovim reads ~/.config/nvim. That folder is a link to ~/.vim, so Vim and Neovim share
		// one folder of plugins and settings. ~/.vim must exist first, or the link opens nothing.
		DirectoryItem{Path: vimDirectoryPath, FileSystem: fileSystem},
		LinkItem{LinkPath: neovimDirectoryPath, TargetPath: vimDirectoryPath, FileSystem: fileSystem},
		LinkItem{
			LinkPath:   filepath.Join(vimDirectoryPath, "config"),
			TargetPath: environment.repositoryPath("vimrc", "config"),
			FileSystem: fileSystem,
		},
		LinkItem{
			LinkPath:   filepath.Join(neovimDirectoryPath, "init.vim"),
			TargetPath: vimrcPath,
			FileSystem: fileSystem,
		},
		LinkItem{
			LinkPath:   environment.homePath(".neovimrc"),
			TargetPath: vimrcPath,
			FileSystem: fileSystem,
		},
		LinkItem{LinkPath: environment.homePath(".vimrc"), TargetPath: vimrcPath, FileSystem: fileSystem},
		LinkItem{
			LinkPath:   environment.homePath(".ideavimrc"),
			TargetPath: environment.repositoryPath("vimrc", "ideavimrc"),
			FileSystem: fileSystem,
		},
		LinkItem{
			LinkPath:   environment.homePath(".xvimrc"),
			TargetPath: environment.repositoryPath("vimrc", "xvimrc"),
			FileSystem: fileSystem,
		},
		LinkItem{
			LinkPath:   environment.homePath(".alacritty.toml"),
			TargetPath: environment.repositoryPath("alacritty.toml"),
			FileSystem: fileSystem,
		},
	)

	// Hammerspoon is a macOS window manager. This repository has no Linux config for it.
	if environment.OperatingSystem == model.OperatingSystemMacos {
		items = append(items, LinkItem{
			LinkPath:   environment.homePath(".hammerspoon", "init.lua"),
			TargetPath: environment.repositoryPath("macos", "hammerspoon.lua"),
			FileSystem: fileSystem,
		})
	}

	return items
}

func listOperatingSystemDotfiles(operatingSystem model.OperatingSystem) []string {
	if operatingSystem == model.OperatingSystemMacos {
		return []string{"slate", "tmux.conf", "spacemacs"}
	}

	return []string{"tmux.conf", "spacemacs"}
}

// isLinuxWithGnome says whether this laptop runs Linux with the GNOME desktop.
func isLinuxWithGnome(input BuildItemsInput) bool {
	if input.Environment.OperatingSystem != model.OperatingSystemLinux {
		return false
	}

	_, hasGnome := input.Machine.Programs.FindProgram("gnome-shell")

	return hasGnome
}

// buildWindowShortcutItems returns the items that give GNOME the same keys as macOS for moving
// a window to another monitor. On macOS the keys are set by macos/hammerspoon.lua instead.
func buildWindowShortcutItems(input BuildItemsInput) []Item {
	if !isLinuxWithGnome(input) {
		return []Item{}
	}

	windowShortcuts := input.Machine.WindowShortcuts

	return []Item{
		WindowShortcutItem{
			Action:          moveWindowToMonitorAboveAction,
			KeyCombination:  moveWindowToMonitorAboveKeys,
			WindowShortcuts: windowShortcuts,
		},
		WindowShortcutItem{
			Action:          moveWindowToMonitorBelowAction,
			KeyCombination:  moveWindowToMonitorBelowKeys,
			WindowShortcuts: windowShortcuts,
		},
		WindowShortcutItem{
			Action:          moveWindowToMonitorLeftAction,
			KeyCombination:  moveWindowToMonitorLeftKeys,
			WindowShortcuts: windowShortcuts,
		},
		WindowShortcutItem{
			Action:          moveWindowToMonitorRightAction,
			KeyCombination:  moveWindowToMonitorRightKeys,
			WindowShortcuts: windowShortcuts,
		},
	}
}

// buildDisplayLayoutWatcherItems returns the items of the display layout watcher: a background
// service that puts the external monitor above the laptop screen each time a monitor is
// plugged in. The service runs `dotfilesctl watch-display-layout`, so it needs no program of
// its own: only its service file must be linked, and the service enabled. It talks to the
// GNOME desktop's display service, so it is only installed on a Linux that runs GNOME.
func buildDisplayLayoutWatcherItems(input BuildItemsInput) []Item {
	environment := input.Environment
	machine := input.Machine

	if !isLinuxWithGnome(input) {
		return []Item{}
	}

	watcherFolderPath := environment.repositoryPath("linux", displayLayoutWatcherFolder)

	return []Item{
		// ~/.config/systemd/user/ is where systemd looks for a user's own services.
		LinkItem{
			LinkPath: environment.homePath(
				".config", "systemd", "user", displayLayoutWatcherService,
			),
			TargetPath: filepath.Join(watcherFolderPath, displayLayoutWatcherService),
			FileSystem: machine.FileSystem,
		},
		UserServiceItem{
			ServiceName:  displayLayoutWatcherService,
			UserServices: machine.UserServices,
		},
	}
}

// buildNetworkManagerItems returns the settings files of NetworkManager, the Linux service that
// connects the laptop to wifi and wired networks. A Linux that does not use NetworkManager has no
// nmcli, its command line program, and gets none of them.
func buildNetworkManagerItems(input BuildItemsInput) []Item {
	environment := input.Environment
	machine := input.Machine

	if environment.OperatingSystem != model.OperatingSystemLinux {
		return []Item{}
	}

	_, hasNetworkManager := machine.Programs.FindProgram("nmcli")

	if !hasNetworkManager {
		return []Item{}
	}

	return []Item{
		NetworkManagerSettingsItem{
			SourceFilePath: environment.repositoryPath(
				"linux", "network-manager", noAutoConnectPhoneSettingsFileName,
			),
			InstalledFilePath: filepath.Join(
				networkManagerSettingsFolderPath, noAutoConnectPhoneSettingsFileName,
			),
			FileSystem:     machine.FileSystem,
			NetworkManager: machine.NetworkManager,
		},
	}
}
