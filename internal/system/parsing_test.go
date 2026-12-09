package system

import (
	"strings"
	"testing"
)

// These tests cover only the functions that read text another program printed. They start no
// program. The text in each test is what the real program prints on Ubuntu 26.04 or macOS.

func TestListPackagesNotInstalled(t *testing.T) {
	// dpkg-query prints no line at all for a package it has never heard of ("ripgrep" here).
	dpkgQueryOutput := "git installed\ncurl installed\nicdiff config-files\n"
	wantedPackages := []string{"git", "ripgrep", "icdiff", "curl"}

	missingPackages := listPackagesNotInstalled(wantedPackages, dpkgQueryOutput)

	// "icdiff" was removed but left config files behind, so it counts as missing too.
	if strings.Join(missingPackages, ",") != "ripgrep,icdiff" {
		t.Errorf("missing packages are %v, wanted [ripgrep icdiff]", missingPackages)
	}
}

func TestListPackagesNotInstalledWithEverythingInstalled(t *testing.T) {
	missingPackages := listPackagesNotInstalled([]string{"git"}, "git installed\n")

	if len(missingPackages) != 0 {
		t.Errorf("missing packages are %v, wanted none", missingPackages)
	}
}

func TestListPackagesNotInstalledWithEmptyOutput(t *testing.T) {
	missingPackages := listPackagesNotInstalled([]string{"git", "curl"}, "")

	if strings.Join(missingPackages, ",") != "git,curl" {
		t.Errorf("missing packages are %v, wanted [git curl]", missingPackages)
	}
}

func TestFindLoginShellInPasswdLine(t *testing.T) {
	loginShellPath, isFound := findLoginShellInPasswdLine(
		"newjoiner:x:1001:1001:New Joiner:/home/newjoiner:/usr/bin/zsh\n",
	)

	if !isFound || loginShellPath != "/usr/bin/zsh" {
		t.Errorf("login shell is %q (found: %v), wanted /usr/bin/zsh", loginShellPath, isFound)
	}
}

func TestFindLoginShellInPasswdLineWithTooFewFields(t *testing.T) {
	_, isFound := findLoginShellInPasswdLine("newjoiner:x:1001\n")

	if isFound {
		t.Error("a line with three fields has no login shell")
	}

	_, isFound = findLoginShellInPasswdLine("")

	if isFound {
		t.Error("an empty line has no login shell")
	}
}

func TestFindLoginShellInDsclLine(t *testing.T) {
	loginShellPath, isFound := findLoginShellInDsclLine("UserShell: /bin/zsh\n")

	if !isFound || loginShellPath != "/bin/zsh" {
		t.Errorf("login shell is %q (found: %v), wanted /bin/zsh", loginShellPath, isFound)
	}
}

func TestFindLoginShellInDsclLineWithAnotherLine(t *testing.T) {
	_, isFound := findLoginShellInDsclLine("No such key: UserShell\n")

	if isFound {
		t.Error("a line that does not start with UserShell: has no login shell")
	}
}

func TestParseGsettingsTextListReadsEveryText(t *testing.T) {
	texts, isTextList := parseGsettingsTextList(
		"['<Super><Shift>Up', '<Super><Control><Alt>Left']\n",
	)

	if !isTextList || strings.Join(texts, ",") != "<Super><Shift>Up,<Super><Control><Alt>Left" {
		t.Errorf("texts are %v (a text list: %v)", texts, isTextList)
	}
}

func TestParseGsettingsTextListReadsOneText(t *testing.T) {
	texts, isTextList := parseGsettingsTextList("['<Super><Shift>Up']\n")

	if !isTextList || strings.Join(texts, ",") != "<Super><Shift>Up" {
		t.Errorf("texts are %v (a text list: %v)", texts, isTextList)
	}
}

// gsettings prints the type in front of an empty list, because "[]" alone does not say what
// the list holds.
func TestParseGsettingsTextListReadsAnEmptyList(t *testing.T) {
	texts, isTextList := parseGsettingsTextList("@as []\n")

	if !isTextList || len(texts) != 0 {
		t.Errorf("texts are %v (a text list: %v), wanted an empty list", texts, isTextList)
	}
}

func TestParseGsettingsTextListRejectsTextThatIsNotAList(t *testing.T) {
	_, isTextList := parseGsettingsTextList("true\n")

	if isTextList {
		t.Error("\"true\" is not a list of texts")
	}
}

func TestFormatGsettingsTextListWritesWhatParseReads(t *testing.T) {
	listText := formatGsettingsTextList([]string{"<Super><Shift>Up", "<Super><Control><Alt>Left"})

	if listText != "['<Super><Shift>Up', '<Super><Control><Alt>Left']" {
		t.Errorf("the list text is %q", listText)
	}
}

func TestFormatGsettingsTextListWritesAnEmptyList(t *testing.T) {
	if formatGsettingsTextList([]string{}) != "[]" {
		t.Errorf("the list text is %q", formatGsettingsTextList([]string{}))
	}
}
