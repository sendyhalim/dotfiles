package setup

import (
	"errors"
	"strings"
	"testing"

	"github.com/sendyhalim/dotfiles/internal/model"
)

const (
	fakeUserName = "newjoiner"
	fakeZshPath  = "/usr/bin/zsh"
)

type loginShellFixture struct {
	loginShells *fakeLoginShells
	programs    *fakePrograms
	item        LoginShellItem
}

// newLoginShellFixture makes a machine whose login shell is bash and where zsh is installed but
// not yet on the list of allowed shells.
func newLoginShellFixture() loginShellFixture {
	loginShells := &fakeLoginShells{
		loginShellPath: "/bin/bash",
		allowedShells:  []string{"/bin/sh", "/bin/bash"},
	}
	programs := &fakePrograms{programPathByName: map[string]string{zshProgram: fakeZshPath}}

	return loginShellFixture{
		loginShells: loginShells,
		programs:    programs,
		item: LoginShellItem{
			UserName:    fakeUserName,
			LoginShells: loginShells,
			Programs:    programs,
		},
	}
}

func TestLoginShellItemSwitchesToZshAndAllowsItFirst(t *testing.T) {
	fixture := newLoginShellFixture()

	checkResult := assertStatus(t, fixture.item, StatusMissing)

	if checkResult.Detail != "the login shell is /bin/bash" {
		t.Errorf("detail is %q", checkResult.Detail)
	}

	assertApplySucceeds(t, fixture.item)
	assertStatus(t, fixture.item, StatusInPlace)

	allowedShells := strings.Join(fixture.loginShells.allowedShells, ",")

	if allowedShells != "/bin/sh,/bin/bash,/usr/bin/zsh" {
		t.Errorf("the allowed shells are %q", allowedShells)
	}
}

func TestLoginShellItemDoesNotAllowZshTwice(t *testing.T) {
	fixture := newLoginShellFixture()
	fixture.loginShells.allowedShells = []string{"/bin/sh", fakeZshPath}

	assertApplySucceeds(t, fixture.item)

	allowedShells := strings.Join(fixture.loginShells.allowedShells, ",")

	if allowedShells != "/bin/sh,/usr/bin/zsh" {
		t.Errorf("the allowed shells are %q", allowedShells)
	}
}

func TestLoginShellItemAcceptsZshInAnyFolder(t *testing.T) {
	fixture := newLoginShellFixture()
	fixture.loginShells.loginShellPath = "/bin/zsh"

	assertStatus(t, fixture.item, StatusInPlace)
}

func TestLoginShellItemFailsWhenZshIsNotInstalled(t *testing.T) {
	fixture := newLoginShellFixture()
	fixture.programs.programPathByName = map[string]string{}

	err := fixture.item.Apply()

	var programMissingError ProgramMissingError

	if !errors.As(err, &programMissingError) || programMissingError.Program != zshProgram {
		t.Fatalf("Apply should return ProgramMissingError for zsh, but returned %v", err)
	}

	if fixture.loginShells.loginShellPath != "/bin/bash" {
		t.Errorf("the login shell changed to %q", fixture.loginShells.loginShellPath)
	}
}

// The old install.sh moved a pinned Node.js default (24.22.1) to the newest version on every
// run. An install must now leave an existing default alone.
func TestNodeDefaultVersionItemLeavesAnExistingDefaultAlone(t *testing.T) {
	nodeVersionManager := &fakeNodeVersionManager{isInstalled: true, defaultVersion: "24.22.1"}
	item := NodeDefaultVersionItem{NodeVersionManager: nodeVersionManager}

	assertStatus(t, item, StatusInPlace)

	Install(InstallInput{Items: []Item{item}, OnItemInstallStarting: ignoreItemInstallStarting})

	if nodeVersionManager.defaultVersion != "24.22.1" {
		t.Errorf("the default version changed to %q", nodeVersionManager.defaultVersion)
	}
}

func TestNodeDefaultVersionItemInstallsADefaultWhenThereIsNone(t *testing.T) {
	nodeVersionManager := &fakeNodeVersionManager{isInstalled: true}
	item := NodeDefaultVersionItem{NodeVersionManager: nodeVersionManager}

	checkResult := assertStatus(t, item, StatusMissing)

	if checkResult.Detail != "nvm has no default Node.js version yet" {
		t.Errorf("detail is %q", checkResult.Detail)
	}

	assertApplySucceeds(t, item)
	assertStatus(t, item, StatusInPlace)

	if nodeVersionManager.defaultVersion != latestLongTermSupportVersion {
		t.Errorf("the default version is %q", nodeVersionManager.defaultVersion)
	}
}

func TestNodeDefaultVersionItemIsMissingWithoutNvm(t *testing.T) {
	item := NodeDefaultVersionItem{NodeVersionManager: &fakeNodeVersionManager{}}

	checkResult := assertStatus(t, item, StatusMissing)

	if checkResult.Detail != "nvm is not installed" {
		t.Errorf("detail is %q", checkResult.Detail)
	}
}

func TestUserServiceItemIsSkippedWithoutADesktopSession(t *testing.T) {
	item := UserServiceItem{ServiceName: "watcher.service", UserServices: &fakeUserServices{}}

	assertStatus(t, item, StatusSkipped)
}

func TestUserServiceItemEnablesAndStartsTheService(t *testing.T) {
	item := UserServiceItem{
		ServiceName:  "watcher.service",
		UserServices: &fakeUserServices{isSessionRunning: true},
	}

	checkResult := assertStatus(t, item, StatusMissing)

	if checkResult.Detail != "the service is not set to start at login" {
		t.Errorf("detail is %q", checkResult.Detail)
	}

	assertApplySucceeds(t, item)
	assertStatus(t, item, StatusInPlace)
}

func TestUserServiceItemIsMissingWhenTheServiceStopped(t *testing.T) {
	item := UserServiceItem{
		ServiceName:  "watcher.service",
		UserServices: &fakeUserServices{isSessionRunning: true, isEnabled: true},
	}

	checkResult := assertStatus(t, item, StatusMissing)

	if !strings.Contains(checkResult.Detail, "journalctl --user -u watcher.service") {
		t.Errorf("detail is %q", checkResult.Detail)
	}
}

type gitCloneFixture struct {
	gitClient *fakeGitClient
	item      GitCloneItem
}

func newGitCloneFixture() gitCloneFixture {
	fileSystem := newFakeFileSystem()
	gitClient := &fakeGitClient{fileSystem: fileSystem, latestTag: "v0.40.3"}

	return gitCloneFixture{
		gitClient: gitClient,
		item: GitCloneItem{
			RepositoryURL: "https://example.com/nvm.git",
			DirectoryPath: "/home/newjoiner/.nvm",
			FileSystem:    fileSystem,
			GitClient:     gitClient,
		},
	}
}

func TestGitCloneItemClonesTheRepository(t *testing.T) {
	fixture := newGitCloneFixture()

	assertStatus(t, fixture.item, StatusMissing)
	assertApplySucceeds(t, fixture.item)
	assertStatus(t, fixture.item, StatusInPlace)

	wantedRequest := model.GitCloneRequest{
		RepositoryURL: "https://example.com/nvm.git",
		DirectoryPath: "/home/newjoiner/.nvm",
	}

	if fixture.gitClient.lastCloneRequest != wantedRequest {
		t.Errorf("the clone request is %+v", fixture.gitClient.lastCloneRequest)
	}

	if fixture.gitClient.checkedOutRevision != "" {
		t.Errorf("no tag should be checked out, but %q was", fixture.gitClient.checkedOutRevision)
	}
}

func TestGitCloneItemShallowCloneAsksForOneCommit(t *testing.T) {
	fixture := newGitCloneFixture()
	fixture.item.IsShallow = true

	assertApplySucceeds(t, fixture.item)

	if !fixture.gitClient.lastCloneRequest.IsShallow {
		t.Error("the clone should be shallow")
	}
}

func TestGitCloneItemChecksOutTheLatestTagWhenAskedTo(t *testing.T) {
	fixture := newGitCloneFixture()
	fixture.item.ShouldCheckOutLatestTag = true

	assertApplySucceeds(t, fixture.item)

	if fixture.gitClient.checkedOutRevision != "v0.40.3" {
		t.Errorf("the copy should be on v0.40.3, but is on %q", fixture.gitClient.checkedOutRevision)
	}
}

func TestGitCloneItemFailsWhenThereIsNoTagToCheckOut(t *testing.T) {
	fixture := newGitCloneFixture()
	fixture.item.ShouldCheckOutLatestTag = true
	fixture.gitClient.latestTag = ""

	err := fixture.item.Apply()

	var noReleaseTagError NoReleaseTagError

	if !errors.As(err, &noReleaseTagError) {
		t.Fatalf("Apply should return NoReleaseTagError, but returned %v", err)
	}
}

func TestDownloadFileItemDownloadsTheFile(t *testing.T) {
	fileSystem := newFakeFileSystem()
	item := DownloadFileItem{
		URL:            "https://example.com/plug.vim",
		FilePath:       "/home/newjoiner/.vim/autoload/plug.vim",
		FileSystem:     fileSystem,
		FileDownloader: &fakeFileDownloader{fileSystem: fileSystem},
	}

	checkResult := assertStatus(t, item, StatusMissing)

	if checkResult.Detail != "not downloaded yet from https://example.com/plug.vim" {
		t.Errorf("detail is %q", checkResult.Detail)
	}

	assertApplySucceeds(t, item)
	assertStatus(t, item, StatusInPlace)
}

func TestManualStepItemCannotBeAppliedAndGivesTheInstruction(t *testing.T) {
	isDone := false
	item := ManualStepItem{
		StepName:    "Homebrew",
		IsDone:      func() (bool, error) { return isDone, nil },
		Instruction: "install it from https://brew.sh, then run this again",
	}

	// Blocked, not missing: an install cannot do the step, so it must not try.
	checkResult := assertStatus(t, item, StatusBlocked)

	if checkResult.Detail != item.Instruction {
		t.Errorf("detail is %q", checkResult.Detail)
	}

	err := item.Apply()

	var manualStepRequiredError ManualStepRequiredError

	if !errors.As(err, &manualStepRequiredError) {
		t.Fatalf("Apply should return ManualStepRequiredError, but returned %v", err)
	}

	if manualStepRequiredError.Instruction != item.Instruction {
		t.Errorf("the instruction is %q", manualStepRequiredError.Instruction)
	}

	isDone = true

	assertStatus(t, item, StatusInPlace)
}
