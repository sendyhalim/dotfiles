package displaylayout

import (
	"errors"
	"fmt"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// The helpers in this file build made-up screens. The numbers are the real ones of the laptop
// and monitors the watcher was written for: a 1920x1200 laptop screen at scale 1.25, and
// 2560x1440 external monitors.

type monitorInput struct {
	connector string
	vendor    string
	product   string
	serial    string
	width     int
	height    int
	isBuiltin bool
}

func buildMonitor(input monitorInput) model.Monitor {
	return model.Monitor{
		Connector:    input.connector,
		Vendor:       input.vendor,
		Product:      input.product,
		Serial:       input.serial,
		IsBuiltin:    input.isBuiltin,
		IsSwitchedOn: true,
		CurrentMode: model.MonitorMode{
			ID:     modeID(input.width, input.height),
			Width:  input.width,
			Height: input.height,
		},
	}
}

func modeID(width int, height int) string {
	return fmt.Sprintf("%dx%d@60", width, height)
}

func buildLaptopScreen() model.Monitor {
	return buildMonitor(monitorInput{
		connector: "eDP-1", vendor: "LEN", product: "0x41c6", serial: "0x00000000",
		width: 1920, height: 1200, isBuiltin: true,
	})
}

func buildHomeMonitor() model.Monitor {
	return buildMonitor(monitorInput{
		connector: "DP-2", vendor: "AOC", product: "Q24P2W1G5", serial: "UFUPBHA000207",
		width: 2560, height: 1440,
	})
}

func buildWorkMonitor(serial string) model.Monitor {
	return buildMonitor(monitorInput{
		connector: "HDMI-1", vendor: "XMI", product: "Mi Monitor", serial: serial,
		width: 2560, height: 1440,
	})
}

type logicalMonitorInput struct {
	connector string
	x         int
	y         int
	// scale 0 means "not set" and becomes 1.
	scale     float64
	isPrimary bool
}

func buildLogicalMonitor(input logicalMonitorInput) model.LogicalMonitor {
	scale := input.scale

	if scale == 0 {
		scale = 1
	}

	return model.LogicalMonitor{
		X:          input.x,
		Y:          input.y,
		Scale:      scale,
		IsPrimary:  input.isPrimary,
		Connectors: []string{input.connector},
	}
}

func buildState(
	monitors []model.Monitor, logicalMonitors []model.LogicalMonitor,
) model.DisplayState {
	return model.DisplayState{
		Serial:          7,
		Monitors:        monitors,
		LogicalMonitors: logicalMonitors,
		LayoutMode:      model.LayoutModeLogical,
	}
}

// buildDefaultGnomeState is the layout GNOME gives a monitor it never saw: the laptop screen is
// primary and the monitor sits to its right. 1536 is the laptop screen's width on the desktop:
// 1920 pixels divided by the scale 1.25.
func buildDefaultGnomeState(externalMonitor model.Monitor) model.DisplayState {
	return buildState(
		[]model.Monitor{buildLaptopScreen(), externalMonitor},
		[]model.LogicalMonitor{
			buildLogicalMonitor(logicalMonitorInput{
				connector: "eDP-1", x: 0, y: 0, scale: 1.25, isPrimary: true,
			}),
			buildLogicalMonitor(logicalMonitorInput{
				connector: externalMonitor.Connector, x: 1536, y: 0,
			}),
		},
	)
}

// buildLaptopOnlyState is the laptop with no monitor plugged in.
func buildLaptopOnlyState() model.DisplayState {
	return buildState(
		[]model.Monitor{buildLaptopScreen()},
		[]model.LogicalMonitor{
			buildLogicalMonitor(logicalMonitorInput{
				connector: "eDP-1", x: 0, y: 0, scale: 1.25, isPrimary: true,
			}),
		},
	)
}

// buildLidClosedState is the laptop with the lid closed and the home monitor plugged in: GNOME
// still lists the laptop screen, but gives it no logical monitor.
func buildLidClosedState() model.DisplayState {
	laptopScreen := buildLaptopScreen()
	laptopScreen.IsSwitchedOn = false
	laptopScreen.CurrentMode = model.MonitorMode{}

	return buildState(
		[]model.Monitor{laptopScreen, buildHomeMonitor()},
		[]model.LogicalMonitor{
			buildLogicalMonitor(logicalMonitorInput{connector: "DP-2", x: 0, y: 0, isPrimary: true}),
		},
	)
}

// placement is the three things the watcher decides for one screen.
type placement struct {
	x         int
	y         int
	isPrimary bool
}

func summarizeLayout(layout model.DisplayLayout) map[string]placement {
	placementByConnector := map[string]placement{}

	for _, wanted := range layout.LogicalMonitors {
		placementByConnector[wanted.Connector] = placement{
			x: wanted.X, y: wanted.Y, isPrimary: wanted.IsPrimary,
		}
	}

	return placementByConnector
}

// buildWantedLayoutFor builds the wanted layout with an empty laptop-primary list, which is how
// the watcher ships.
func buildWantedLayoutFor(state model.DisplayState) LayoutDecision {
	return BuildWantedLayout(BuildWantedLayoutInput{State: state})
}

// workMonitorModels is a laptop-primary list that holds the model of buildWorkMonitor.
var workMonitorModels = []MonitorModel{{Vendor: "XMI", Product: "Mi Monitor"}}

// fakeDisplay stands in for the desktop. It keeps the screens in memory, and ApplyLayout
// really moves them, so a test can apply a layout and then read the new state back.
type fakeDisplay struct {
	state model.DisplayState
	// appliedLayoutCount is how many times the screens were really changed.
	appliedLayoutCount int
	// verifiedLayoutCount is how many times the desktop was only asked to check a layout.
	verifiedLayoutCount int
	readError           error
	applyError          error
}

func (display *fakeDisplay) ReadState() (model.DisplayState, error) {
	if display.readError != nil {
		return model.DisplayState{}, display.readError
	}

	return display.state, nil
}

func (display *fakeDisplay) VerifyLayout(layout model.DisplayLayout) error {
	display.verifiedLayoutCount++

	return nil
}

func (display *fakeDisplay) ApplyLayout(layout model.DisplayLayout) error {
	if display.applyError != nil {
		return display.applyError
	}

	// The real desktop refuses a layout built from an older state.
	if layout.StateSerial != display.state.Serial {
		return errors.New("the layout was built from an old state")
	}

	logicalMonitors := []model.LogicalMonitor{}

	for _, wanted := range layout.LogicalMonitors {
		logicalMonitors = append(logicalMonitors, model.LogicalMonitor{
			X:          wanted.X,
			Y:          wanted.Y,
			Scale:      wanted.Scale,
			Transform:  wanted.Transform,
			IsPrimary:  wanted.IsPrimary,
			Connectors: []string{wanted.Connector},
		})
	}

	display.state.LogicalMonitors = logicalMonitors
	// The real desktop gives every new state a new serial.
	display.state.Serial++
	display.appliedLayoutCount++

	return nil
}
