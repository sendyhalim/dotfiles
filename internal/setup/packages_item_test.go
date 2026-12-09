package setup

import (
	"errors"
	"strings"
	"testing"
)

type packagesFixture struct {
	packageManager *fakePackageManager
	warnings       *[]string
	item           PackagesItem
}

// newPackagesFixture makes an item that wants git, ripgrep and git-delta, on a machine where
// only git is installed.
func newPackagesFixture() packagesFixture {
	packageManager := &fakePackageManager{isInstalledByPackage: map[string]bool{"git": true}}
	warnings := &[]string{}

	return packagesFixture{
		packageManager: packageManager,
		warnings:       warnings,
		item: PackagesItem{
			Label:          "apt packages",
			Packages:       []string{"git", "ripgrep", "git-delta"},
			PackageManager: packageManager,
			Warn: func(message string) {
				*warnings = append(*warnings, message)
			},
		},
	}
}

func TestPackagesItemIsInPlaceWhenEveryPackageIsInstalled(t *testing.T) {
	fixture := newPackagesFixture()
	fixture.packageManager.isInstalledByPackage["ripgrep"] = true
	fixture.packageManager.isInstalledByPackage["git-delta"] = true

	assertStatus(t, fixture.item, StatusInPlace)
}

func TestPackagesItemNamesTheMissingPackages(t *testing.T) {
	fixture := newPackagesFixture()

	checkResult := assertStatus(t, fixture.item, StatusMissing)

	if checkResult.Detail != "not installed: ripgrep, git-delta" {
		t.Errorf("detail is %q", checkResult.Detail)
	}
}

func TestPackagesItemInstallsTheMissingPackages(t *testing.T) {
	fixture := newPackagesFixture()

	assertApplySucceeds(t, fixture.item)
	assertStatus(t, fixture.item, StatusInPlace)

	if len(*fixture.warnings) != 0 {
		t.Errorf("no warning was expected, but got %v", *fixture.warnings)
	}
}

// This is the bug the old install.sh had on 2026-12-07: one package source answered
// "404 Not Found", `apt-get update` ended with an error, and because of `&&` the install was
// never tried. The four missing packages stayed missing on every run.
func TestPackagesItemStillInstallsWhenTheRefreshFails(t *testing.T) {
	fixture := newPackagesFixture()
	fixture.packageManager.refreshError = errors.New("one package source answered 404")

	assertApplySucceeds(t, fixture.item)
	assertStatus(t, fixture.item, StatusInPlace)

	if len(*fixture.warnings) != 1 {
		t.Fatalf("one warning was expected, but got %v", *fixture.warnings)
	}

	warning := (*fixture.warnings)[0]
	hasReason := strings.Contains(warning, "one package source answered 404")
	saysItContinues := strings.Contains(warning, "Trying to install the packages anyway")

	if !hasReason || !saysItContinues {
		t.Errorf("the warning is %q", warning)
	}
}

func TestPackagesItemReportsAFailedInstall(t *testing.T) {
	fixture := newPackagesFixture()
	fixture.packageManager.installError = errors.New("no network")

	err := fixture.item.Apply()

	if err == nil || err.Error() != "no network" {
		t.Fatalf("Apply should return the error of the failed install, but returned %v", err)
	}

	assertStatus(t, fixture.item, StatusMissing)
}
