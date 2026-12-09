package system

import (
	"fmt"
	"strings"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// gnomeWindowShortcutsSchema is the group of GNOME settings that holds the keyboard shortcuts of
// the window actions, such as "move-to-monitor-up". Settings > Keyboard changes the same group.
const gnomeWindowShortcutsSchema = "org.gnome.desktop.wm.keybindings"

// gsettingsEmptyListTypeNote is what `gsettings get` prints in front of an empty list, as in
// "@as []". It says the empty list is a list of texts.
const gsettingsEmptyListTypeNote = "@as "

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
