package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sendyhalim/dotfiles/internal/displaylayout"
	"github.com/sendyhalim/dotfiles/internal/model"
	"github.com/sendyhalim/dotfiles/internal/system"
)

// settleDelay is how long the watcher waits after the last "monitors changed" message before
// it arranges the screens. Plugging one cable in makes GNOME send several messages within a
// moment, and the watcher should read the settled state once.
const settleDelay = 1500 * time.Millisecond

// laptopPrimaryListFileName is the file in the repository's linux/display-layout-watcher folder
// that lists the monitor models that leave the laptop screen primary.
const laptopPrimaryListFileName = "laptop-primary-monitors.json"

// runWatchDisplayLayoutCommand runs `watch-display-layout` and returns the exit code. Without
// --dry-run it only returns when the connection to the desktop closes, with a non-zero exit
// code, so the background service starts it again.
func runWatchDisplayLayoutCommand(commandArguments []string) int {
	flags := flag.NewFlagSet(commandWatchDisplayLayout, flag.ExitOnError)
	repositoryDirectory := flags.String(
		"repository", defaultRepositoryDirectory, "folder of the dotfiles repository",
	)
	isDryRun := flags.Bool(
		"dry-run", false, "print what would be applied now, change nothing, and end",
	)
	// ExitOnError makes Parse print the problem and end the program, so it never returns one.
	_ = flags.Parse(commandArguments)

	laptopPrimaryModels, err := readLaptopPrimaryModels(*repositoryDirectory)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Stopped:", err)

		return exitCodeWrongUsage
	}

	display, err := system.ConnectGnomeDisplay()

	if err != nil {
		fmt.Fprintln(os.Stderr, "Stopped:", err)

		return exitCodeProblemFound
	}

	defer display.Close()

	watchInput := watchDisplayLayoutInput{
		display:             display,
		laptopPrimaryModels: laptopPrimaryModels,
	}

	if *isDryRun {
		return runDisplayLayoutDryRun(watchInput)
	}

	return watchDisplayLayout(watchInput)
}

// readLaptopPrimaryModels reads the laptop-primary list from the dotfiles repository: the
// monitor models that leave the laptop screen primary.
func readLaptopPrimaryModels(repositoryDirectory string) ([]displaylayout.MonitorModel, error) {
	listFilePath := filepath.Join(
		repositoryDirectory, "linux", "display-layout-watcher", laptopPrimaryListFileName,
	)
	listText, err := os.ReadFile(listFilePath)

	if err != nil {
		return nil, fmt.Errorf("could not read the laptop-primary monitor list: %w", err)
	}

	laptopPrimaryModels, err := displaylayout.ParseLaptopPrimaryModels(listText)

	if err != nil {
		return nil, fmt.Errorf("%w (in %s)", err, listFilePath)
	}

	return laptopPrimaryModels, nil
}

// watchDisplayLayoutInput is what the dry run and the watcher both need.
type watchDisplayLayoutInput struct {
	display             *system.GnomeDisplay
	laptopPrimaryModels []displaylayout.MonitorModel
}

func runDisplayLayoutDryRun(input watchDisplayLayoutInput) int {
	result, err := displaylayout.ArrangeScreens(displaylayout.ArrangeInput{
		Display:             input.display,
		LaptopPrimaryModels: input.laptopPrimaryModels,
		IsDryRun:            true,
	})

	if err != nil {
		fmt.Fprintln(os.Stderr, "Stopped:", err)

		return exitCodeProblemFound
	}

	fmt.Println(describeArrangeResult(result))

	return exitCodeSuccess
}

func watchDisplayLayout(input watchDisplayLayoutInput) int {
	monitorsChanged, err := input.display.SubscribeMonitorsChanged()

	if err != nil {
		fmt.Fprintln(os.Stderr, "Stopped:", err)

		return exitCodeProblemFound
	}

	watcher := displaylayout.NewWatcher(displaylayout.NewWatcherInput{
		Display:             input.display,
		LaptopPrimaryModels: input.laptopPrimaryModels,
	})
	err = watcher.Run(displaylayout.RunInput{
		MonitorsChanged:  monitorsChanged,
		StartSettleTimer: startSettleTimer,
		OnArranged: func(result displaylayout.ArrangeResult) {
			fmt.Println(describeArrangeResult(result))
		},
		OnProblem: func(problem error) {
			fmt.Fprintln(os.Stderr, "Problem:", problem)
		},
	})

	// Run only returns with an error. A non-zero exit code makes the service manager start the
	// watcher again.
	fmt.Fprintln(os.Stderr, "Stopped:", err)

	return exitCodeProblemFound
}

// startSettleTimer returns a channel that gets one value after settleDelay.
func startSettleTimer() <-chan struct{} {
	// Room for one value, so the timer never waits for a reader that already moved on to a
	// newer timer.
	settled := make(chan struct{}, 1)

	time.AfterFunc(settleDelay, func() {
		settled <- struct{}{}
	})

	return settled
}

// describeArrangeResult returns the log line for one arranging. The lines go to the service's
// log, read with `journalctl --user -u display-layout-watcher`.
func describeArrangeResult(result displaylayout.ArrangeResult) string {
	switch result.Outcome {
	case displaylayout.ArrangeOutcomeLeftAlone:
		return "Left the layout alone: " + result.SkipReason + "."
	case displaylayout.ArrangeOutcomeAlreadyRight:
		return "The layout is already right: " + describeLayout(result.Layout) + "."
	case displaylayout.ArrangeOutcomeWouldApply:
		return "Would apply (GNOME accepts it): " + describeLayout(result.Layout) + "."
	default:
		return "Applied: " + describeLayout(result.Layout) + "."
	}
}

// describeLayout returns for example "DP-2 at (0, 0) primary, eDP-1 at (512, 1440)".
func describeLayout(layout model.DisplayLayout) string {
	descriptions := []string{}

	for _, wanted := range layout.LogicalMonitors {
		description := fmt.Sprintf("%s at (%d, %d)", wanted.Connector, wanted.X, wanted.Y)

		if wanted.IsPrimary {
			description += " primary"
		}

		descriptions = append(descriptions, description)
	}

	return strings.Join(descriptions, ", ")
}
