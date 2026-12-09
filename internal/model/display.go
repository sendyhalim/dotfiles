package model

// The types in this file describe the screens of a laptop the way the desktop reports them.
// They are used by the display layout watcher: internal/displaylayout holds its rules, and
// internal/system reads and applies these values through the GNOME desktop.

// LayoutMode says how the desktop turns a screen's pixels into a size on the desktop.
type LayoutMode string

const (
	// LayoutModeLogical means a screen's size on the desktop is its pixel size divided by its
	// scale. A 1920 pixel wide screen at scale 1.25 is 1536 wide on the desktop.
	LayoutModeLogical LayoutMode = "logical"
	// LayoutModePhysical means a screen's size on the desktop is its pixel size, whatever
	// the scale.
	LayoutModePhysical LayoutMode = "physical"
)

// MonitorMode is one resolution a monitor can show.
type MonitorMode struct {
	// ID is the desktop's own name for the mode, for example "2560x1440@59.951".
	ID     string
	Width  int
	Height int
}

// Monitor is one physical screen that is plugged in.
type Monitor struct {
	// Connector is the port the monitor is on, for example "eDP-1" (the laptop's own screen),
	// "DP-2" or "HDMI-1".
	Connector string
	Vendor    string
	Product   string
	Serial    string
	// IsBuiltin is true for the laptop's own screen.
	IsBuiltin bool
	// IsSwitchedOn is false for a monitor that is plugged in but shows nothing, for example
	// the laptop's screen while the lid is closed. CurrentMode is only filled when it is true.
	IsSwitchedOn bool
	CurrentMode  MonitorMode
}

// LogicalMonitor is one rectangle of the desktop. It normally shows on one monitor. When two
// monitors mirror each other, one logical monitor lists both connectors.
type LogicalMonitor struct {
	X     int
	Y     int
	Scale float64
	// Transform is the desktop's own number for the screen's rotation. The watcher never
	// changes it; it only passes it back when it applies a layout.
	Transform uint32
	// IsQuarterTurned is true when the screen is rotated by 90 or 270 degrees, which swaps its
	// width and height on the desktop.
	IsQuarterTurned bool
	IsPrimary       bool
	Connectors      []string
}

// DisplayState is everything the desktop reports about the screens at one moment.
type DisplayState struct {
	// Serial changes each time the monitors change. The desktop only accepts a new layout that
	// quotes the serial of the state it was built from.
	Serial          uint32
	Monitors        []Monitor
	LogicalMonitors []LogicalMonitor
	LayoutMode      LayoutMode
}

// WantedLogicalMonitor is where one monitor should sit in a new layout.
type WantedLogicalMonitor struct {
	Connector string
	// ModeID is the resolution to use, as a MonitorMode.ID.
	ModeID    string
	X         int
	Y         int
	Scale     float64
	Transform uint32
	IsPrimary bool
}

// DisplayLayout is a complete new layout to hand to the desktop.
type DisplayLayout struct {
	// StateSerial is the DisplayState.Serial this layout was built from.
	StateSerial     uint32
	LayoutMode      LayoutMode
	LogicalMonitors []WantedLogicalMonitor
}
