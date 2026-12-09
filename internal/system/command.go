// Package system is the data layer of dotfilesctl: the only code that touches the real machine.
// It reads and writes the filesystem and starts other programs (apt-get, git, systemctl, ...).
//
// The service layer (internal/setup) never imports this package. It names the interfaces it
// needs, and the types here happen to have those methods. cmd/dotfilesctl connects the two.
// Every method here answers in plain words of the problem, such as "these packages are missing"
// or "the login shell is /bin/bash", never in the raw text a program printed.
package system

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// command is one program to run, with its arguments.
type command struct {
	program   string
	arguments []string
	// extraEnvironment holds extra environment variables for the program, each as "NAME=value".
	extraEnvironment []string
	// input is text sent to the program's standard input. Empty means "send nothing".
	input string
}

// String returns the command the way a person would type it, for error messages.
func (command command) String() string {
	words := append([]string{command.program}, command.arguments...)

	return strings.Join(words, " ")
}

// commandOutput is what a program printed and the exit code it ended with. Exit code 0 means
// the program reported success.
type commandOutput struct {
	stdout   string
	exitCode int
}

// capture runs a program quietly and returns what it printed. A program that ends with a
// non-zero exit code is NOT an error here: the caller reads exitCode. The error is only for a
// program that could not be started at all.
func capture(command command) (commandOutput, error) {
	process := buildProcess(command)
	stdout, err := process.Output()

	var exitError *exec.ExitError

	if errors.As(err, &exitError) {
		return commandOutput{stdout: string(stdout), exitCode: exitError.ExitCode()}, nil
	}

	if err != nil {
		return commandOutput{}, fmt.Errorf("could not start `%s`: %w", command, err)
	}

	return commandOutput{stdout: string(stdout), exitCode: 0}, nil
}

// runInTerminal runs a program connected to the user's terminal, so the user sees its output
// and can type a password. `sudo` and `chsh` need this. A non-zero exit code is an error here.
func runInTerminal(command command) error {
	process := buildProcess(command)
	process.Stdout = os.Stdout
	process.Stderr = os.Stderr

	// With no input of our own, the program reads the keyboard, for example for a password.
	if process.Stdin == nil {
		process.Stdin = os.Stdin
	}

	err := process.Run()

	if err != nil {
		return fmt.Errorf("`%s` failed: %w", command, err)
	}

	return nil
}

func buildProcess(command command) *exec.Cmd {
	process := exec.Command(command.program, command.arguments...)
	process.Env = append(os.Environ(), command.extraEnvironment...)

	if command.input != "" {
		process.Stdin = strings.NewReader(command.input)
	}

	return process
}
