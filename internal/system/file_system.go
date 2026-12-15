package system

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// directoryPermissions is "the owner may read, write and enter; everybody else may read and
// enter". It is the usual permission of a folder in a home folder.
const directoryPermissions = 0o755

// FileSystem reads and changes the real filesystem.
type FileSystem struct{}

// DoesPathExist follows symbolic links, so a link to a deleted file counts as "does not exist".
func (fileSystem FileSystem) DoesPathExist(path string) (bool, error) {
	_, err := os.Stat(path)

	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

// IsDirectory follows symbolic links: a link to a folder is a directory. A path that does not
// exist is not a directory.
func (fileSystem FileSystem) IsDirectory(path string) (bool, error) {
	pathInfo, err := os.Stat(path)

	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return pathInfo.IsDir(), nil
}

// DescribePath says what sits at the path itself. It does not follow a symbolic link there.
func (fileSystem FileSystem) DescribePath(path string) (model.PathState, error) {
	// Lstat reads the link itself. Stat would follow it and describe the target instead.
	pathInfo, err := os.Lstat(path)

	if errors.Is(err, fs.ErrNotExist) {
		return model.PathState{Kind: model.PathKindAbsent}, nil
	}

	if err != nil {
		return model.PathState{}, err
	}

	if isSymbolicLink(pathInfo) {
		linkTargetPath, err := os.Readlink(path)

		if err != nil {
			return model.PathState{}, err
		}

		return model.PathState{Kind: model.PathKindSymbolicLink, LinkTargetPath: linkTargetPath}, nil
	}

	if pathInfo.IsDir() {
		return model.PathState{Kind: model.PathKindDirectory}, nil
	}

	return model.PathState{Kind: model.PathKindFile}, nil
}

// CreateSymbolicLink creates the link and any missing parent folder. It fails when something
// already sits at the link's path.
func (fileSystem FileSystem) CreateSymbolicLink(link model.SymbolicLink) error {
	err := os.MkdirAll(filepath.Dir(link.LinkPath), directoryPermissions)

	if err != nil {
		return err
	}

	return os.Symlink(link.TargetPath, link.LinkPath)
}

// RemoveSymbolicLink deletes a link, never the file or folder it points at. It refuses to
// delete anything that is not a symbolic link, so a mistake in the caller cannot delete a real
// file.
func (fileSystem FileSystem) RemoveSymbolicLink(path string) error {
	pathInfo, err := os.Lstat(path)

	if err != nil {
		return err
	}

	if !isSymbolicLink(pathInfo) {
		return fmt.Errorf("%s is not a symbolic link, so it was not removed", path)
	}

	return os.Remove(path)
}

// CreateDirectory creates the folder and any missing parent folder.
func (fileSystem FileSystem) CreateDirectory(path string) error {
	return os.MkdirAll(path, directoryPermissions)
}

// ReadFile returns the text of a file. It follows a symbolic link at the path.
func (fileSystem FileSystem) ReadFile(path string) (string, error) {
	content, err := os.ReadFile(path)

	if err != nil {
		return "", err
	}

	return string(content), nil
}

func isSymbolicLink(fileInfo fs.FileInfo) bool {
	return fileInfo.Mode()&fs.ModeSymlink != 0
}
