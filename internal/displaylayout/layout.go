// Package displaylayout is the service layer of the display layout watcher. It decides where
// the screens of a laptop should sit when an external monitor is plugged in: the external
// monitor goes above the laptop screen, and the external monitor is the primary screen (the one
// with the top bar and the dock). The one exception is a monitor model on the laptop-primary
// list (see laptop_primary_monitors.go): with such a monitor the laptop screen stays primary.
//
// Why it exists: GNOME (the Ubuntu desktop) saves a layout per exact monitor, that is the same
// port, brand, model and serial number. A different unit of the same model, for example the
// monitor on another desk at work, starts from GNOME's default layout again. The watcher gives
// every external monitor the same layout.
//
// This package never talks to the desktop itself. It works on the plain values of
// internal/model and reaches the desktop through the Display interface in watcher.go.
package displaylayout

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// LayoutDecision is the answer of BuildWantedLayout: either a layout to apply, or the reason
// the current layout must be left alone.
type LayoutDecision struct {
	// HasLayout is false when the layout must be left alone. SkipReason then says why.
	HasLayout  bool
	Layout     model.DisplayLayout
	SkipReason string
}

func leaveLayoutAlone(reason string) LayoutDecision {
	return LayoutDecision{SkipReason: reason}
}

// BuildWantedLayoutInput is what BuildWantedLayout needs.
type BuildWantedLayoutInput struct {
	State model.DisplayState
	// LaptopPrimaryModels are the monitor models that leave the laptop screen primary. For
	// every other model the external monitor becomes primary.
	LaptopPrimaryModels []MonitorModel
}

// BuildWantedLayout returns the wanted layout: the external monitor on top and primary, and the
// laptop screen centred under it. For a monitor model on the laptop-primary list the positions
// are the same, but the laptop screen is primary. Scale, rotation and resolution are copied
// from the current layout, so only the positions and the primary screen change.
func BuildWantedLayout(input BuildWantedLayoutInput) LayoutDecision {
	state := input.State
	laptopScreens := []model.Monitor{}
	externalMonitors := []model.Monitor{}

	for _, monitor := range state.Monitors {
		if monitor.IsBuiltin {
			laptopScreens = append(laptopScreens, monitor)
		} else {
			externalMonitors = append(externalMonitors, monitor)
		}
	}

	if len(laptopScreens) != 1 || len(externalMonitors) != 1 {
		return leaveLayoutAlone("this is not one laptop screen plus one external monitor")
	}

	laptopScreen := laptopScreens[0]
	externalMonitor := externalMonitors[0]
	isLaptopPrimary := isLaptopPrimaryModel(input.LaptopPrimaryModels, externalMonitor)
	laptopLogical, hasLaptopLogical := findLogicalMonitor(state, laptopScreen.Connector)
	externalLogical, hasExternalLogical := findLogicalMonitor(state, externalMonitor.Connector)

	// With the lid closed the desktop switches the laptop screen off. Mirroring puts both
	// monitors in one logical monitor. Both are choices the watcher must not undo.
	if !hasLaptopLogical || !hasExternalLogical {
		return leaveLayoutAlone("one screen is switched off, or the screens mirror each other")
	}

	laptopSize := computeDesktopSize(desktopSizeInput{
		monitor:        laptopScreen,
		logicalMonitor: laptopLogical,
		layoutMode:     state.LayoutMode,
	})
	externalSize := computeDesktopSize(desktopSizeInput{
		monitor:        externalMonitor,
		logicalMonitor: externalLogical,
		layoutMode:     state.LayoutMode,
	})

	// The narrower screen is centred against the wider one. The desktop requires the top-left
	// corner of the whole layout to be (0, 0), so the wider screen always starts at x = 0.
	externalX := 0
	laptopX := 0

	if externalSize.width >= laptopSize.width {
		laptopX = (externalSize.width - laptopSize.width) / 2
	} else {
		externalX = (laptopSize.width - externalSize.width) / 2
	}

	wantedExternal := model.WantedLogicalMonitor{
		Connector: externalMonitor.Connector,
		ModeID:    externalMonitor.CurrentMode.ID,
		X:         externalX,
		Y:         0,
		Scale:     externalLogical.Scale,
		Transform: externalLogical.Transform,
		IsPrimary: !isLaptopPrimary,
	}
	wantedLaptop := model.WantedLogicalMonitor{
		Connector: laptopScreen.Connector,
		ModeID:    laptopScreen.CurrentMode.ID,
		X:         laptopX,
		Y:         externalSize.height,
		Scale:     laptopLogical.Scale,
		Transform: laptopLogical.Transform,
		IsPrimary: isLaptopPrimary,
	}

	return LayoutDecision{
		HasLayout: true,
		Layout: model.DisplayLayout{
			StateSerial:     state.Serial,
			LayoutMode:      state.LayoutMode,
			LogicalMonitors: []model.WantedLogicalMonitor{wantedExternal, wantedLaptop},
		},
	}
}

// findLogicalMonitor returns the logical monitor that shows on this connector alone. Two
// mirrored monitors share one logical monitor, which this deliberately does not return.
func findLogicalMonitor(state model.DisplayState, connector string) (model.LogicalMonitor, bool) {
	for _, logicalMonitor := range state.LogicalMonitors {
		isOnThisConnectorAlone := len(logicalMonitor.Connectors) == 1 &&
			logicalMonitor.Connectors[0] == connector

		if isOnThisConnectorAlone {
			return logicalMonitor, true
		}
	}

	return model.LogicalMonitor{}, false
}

type desktopSize struct {
	width  int
	height int
}

type desktopSizeInput struct {
	monitor        model.Monitor
	logicalMonitor model.LogicalMonitor
	layoutMode     model.LayoutMode
}

// computeDesktopSize returns the width and height the screen takes on the desktop.
func computeDesktopSize(input desktopSizeInput) desktopSize {
	width := input.monitor.CurrentMode.Width
	height := input.monitor.CurrentMode.Height

	if input.layoutMode == model.LayoutModeLogical {
		width = int(math.Round(float64(width) / input.logicalMonitor.Scale))
		height = int(math.Round(float64(height) / input.logicalMonitor.Scale))
	}

	if input.logicalMonitor.IsQuarterTurned {
		return desktopSize{width: height, height: width}
	}

	return desktopSize{width: width, height: height}
}

// IsLayoutAlreadyApplied says whether every screen already sits where the layout wants it and
// the right screen is primary.
func IsLayoutAlreadyApplied(state model.DisplayState, layout model.DisplayLayout) bool {
	for _, wanted := range layout.LogicalMonitors {
		current, hasCurrent := findLogicalMonitor(state, wanted.Connector)

		if !hasCurrent {
			return false
		}

		isSamePosition := current.X == wanted.X && current.Y == wanted.Y

		if !isSamePosition || current.IsPrimary != wanted.IsPrimary {
			return false
		}
	}

	return true
}

// ListScreensInUse returns one text that names which monitors are plugged in and which of them
// are switched on. Two states with the same text mean no monitor was plugged or unplugged and
// no screen was switched on or off. Moving a screen, or changing which one is primary, does not
// change the text.
func ListScreensInUse(state model.DisplayState) string {
	screens := []string{}

	for _, monitor := range state.Monitors {
		screens = append(
			screens,
			fmt.Sprintf(
				"%s|%s|%s|%s|on=%t",
				monitor.Connector, monitor.Vendor, monitor.Product, monitor.Serial,
				monitor.IsSwitchedOn,
			),
		)
	}

	// Sorted, so the order the desktop happens to list the monitors in does not matter.
	sort.Strings(screens)

	return strings.Join(screens, "\n")
}
