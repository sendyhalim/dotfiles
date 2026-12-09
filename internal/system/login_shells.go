package system

import (
	"fmt"
	"os"
	"strings"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// loginShellFieldIndex is where the login shell sits in a line of the Linux user database.
// A line looks like "sendy:x:1001:1001:Sendy:/home/sendy:/usr/bin/zsh": seven fields with ":"
// between them, and the shell is the seventh.
const loginShellFieldIndex = 6

// macosLoginShellPrefix starts the one line `dscl` prints for a user's shell on macOS, for
// example "UserShell: /bin/zsh".
const macosLoginShellPrefix = "UserShell:"

// LoginShells reads and changes a user's login shell: the shell a new terminal starts with.
type LoginShells struct {
	OperatingSystem model.OperatingSystem
	// ShellsFilePath is /etc/shells, the list of shells a user is allowed to switch to.
	// `chsh` refuses a shell that is not on this list.
	ShellsFilePath string
}

// ReadLoginShellPath asks the user database, not the SHELL environment variable. SHELL keeps
// its old value until the next login, so right after a change it would still name the old shell.
func (loginShells LoginShells) ReadLoginShellPath(userName string) (string, error) {
	if loginShells.OperatingSystem == model.OperatingSystemMacos {
		return readMacosLoginShellPath(userName)
	}

	return readLinuxLoginShellPath(userName)
}

func readLinuxLoginShellPath(userName string) (string, error) {
	// `getent passwd <user>` prints the user's line of the user database. Unlike reading
	// /etc/passwd, it also finds a user that comes from a company directory server.
	getentCommand := command{program: "getent", arguments: []string{"passwd", userName}}
	output, err := capture(getentCommand)

	if err != nil {
		return "", err
	}

	loginShellPath, isFound := findLoginShellInPasswdLine(output.stdout)

	if output.exitCode != 0 || !isFound {
		return "", fmt.Errorf("`%s` did not print a line for this user", getentCommand)
	}

	return loginShellPath, nil
}

// findLoginShellInPasswdLine returns the seventh field of a user database line, and false when
// the line has fewer than seven fields.
func findLoginShellInPasswdLine(passwdLine string) (string, bool) {
	fields := strings.Split(strings.TrimSpace(passwdLine), ":")

	if len(fields) <= loginShellFieldIndex {
		return "", false
	}

	return fields[loginShellFieldIndex], true
}

func readMacosLoginShellPath(userName string) (string, error) {
	dsclCommand := command{
		program:   "dscl",
		arguments: []string{".", "-read", "/Users/" + userName, "UserShell"},
	}
	output, err := capture(dsclCommand)

	if err != nil {
		return "", err
	}

	loginShellPath, isFound := findLoginShellInDsclLine(output.stdout)

	if output.exitCode != 0 || !isFound {
		return "", fmt.Errorf("`%s` did not print the login shell", dsclCommand)
	}

	return loginShellPath, nil
}

// findLoginShellInDsclLine reads a line such as "UserShell: /bin/zsh" and returns "/bin/zsh".
// It returns false when the line does not start with "UserShell:".
func findLoginShellInDsclLine(dsclLine string) (string, bool) {
	line := strings.TrimSpace(dsclLine)

	if !strings.HasPrefix(line, macosLoginShellPrefix) {
		return "", false
	}

	return strings.TrimSpace(strings.TrimPrefix(line, macosLoginShellPrefix)), true
}

// IsShellAllowed says whether the shell is on the list of shells a user may switch to.
func (loginShells LoginShells) IsShellAllowed(shellPath string) (bool, error) {
	shellsFileContent, err := os.ReadFile(loginShells.ShellsFilePath)

	if err != nil {
		return false, err
	}

	for _, line := range strings.Split(string(shellsFileContent), "\n") {
		if strings.TrimSpace(line) == shellPath {
			return true, nil
		}
	}

	return false, nil
}

// AllowShell adds the shell to the list of shells a user may switch to.
func (loginShells LoginShells) AllowShell(shellPath string) error {
	// `tee -a` adds its input to the end of the file. It runs under sudo because only root may
	// write /etc/shells.
	return runInTerminal(
		command{
			program:   "sudo",
			arguments: []string{"tee", "-a", loginShells.ShellsFilePath},
			input:     shellPath + "\n",
		},
	)
}

func (loginShells LoginShells) ChangeLoginShell(shellPath string) error {
	return runInTerminal(command{program: "chsh", arguments: []string{"-s", shellPath}})
}
