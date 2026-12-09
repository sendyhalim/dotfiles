package setup

import (
	"slices"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// WindowShortcutItem keeps one key combination set for one window action of the desktop, for
// example "<Super><Control><Alt>Up" for "move the window to the monitor above". It exists so
// Linux uses the same keys as macOS, where macos/hammerspoon.lua sets them.
//
// It only adds its key combination. The combinations the action already has, such as the
// desktop's own default, keep working.
//
// It never takes keys away from another shortcut. When the keys are already used elsewhere, the
// item is blocked until the person frees them.
type WindowShortcutItem struct {
	// Action is the desktop's own name for what the keys do, for example "move-to-monitor-up".
	Action string
	// KeyCombination is written in the desktop's own notation, for example
	// "<Super><Control><Alt>Up".
	KeyCombination  string
	WindowShortcuts WindowShortcuts
}

func (item WindowShortcutItem) Name() string {
	return "window shortcut " + item.KeyCombination + " for " + item.Action
}

func (item WindowShortcutItem) Check() (CheckResult, error) {
	keyCombinations, err := item.WindowShortcuts.ReadKeyCombinations(item.Action)

	if err != nil {
		return CheckResult{}, err
	}

	if slices.Contains(keyCombinations, item.KeyCombination) {
		return resultInPlace(), nil
	}

	otherActions, err := item.listOtherActionsUsingTheKeys()

	if err != nil {
		return CheckResult{}, err
	}

	if len(otherActions) > 0 {
		keyCombinationTakenError := KeyCombinationTakenError{
			KeyCombination: item.KeyCombination,
			OtherActions:   otherActions,
		}

		return resultBlocked(keyCombinationTakenError.Error()), nil
	}

	return resultMissing("the keys are not set for this action yet"), nil
}

func (item WindowShortcutItem) listOtherActionsUsingTheKeys() ([]string, error) {
	return item.WindowShortcuts.ListOtherActionsUsing(
		model.KeyCombinationUse{KeyCombination: item.KeyCombination, Action: item.Action},
	)
}

func (item WindowShortcutItem) Apply() error {
	keyCombinations, err := item.WindowShortcuts.ReadKeyCombinations(item.Action)

	if err != nil {
		return err
	}

	// Adding the keys a second time would list them twice.
	if slices.Contains(keyCombinations, item.KeyCombination) {
		return nil
	}

	otherActions, err := item.listOtherActionsUsingTheKeys()

	if err != nil {
		return err
	}

	if len(otherActions) > 0 {
		return KeyCombinationTakenError{
			KeyCombination: item.KeyCombination,
			OtherActions:   otherActions,
		}
	}

	// A copy, so the list the data layer returned is not changed.
	wantedKeyCombinations := slices.Clone(keyCombinations)
	wantedKeyCombinations = append(wantedKeyCombinations, item.KeyCombination)

	return item.WindowShortcuts.WriteKeyCombinations(
		model.WindowShortcutKeys{Action: item.Action, KeyCombinations: wantedKeyCombinations},
	)
}
