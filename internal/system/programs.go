package system

import (
	"os/exec"
)

// Programs answers questions about the programs and developer tools installed on the machine.
type Programs struct{}

// FindProgram returns the full path of a program, and false when it is not installed.
func (programs Programs) FindProgram(program string) (string, bool) {
	programPath, err := exec.LookPath(program)

	if err != nil {
		return "", false
	}

	return programPath, true
}

// IsXcodeCommandLineToolsInstalled says whether macOS has Apple's compilers, make and git.
func (programs Programs) IsXcodeCommandLineToolsInstalled() (bool, error) {
	// `xcode-select -p` prints the tools' folder and ends with exit code 0 only when the tools
	// are installed.
	output, err := capture(command{program: "xcode-select", arguments: []string{"-p"}})

	if err != nil {
		return false, err
	}

	return output.exitCode == 0, nil
}
