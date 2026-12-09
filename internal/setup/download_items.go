package setup

import (
	"github.com/sendyhalim/dotfiles/internal/model"
)

// GitCloneItem keeps a copy of a git repository in a folder. oh-my-zsh, antidote (the zsh
// plugin manager) and nvm (the Node.js version manager) are installed this way.
type GitCloneItem struct {
	RepositoryURL string
	DirectoryPath string
	// IsShallow downloads only the newest commit, which is faster. The history is not needed
	// to use the tool.
	IsShallow bool
	// ShouldCheckOutLatestTag switches the copy to its newest release tag after cloning. nvm
	// asks for this: its main branch can hold changes that are not released yet.
	ShouldCheckOutLatestTag bool
	FileSystem              FileSystem
	GitClient               GitClient
}

func (item GitCloneItem) Name() string {
	return "git clone in " + item.DirectoryPath
}

// Check only looks whether the folder is there. It does not check that the copy is up to date,
// because that needs the network.
func (item GitCloneItem) Check() (CheckResult, error) {
	isDirectoryPresent, err := item.FileSystem.DoesPathExist(item.DirectoryPath)

	if err != nil {
		return CheckResult{}, err
	}

	if !isDirectoryPresent {
		return resultMissing("not cloned yet from " + item.RepositoryURL), nil
	}

	return resultInPlace(), nil
}

func (item GitCloneItem) Apply() error {
	err := item.GitClient.Clone(
		model.GitCloneRequest{
			RepositoryURL: item.RepositoryURL,
			DirectoryPath: item.DirectoryPath,
			IsShallow:     item.IsShallow,
		},
	)

	if err != nil {
		return err
	}

	if !item.ShouldCheckOutLatestTag {
		return nil
	}

	latestTag, err := item.GitClient.FindLatestTag(item.DirectoryPath)

	if err != nil {
		return err
	}

	if latestTag == "" {
		return NoReleaseTagError{DirectoryPath: item.DirectoryPath}
	}

	return item.GitClient.CheckOut(
		model.GitCheckoutRequest{DirectoryPath: item.DirectoryPath, Revision: latestTag},
	)
}

// DownloadFileItem keeps one downloaded file in place. vim-plug, the plugin manager of Vim and
// Neovim, is a single file installed this way.
type DownloadFileItem struct {
	URL            string
	FilePath       string
	FileSystem     FileSystem
	FileDownloader FileDownloader
}

func (item DownloadFileItem) Name() string {
	return "downloaded file " + item.FilePath
}

func (item DownloadFileItem) Check() (CheckResult, error) {
	isFilePresent, err := item.FileSystem.DoesPathExist(item.FilePath)

	if err != nil {
		return CheckResult{}, err
	}

	if !isFilePresent {
		return resultMissing("not downloaded yet from " + item.URL), nil
	}

	return resultInPlace(), nil
}

func (item DownloadFileItem) Apply() error {
	return item.FileDownloader.Download(
		model.DownloadRequest{URL: item.URL, FilePath: item.FilePath},
	)
}

// ManualStepItem is something dotfilesctl can check but cannot install by itself, for example
// Homebrew, whose installer asks questions. While the step is not done, Check answers "blocked"
// with the instruction to follow. Apply always fails with ManualStepRequiredError, which
// carries the same instruction.
type ManualStepItem struct {
	StepName string
	// IsDone only looks. It follows the same rules as Item.Check: no network, no password.
	IsDone func() (bool, error)
	// Instruction tells the person what to do, for example "install it from https://brew.sh".
	Instruction string
}

func (item ManualStepItem) Name() string {
	return item.StepName
}

func (item ManualStepItem) Check() (CheckResult, error) {
	isDone, err := item.IsDone()

	if err != nil {
		return CheckResult{}, err
	}

	if !isDone {
		return resultBlocked(item.Instruction), nil
	}

	return resultInPlace(), nil
}

func (item ManualStepItem) Apply() error {
	return ManualStepRequiredError{Instruction: item.Instruction}
}
