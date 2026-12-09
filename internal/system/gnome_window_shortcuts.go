package system

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// gnomeWindowShortcutsSchema is the group of GNOME settings that holds the keyboard shortcuts of
// the window actions, such as "move-to-monitor-up". Settings > Keyboard changes the same group.
const gnomeWindowShortcutsSchema = "org.gnome.desktop.wm.keybindings"

// gsettingsEmptyListTypeNote is what `gsettings get` prints in front of an empty list, as in
// "@as []". It says the empty list is a list of texts.
const gsettingsEmptyListTypeNote = "@as "

// The settings below hold the shortcuts a person adds by hand in Settings > Keyboard > Custom
// Shortcuts. gnomeCustomShortcutListKey lists one settings path per custom shortcut, and each
// path holds that shortcut's "name" and "binding" (its key combination).
const (
	gnomeMediaKeysSchema       = "org.gnome.settings-daemon.plugins.media-keys"
	gnomeCustomShortcutListKey = "custom-keybindings"
	gnomeCustomShortcutSchema  = "org.gnome.settings-daemon.plugins.media-keys.custom-keybinding"
)

// settingLinePartCount is how many parts a line of `gsettings list-recursively` has:
// "<schema> <key> <value>".
const settingLinePartCount = 3

// canonicalModifierBySpelling maps every spelling GNOME accepts for a modifier key, in lower
// case, to one spelling. GNOME reads "<Primary>", "<Ctrl>" and "<Ctl>" as Control, "<Shft>" as
// Shift and "<Mod1>" as Alt. The list follows GNOME's own reader of key combinations
// (accelerator_parse in mutter's src/core/meta-accel-parse.c).
var canonicalModifierBySpelling = map[string]string{
	"control": "control",
	"ctrl":    "control",
	"ctl":     "control",
	"primary": "control",
	"shift":   "shift",
	"shft":    "shift",
	"alt":     "alt",
	"mod1":    "alt",
	"super":   "super",
	"meta":    "meta",
	"hyper":   "hyper",
	"mod2":    "mod2",
	"mod3":    "mod3",
	"mod4":    "mod4",
	"mod5":    "mod5",
}

// GnomeWindowShortcuts reads and changes GNOME's window shortcuts with the gsettings program.
type GnomeWindowShortcuts struct{}

// ReadKeyCombinations returns every key combination that triggers the action, for example
// ["<Super><Shift>Up"] for "move-to-monitor-up".
func (windowShortcuts GnomeWindowShortcuts) ReadKeyCombinations(action string) ([]string, error) {
	gsettingsCommand := command{
		program:   "gsettings",
		arguments: []string{"get", gnomeWindowShortcutsSchema, action},
	}
	output, err := capture(gsettingsCommand)

	if err != nil {
		return nil, err
	}

	// gsettings ends with a non-zero exit code when GNOME has no action with this name.
	if output.exitCode != 0 {
		return nil, fmt.Errorf("`%s` failed with exit code %d", gsettingsCommand, output.exitCode)
	}

	keyCombinations, isTextList := parseGsettingsTextList(output.stdout)

	if !isTextList {
		return nil, fmt.Errorf(
			"`%s` printed %q, which is not a list of texts", gsettingsCommand, output.stdout,
		)
	}

	return keyCombinations, nil
}

// WriteKeyCombinations replaces the action's key combinations with the given list.
func (windowShortcuts GnomeWindowShortcuts) WriteKeyCombinations(
	shortcutKeys model.WindowShortcutKeys,
) error {
	return runInTerminal(
		command{
			program: "gsettings",
			arguments: []string{
				"set",
				gnomeWindowShortcutsSchema,
				shortcutKeys.Action,
				formatGsettingsTextList(shortcutKeys.KeyCombinations),
			},
		},
	)
}

// parseGsettingsTextList reads a list of texts the way `gsettings get` prints it, for example
// "['<Super><Shift>Up', '<Super>k']" or "@as []" for an empty list. It returns false when the
// text is not such a list.
//
// It splits at every comma. That is safe for key combinations: GNOME writes a key by its name
// ("comma", "apostrophe"), so a key combination never holds a comma or a quote itself.
func parseGsettingsTextList(gsettingsOutput string) ([]string, bool) {
	listText := strings.TrimPrefix(strings.TrimSpace(gsettingsOutput), gsettingsEmptyListTypeNote)
	isBracketed := strings.HasPrefix(listText, "[") && strings.HasSuffix(listText, "]")

	if !isBracketed {
		return nil, false
	}

	innerText := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(listText, "["), "]"))
	texts := []string{}

	if innerText == "" {
		return texts, true
	}

	for _, quotedText := range strings.Split(innerText, ",") {
		texts = append(texts, strings.Trim(strings.TrimSpace(quotedText), "'"))
	}

	return texts, true
}

// formatGsettingsTextList writes a list of texts the way `gsettings set` reads it, for example
// "['<Super><Shift>Up', '<Super>k']".
func formatGsettingsTextList(texts []string) string {
	quotedTexts := []string{}

	for _, text := range texts {
		quotedTexts = append(quotedTexts, "'"+text+"'")
	}

	return "[" + strings.Join(quotedTexts, ", ") + "]"
}

// ListOtherActionsUsing returns the names of the other GNOME shortcuts that the key combination
// already triggers: the settings that hold it, and the custom shortcuts a person added by hand.
// The window action that asks is left out.
//
// It reads the settings of every program GNOME knows the settings of. A program that keeps its
// shortcuts somewhere else is not seen.
func (windowShortcuts GnomeWindowShortcuts) ListOtherActionsUsing(
	keyCombinationUse model.KeyCombinationUse,
) ([]string, error) {
	// Prints every GNOME setting, one per line, as "<schema> <key> <value>".
	listCommand := command{program: "gsettings", arguments: []string{"list-recursively"}}
	output, err := capture(listCommand)

	if err != nil {
		return nil, err
	}

	if output.exitCode != 0 {
		return nil, fmt.Errorf("`%s` failed with exit code %d", listCommand, output.exitCode)
	}

	settingNames := listSettingsUsingKeyCombination(listSettingsUsingKeyCombinationInput{
		settingsText:      output.stdout,
		keyCombination:    keyCombinationUse.KeyCombination,
		exceptSettingName: gnomeWindowShortcutsSchema + " " + keyCombinationUse.Action,
	})
	customShortcutNames, err := listCustomShortcutsUsing(keyCombinationUse.KeyCombination)

	if err != nil {
		return nil, err
	}

	return append(settingNames, customShortcutNames...), nil
}

type listSettingsUsingKeyCombinationInput struct {
	// settingsText is what `gsettings list-recursively` printed.
	settingsText   string
	keyCombination string
	// exceptSettingName is the one setting to leave out, as "<schema> <key>".
	exceptSettingName string
}

// listSettingsUsingKeyCombination returns the settings whose value holds the key combination,
// each as "<schema> <key>", for example "org.gnome.desktop.wm.keybindings move-to-monitor-up".
func listSettingsUsingKeyCombination(input listSettingsUsingKeyCombinationInput) []string {
	wantedKeyCombination := normalizeKeyCombination(input.keyCombination)
	settingNames := []string{}

	for _, line := range strings.Split(input.settingsText, "\n") {
		// The value is the third part and may hold spaces itself, so the line is cut at the
		// first two spaces only.
		parts := strings.SplitN(line, " ", settingLinePartCount)

		if len(parts) != settingLinePartCount {
			continue
		}

		settingName := parts[0] + " " + parts[1]
		keyCombinations := listNormalizedKeyCombinations(parts[2])
		isUsingTheKeys := slices.Contains(keyCombinations, wantedKeyCombination)

		if isUsingTheKeys && settingName != input.exceptSettingName {
			settingNames = append(settingNames, settingName)
		}
	}

	return settingNames
}

// listNormalizedKeyCombinations reads the value of one setting and returns the key combinations
// in it, each written the normalizeKeyCombination way.
func listNormalizedKeyCombinations(settingValue string) []string {
	texts, isTextList := parseGsettingsTextList(settingValue)

	// Some programs save a shortcut as one text instead of a list, for example
	// '<ctrl><shift>w'. Every other value (true, 5, a dictionary) is read as one text too. That
	// is harmless: such a value never equals a key combination.
	if !isTextList {
		texts = []string{trimGsettingsText(settingValue)}
	}

	keyCombinations := []string{}

	for _, text := range texts {
		keyCombinations = append(keyCombinations, normalizeKeyCombination(text))
	}

	return keyCombinations
}

// normalizeKeyCombination rewrites a key combination so that two spellings of the same keys
// become the same text. Example: "<Primary><Super><Alt>Left" and "<super><alt><ctrl>left" both
// become "alt+control+super+left".
//
// GNOME ignores upper and lower case, the order of the modifier keys, and a "<...>" part it
// does not know. The key itself always comes last.
func normalizeKeyCombination(keyCombination string) string {
	remainingText := strings.ToLower(strings.TrimSpace(keyCombination))
	modifiers := []string{}

	for strings.HasPrefix(remainingText, "<") {
		modifierEnd := strings.Index(remainingText, ">")

		// A "<" that is never closed is not a modifier key. What is left is taken as the key.
		if modifierEnd == -1 {
			break
		}

		modifier, isKnownModifier := canonicalModifierBySpelling[remainingText[1:modifierEnd]]

		if isKnownModifier && !slices.Contains(modifiers, modifier) {
			modifiers = append(modifiers, modifier)
		}

		remainingText = remainingText[modifierEnd+1:]
	}

	sort.Strings(modifiers)

	return strings.Join(append(modifiers, remainingText), "+")
}

// listCustomShortcutsUsing returns the custom shortcuts (added by hand in Settings > Keyboard)
// that use the key combination, each as `custom shortcut "<its name>"`.
func listCustomShortcutsUsing(keyCombination string) ([]string, error) {
	output, err := capture(
		command{
			program:   "gsettings",
			arguments: []string{"get", gnomeMediaKeysSchema, gnomeCustomShortcutListKey},
		},
	)

	if err != nil {
		return nil, err
	}

	customShortcutPaths, isTextList := parseGsettingsTextList(output.stdout)

	// A GNOME without this setting has no custom shortcuts.
	if output.exitCode != 0 || !isTextList {
		return []string{}, nil
	}

	wantedKeyCombination := normalizeKeyCombination(keyCombination)
	customShortcutNames := []string{}

	for _, customShortcutPath := range customShortcutPaths {
		customShortcut, err := readCustomShortcut(customShortcutPath)

		if err != nil {
			return nil, err
		}

		if normalizeKeyCombination(customShortcut.keyCombination) == wantedKeyCombination {
			customShortcutNames = append(
				customShortcutNames, `custom shortcut "`+customShortcut.name+`"`,
			)
		}
	}

	return customShortcutNames, nil
}

// customShortcut is one shortcut a person added by hand in Settings > Keyboard.
type customShortcut struct {
	name           string
	keyCombination string
}

// readCustomShortcut reads the custom shortcut kept at one settings path, for example
// "/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/custom0/".
func readCustomShortcut(customShortcutPath string) (customShortcut, error) {
	schemaWithPath := gnomeCustomShortcutSchema + ":" + customShortcutPath
	nameOutput, err := capture(
		command{program: "gsettings", arguments: []string{"get", schemaWithPath, "name"}},
	)

	if err != nil {
		return customShortcut{}, err
	}

	keyCombinationOutput, err := capture(
		command{program: "gsettings", arguments: []string{"get", schemaWithPath, "binding"}},
	)

	if err != nil {
		return customShortcut{}, err
	}

	// A path that no longer holds a shortcut prints nothing. It then has an empty name and no
	// keys, so it never matches.
	return customShortcut{
		name:           trimGsettingsText(nameOutput.stdout),
		keyCombination: trimGsettingsText(keyCombinationOutput.stdout),
	}, nil
}

// trimGsettingsText removes the quotes `gsettings get` prints around one text. gsettings uses
// single quotes, and double quotes for a text that holds a single quote itself.
func trimGsettingsText(gsettingsOutput string) string {
	return strings.Trim(strings.TrimSpace(gsettingsOutput), `'"`)
}
