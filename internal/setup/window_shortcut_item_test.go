package setup

import (
	"errors"
	"strings"
	"testing"
)

const (
	testWindowAction   = "move-to-monitor-up"
	testKeyCombination = "<Super><Control><Alt>Up"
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

	if fixture.listKeyCombinations() != "<Super><Shift>Up,<Super><Control><Alt>Up" {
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

	if fixture.listKeyCombinations() != "<Super><Shift>Up,<Super><Control><Alt>Up" {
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

// otherActionUsingTheKeys is how the data layer names another shortcut that uses the keys.
const otherActionUsingTheKeys = "org.gnome.desktop.wm.keybindings switch-to-workspace-left"

func newWindowShortcutFixtureWithTheKeysTaken() windowShortcutFixture {
	fixture := newWindowShortcutFixture([]string{gnomeDefaultKeyCombination})
	fixture.windowShortcuts.otherActionsByKeyCombination = map[string][]string{
		testKeyCombination: {otherActionUsingTheKeys},
	}

	return fixture
}

func TestWindowShortcutItemIsBlockedWhenAnotherShortcutUsesTheKeys(t *testing.T) {
	fixture := newWindowShortcutFixtureWithTheKeysTaken()

	checkResult := assertStatus(t, fixture.item, StatusBlocked)

	// The detail must name the other shortcut, so the person knows where to free the keys.
	if !strings.Contains(checkResult.Detail, otherActionUsingTheKeys) {
		t.Errorf("detail is %q, wanted it to name %q", checkResult.Detail, otherActionUsingTheKeys)
	}
}

func TestWindowShortcutItemRefusesToTakeTheKeysFromAnotherShortcut(t *testing.T) {
	fixture := newWindowShortcutFixtureWithTheKeysTaken()

	err := fixture.item.Apply()

	var keyCombinationTakenError KeyCombinationTakenError

	if !errors.As(err, &keyCombinationTakenError) {
		t.Fatalf("Apply should return KeyCombinationTakenError, but returned %v", err)
	}

	if keyCombinationTakenError.KeyCombination != testKeyCombination {
		t.Errorf("the error names the keys %q", keyCombinationTakenError.KeyCombination)
	}

	if strings.Join(keyCombinationTakenError.OtherActions, ",") != otherActionUsingTheKeys {
		t.Errorf("the error names the shortcuts %v", keyCombinationTakenError.OtherActions)
	}

	if fixture.windowShortcuts.writeCount != 0 {
		t.Errorf("the keys were written %d times, wanted 0", fixture.windowShortcuts.writeCount)
	}
}

// Keys the item's own action already has are in place, whatever else uses them. The item only
// guards the moment it adds keys.
func TestWindowShortcutItemInPlaceIsNotBlockedByAnotherShortcut(t *testing.T) {
	fixture := newWindowShortcutFixtureWithTheKeysTaken()
	fixture.windowShortcuts.keyCombinationsByAction[testWindowAction] = []string{
		gnomeDefaultKeyCombination, testKeyCombination,
	}

	assertStatus(t, fixture.item, StatusInPlace)
}

func TestInstallLeavesAWindowShortcutAloneWhenTheKeysAreTaken(t *testing.T) {
	fixture := newWindowShortcutFixtureWithTheKeysTaken()

	report := installQuietly([]Item{fixture.item})

	assertOutcomes(t, report, []Outcome{OutcomeBlocked})

	if fixture.listKeyCombinations() != gnomeDefaultKeyCombination {
		t.Errorf("the key combinations are %q", fixture.listKeyCombinations())
	}
}
