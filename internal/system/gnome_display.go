package system

import (
	"fmt"

	"github.com/godbus/dbus/v5"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// GNOME's display service. It is the service the Settings > Displays screen and the `gdctl`
// command use. It is reached over D-Bus, the message system Linux desktop programs use to call
// each other. "Mutter" is the part of GNOME that manages the screens.
const (
	mutterDisplayServiceName = "org.gnome.Mutter.DisplayConfig"
	mutterDisplayObjectPath  = "/org/gnome/Mutter/DisplayConfig"
	mutterMonitorsChanged    = "MonitorsChanged"
)

// The service can take a layout in three ways. Verify only checks that the layout is valid.
// Temporary applies it without saving it to ~/.config/monitors.xml, so that file does not grow
// by one entry per desk. The third way, persistent (2), saves it; this program never uses it.
const (
	mutterApplyMethodVerify    uint32 = 0
	mutterApplyMethodTemporary uint32 = 1
)

// The service's numbers for the two layout modes.
const (
	mutterLayoutModeLogical  uint32 = 1
	mutterLayoutModePhysical uint32 = 2
)

// monitorsChangedBufferSize is how many D-Bus messages may wait while the watcher is busy.
// The D-Bus library drops a message when its channel is full.
const monitorsChangedBufferSize = 16

// The types below have the exact shape of the values the display service sends and expects.
// The D-Bus library fills and reads them field by field, in order, so the order of the fields
// must not change.

type mutterMonitorSpec struct {
	Connector string
	Vendor    string
	Product   string
	Serial    string
}

type mutterMode struct {
	ID              string
	Width           int32
	Height          int32
	RefreshRate     float64
	PreferredScale  float64
	SupportedScales []float64
	Properties      map[string]dbus.Variant
}

type mutterMonitor struct {
	Spec       mutterMonitorSpec
	Modes      []mutterMode
	Properties map[string]dbus.Variant
}

type mutterLogicalMonitor struct {
	X          int32
	Y          int32
	Scale      float64
	Transform  uint32
	IsPrimary  bool
	Monitors   []mutterMonitorSpec
	Properties map[string]dbus.Variant
}

type mutterWantedMonitor struct {
	Connector  string
	ModeID     string
	Properties map[string]dbus.Variant
}

type mutterWantedLogicalMonitor struct {
	X         int32
	Y         int32
	Scale     float64
	Transform uint32
	IsPrimary bool
	Monitors  []mutterWantedMonitor
}

// GnomeDisplay reads and changes the screen layout of the GNOME desktop.
type GnomeDisplay struct {
	connection *dbus.Conn
	// canChangeLayoutMode is what the service said in the last ReadState. A service that
	// cannot change the layout mode refuses a layout that names one.
	canChangeLayoutMode bool
}

// ConnectGnomeDisplay opens a connection to the desktop session's message bus.
func ConnectGnomeDisplay() (*GnomeDisplay, error) {
	connection, err := dbus.ConnectSessionBus()

	if err != nil {
		return nil, fmt.Errorf("could not connect to the desktop session's message bus: %w", err)
	}

	return &GnomeDisplay{connection: connection}, nil
}

func (display *GnomeDisplay) Close() error {
	return display.connection.Close()
}

func (display *GnomeDisplay) displayService() dbus.BusObject {
	return display.connection.Object(mutterDisplayServiceName, mutterDisplayObjectPath)
}

func (display *GnomeDisplay) ReadState() (model.DisplayState, error) {
	var serial uint32

	var mutterMonitors []mutterMonitor

	var mutterLogicalMonitors []mutterLogicalMonitor

	var properties map[string]dbus.Variant

	err := display.displayService().
		Call(mutterDisplayServiceName+".GetCurrentState", 0).
		Store(&serial, &mutterMonitors, &mutterLogicalMonitors, &properties)

	if err != nil {
		return model.DisplayState{}, fmt.Errorf("could not read the screens from GNOME: %w", err)
	}

	display.canChangeLayoutMode = readBoolProperty(properties, "supports-changing-layout-mode")
	logicalMonitors := []model.LogicalMonitor{}
	isSwitchedOnByConnector := map[string]bool{}

	for _, mutterLogical := range mutterLogicalMonitors {
		connectors := []string{}

		for _, monitorSpec := range mutterLogical.Monitors {
			connectors = append(connectors, monitorSpec.Connector)
			isSwitchedOnByConnector[monitorSpec.Connector] = true
		}

		logicalMonitors = append(logicalMonitors, model.LogicalMonitor{
			X:         int(mutterLogical.X),
			Y:         int(mutterLogical.Y),
			Scale:     mutterLogical.Scale,
			Transform: mutterLogical.Transform,
			// GNOME numbers the rotations 0 to 7. The odd numbers are a quarter turn (90 or
			// 270 degrees, plain or mirrored).
			IsQuarterTurned: mutterLogical.Transform%2 == 1,
			IsPrimary:       mutterLogical.IsPrimary,
			Connectors:      connectors,
		})
	}

	monitors := []model.Monitor{}

	for _, mutterMonitor := range mutterMonitors {
		monitors = append(monitors, model.Monitor{
			Connector:    mutterMonitor.Spec.Connector,
			Vendor:       mutterMonitor.Spec.Vendor,
			Product:      mutterMonitor.Spec.Product,
			Serial:       mutterMonitor.Spec.Serial,
			IsBuiltin:    readBoolProperty(mutterMonitor.Properties, "is-builtin"),
			IsSwitchedOn: isSwitchedOnByConnector[mutterMonitor.Spec.Connector],
			CurrentMode:  findCurrentMode(mutterMonitor.Modes),
		})
	}

	return model.DisplayState{
		Serial:          serial,
		Monitors:        monitors,
		LogicalMonitors: logicalMonitors,
		LayoutMode:      readLayoutMode(properties),
	}, nil
}

// findCurrentMode returns the resolution the monitor shows now. A monitor that shows nothing
// has no current mode, and gets an empty MonitorMode.
func findCurrentMode(modes []mutterMode) model.MonitorMode {
	for _, mode := range modes {
		if readBoolProperty(mode.Properties, "is-current") {
			return model.MonitorMode{ID: mode.ID, Width: int(mode.Width), Height: int(mode.Height)}
		}
	}

	return model.MonitorMode{}
}

// readBoolProperty returns false when the property is missing or is not a true/false value.
func readBoolProperty(properties map[string]dbus.Variant, name string) bool {
	variant, hasProperty := properties[name]

	if !hasProperty {
		return false
	}

	value, isBool := variant.Value().(bool)

	return isBool && value
}

// readLayoutMode returns the logical mode when the service does not say which mode it uses.
// Logical is the mode GNOME uses on Wayland.
func readLayoutMode(properties map[string]dbus.Variant) model.LayoutMode {
	variant, hasProperty := properties["layout-mode"]

	if !hasProperty {
		return model.LayoutModeLogical
	}

	layoutMode, isNumber := variant.Value().(uint32)

	if isNumber && layoutMode == mutterLayoutModePhysical {
		return model.LayoutModePhysical
	}

	return model.LayoutModeLogical
}

func (display *GnomeDisplay) VerifyLayout(layout model.DisplayLayout) error {
	return display.sendLayout(layout, mutterApplyMethodVerify)
}

func (display *GnomeDisplay) ApplyLayout(layout model.DisplayLayout) error {
	return display.sendLayout(layout, mutterApplyMethodTemporary)
}

func (display *GnomeDisplay) sendLayout(layout model.DisplayLayout, applyMethod uint32) error {
	wantedLogicalMonitors := []mutterWantedLogicalMonitor{}

	for _, wanted := range layout.LogicalMonitors {
		wantedLogicalMonitors = append(wantedLogicalMonitors, mutterWantedLogicalMonitor{
			X:         int32(wanted.X),
			Y:         int32(wanted.Y),
			Scale:     wanted.Scale,
			Transform: wanted.Transform,
			IsPrimary: wanted.IsPrimary,
			Monitors: []mutterWantedMonitor{
				{
					Connector:  wanted.Connector,
					ModeID:     wanted.ModeID,
					Properties: map[string]dbus.Variant{},
				},
			},
		})
	}

	properties := map[string]dbus.Variant{}

	if display.canChangeLayoutMode {
		properties["layout-mode"] = dbus.MakeVariant(toMutterLayoutMode(layout.LayoutMode))
	}

	call := display.displayService().Call(
		mutterDisplayServiceName+".ApplyMonitorsConfig",
		0,
		layout.StateSerial,
		applyMethod,
		wantedLogicalMonitors,
		properties,
	)

	if call.Err != nil {
		return fmt.Errorf("GNOME did not accept the layout: %w", call.Err)
	}

	return nil
}

func toMutterLayoutMode(layoutMode model.LayoutMode) uint32 {
	if layoutMode == model.LayoutModePhysical {
		return mutterLayoutModePhysical
	}

	return mutterLayoutModeLogical
}

// SubscribeMonitorsChanged returns a channel that gets one value each time GNOME says the
// monitors changed: a plug, an unplug, a lid opened, or a layout change. The channel is closed
// when the connection to the message bus closes.
//
// Several messages in a row become one waiting value. That loses nothing: each value only
// means "read the screens again", and the reader always reads the newest state.
func (display *GnomeDisplay) SubscribeMonitorsChanged() (<-chan struct{}, error) {
	err := display.connection.AddMatchSignal(
		dbus.WithMatchObjectPath(mutterDisplayObjectPath),
		dbus.WithMatchInterface(mutterDisplayServiceName),
		dbus.WithMatchMember(mutterMonitorsChanged),
	)

	if err != nil {
		return nil, fmt.Errorf("could not subscribe to GNOME's monitor changes: %w", err)
	}

	signals := make(chan *dbus.Signal, monitorsChangedBufferSize)
	display.connection.Signal(signals)
	monitorsChanged := make(chan struct{}, 1)

	go forwardMonitorsChanged(signals, monitorsChanged)

	return monitorsChanged, nil
}

func forwardMonitorsChanged(signals <-chan *dbus.Signal, monitorsChanged chan<- struct{}) {
	wantedSignalName := mutterDisplayServiceName + "." + mutterMonitorsChanged

	// The library closes `signals` when the connection closes, which ends this loop.
	for signal := range signals {
		if signal.Name != wantedSignalName {
			continue
		}

		// When a value is already waiting, the reader has not caught up yet, and one waiting
		// value is enough. `default` skips the send instead of blocking.
		select {
		case monitorsChanged <- struct{}{}:
		default:
		}
	}

	close(monitorsChanged)
}
