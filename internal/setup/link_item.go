package setup

import (
	"fmt"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// LinkItem keeps a symbolic link in place. A symbolic link is a small file that points at
// another path. Example: ~/.zshrc points at zsh/zshrc in this repository, so editing the file
// in the repository changes the shell config directly.
type LinkItem struct {
	// LinkPath is where the link is created, for example /home/you/.zshrc.
	LinkPath string
	// TargetPath is the path the link points at, for example <repository>/zsh/zshrc.
	TargetPath string
	// ShouldKeepExisting accepts anything that already sits at LinkPath, including a real
	// folder. ~/.zsh-custom needs this: a laptop may have its own folder there, and replacing
	// it would lose that laptop's own zsh plugins.
	ShouldKeepExisting bool
	FileSystem         FileSystem
}

func (item LinkItem) Name() string {
	return "link " + item.LinkPath
}

func (item LinkItem) Check() (CheckResult, error) {
	isTargetPresent, err := item.FileSystem.DoesPathExist(item.TargetPath)

	if err != nil {
		return CheckResult{}, err
	}

	if !isTargetPresent {
		return resultMissing(TargetMissingError{TargetPath: item.TargetPath}.Error()), nil
	}

	linkState, err := item.FileSystem.DescribePath(item.LinkPath)

	if err != nil {
		return CheckResult{}, err
	}

	if linkState.Kind == model.PathKindAbsent {
		return resultMissing("the link does not exist yet"), nil
	}

	if item.ShouldKeepExisting {
		return resultInPlace(), nil
	}

	// Somebody put a real file or folder here. Replacing it could lose their work, so only the
	// person can clear it.
	if linkState.Kind != model.PathKindSymbolicLink {
		return resultBlocked("a real file or folder is in the way; move it away first"), nil
	}

	if linkState.LinkTargetPath != item.TargetPath {
		detail := fmt.Sprintf(
			"it points at %s, not at %s", linkState.LinkTargetPath, item.TargetPath,
		)

		return resultMissing(detail), nil
	}

	return resultInPlace(), nil
}

func (item LinkItem) Apply() error {
	isTargetPresent, err := item.FileSystem.DoesPathExist(item.TargetPath)

	if err != nil {
		return err
	}

	if !isTargetPresent {
		return TargetMissingError{TargetPath: item.TargetPath}
	}

	linkState, err := item.FileSystem.DescribePath(item.LinkPath)

	if err != nil {
		return err
	}

	isRealFileOrFolder := linkState.Kind == model.PathKindFile ||
		linkState.Kind == model.PathKindDirectory

	if isRealFileOrFolder {
		return RealFileInTheWayError{Path: item.LinkPath}
	}

	// A link that points somewhere else is replaced. Removing a link never removes the file or
	// folder it points at.
	if linkState.Kind == model.PathKindSymbolicLink {
		err = item.FileSystem.RemoveSymbolicLink(item.LinkPath)

		if err != nil {
			return err
		}
	}

	return item.FileSystem.CreateSymbolicLink(
		model.SymbolicLink{LinkPath: item.LinkPath, TargetPath: item.TargetPath},
	)
}

// DirectoryItem keeps a plain folder in place. ~/.vim needs this: ~/.config/nvim is a link to
// it, and a link to a folder that does not exist opens nothing.
type DirectoryItem struct {
	Path       string
	FileSystem FileSystem
}

func (item DirectoryItem) Name() string {
	return "folder " + item.Path
}

func (item DirectoryItem) Check() (CheckResult, error) {
	isDirectoryPresent, err := item.FileSystem.DoesPathExist(item.Path)

	if err != nil {
		return CheckResult{}, err
	}

	if !isDirectoryPresent {
		return resultMissing("the folder does not exist yet"), nil
	}

	isDirectory, err := item.FileSystem.IsDirectory(item.Path)

	if err != nil {
		return CheckResult{}, err
	}

	if !isDirectory {
		return resultBlocked("a file with this name is in the way; move it away first"), nil
	}

	return resultInPlace(), nil
}

func (item DirectoryItem) Apply() error {
	return item.FileSystem.CreateDirectory(item.Path)
}
