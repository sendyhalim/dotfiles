package setup

import (
	"errors"
	"strings"
	"testing"

	"github.com/sendyhalim/dotfiles/internal/model"
)

const (
	fakeLinkPath   = "/home/newjoiner/.zshrc"
	fakeTargetPath = "/repository/zsh/zshrc"
)

type linkFixture struct {
	fileSystem *fakeFileSystem
	item       LinkItem
}

// newLinkFixture makes a fake filesystem that holds only the link's target.
func newLinkFixture() linkFixture {
	fileSystem := newFakeFileSystem()
	fileSystem.addFile(fakeTargetPath)

	return linkFixture{
		fileSystem: fileSystem,
		item: LinkItem{
			LinkPath:   fakeLinkPath,
			TargetPath: fakeTargetPath,
			FileSystem: fileSystem,
		},
	}
}

func TestLinkItemIsMissingBeforeApplyAndInPlaceAfter(t *testing.T) {
	fixture := newLinkFixture()

	assertStatus(t, fixture.item, StatusMissing)
	assertApplySucceeds(t, fixture.item)
	assertStatus(t, fixture.item, StatusInPlace)
}

func TestLinkItemApplyTwiceKeepsTheLink(t *testing.T) {
	fixture := newLinkFixture()

	assertApplySucceeds(t, fixture.item)
	assertApplySucceeds(t, fixture.item)
	assertStatus(t, fixture.item, StatusInPlace)
}

func TestLinkItemReplacesALinkThatPointsSomewhereElse(t *testing.T) {
	fixture := newLinkFixture()
	otherTargetPath := "/somewhere/else/zshrc"
	fixture.fileSystem.addFile(otherTargetPath)
	fixture.fileSystem.addSymbolicLink(
		model.SymbolicLink{LinkPath: fakeLinkPath, TargetPath: otherTargetPath},
	)

	checkResult := assertStatus(t, fixture.item, StatusMissing)

	if !strings.Contains(checkResult.Detail, otherTargetPath) {
		t.Errorf("the detail %q should name the wrong target %s", checkResult.Detail, otherTargetPath)
	}

	assertApplySucceeds(t, fixture.item)
	assertStatus(t, fixture.item, StatusInPlace)

	// Replacing the link must not delete the file the old link pointed at.
	isOtherTargetPresent, _ := fixture.fileSystem.DoesPathExist(otherTargetPath)

	if !isOtherTargetPresent {
		t.Error("the file the old link pointed at was deleted")
	}
}

func TestLinkItemRefusesToReplaceARealFile(t *testing.T) {
	fixture := newLinkFixture()
	fixture.fileSystem.addFile(fakeLinkPath)

	// Blocked, not missing: an install must not even try, and the person has to move the file.
	checkResult := assertStatus(t, fixture.item, StatusBlocked)

	if !strings.Contains(checkResult.Detail, "a real file or folder is in the way") {
		t.Errorf("detail is %q", checkResult.Detail)
	}

	err := fixture.item.Apply()

	var realFileInTheWayError RealFileInTheWayError

	if !errors.As(err, &realFileInTheWayError) || realFileInTheWayError.Path != fakeLinkPath {
		t.Fatalf("Apply should return RealFileInTheWayError for %s, but returned %v", fakeLinkPath, err)
	}

	linkState, _ := fixture.fileSystem.DescribePath(fakeLinkPath)

	if linkState.Kind != model.PathKindFile {
		t.Errorf("the real file was replaced by a %s", linkState.Kind)
	}
}

func TestLinkItemRefusesToReplaceARealFolder(t *testing.T) {
	fixture := newLinkFixture()
	fixture.fileSystem.addDirectory(fakeLinkPath)

	assertStatus(t, fixture.item, StatusBlocked)

	err := fixture.item.Apply()

	var realFileInTheWayError RealFileInTheWayError

	if !errors.As(err, &realFileInTheWayError) {
		t.Fatalf("Apply should return RealFileInTheWayError, but returned %v", err)
	}
}

func TestLinkItemIsMissingWhenTheTargetDoesNotExist(t *testing.T) {
	fixture := newLinkFixture()
	fixture.item.TargetPath = "/repository/deleted-file"

	checkResult := assertStatus(t, fixture.item, StatusMissing)

	if !strings.Contains(checkResult.Detail, "does not exist") {
		t.Errorf("the detail %q should say the target does not exist", checkResult.Detail)
	}

	err := fixture.item.Apply()

	var targetMissingError TargetMissingError

	if !errors.As(err, &targetMissingError) {
		t.Fatalf("Apply should return TargetMissingError, but returned %v", err)
	}
}

func TestLinkItemIsMissingWhenItsTargetWasDeletedLater(t *testing.T) {
	fixture := newLinkFixture()
	assertApplySucceeds(t, fixture.item)

	delete(fixture.fileSystem.stateByPath, fakeTargetPath)

	assertStatus(t, fixture.item, StatusMissing)
}

func TestLinkItemKeepsAnExistingFolderWhenAskedTo(t *testing.T) {
	fixture := newLinkFixture()
	fixture.item.ShouldKeepExisting = true

	// Nothing is there yet, so it is still missing.
	assertStatus(t, fixture.item, StatusMissing)

	fixture.fileSystem.addDirectory(fakeLinkPath)

	// A real folder is there now. With ShouldKeepExisting that counts as in place.
	assertStatus(t, fixture.item, StatusInPlace)
}

func TestDirectoryItemCreatesTheFolder(t *testing.T) {
	item := DirectoryItem{Path: "/home/newjoiner/.vim", FileSystem: newFakeFileSystem()}

	assertStatus(t, item, StatusMissing)
	assertApplySucceeds(t, item)
	assertStatus(t, item, StatusInPlace)
}

func TestDirectoryItemAcceptsALinkToAFolder(t *testing.T) {
	fileSystem := newFakeFileSystem()
	fileSystem.addDirectory("/data/vim")
	fileSystem.addSymbolicLink(
		model.SymbolicLink{LinkPath: "/home/newjoiner/.vim", TargetPath: "/data/vim"},
	)
	item := DirectoryItem{Path: "/home/newjoiner/.vim", FileSystem: fileSystem}

	assertStatus(t, item, StatusInPlace)
}

func TestDirectoryItemIsBlockedWhenAFileIsInTheWay(t *testing.T) {
	fileSystem := newFakeFileSystem()
	fileSystem.addFile("/home/newjoiner/.vim")
	item := DirectoryItem{Path: "/home/newjoiner/.vim", FileSystem: fileSystem}

	checkResult := assertStatus(t, item, StatusBlocked)

	if !strings.Contains(checkResult.Detail, "a file with this name is in the way") {
		t.Errorf("detail is %q", checkResult.Detail)
	}
}
