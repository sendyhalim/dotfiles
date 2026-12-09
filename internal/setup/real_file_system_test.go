package setup

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sendyhalim/dotfiles/internal/model"
	"github.com/sendyhalim/dotfiles/internal/system"
)

// The tests in this file run the link items against the REAL filesystem code
// (system.FileSystem), inside temporary folders that Go deletes when the test ends. They never
// touch the real home folder.
//
// They exist because a fake filesystem cannot prove how real symbolic links behave. The most
// important case: ~/.config/nvim is itself a link to ~/.vim, and ~/.config/nvim/init.vim is a
// link created THROUGH that link.

const (
	testFilePermissions      = 0o644
	testDirectoryPermissions = 0o755
)

func writeRealFile(t *testing.T, path string, content string) {
	t.Helper()

	err := os.MkdirAll(filepath.Dir(path), testDirectoryPermissions)

	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path, []byte(content), testFilePermissions)

	if err != nil {
		t.Fatal(err)
	}
}

func newRealLinkItem(t *testing.T) LinkItem {
	t.Helper()

	targetPath := filepath.Join(t.TempDir(), "zshrc")
	writeRealFile(t, targetPath, "the real config")

	return LinkItem{
		LinkPath:   filepath.Join(t.TempDir(), "nested", ".zshrc"),
		TargetPath: targetPath,
		FileSystem: system.FileSystem{},
	}
}

func TestRealLinkCanBeReadThrough(t *testing.T) {
	item := newRealLinkItem(t)

	assertStatus(t, item, StatusMissing)
	assertApplySucceeds(t, item)
	assertStatus(t, item, StatusInPlace)

	content, err := os.ReadFile(item.LinkPath)

	if err != nil || string(content) != "the real config" {
		t.Fatalf("reading through the link gave %q, error %v", content, err)
	}
}

func TestRealLinkThatPointsSomewhereElseIsReplaced(t *testing.T) {
	item := newRealLinkItem(t)
	otherTargetPath := filepath.Join(t.TempDir(), "other-zshrc")
	writeRealFile(t, otherTargetPath, "another config")

	err := os.MkdirAll(filepath.Dir(item.LinkPath), testDirectoryPermissions)

	if err != nil {
		t.Fatal(err)
	}

	err = os.Symlink(otherTargetPath, item.LinkPath)

	if err != nil {
		t.Fatal(err)
	}

	assertStatus(t, item, StatusMissing)
	assertApplySucceeds(t, item)
	assertStatus(t, item, StatusInPlace)

	otherContent, err := os.ReadFile(otherTargetPath)

	if err != nil || string(otherContent) != "another config" {
		t.Fatalf("the old target was changed: content %q, error %v", otherContent, err)
	}
}

func TestRealFileInTheWayIsNotReplaced(t *testing.T) {
	item := newRealLinkItem(t)
	writeRealFile(t, item.LinkPath, "written by hand")

	assertStatus(t, item, StatusBlocked)

	err := item.Apply()

	var realFileInTheWayError RealFileInTheWayError

	if !errors.As(err, &realFileInTheWayError) {
		t.Fatalf("Apply should return RealFileInTheWayError, but returned %v", err)
	}

	content, readError := os.ReadFile(item.LinkPath)

	if readError != nil || string(content) != "written by hand" {
		t.Fatalf("the real file was changed: content %q, error %v", content, readError)
	}
}

// newFakeRepository makes a temporary folder with every file and folder the Linux links
// point at.
func newFakeRepository(t *testing.T) string {
	t.Helper()

	repositoryDirectoryPath := t.TempDir()
	filePaths := []string{
		"linux/tmux.conf", "linux/spacemacs",
		"zsh/zshrc", "zsh/zsh-custom/themes/placeholder",
		"git/gitconfig", "git/gitignore",
		"tmux/tmux.theme.conf",
		"vimrc/vimrc", "vimrc/ideavimrc", "vimrc/xvimrc", "vimrc/config/placeholder",
		"alacritty.toml",
	}

	for _, filePath := range filePaths {
		writeRealFile(t, filepath.Join(repositoryDirectoryPath, filePath), "placeholder")
	}

	return repositoryDirectoryPath
}

// A fresh laptop has an empty home folder. Installing the links and folders there must work in
// one run, and a second run must find nothing left to do.
func TestRealLinksInstallOnAnEmptyHomeAndASecondRunChangesNothing(t *testing.T) {
	homeDirectoryPath := t.TempDir()
	items := buildLinkItems(BuildItemsInput{
		Environment: Environment{
			OperatingSystem:         model.OperatingSystemLinux,
			HomeDirectoryPath:       homeDirectoryPath,
			RepositoryDirectoryPath: newFakeRepository(t),
		},
		Machine: Machine{FileSystem: system.FileSystem{}},
		Warn:    ignoreWarning,
	})

	firstReport := installQuietly(items)

	for _, itemReport := range firstReport.ItemReports {
		if itemReport.Outcome != OutcomeInstalled {
			t.Errorf("first run: %q is %q (%s)", itemReport.ItemName, itemReport.Outcome, itemReport.Detail)
		}
	}

	secondReport := installQuietly(items)

	for _, itemReport := range secondReport.ItemReports {
		if itemReport.Outcome != OutcomeOK {
			t.Errorf("second run: %q is %q (%s)", itemReport.ItemName, itemReport.Outcome, itemReport.Detail)
		}
	}

	// init.vim was created through the ~/.config/nvim link, so the real file sits in ~/.vim.
	content, err := os.ReadFile(filepath.Join(homeDirectoryPath, ".vim", "init.vim"))

	if err != nil || string(content) != "placeholder" {
		t.Errorf("~/.vim/init.vim reads %q, error %v", content, err)
	}
}
