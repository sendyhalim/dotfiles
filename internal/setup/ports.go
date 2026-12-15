package setup

import (
	"github.com/sendyhalim/dotfiles/internal/model"
)

// The interfaces in this file are everything the service layer needs from the machine. Each
// answers in words of the problem ("these packages are missing"), never in the raw text a
// program printed. internal/system implements them on the real machine. A test implements them
// with a fake that keeps its state in memory.

// FileSystem reads and changes files, folders and symbolic links.
type FileSystem interface {
	// DoesPathExist follows symbolic links, so a link to a deleted file does not exist.
	DoesPathExist(path string) (bool, error)
	// IsDirectory follows symbolic links: a link to a folder is a directory.
	IsDirectory(path string) (bool, error)
	// DescribePath says what sits at the path itself, without following a link there.
	DescribePath(path string) (model.PathState, error)
	// CreateSymbolicLink also creates the link's missing parent folders.
	CreateSymbolicLink(link model.SymbolicLink) error
	// RemoveSymbolicLink deletes a link, never what the link points at.
	RemoveSymbolicLink(path string) error
	// CreateDirectory also creates the missing parent folders.
	CreateDirectory(path string) error
	// ReadFile returns the text of a file. It follows a symbolic link at the path.
	ReadFile(path string) (string, error)
}

// PackageManager installs packages: apt-get on Debian and Ubuntu, Homebrew on macOS.
type PackageManager interface {
	// ListMissingPackages returns the packages of the list that are not installed, in the
	// order they were given.
	ListMissingPackages(packages []string) ([]string, error)
	// RefreshPackageLists downloads the newest lists of available packages.
	RefreshPackageLists() error
	InstallPackages(packages []string) error
}

// GitClient copies git repositories from the network.
type GitClient interface {
	Clone(request model.GitCloneRequest) error
	// FindLatestTag returns the newest release tag of the copy in the folder, and an empty text
	// when the copy has no tag.
	FindLatestTag(directoryPath string) (string, error)
	CheckOut(request model.GitCheckoutRequest) error
}

// FileDownloader saves one file from the network.
type FileDownloader interface {
	Download(request model.DownloadRequest) error
}

// LoginShells reads and changes a user's login shell: the shell a new terminal starts with.
type LoginShells interface {
	ReadLoginShellPath(userName string) (string, error)
	// IsShellAllowed says whether the system lets users switch to this shell.
	IsShellAllowed(shellPath string) (bool, error)
	AllowShell(shellPath string) error
	ChangeLoginShell(shellPath string) error
}

// Programs answers questions about the programs and developer tools on the machine.
type Programs interface {
	// FindProgram returns the full path of a program, and false when it is not installed.
	FindProgram(program string) (string, bool)
	IsXcodeCommandLineToolsInstalled() (bool, error)
}

// UserServices manages the background programs Linux starts for one user at login.
type UserServices interface {
	// IsSessionRunning says whether there is a user service manager to talk to. Over SSH, or
	// before the first desktop login, there is none.
	IsSessionRunning() (bool, error)
	// IsServiceEnabled says whether the service starts by itself at every login.
	IsServiceEnabled(serviceName string) (bool, error)
	IsServiceRunning(serviceName string) (bool, error)
	// ReloadServiceFiles makes the service manager read the service files again.
	ReloadServiceFiles() error
	EnableAndStartService(serviceName string) error
}

// NodeVersionManager is nvm, the tool that installs Node.js versions.
type NodeVersionManager interface {
	IsInstalled() (bool, error)
	// HasDefaultVersion says whether a new terminal has a Node.js version to use.
	HasDefaultVersion() (bool, error)
	// InstallLatestLongTermSupportAsDefault installs the newest long-term-support version of
	// Node.js and makes it the default for new terminals.
	InstallLatestLongTermSupportAsDefault() error
}

// WindowShortcuts reads and changes the keyboard shortcuts of the desktop's window actions, for
// example "move the window to the monitor above".
type WindowShortcuts interface {
	// ReadKeyCombinations returns every key combination that triggers the action.
	ReadKeyCombinations(action string) ([]string, error)
	// WriteKeyCombinations replaces the action's key combinations with the given list.
	WriteKeyCombinations(shortcutKeys model.WindowShortcutKeys) error
	// ListOtherActionsUsing returns the names of the other shortcuts of the desktop that the
	// key combination already triggers, written so a person can find them. The list is empty
	// when the keys are free. Two spellings of the same keys count as the same keys.
	ListOtherActionsUsing(keyCombinationUse model.KeyCombinationUse) ([]string, error)
}

// NetworkManager changes the settings of NetworkManager, the Linux service that connects the
// laptop to wifi and wired networks. Its settings folder belongs to root, so both methods ask
// for the person's password through sudo.
type NetworkManager interface {
	// InstallSettingsFile copies a settings file into NetworkManager's settings folder.
	InstallSettingsFile(request model.FileCopyRequest) error
	// ReloadSettings makes NetworkManager read its settings files again, without dropping the
	// connections that are up.
	ReloadSettings() error
}

// Machine is every data layer dependency in one value, so it can be handed around as one thing.
type Machine struct {
	FileSystem         FileSystem
	PackageManager     PackageManager
	GitClient          GitClient
	FileDownloader     FileDownloader
	LoginShells        LoginShells
	Programs           Programs
	UserServices       UserServices
	NodeVersionManager NodeVersionManager
	WindowShortcuts    WindowShortcuts
	NetworkManager     NetworkManager
}
