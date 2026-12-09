package displaylayout

import (
	"github.com/sendyhalim/dotfiles/internal/model"
)

// Display is what this package needs from the desktop. internal/system implements it by
// talking to GNOME. The tests implement it with a fake that keeps the screens in memory.
type Display interface {
	ReadState() (model.DisplayState, error)
	// VerifyLayout asks the desktop whether it would accept the layout. It changes nothing.
	VerifyLayout(layout model.DisplayLayout) error
	// ApplyLayout changes the screens now, without saving the layout as the desktop's own
	// remembered layout for these monitors.
	ApplyLayout(layout model.DisplayLayout) error
}

// ArrangeOutcome is what one ArrangeScreens call did.
type ArrangeOutcome string

const (
	// ArrangeOutcomeLeftAlone means the watcher must not touch this set of screens.
	// ArrangeResult.SkipReason says why.
	ArrangeOutcomeLeftAlone ArrangeOutcome = "left alone"
	// ArrangeOutcomeAlreadyRight means the screens already sit where the watcher wants them.
	ArrangeOutcomeAlreadyRight ArrangeOutcome = "already right"
	// ArrangeOutcomeApplied means the layout was changed.
	ArrangeOutcomeApplied ArrangeOutcome = "applied"
	// ArrangeOutcomeWouldApply means a dry run: the desktop accepts the layout, and nothing
	// was changed.
	ArrangeOutcomeWouldApply ArrangeOutcome = "would apply"
)

// ArrangeResult describes one ArrangeScreens call, so the caller can log it.
type ArrangeResult struct {
	Outcome ArrangeOutcome
	// Layout is the wanted layout. It is empty for ArrangeOutcomeLeftAlone.
	Layout     model.DisplayLayout
	SkipReason string
}

// ArrangeInput is what ArrangeScreens needs.
type ArrangeInput struct {
	Display Display
	// LaptopPrimaryModels are the monitor models that leave the laptop screen primary.
	LaptopPrimaryModels []MonitorModel
	// IsDryRun only asks the desktop to check the layout, and changes nothing.
	IsDryRun bool
}

// ArrangeScreens applies the wanted layout to the monitors plugged in right now.
func ArrangeScreens(input ArrangeInput) (ArrangeResult, error) {
	state, err := input.Display.ReadState()

	if err != nil {
		return ArrangeResult{}, err
	}

	decision := BuildWantedLayout(BuildWantedLayoutInput{
		State:               state,
		LaptopPrimaryModels: input.LaptopPrimaryModels,
	})

	if !decision.HasLayout {
		return ArrangeResult{
			Outcome:    ArrangeOutcomeLeftAlone,
			SkipReason: decision.SkipReason,
		}, nil
	}

	if IsLayoutAlreadyApplied(state, decision.Layout) {
		return ArrangeResult{Outcome: ArrangeOutcomeAlreadyRight, Layout: decision.Layout}, nil
	}

	if input.IsDryRun {
		err = input.Display.VerifyLayout(decision.Layout)

		if err != nil {
			return ArrangeResult{}, err
		}

		return ArrangeResult{Outcome: ArrangeOutcomeWouldApply, Layout: decision.Layout}, nil
	}

	err = input.Display.ApplyLayout(decision.Layout)

	if err != nil {
		return ArrangeResult{}, err
	}

	return ArrangeResult{Outcome: ArrangeOutcomeApplied, Layout: decision.Layout}, nil
}

// ConnectionLostError means the desktop stopped sending "monitors changed" messages because the
// connection to it closed. The watcher cannot continue, and must be started again.
type ConnectionLostError struct{}

func (err ConnectionLostError) Error() string {
	return "the connection to the desktop's display service closed"
}

// Watcher arranges the screens each time a monitor is plugged in or a screen is switched on.
//
// The desktop sends a "monitors changed" message for a plug, but also when somebody (or this
// watcher) only moves a screen or changes which one is primary. The watcher acts only when a
// monitor was plugged or unplugged, or a screen was switched on or off (opening the laptop lid
// switches the laptop screen on). This keeps a layout set by hand in Settings > Displays until
// the next plug, and it stops the watcher from reacting to its own change forever.
//
// Plugging one cable in makes the desktop send several messages within a moment. So the
// watcher does not arrange right away: the caller starts a short "settle" timer after each
// message, and the watcher arranges once when that timer ends.
type Watcher struct {
	display             Display
	laptopPrimaryModels []MonitorModel
	// screensInUse is the ListScreensInUse text of the last state the watcher saw.
	screensInUse string
	// wasScreenPluggedOrSwitched is true from the moment a message showed a plug or a switch,
	// until the watcher arranged the screens for it.
	wasScreenPluggedOrSwitched bool
}

// NewWatcherInput is what NewWatcher needs.
type NewWatcherInput struct {
	Display Display
	// LaptopPrimaryModels are the monitor models that leave the laptop screen primary.
	LaptopPrimaryModels []MonitorModel
}

func NewWatcher(input NewWatcherInput) *Watcher {
	return &Watcher{display: input.Display, laptopPrimaryModels: input.LaptopPrimaryModels}
}

// arrangeScreens applies the wanted layout to the monitors plugged in right now.
func (watcher *Watcher) arrangeScreens() (ArrangeResult, error) {
	return ArrangeScreens(ArrangeInput{
		Display:             watcher.display,
		LaptopPrimaryModels: watcher.laptopPrimaryModels,
	})
}

// Start arranges the screens once, for a monitor that was already plugged in before the watcher
// started, and remembers which screens are in use.
func (watcher *Watcher) Start() (ArrangeResult, error) {
	result, err := watcher.arrangeScreens()

	if err != nil {
		return ArrangeResult{}, err
	}

	state, err := watcher.display.ReadState()

	if err != nil {
		return ArrangeResult{}, err
	}

	watcher.screensInUse = ListScreensInUse(state)

	return result, nil
}

// HandleMonitorsChanged must be called for every "monitors changed" message. It only takes
// note of what changed; HandleSettled does the arranging.
//
// It compares on every message, not only once the settle timer ends, because a monitor that
// drops out and comes back before the timer ends (waking from sleep does this) would look
// unchanged by then.
func (watcher *Watcher) HandleMonitorsChanged() error {
	state, err := watcher.display.ReadState()

	if err != nil {
		return err
	}

	screensInUse := ListScreensInUse(state)

	if screensInUse != watcher.screensInUse {
		watcher.screensInUse = screensInUse
		watcher.wasScreenPluggedOrSwitched = true
	}

	return nil
}

// HandleSettled must be called when no "monitors changed" message arrived for the length of the
// settle timer. It arranges the screens when a plug or a switch happened since the last time.
// HasArranged is false when there was nothing to do.
func (watcher *Watcher) HandleSettled() (SettledResult, error) {
	if !watcher.wasScreenPluggedOrSwitched {
		return SettledResult{}, nil
	}

	watcher.wasScreenPluggedOrSwitched = false
	result, err := watcher.arrangeScreens()

	if err != nil {
		return SettledResult{}, err
	}

	return SettledResult{HasArranged: true, ArrangeResult: result}, nil
}

// SettledResult is the answer of Watcher.HandleSettled.
type SettledResult struct {
	HasArranged   bool
	ArrangeResult ArrangeResult
}

// RunInput is what Watcher.Run needs.
type RunInput struct {
	// MonitorsChanged delivers one value per "monitors changed" message of the desktop. It is
	// closed when the connection to the desktop closes.
	MonitorsChanged <-chan struct{}
	// StartSettleTimer returns a channel that delivers one value after the settle time. It is
	// passed in so a test can end the wait itself instead of sleeping.
	StartSettleTimer func() <-chan struct{}
	// OnArranged is called after each arranging, so the caller can log what happened.
	OnArranged func(result ArrangeResult)
	// OnProblem is called for an error the watcher can continue past. Example: the desktop
	// refuses a layout because the monitors changed again while it was being built. That
	// change sends a new message, so the watcher tries again by itself.
	OnProblem func(err error)
}

// Run arranges the screens once, then waits for messages until the connection to the desktop
// closes. It then returns ConnectionLostError, so the program can end with an error and be
// started again.
func (watcher *Watcher) Run(input RunInput) error {
	firstResult, err := watcher.Start()

	if err != nil {
		return err
	}

	input.OnArranged(firstResult)

	// A nil channel never delivers a value, so "no timer is running" needs no extra flag.
	var settled <-chan struct{}

	for {
		select {
		case _, isConnected := <-input.MonitorsChanged:
			if !isConnected {
				return ConnectionLostError{}
			}

			watcher.noteMonitorsChanged(input)
			// Starting a new timer on every message restarts the wait.
			settled = input.StartSettleTimer()
		case <-settled:
			settled = nil
			watcher.arrangeAfterSettling(input)
		}
	}
}

func (watcher *Watcher) noteMonitorsChanged(input RunInput) {
	err := watcher.HandleMonitorsChanged()

	if err != nil {
		input.OnProblem(err)
	}
}

func (watcher *Watcher) arrangeAfterSettling(input RunInput) {
	settledResult, err := watcher.HandleSettled()

	if err != nil {
		input.OnProblem(err)

		return
	}

	if settledResult.HasArranged {
		input.OnArranged(settledResult.ArrangeResult)
	}
}
