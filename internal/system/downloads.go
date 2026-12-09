package system

import (
	"strings"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// Git runs the git program.
type Git struct{}

func (git Git) Clone(request model.GitCloneRequest) error {
	cloneArguments := []string{"clone"}

	if request.IsShallow {
		cloneArguments = append(cloneArguments, "--depth=1")
	}

	cloneArguments = append(cloneArguments, request.RepositoryURL, request.DirectoryPath)

	return runInTerminal(command{program: "git", arguments: cloneArguments})
}

// FindLatestTag returns the newest release tag of the git copy in the folder, for example
// "v0.40.3". It returns an empty text when the copy has no tag at all.
func (git Git) FindLatestTag(directoryPath string) (string, error) {
	output, err := capture(
		command{
			program:   "git",
			arguments: []string{"-C", directoryPath, "describe", "--abbrev=0", "--tags"},
		},
	)

	if err != nil {
		return "", err
	}

	// git ends with a non-zero exit code when there is no tag to describe.
	if output.exitCode != 0 {
		return "", nil
	}

	return strings.TrimSpace(output.stdout), nil
}

func (git Git) CheckOut(request model.GitCheckoutRequest) error {
	return runInTerminal(
		command{
			program:   "git",
			arguments: []string{"-C", request.DirectoryPath, "checkout", request.Revision},
		},
	)
}

// Curl downloads files with the curl program.
type Curl struct{}

func (curl Curl) Download(request model.DownloadRequest) error {
	// -f makes curl fail on an HTTP error instead of saving the error page as the file.
	// -L follows redirects. --create-dirs makes the missing parent folders.
	return runInTerminal(
		command{
			program:   "curl",
			arguments: []string{"-fLo", request.FilePath, "--create-dirs", request.URL},
		},
	)
}
