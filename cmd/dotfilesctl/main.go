// dotfilesctl puts these dotfiles in place on a laptop and checks that they still are.
//
//	dotfilesctl install                  only report what an install would do (a dry run)
//	dotfilesctl install --dry-run=false  put in place whatever is missing
//	dotfilesctl healthcheck              only look, change nothing
//	dotfilesctl --help                   show the commands, and which build this program is
//	dotfilesctl watch-display-layout  keep the external monitor above the laptop, primary
//
// install.sh in the repository's top folder installs Go when it is missing, builds this program
// into ~/.local/bin/dotfilesctl, and runs `dotfilesctl install` with the options it was given
// itself, so `./install.sh --dry-run=false` really installs. After that first run,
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
	// The three ways to ask for the help text.
	commandHelp          = "help"
	commandHelpOption    = "--help"
	commandHelpShortForm = "-h"

	// Exit codes: 0 means success, 1 means a problem was found or the command failed, 2 means
	// dotfilesctl itself was called the wrong way.
	exitCodeSuccess      = 0
	exitCodeProblemFound = 1
	exitCodeWrongUsage   = 2

	usage = `Usage: dotfilesctl <command> [options]

Commands:
  install      By default a dry run: it only reports what it would do, and changes nothing.
               [missing] is what it would put in place, [blocked] is what it would not touch
               because something is in the way, such as a real file where a link should go or
               keys another shortcut already uses.
               With --dry-run=false it really puts in place whatever is missing. That is safe
               to run again: a second run changes nothing. Write it with the "=": a separate
               "--dry-run false" is not understood.
  healthcheck  Only look, and report what is missing or blocked. Changes nothing, asks for no
               password. It reports the same as the dry run of install.
  watch-display-layout
               Put the external monitor above the laptop screen and make it the primary
               screen, now and again each time a monitor is plugged in. It keeps running; a
               background service starts it at login.
               A monitor model listed in linux/display-layout-watcher/laptop-primary-monitors.json
               leaves the laptop screen primary.
               With --dry-run it prints what it would do now, changes nothing, and ends.
  --help       Show this text, and which build this program is: the commit of the dotfiles
               repository it was built from, and when it was built.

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

// The codes that tell a terminal to switch colours. The first starts bright white text on a
// bright green background; the second goes back to the terminal's normal colours.
const (
	terminalHighlightStart = "\x1b[97;102m"
	terminalHighlightEnd   = "\x1b[0m"
)

// writeUsage prints the help text, and under it which build this program is. On a terminal the
// build line is highlighted, so it stands out under the long help text.
func writeUsage(output *os.File) {
	buildLine := describeBuild()

	// A file or another program would get the colour codes as strange characters in the text.
	if isTerminal(output) {
		buildLine = terminalHighlightStart + buildLine + terminalHighlightEnd
	}

	fmt.Fprintln(output, usage)
	fmt.Fprintln(output)
	fmt.Fprintln(output, buildLine)
}

// isTerminal says whether the output goes to a terminal window, and not into a file or into
// another program (as in `dotfilesctl --help | less`).
func isTerminal(output *os.File) bool {
	outputInfo, err := output.Stat()

	// When the kind of output cannot be read, plain text is the safe choice: it is readable
	// everywhere.
	if err != nil {
		return false
	}

	return outputInfo.Mode()&os.ModeCharDevice != 0
}

func main() {
	if len(os.Args) < 2 {
		writeUsage(os.Stderr)
		os.Exit(exitCodeWrongUsage)
	}

	commandName := os.Args[1]
	commandArguments := os.Args[2:]

	switch commandName {
	case commandInstall, commandHealthcheck:
		os.Exit(runSetupCommand(commandName, commandArguments))
	case commandWatchDisplayLayout:
		os.Exit(runWatchDisplayLayoutCommand(commandArguments))
	case commandHelp, commandHelpOption, commandHelpShortForm:
		// Help that was asked for is not an error, so it goes to the normal output.
		writeUsage(os.Stdout)
		os.Exit(exitCodeSuccess)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command %q.\n\n", commandName)
		writeUsage(os.Stderr)
		os.Exit(exitCodeWrongUsage)
	}
}
