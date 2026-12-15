// Package model holds the plain data types that the service layer (internal/setup) and the data
// layer (internal/system) both use. It has no logic and imports nothing from this repository,
// so the data layer never has to import the service layer.
package model

// OperatingSystem is one of the two systems these dotfiles support. The value is also the name
// of the folder in this repository that holds that system's own files: linux/ or macos/.
type OperatingSystem string

const (
	OperatingSystemLinux OperatingSystem = "linux"
	OperatingSystemMacos OperatingSystem = "macos"
)

// PathKind says what sits at a path.
type PathKind string

const (
	// PathKindAbsent means nothing is there.
	PathKindAbsent PathKind = "absent"
	// PathKindSymbolicLink means a symbolic link is there: a small file that points at another
	// path. The link may point at something that no longer exists.
	PathKindSymbolicLink PathKind = "symbolic link"
	// PathKindDirectory means a real folder is there.
	PathKindDirectory PathKind = "directory"
	// PathKindFile means a real file is there.
	PathKindFile PathKind = "file"
)

// PathState describes one path without following a symbolic link at that path.
type PathState struct {
	Kind PathKind
	// LinkTargetPath is where the link points. It is only filled for PathKindSymbolicLink.
	LinkTargetPath string
}

// SymbolicLink is a link to create: LinkPath will point at TargetPath.
type SymbolicLink struct {
	LinkPath   string
	TargetPath string
}

// GitCloneRequest asks for a copy of a git repository in a folder.
type GitCloneRequest struct {
	RepositoryURL string
	DirectoryPath string
	// IsShallow downloads only the newest commit, which is faster.
	IsShallow bool
}

// GitCheckoutRequest asks to switch a git copy to a tag, branch or commit.
type GitCheckoutRequest struct {
	DirectoryPath string
	Revision      string
}

// DownloadRequest asks to save the file at URL as FilePath.
type DownloadRequest struct {
	URL      string
	FilePath string
}

// WindowShortcutKeys is the full list of key combinations for one window action of the desktop.
type WindowShortcutKeys struct {
	// Action is the desktop's own name for what the keys do, for example "move-to-monitor-up".
	Action string
	// KeyCombinations are the keys that trigger the action, in the desktop's own notation, for
	// example "<Super><Control><Alt>Up".
	KeyCombinations []string
}

// KeyCombinationUse asks which shortcuts of the desktop a key combination already triggers.
type KeyCombinationUse struct {
	// KeyCombination is written in the desktop's own notation, for example
	// "<Super><Control><Alt>Up".
	KeyCombination string
	// Action is the window action that wants the keys. It is left out of the answer.
	Action string
}

// FileCopyRequest asks to copy the file at SourcePath to DestinationPath.
type FileCopyRequest struct {
	SourcePath      string
	DestinationPath string
}
