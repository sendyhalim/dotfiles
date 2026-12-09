package displaylayout

import (
	"errors"
	"testing"
)

func newTestWatcher(display *fakeDisplay) *Watcher {
	return NewWatcher(NewWatcherInput{Display: display})
}

func startTestWatcher(t *testing.T, display *fakeDisplay) (*Watcher, ArrangeResult) {
	t.Helper()

	watcher := newTestWatcher(display)
	result, err := watcher.Start()

	if err != nil {
		t.Fatalf("Start returned an error: %v", err)
	}

	return watcher, result
}

// sendMonitorsChanged plays one "monitors changed" message from the desktop.
func sendMonitorsChanged(t *testing.T, watcher *Watcher) {
	t.Helper()

	err := watcher.HandleMonitorsChanged()

	if err != nil {
		t.Fatalf("HandleMonitorsChanged returned an error: %v", err)
	}
}

// letSettle plays the end of the settle timer.
func letSettle(t *testing.T, watcher *Watcher) SettledResult {
	t.Helper()

	settledResult, err := watcher.HandleSettled()

	if err != nil {
		t.Fatalf("HandleSettled returned an error: %v", err)
	}

	return settledResult
}

func assertHomeLayoutIsApplied(t *testing.T, display *fakeDisplay) {
	t.Helper()

	layout := buildWantedLayoutFor(display.state).Layout

	if !IsLayoutAlreadyApplied(display.state, layout) {
		t.Errorf("the home layout is not applied; the screens are %+v", display.state.LogicalMonitors)
	}
}

func TestArrangeScreensDryRunOnlyAsksTheDesktopToCheck(t *testing.T) {
	display := &fakeDisplay{state: buildDefaultGnomeState(buildHomeMonitor())}

	result, err := ArrangeScreens(ArrangeInput{Display: display, IsDryRun: true})

	if err != nil || result.Outcome != ArrangeOutcomeWouldApply {
		t.Fatalf("outcome is %q, error %v", result.Outcome, err)
	}

	if display.appliedLayoutCount != 0 || display.verifiedLayoutCount != 1 {
		t.Errorf(
			"applied %d times and verified %d times; wanted 0 and 1",
			display.appliedLayoutCount, display.verifiedLayoutCount,
		)
	}
}

func TestStartArrangesAMonitorThatWasAlreadyPluggedIn(t *testing.T) {
	display := &fakeDisplay{state: buildDefaultGnomeState(buildHomeMonitor())}

	_, result := startTestWatcher(t, display)

	if result.Outcome != ArrangeOutcomeApplied {
		t.Errorf("outcome is %q", result.Outcome)
	}

	assertHomeLayoutIsApplied(t, display)
}

func TestStartLeavesTheLaptopAloneWhenNoMonitorIsPluggedIn(t *testing.T) {
	display := &fakeDisplay{state: buildLaptopOnlyState()}

	_, result := startTestWatcher(t, display)

	if result.Outcome != ArrangeOutcomeLeftAlone || display.appliedLayoutCount != 0 {
		t.Errorf("outcome is %q, applied %d times", result.Outcome, display.appliedLayoutCount)
	}
}

func TestPluggingAMonitorInAppliesTheLayoutOnce(t *testing.T) {
	display := &fakeDisplay{state: buildLaptopOnlyState()}
	watcher, _ := startTestWatcher(t, display)

	display.state = buildDefaultGnomeState(buildHomeMonitor())
	// One plug makes the desktop send several messages within a moment.
	sendMonitorsChanged(t, watcher)
	sendMonitorsChanged(t, watcher)
	sendMonitorsChanged(t, watcher)
	settledResult := letSettle(t, watcher)

	if !settledResult.HasArranged || settledResult.ArrangeResult.Outcome != ArrangeOutcomeApplied {
		t.Fatalf("settled result is %+v", settledResult)
	}

	if display.appliedLayoutCount != 1 {
		t.Errorf("the layout was applied %d times, wanted 1", display.appliedLayoutCount)
	}

	assertHomeLayoutIsApplied(t, display)
}

// Applying a layout makes the desktop send "monitors changed" too. The watcher must not answer
// its own change with another change, or it would never stop.
func TestWatcherDoesNotReactToItsOwnChange(t *testing.T) {
	display := &fakeDisplay{state: buildLaptopOnlyState()}
	watcher, _ := startTestWatcher(t, display)
	display.state = buildDefaultGnomeState(buildHomeMonitor())
	sendMonitorsChanged(t, watcher)
	letSettle(t, watcher)

	// The message caused by the watcher's own ApplyLayout.
	sendMonitorsChanged(t, watcher)
	settledResult := letSettle(t, watcher)

	if settledResult.HasArranged || display.appliedLayoutCount != 1 {
		t.Errorf(
			"arranged again: %v; the layout was applied %d times, wanted 1",
			settledResult.HasArranged, display.appliedLayoutCount,
		)
	}
}

func TestSettlingWithoutAnyMessageDoesNothing(t *testing.T) {
	display := &fakeDisplay{state: buildDefaultGnomeState(buildHomeMonitor())}
	watcher, _ := startTestWatcher(t, display)

	settledResult := letSettle(t, watcher)

	if settledResult.HasArranged || display.appliedLayoutCount != 1 {
		t.Errorf("arranged: %v, applied %d times", settledResult.HasArranged, display.appliedLayoutCount)
	}
}

// A person who moves the screens by hand in Settings > Displays keeps that layout until the
// next plug.
func TestLayoutChangedByHandIsKept(t *testing.T) {
	display := &fakeDisplay{state: buildDefaultGnomeState(buildHomeMonitor())}
	watcher, _ := startTestWatcher(t, display)

	handMadeState := buildDefaultGnomeState(buildHomeMonitor())
	handMadeState.Serial = display.state.Serial + 1
	display.state = handMadeState
	sendMonitorsChanged(t, watcher)
	settledResult := letSettle(t, watcher)

	if settledResult.HasArranged {
		t.Error("the watcher arranged the screens again after a change made by hand")
	}

	firstLogicalMonitor := display.state.LogicalMonitors[0]
	isLaptopStillPrimary := firstLogicalMonitor.Connectors[0] == "eDP-1" &&
		firstLogicalMonitor.IsPrimary

	if !isLaptopStillPrimary {
		t.Errorf("the hand-made layout was changed: %+v", display.state.LogicalMonitors)
	}
}

// Waking from sleep can make a monitor drop out and come back before the settle timer ends.
// By the time the timer ends the same monitor is there again, but the desktop has put it back
// in its default place, so the layout must be applied again.
func TestMonitorThatDropsOutAndReturnsBeforeSettlingIsArrangedAgain(t *testing.T) {
	display := &fakeDisplay{state: buildDefaultGnomeState(buildHomeMonitor())}
	watcher, _ := startTestWatcher(t, display)

	display.state = buildLaptopOnlyState()
	sendMonitorsChanged(t, watcher)
	display.state = buildDefaultGnomeState(buildHomeMonitor())
	sendMonitorsChanged(t, watcher)
	settledResult := letSettle(t, watcher)

	if !settledResult.HasArranged || settledResult.ArrangeResult.Outcome != ArrangeOutcomeApplied {
		t.Fatalf("settled result is %+v", settledResult)
	}

	assertHomeLayoutIsApplied(t, display)
}

func TestMonitorThatReturnsAlreadyArrangedIsReportedAsAlreadyRight(t *testing.T) {
	display := &fakeDisplay{state: buildArrangedHomeState()}
	watcher, _ := startTestWatcher(t, display)

	display.state = buildLaptopOnlyState()
	sendMonitorsChanged(t, watcher)
	// The desktop remembered the layout for this exact monitor and restored it by itself.
	display.state = buildArrangedHomeState()
	sendMonitorsChanged(t, watcher)
	settledResult := letSettle(t, watcher)

	if settledResult.ArrangeResult.Outcome != ArrangeOutcomeAlreadyRight {
		t.Errorf("outcome is %q", settledResult.ArrangeResult.Outcome)
	}

	if display.appliedLayoutCount != 0 {
		t.Errorf("the layout was applied %d times, wanted 0", display.appliedLayoutCount)
	}
}

func TestUnpluggingTheMonitorLeavesTheLaptopAlone(t *testing.T) {
	display := &fakeDisplay{state: buildArrangedHomeState()}
	watcher, _ := startTestWatcher(t, display)

	display.state = buildLaptopOnlyState()
	sendMonitorsChanged(t, watcher)
	settledResult := letSettle(t, watcher)

	if settledResult.ArrangeResult.Outcome != ArrangeOutcomeLeftAlone {
		t.Errorf("outcome is %q", settledResult.ArrangeResult.Outcome)
	}
}

func TestOpeningTheLidArrangesTheScreens(t *testing.T) {
	display := &fakeDisplay{state: buildLidClosedState()}
	watcher, firstResult := startTestWatcher(t, display)

	if firstResult.Outcome != ArrangeOutcomeLeftAlone {
		t.Fatalf("with the lid closed the outcome is %q", firstResult.Outcome)
	}

	// Opening the lid: the desktop switches the laptop screen on, in its default place.
	display.state = buildDefaultGnomeState(buildHomeMonitor())
	sendMonitorsChanged(t, watcher)
	settledResult := letSettle(t, watcher)

	if settledResult.ArrangeResult.Outcome != ArrangeOutcomeApplied {
		t.Errorf("outcome is %q", settledResult.ArrangeResult.Outcome)
	}

	assertHomeLayoutIsApplied(t, display)
}

func TestAnotherDeskAtWorkGetsTheSameLayout(t *testing.T) {
	display := &fakeDisplay{state: buildLaptopOnlyState()}
	watcher, _ := startTestWatcher(t, display)

	// A unit of the Mi Monitor the laptop has never been plugged into.
	display.state = buildDefaultGnomeState(buildWorkMonitor("6305910099999"))
	sendMonitorsChanged(t, watcher)
	settledResult := letSettle(t, watcher)

	wanted := map[string]placement{
		"HDMI-1": {x: 0, y: 0, isPrimary: true},
		"eDP-1":  {x: 512, y: 1440, isPrimary: false},
	}
	actual := summarizeLayout(settledResult.ArrangeResult.Layout)

	if actual["HDMI-1"] != wanted["HDMI-1"] || actual["eDP-1"] != wanted["eDP-1"] {
		t.Errorf("the layout is %+v, wanted %+v", actual, wanted)
	}

	if display.appliedLayoutCount != 1 {
		t.Errorf("the layout was applied %d times, wanted 1", display.appliedLayoutCount)
	}
}

func TestWatcherKeepsTheLaptopPrimaryForAModelOnTheLaptopPrimaryList(t *testing.T) {
	display := &fakeDisplay{state: buildLaptopOnlyState()}
	watcher := NewWatcher(NewWatcherInput{
		Display:             display,
		LaptopPrimaryModels: workMonitorModels,
	})
	_, err := watcher.Start()

	if err != nil {
		t.Fatalf("Start returned an error: %v", err)
	}

	display.state = buildDefaultGnomeState(buildWorkMonitor("6305910099999"))
	sendMonitorsChanged(t, watcher)
	settledResult := letSettle(t, watcher)

	wanted := map[string]placement{
		"HDMI-1": {x: 0, y: 0, isPrimary: false},
		"eDP-1":  {x: 512, y: 1440, isPrimary: true},
	}
	actual := summarizeLayout(settledResult.ArrangeResult.Layout)

	if actual["HDMI-1"] != wanted["HDMI-1"] || actual["eDP-1"] != wanted["eDP-1"] {
		t.Errorf("the layout is %+v, wanted %+v", actual, wanted)
	}

	if display.appliedLayoutCount != 1 {
		t.Errorf("the layout was applied %d times, wanted 1", display.appliedLayoutCount)
	}
}

func TestRefusedLayoutIsReportedAndTheNextPlugStillWorks(t *testing.T) {
	display := &fakeDisplay{state: buildLaptopOnlyState()}
	watcher, _ := startTestWatcher(t, display)

	display.state = buildDefaultGnomeState(buildHomeMonitor())
	display.applyError = errors.New("the monitors changed again")
	sendMonitorsChanged(t, watcher)
	_, err := watcher.HandleSettled()

	if err == nil || err.Error() != "the monitors changed again" {
		t.Fatalf("HandleSettled should return the desktop's refusal, but returned %v", err)
	}

	// Unplug and plug again; this time the desktop accepts the layout.
	display.applyError = nil
	display.state = buildLaptopOnlyState()
	sendMonitorsChanged(t, watcher)
	letSettle(t, watcher)
	display.state = buildDefaultGnomeState(buildHomeMonitor())
	sendMonitorsChanged(t, watcher)
	settledResult := letSettle(t, watcher)

	if settledResult.ArrangeResult.Outcome != ArrangeOutcomeApplied {
		t.Errorf("outcome is %q", settledResult.ArrangeResult.Outcome)
	}
}

func TestHandleMonitorsChangedReturnsAReadError(t *testing.T) {
	display := &fakeDisplay{state: buildLaptopOnlyState()}
	watcher, _ := startTestWatcher(t, display)
	display.readError = errors.New("the desktop did not answer")

	err := watcher.HandleMonitorsChanged()

	if err == nil || err.Error() != "the desktop did not answer" {
		t.Errorf("the read error should be returned, but got %v", err)
	}
}

func TestStartReturnsAReadError(t *testing.T) {
	display := &fakeDisplay{readError: errors.New("the desktop did not answer")}

	_, err := newTestWatcher(display).Start()

	if err == nil {
		t.Error("Start should return the read error")
	}
}

// runFixture drives Watcher.Run from a test. The test owns both channels, so it decides when a
// message arrives and when the settle timer ends, and nothing ever sleeps.
type runFixture struct {
	monitorsChanged chan struct{}
	settled         chan struct{}
	arranged        chan ArrangeResult
	problems        chan error
	finished        chan error
}

func startRun(display *fakeDisplay) runFixture {
	fixture := runFixture{
		monitorsChanged: make(chan struct{}),
		settled:         make(chan struct{}),
		arranged:        make(chan ArrangeResult),
		problems:        make(chan error),
		finished:        make(chan error),
	}
	watcher := newTestWatcher(display)

	go func() {
		fixture.finished <- watcher.Run(RunInput{
			MonitorsChanged: fixture.monitorsChanged,
			StartSettleTimer: func() <-chan struct{} {
				return fixture.settled
			},
			OnArranged: func(result ArrangeResult) {
				fixture.arranged <- result
			},
			OnProblem: func(err error) {
				fixture.problems <- err
			},
		})
	}()

	return fixture
}

func TestRunArrangesOnAPlugAndEndsWhenTheConnectionCloses(t *testing.T) {
	display := &fakeDisplay{state: buildLaptopOnlyState()}
	fixture := startRun(display)

	firstResult := <-fixture.arranged

	if firstResult.Outcome != ArrangeOutcomeLeftAlone {
		t.Fatalf("the first outcome is %q", firstResult.Outcome)
	}

	// Run is now waiting for a message, so the test may change the screens.
	display.state = buildDefaultGnomeState(buildHomeMonitor())
	fixture.monitorsChanged <- struct{}{}
	fixture.settled <- struct{}{}
	secondResult := <-fixture.arranged

	if secondResult.Outcome != ArrangeOutcomeApplied {
		t.Errorf("the outcome after the plug is %q", secondResult.Outcome)
	}

	close(fixture.monitorsChanged)
	err := <-fixture.finished

	var connectionLostError ConnectionLostError

	if !errors.As(err, &connectionLostError) {
		t.Errorf("Run should end with ConnectionLostError, but ended with %v", err)
	}

	assertHomeLayoutIsApplied(t, display)
}

func TestRunReportsARefusedLayoutAndKeepsRunning(t *testing.T) {
	display := &fakeDisplay{state: buildLaptopOnlyState()}
	fixture := startRun(display)
	<-fixture.arranged

	display.state = buildDefaultGnomeState(buildHomeMonitor())
	display.applyError = errors.New("the monitors changed again")
	fixture.monitorsChanged <- struct{}{}
	fixture.settled <- struct{}{}
	problem := <-fixture.problems

	if problem.Error() != "the monitors changed again" {
		t.Errorf("the problem is %v", problem)
	}

	// Run is still alive: it takes another message, and only ends when the connection closes.
	fixture.monitorsChanged <- struct{}{}
	close(fixture.monitorsChanged)
	<-fixture.finished
}

func TestRunEndsWithTheErrorWhenTheFirstReadFails(t *testing.T) {
	display := &fakeDisplay{readError: errors.New("the desktop did not answer")}
	fixture := startRun(display)

	err := <-fixture.finished

	if err == nil || err.Error() != "the desktop did not answer" {
		t.Errorf("Run should end with the read error, but ended with %v", err)
	}
}
