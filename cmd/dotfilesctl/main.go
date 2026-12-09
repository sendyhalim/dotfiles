// dotfilesctl puts these dotfiles in place on a laptop and checks that they still are.
//
//	dotfilesctl install               put in place whatever is missing
//	dotfilesctl healthcheck           only look, change nothing
//	dotfilesctl watch-display-layout  keep the external monitor above the laptop, primary
//
// install.sh in the repository's top folder installs Go when it is missing, builds this program
// into ~/.local/bin/dotfilesctl, and runs `dotfilesctl install`. After that first run,
// `dotfilesctl` works from any folder.
//
// This package is the protocol layer: it reads the command line, connects the service layer
// (internal/setup and internal/displaylayout) to the data layer (internal/system), prints the
// results, and picks the exit code. It holds no rule about what "installed" means or where a
// screen goes; those are all in the service layer.
package main

import (
	"fmt"
	"os"
)

const (
	commandInstall            = "install"
	commandHealthcheck        = "healthcheck"
	commandWatchDisplayLayout = "watch-display-layout"

	// Exit codes: 0 means success, 1 means a problem was found or the command failed, 2 means
	// dotfilesctl itself was called the wrong way.
	exitCodeSuccess      = 0
	exitCodeProblemFound = 1
	exitCodeWrongUsage   = 2

	usage = `Usage: dotfilesctl <command> [options]

Commands:
  install      Put in place whatever is missing. Safe to run again: a second run changes nothing.
  healthcheck  Only look, and report what is missing. Changes nothing, asks for no password.
  watch-display-layout
               Put the external monitor above the laptop screen and make it the primary
               screen, now and again each time a monitor is plugged in. It keeps running; a
               background service starts it at login.
               A monitor model listed in linux/display-layout-watcher/laptop-primary-monitors.json
               leaves the laptop screen primary.
               With --dry-run it prints what it would do now, changes nothing, and ends.

Every command takes --repository <folder>: the folder of the dotfiles repository. The default
is the folder this program was built from.

After changing the Go code, run ./install.sh in the dotfiles repository. It builds this program
again; until then this program still runs the old code.`
)

// defaultRepositoryDirectory is the folder of the dotfiles repository this program was built
// from. install.sh fills it in while building, with the Go build option
// `-ldflags "-X main.defaultRepositoryDirectory=<folder>"`. That is how `dotfilesctl` finds the
// repository when it is run from another folder. A program built with a plain `go build` has no
// folder filled in, and uses the current folder.
var defaultRepositoryDirectory = "."

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(exitCodeWrongUsage)
	}

	commandName := os.Args[1]
	commandArguments := os.Args[2:]

	switch commandName {
	case commandInstall, commandHealthcheck:
		os.Exit(runSetupCommand(commandName, commandArguments))
	case commandWatchDisplayLayout:
		os.Exit(runWatchDisplayLayoutCommand(commandArguments))
	default:
		fmt.Fprintf(os.Stderr, "Unknown command %q.\n\n%s\n", commandName, usage)
		os.Exit(exitCodeWrongUsage)
	}
}
