// Package setup is the service layer of dotfilesctl. It holds the rules: what must be in place
// on a laptop (links to the config files in this repository, packages, tools cloned from
// GitHub, window shortcuts, one background service, a NetworkManager settings file), how to tell
// whether each is in place, and in which order to install them.
//
// It never touches the machine itself. Everything it needs from the machine is an interface in
// ports.go. The real implementations are in internal/system (the data layer), and the tests in
// this package use fakes.
//
// Each thing to keep in place is an Item with two functions. Check only looks. Apply puts the
// thing in place. Healthcheck calls Check on every item. Install calls Check, and calls Apply
// only where Check says something is missing. Because both use the same Check, they can never
// disagree about what "installed" means.
//
// Check also says when an item is blocked: not in place, and Apply cannot put it there because
// something is in the way that only the person can clear. Install never calls Apply for a
// blocked item. That makes a healthcheck a dry run of an install: "missing" is what the install
// would put in place, and "blocked" is what it would leave alone and why.
package setup

// Status is what a Check found.
type Status string

const (
	// StatusInPlace means there is nothing to do.
	StatusInPlace Status = "in place"
	// StatusMissing means Apply has work to do.
	StatusMissing Status = "missing"
	// StatusSkipped means the item cannot be checked or installed right now, and that this is
	// expected. Example: the background service when nobody is logged in to the desktop.
	StatusSkipped Status = "skipped"
	// StatusBlocked means the item is not in place and Apply cannot put it there, because
	// something is in the way that only the person can clear. Examples: a real file sits where
	// a link should be created, or a key combination is already used by another shortcut.
	//
	// It is only for what an install cannot fix by itself. Something an earlier item of the same
	// install puts in place, such as a link's missing target folder, is StatusMissing.
	StatusBlocked Status = "blocked"
)

// CheckResult is the answer of one Check. Detail says what is missing, what is in the way, or
// why the item was skipped, in words a person can act on. It is empty when the item is in place.
type CheckResult struct {
	Status Status
	Detail string
}

// Item is one thing dotfilesctl keeps in place.
type Item interface {
	// Name is the line shown for this item in the report.
	Name() string

	// Check looks at the machine and changes nothing. It must not use the network and must not
	// ask for a password, so a healthcheck is always quick and safe to run.
	Check() (CheckResult, error)

	// Apply puts the item in place. It is only called after Check returned StatusMissing.
	Apply() error
}

func resultInPlace() CheckResult {
	return CheckResult{Status: StatusInPlace}
}

func resultMissing(detail string) CheckResult {
	return CheckResult{Status: StatusMissing, Detail: detail}
}

func resultSkipped(detail string) CheckResult {
	return CheckResult{Status: StatusSkipped, Detail: detail}
}

func resultBlocked(detail string) CheckResult {
	return CheckResult{Status: StatusBlocked, Detail: detail}
}
