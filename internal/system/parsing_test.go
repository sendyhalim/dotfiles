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

func TestNormalizeKeyCombinationMakesEverySpellingOfTheSameKeysEqual(t *testing.T) {
	wantedKeyCombination := normalizeKeyCombination("<Super><Control><Alt>Left")
	// GNOME reads each of these as the same keys.
	sameKeyCombinations := []string{
		"<Control><Super><Alt>Left",
		"<Primary><Super><Alt>Left",
		"<super><ctrl><alt>left",
		"<Super><Ctl><Mod1>Left",
		"<Super><Control><Alt><Unknown>Left",
		"  <Super><Control><Alt>Left\n",
	}

	for _, sameKeyCombination := range sameKeyCombinations {
		normalizedKeyCombination := normalizeKeyCombination(sameKeyCombination)

		if normalizedKeyCombination != wantedKeyCombination {
			t.Errorf(
				"%q became %q, wanted %q",
				sameKeyCombination, normalizedKeyCombination, wantedKeyCombination,
			)
		}
	}
}

func TestNormalizeKeyCombinationKeepsDifferentKeysDifferent(t *testing.T) {
	wantedKeyCombination := normalizeKeyCombination("<Super><Control><Alt>Left")
	differentKeyCombinations := []string{
		"<Super><Control><Alt>Right",
		"<Super><Shift><Alt>Left",
		"<Control><Alt>Left",
		"<Super><Control><Alt><Shift>Left",
		"Left",
		"",
	}

	for _, differentKeyCombination := range differentKeyCombinations {
		if normalizeKeyCombination(differentKeyCombination) == wantedKeyCombination {
			t.Errorf("%q should not equal <Super><Control><Alt>Left", differentKeyCombination)
		}
	}
}

// realGnomeSettingsText holds lines `gsettings list-recursively` prints on Ubuntu 26.04: text
// lists, one text, a true/false value, an empty list and a dictionary with spaces.
const realGnomeSettingsText = `org.gnome.desktop.wm.keybindings move-to-monitor-up ['<Super><Shift>Up']
org.gnome.desktop.wm.keybindings switch-to-workspace-left ['<Super>Page_Up', '<Super><Alt>Left', '<Control><Alt>Left']
org.gnome.desktop.wm.keybindings move-to-workspace-left ['<Super><Shift><Alt>Left', '<Control><Shift><Alt>Left']
org.gnome.mutter edge-tiling false
org.gnome.mutter.keybindings toggle-tiled-left @as []
org.gnome.Ptyxis.Shortcuts close-tab '<ctrl><shift>w'
org.gnome.settings-daemon.plugins.media-keys custom-keybindings ['/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/custom0/']
org.gnome.shell.extensions.tiling-assistant overridden-settings {'org.gnome.mutter.edge-tiling': <@mb nothing>, 'org.gnome.mutter.keybindings.toggle-tiled-left': <@mb nothing>}
`

func listRealGnomeSettingsUsing(keyCombination string) string {
	settingNames := listSettingsUsingKeyCombination(listSettingsUsingKeyCombinationInput{
		settingsText:      realGnomeSettingsText,
		keyCombination:    keyCombination,
		exceptSettingName: "org.gnome.desktop.wm.keybindings move-to-monitor-up",
	})

	return strings.Join(settingNames, ",")
}

func TestListSettingsUsingKeyCombinationFindsNothingForFreeKeys(t *testing.T) {
	settingNames := listRealGnomeSettingsUsing("<Super><Control><Alt>Left")

	if settingNames != "" {
		t.Errorf("settings using the keys are %q, wanted none", settingNames)
	}
}

func TestListSettingsUsingKeyCombinationFindsTheKeysInsideAList(t *testing.T) {
	// The setting spells it "<Control><Alt>Left"; this is the same keys in another spelling.
	settingNames := listRealGnomeSettingsUsing("<alt><ctrl>left")

	if settingNames != "org.gnome.desktop.wm.keybindings switch-to-workspace-left" {
		t.Errorf("settings using the keys are %q", settingNames)
	}
}

func TestListSettingsUsingKeyCombinationFindsAShortcutSavedAsOneText(t *testing.T) {
	settingNames := listRealGnomeSettingsUsing("<Control><Shift>w")

	if settingNames != "org.gnome.Ptyxis.Shortcuts close-tab" {
		t.Errorf("settings using the keys are %q", settingNames)
	}
}

func TestListSettingsUsingKeyCombinationLeavesOutTheSettingThatAsks(t *testing.T) {
	settingNames := listRealGnomeSettingsUsing("<Super><Shift>Up")

	if settingNames != "" {
		t.Errorf("settings using the keys are %q, wanted none", settingNames)
	}
}

func TestTrimGsettingsTextRemovesTheQuotes(t *testing.T) {
	if trimGsettingsText("'Classic Area Screenshot'\n") != "Classic Area Screenshot" {
		t.Errorf("the text is %q", trimGsettingsText("'Classic Area Screenshot'\n"))
	}
}
