package displaylayout

import (
	"strings"
	"testing"

	"github.com/sendyhalim/dotfiles/internal/model"
)

func assertPlacements(t *testing.T, decision LayoutDecision, wanted map[string]placement) {
	t.Helper()

	if !decision.HasLayout {
		t.Fatalf("a layout was expected, but the layout was left alone: %s", decision.SkipReason)
	}

	actual := summarizeLayout(decision.Layout)

	if len(actual) != len(wanted) {
		t.Fatalf("the layout is %+v, wanted %+v", actual, wanted)
	}

	for connector, wantedPlacement := range wanted {
		if actual[connector] != wantedPlacement {
			t.Fatalf("the layout is %+v, wanted %+v", actual, wanted)
		}
	}
}

func assertLeftAlone(t *testing.T, decision LayoutDecision, wantedReasonPart string) {
	t.Helper()

	if decision.HasLayout {
		t.Fatalf("the layout should be left alone, but got %+v", summarizeLayout(decision.Layout))
	}

	if !strings.Contains(decision.SkipReason, wantedReasonPart) {
		t.Errorf("the reason is %q, wanted it to contain %q", decision.SkipReason, wantedReasonPart)
	}
}

func TestHomeMonitorGoesAboveAndBecomesPrimary(t *testing.T) {
	decision := buildWantedLayoutFor(buildDefaultGnomeState(buildHomeMonitor()))

	// The laptop screen is 1920 / 1.25 = 1536 wide on the desktop. Centred under a 2560 wide
	// monitor it starts at (2560 - 1536) / 2 = 512.
	assertPlacements(t, decision, map[string]placement{
		"DP-2":  {x: 0, y: 0, isPrimary: true},
		"eDP-1": {x: 512, y: 1440, isPrimary: false},
	})
}

func TestWorkMonitorGoesAboveAndBecomesPrimary(t *testing.T) {
	decision := buildWantedLayoutFor(buildDefaultGnomeState(buildWorkMonitor("6305910048438")))

	assertPlacements(t, decision, map[string]placement{
		"HDMI-1": {x: 0, y: 0, isPrimary: true},
		"eDP-1":  {x: 512, y: 1440, isPrimary: false},
	})
}

func TestAnotherUnitOfTheSameModelGetsTheSameLayout(t *testing.T) {
	secondDesk := buildWantedLayoutFor(buildDefaultGnomeState(buildWorkMonitor("6305910071758")))

	assertPlacements(t, secondDesk, map[string]placement{
		"HDMI-1": {x: 0, y: 0, isPrimary: true},
		"eDP-1":  {x: 512, y: 1440, isPrimary: false},
	})
}

func TestMonitorOnTheLaptopPrimaryListGoesAboveAndLaptopStaysPrimary(t *testing.T) {
	decision := BuildWantedLayout(BuildWantedLayoutInput{
		State:               buildDefaultGnomeState(buildWorkMonitor("6305910048438")),
		LaptopPrimaryModels: workMonitorModels,
	})

	assertPlacements(t, decision, map[string]placement{
		"HDMI-1": {x: 0, y: 0, isPrimary: false},
		"eDP-1":  {x: 512, y: 1440, isPrimary: true},
	})
}

func TestAnotherUnitOfAModelOnTheLaptopPrimaryListMatchesToo(t *testing.T) {
	secondDesk := BuildWantedLayout(BuildWantedLayoutInput{
		State:               buildDefaultGnomeState(buildWorkMonitor("6305910071758")),
		LaptopPrimaryModels: workMonitorModels,
	})

	assertPlacements(t, secondDesk, map[string]placement{
		"HDMI-1": {x: 0, y: 0, isPrimary: false},
		"eDP-1":  {x: 512, y: 1440, isPrimary: true},
	})
}

func TestMonitorNotOnTheLaptopPrimaryListStillBecomesPrimary(t *testing.T) {
	decision := BuildWantedLayout(BuildWantedLayoutInput{
		State:               buildDefaultGnomeState(buildHomeMonitor()),
		LaptopPrimaryModels: workMonitorModels,
	})

	assertPlacements(t, decision, map[string]placement{
		"DP-2":  {x: 0, y: 0, isPrimary: true},
		"eDP-1": {x: 512, y: 1440, isPrimary: false},
	})
}

// The same vendor with another product is another model, so it is not on the list.
func TestSameVendorWithAnotherProductIsNotOnTheLaptopPrimaryList(t *testing.T) {
	otherProduct := buildMonitor(monitorInput{
		connector: "HDMI-1", vendor: "XMI", product: "Mi Curved", serial: "C3",
		width: 2560, height: 1440,
	})
	decision := BuildWantedLayout(BuildWantedLayoutInput{
		State:               buildDefaultGnomeState(otherProduct),
		LaptopPrimaryModels: workMonitorModels,
	})

	assertPlacements(t, decision, map[string]placement{
		"HDMI-1": {x: 0, y: 0, isPrimary: true},
		"eDP-1":  {x: 512, y: 1440, isPrimary: false},
	})
}

func TestScaleRotationAndResolutionAreKept(t *testing.T) {
	decision := buildWantedLayoutFor(buildDefaultGnomeState(buildHomeMonitor()))
	wantedLaptop := decision.Layout.LogicalMonitors[1]

	if wantedLaptop.Connector != "eDP-1" {
		t.Fatalf("the second logical monitor should be eDP-1, but is %q", wantedLaptop.Connector)
	}

	if wantedLaptop.Scale != 1.25 || wantedLaptop.Transform != 0 {
		t.Errorf("scale is %v and transform is %d", wantedLaptop.Scale, wantedLaptop.Transform)
	}

	if wantedLaptop.ModeID != "1920x1200@60" {
		t.Errorf("the mode is %q", wantedLaptop.ModeID)
	}
}

func TestLayoutQuotesTheSerialAndLayoutModeOfItsState(t *testing.T) {
	state := buildDefaultGnomeState(buildHomeMonitor())
	state.Serial = 42

	layout := buildWantedLayoutFor(state).Layout

	if layout.StateSerial != 42 || layout.LayoutMode != model.LayoutModeLogical {
		t.Errorf("serial is %d and layout mode is %q", layout.StateSerial, layout.LayoutMode)
	}
}

func TestLaptopScreenWiderThanTheMonitorStartsAtZero(t *testing.T) {
	smallMonitor := buildMonitor(monitorInput{
		connector: "DP-2", vendor: "AOC", product: "Q24P2W1G5", serial: "A1",
		width: 1280, height: 720,
	})
	state := buildState(
		[]model.Monitor{buildLaptopScreen(), smallMonitor},
		[]model.LogicalMonitor{
			buildLogicalMonitor(logicalMonitorInput{connector: "eDP-1", x: 0, y: 0, isPrimary: true}),
			buildLogicalMonitor(logicalMonitorInput{connector: "DP-2", x: 1920, y: 0}),
		},
	)

	// The laptop screen is 1920 wide here (scale 1), the monitor 1280. The monitor is centred
	// above: (1920 - 1280) / 2 = 320.
	assertPlacements(t, buildWantedLayoutFor(state), map[string]placement{
		"DP-2":  {x: 320, y: 0, isPrimary: true},
		"eDP-1": {x: 0, y: 720, isPrimary: false},
	})
}

func TestPhysicalLayoutModeIgnoresTheScale(t *testing.T) {
	state := buildDefaultGnomeState(buildHomeMonitor())
	state.LayoutMode = model.LayoutModePhysical

	// In physical mode the laptop screen counts as its full 1920 pixels:
	// (2560 - 1920) / 2 = 320.
	assertPlacements(t, buildWantedLayoutFor(state), map[string]placement{
		"DP-2":  {x: 0, y: 0, isPrimary: true},
		"eDP-1": {x: 320, y: 1440, isPrimary: false},
	})
}

func TestRotatedMonitorSwapsWidthAndHeight(t *testing.T) {
	rotatedMonitor := buildLogicalMonitor(logicalMonitorInput{connector: "DP-2", x: 1920, y: 0})
	rotatedMonitor.Transform = 1
	rotatedMonitor.IsQuarterTurned = true
	state := buildState(
		[]model.Monitor{buildLaptopScreen(), buildHomeMonitor()},
		[]model.LogicalMonitor{
			buildLogicalMonitor(logicalMonitorInput{connector: "eDP-1", x: 0, y: 0, isPrimary: true}),
			rotatedMonitor,
		},
	)

	// Rotated, the 2560x1440 monitor is 1440 wide and 2560 tall. The 1920 wide laptop screen is
	// the wider one, so the monitor is centred above it: (1920 - 1440) / 2 = 240.
	assertPlacements(t, buildWantedLayoutFor(state), map[string]placement{
		"DP-2":  {x: 240, y: 0, isPrimary: true},
		"eDP-1": {x: 0, y: 2560, isPrimary: false},
	})
}

func TestMonitorNeverSeenBeforeGoesAboveAndBecomesPrimary(t *testing.T) {
	neverSeenMonitor := buildMonitor(monitorInput{
		connector: "HDMI-1", vendor: "POL", product: "POLYTRON", serial: "0x00000001",
		width: 3840, height: 2160,
	})

	decision := buildWantedLayoutFor(buildDefaultGnomeState(neverSeenMonitor))

	// The laptop screen is 1536 wide on the desktop. Centred under a 3840 wide monitor it
	// starts at (3840 - 1536) / 2 = 1152.
	assertPlacements(t, decision, map[string]placement{
		"HDMI-1": {x: 0, y: 0, isPrimary: true},
		"eDP-1":  {x: 1152, y: 2160, isPrimary: false},
	})
}

func TestClosedLidIsLeftAlone(t *testing.T) {
	assertLeftAlone(t, buildWantedLayoutFor(buildLidClosedState()), "switched off")
}

func TestMirroredScreensAreLeftAlone(t *testing.T) {
	mirrored := buildLogicalMonitor(
		logicalMonitorInput{connector: "eDP-1", x: 0, y: 0, isPrimary: true},
	)
	mirrored.Connectors = []string{"eDP-1", "DP-2"}
	state := buildState(
		[]model.Monitor{buildLaptopScreen(), buildHomeMonitor()},
		[]model.LogicalMonitor{mirrored},
	)

	assertLeftAlone(t, buildWantedLayoutFor(state), "mirror each other")
}

func TestLaptopScreenAloneIsLeftAlone(t *testing.T) {
	decision := buildWantedLayoutFor(buildLaptopOnlyState())

	assertLeftAlone(t, decision, "not one laptop screen plus one external monitor")
}

func TestTwoExternalMonitorsAreLeftAlone(t *testing.T) {
	secondMonitor := buildMonitor(monitorInput{
		connector: "DP-3", vendor: "AOC", product: "Q24P2W1G5", serial: "B2",
		width: 2560, height: 1440,
	})
	state := buildState(
		[]model.Monitor{buildLaptopScreen(), buildHomeMonitor(), secondMonitor},
		[]model.LogicalMonitor{
			buildLogicalMonitor(logicalMonitorInput{connector: "eDP-1", x: 0, y: 0, isPrimary: true}),
			buildLogicalMonitor(logicalMonitorInput{connector: "DP-2", x: 1920, y: 0}),
			buildLogicalMonitor(logicalMonitorInput{connector: "DP-3", x: 4480, y: 0}),
		},
	)

	assertLeftAlone(t, buildWantedLayoutFor(state), "not one laptop screen plus one external monitor")
}

// buildArrangedHomeState is the home layout once it is applied.
func buildArrangedHomeState() model.DisplayState {
	return buildState(
		[]model.Monitor{buildLaptopScreen(), buildHomeMonitor()},
		[]model.LogicalMonitor{
			buildLogicalMonitor(logicalMonitorInput{connector: "DP-2", x: 0, y: 0, isPrimary: true}),
			buildLogicalMonitor(logicalMonitorInput{connector: "eDP-1", x: 512, y: 1440, scale: 1.25}),
		},
	)
}

func TestDefaultGnomeLayoutIsNotTheWantedOne(t *testing.T) {
	state := buildDefaultGnomeState(buildHomeMonitor())

	if IsLayoutAlreadyApplied(state, buildWantedLayoutFor(state).Layout) {
		t.Error("GNOME's default layout should not count as the wanted layout")
	}
}

func TestWantedLayoutIsRecognizedOnceItIsApplied(t *testing.T) {
	state := buildArrangedHomeState()

	if !IsLayoutAlreadyApplied(state, buildWantedLayoutFor(state).Layout) {
		t.Error("the applied layout should count as the wanted layout")
	}
}

func TestRightPositionWithTheWrongPrimaryIsNotApplied(t *testing.T) {
	state := buildState(
		[]model.Monitor{buildLaptopScreen(), buildHomeMonitor()},
		[]model.LogicalMonitor{
			buildLogicalMonitor(logicalMonitorInput{connector: "DP-2", x: 0, y: 0}),
			buildLogicalMonitor(logicalMonitorInput{
				connector: "eDP-1", x: 512, y: 1440, scale: 1.25, isPrimary: true,
			}),
		},
	)

	if IsLayoutAlreadyApplied(state, buildWantedLayoutFor(state).Layout) {
		t.Error("the right positions with the wrong primary screen are not the wanted layout")
	}
}

func TestMovingAScreenDoesNotChangeTheScreensInUse(t *testing.T) {
	defaultState := buildDefaultGnomeState(buildHomeMonitor())

	if ListScreensInUse(defaultState) != ListScreensInUse(buildArrangedHomeState()) {
		t.Error("moving a screen should not change the screens in use")
	}
}

func TestOrderOfTheMonitorsDoesNotChangeTheScreensInUse(t *testing.T) {
	state := buildArrangedHomeState()
	reversedState := buildArrangedHomeState()
	reversedState.Monitors = []model.Monitor{state.Monitors[1], state.Monitors[0]}

	if ListScreensInUse(state) != ListScreensInUse(reversedState) {
		t.Error("the order GNOME lists the monitors in should not matter")
	}
}

func TestUnpluggingTheMonitorChangesTheScreensInUse(t *testing.T) {
	pluggedState := buildDefaultGnomeState(buildHomeMonitor())

	if ListScreensInUse(pluggedState) == ListScreensInUse(buildLaptopOnlyState()) {
		t.Error("unplugging the monitor should change the screens in use")
	}
}

func TestAnotherUnitOfTheSameModelChangesTheScreensInUse(t *testing.T) {
	firstDesk := buildDefaultGnomeState(buildWorkMonitor("6305910048438"))
	secondDesk := buildDefaultGnomeState(buildWorkMonitor("6305910071758"))

	if ListScreensInUse(firstDesk) == ListScreensInUse(secondDesk) {
		t.Error("another unit of the same model should change the screens in use")
	}
}

func TestOpeningTheLidChangesTheScreensInUse(t *testing.T) {
	lidOpenState := buildDefaultGnomeState(buildHomeMonitor())

	if ListScreensInUse(buildLidClosedState()) == ListScreensInUse(lidOpenState) {
		t.Error("opening the lid should change the screens in use")
	}
}
