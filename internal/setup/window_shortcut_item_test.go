package setup

import (
	"strings"
	"testing"
)

const (
	testWindowAction   = "move-to-monitor-up"
	testKeyCombination = "<Super><Control><Alt>Left"
	// gnomeDefaultKeyCombination is what GNOME sets for the action by itself.
	gnomeDefaultKeyCombination = "<Super><Shift>Up"
)

type windowShortcutFixture struct {
	windowShortcuts *fakeWindowShortcuts
	item            WindowShortcutItem
}

// newWindowShortcutFixture starts with the action having only the given key combinations.
func newWindowShortcutFixture(keyCombinations []string) windowShortcutFixture {
	windowShortcuts := &fakeWindowShortcuts{
		keyCombinationsByAction: map[string][]string{testWindowAction: keyCombinations},
	}

	return windowShortcutFixture{
		windowShortcuts: windowShortcuts,
		item: WindowShortcutItem{
			Action:          testWindowAction,
			KeyCombination:  testKeyCombination,
			WindowShortcuts: windowShortcuts,
		},
	}
}

func (fixture windowShortcutFixture) listKeyCombinations() string {
	return strings.Join(fixture.windowShortcuts.keyCombinationsByAction[testWindowAction], ",")
}

func TestWindowShortcutItemAddsTheKeysAndKeepsTheExistingOnes(t *testing.T) {
	fixture := newWindowShortcutFixture([]string{gnomeDefaultKeyCombination})

	assertStatus(t, fixture.item, StatusMissing)
	assertApplySucceeds(t, fixture.item)
	assertStatus(t, fixture.item, StatusInPlace)

	if fixture.listKeyCombinations() != "<Super><Shift>Up,<Super><Control><Alt>Left" {
		t.Errorf("the key combinations are %q", fixture.listKeyCombinations())
	}
}

func TestWindowShortcutItemAddsTheKeysToAnActionWithoutAnyKeys(t *testing.T) {
	fixture := newWindowShortcutFixture([]string{})

	assertStatus(t, fixture.item, StatusMissing)
	assertApplySucceeds(t, fixture.item)
	assertStatus(t, fixture.item, StatusInPlace)

	if fixture.listKeyCombinations() != testKeyCombination {
		t.Errorf("the key combinations are %q", fixture.listKeyCombinations())
	}
}

func TestWindowShortcutItemIsInPlaceWhenTheKeysAreAlreadySet(t *testing.T) {
	fixture := newWindowShortcutFixture([]string{gnomeDefaultKeyCombination, testKeyCombination})

	assertStatus(t, fixture.item, StatusInPlace)
}

func TestWindowShortcutItemDoesNotAddTheKeysTwice(t *testing.T) {
	fixture := newWindowShortcutFixture([]string{gnomeDefaultKeyCombination})

	assertApplySucceeds(t, fixture.item)
	assertApplySucceeds(t, fixture.item)

	if fixture.listKeyCombinations() != "<Super><Shift>Up,<Super><Control><Alt>Left" {
		t.Errorf("the key combinations are %q", fixture.listKeyCombinations())
	}

	if fixture.windowShortcuts.writeCount != 1 {
		t.Errorf("the keys were written %d times, wanted 1", fixture.windowShortcuts.writeCount)
	}
}

// Apply must hand the data layer a new list. Changing the list it was given would change the
// data layer's own value behind its back.
func TestWindowShortcutItemDoesNotChangeTheListItRead(t *testing.T) {
	existingKeyCombinations := make([]string, 1, 2)
	existingKeyCombinations[0] = gnomeDefaultKeyCombination
	fixture := newWindowShortcutFixture(existingKeyCombinations)

	assertApplySucceeds(t, fixture.item)

	// The list has room for a second text. Appending to it directly would write there.
	roomAfterTheList := existingKeyCombinations[:2][1]

	if roomAfterTheList != "" {
		t.Errorf("the list that was read now also holds %q", roomAfterTheList)
	}
}
