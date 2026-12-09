package system

import (
	"os/exec"
	"strings"
)

// systemdEnabledState is the word `systemctl is-enabled` prints for a service that starts by
// itself at every login.
const systemdEnabledState = "enabled"

// SystemdUserServices manages systemd user services. A user service is a background program
// Linux starts for one user when they log in, with no root.
type SystemdUserServices struct{}

// IsSessionRunning says whether there is a user service manager to talk to. Over SSH, or before
// the first desktop login, there is none.
func (services SystemdUserServices) IsSessionRunning() (bool, error) {
	_, err := exec.LookPath("systemctl")

	if err != nil {
		return false, nil
	}

	output, err := capture(systemctlCommand("show-environment"))

	if err != nil {
		return false, err
	}

	return output.exitCode == 0, nil
}

// IsServiceEnabled says whether the service starts by itself at every login.
func (services SystemdUserServices) IsServiceEnabled(serviceName string) (bool, error) {
	output, err := capture(systemctlCommand("is-enabled", serviceName))

	if err != nil {
		return false, err
	}

	return strings.TrimSpace(output.stdout) == systemdEnabledState, nil
}

func (services SystemdUserServices) IsServiceRunning(serviceName string) (bool, error) {
	// `is-active --quiet` prints nothing and ends with exit code 0 only when the service runs.
	output, err := capture(systemctlCommand("is-active", "--quiet", serviceName))

	if err != nil {
		return false, err
	}

	return output.exitCode == 0, nil
}

// ReloadServiceFiles makes systemd read the service files again, so it sees a file that was
// just linked.
func (services SystemdUserServices) ReloadServiceFiles() error {
	return runInTerminal(systemctlCommand("daemon-reload"))
}

// EnableAndStartService makes the service start at every login from now on ("enable"), and also
// starts it right away ("--now").
func (services SystemdUserServices) EnableAndStartService(serviceName string) error {
	return runInTerminal(systemctlCommand("enable", "--now", serviceName))
}

func systemctlCommand(arguments ...string) command {
	return command{program: "systemctl", arguments: append([]string{"--user"}, arguments...)}
}
