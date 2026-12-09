package setup

import (
	"path/filepath"
)

const zshProgram = "zsh"

// LoginShellItem makes zsh the login shell: the shell a new terminal starts with.
type LoginShellItem struct {
	UserName    string
	LoginShells LoginShells
	Programs    Programs
}

func (item LoginShellItem) Name() string {
	return "login shell is zsh"
}

func (item LoginShellItem) Check() (CheckResult, error) {
	loginShellPath, err := item.LoginShells.ReadLoginShellPath(item.UserName)

	if err != nil {
		return CheckResult{}, err
	}

	// The shell's folder differs per system (/bin/zsh, /usr/bin/zsh), so only the program name
	// at the end of the path is compared.
	if filepath.Base(loginShellPath) != zshProgram {
		return resultMissing("the login shell is " + loginShellPath), nil
	}

	return resultInPlace(), nil
}

func (item LoginShellItem) Apply() error {
	zshPath, isZshInstalled := item.Programs.FindProgram(zshProgram)

	if !isZshInstalled {
		return ProgramMissingError{Program: zshProgram}
	}

	isZshAllowed, err := item.LoginShells.IsShellAllowed(zshPath)

	if err != nil {
		return err
	}

	// The system refuses to switch to a shell that is not on its list of allowed shells.
	if !isZshAllowed {
		err = item.LoginShells.AllowShell(zshPath)

		if err != nil {
			return err
		}
	}

	return item.LoginShells.ChangeLoginShell(zshPath)
}

// NodeDefaultVersionItem makes sure nvm (the Node.js version manager) has a default Node.js
// version, so a new terminal has a working `node`.
//
// It installs a version only when there is NO default yet. A laptop whose default is already
// pinned, for example to 24.22.1, keeps that pin. Moving an existing default to a newer version
// is a decision for the person, not for an install script.
type NodeDefaultVersionItem struct {
	NodeVersionManager NodeVersionManager
}

func (item NodeDefaultVersionItem) Name() string {
	return "default Node.js version"
}

func (item NodeDefaultVersionItem) Check() (CheckResult, error) {
	isNvmInstalled, err := item.NodeVersionManager.IsInstalled()

	if err != nil {
		return CheckResult{}, err
	}

	if !isNvmInstalled {
		return resultMissing("nvm is not installed"), nil
	}

	hasDefaultVersion, err := item.NodeVersionManager.HasDefaultVersion()

	if err != nil {
		return CheckResult{}, err
	}

	if !hasDefaultVersion {
		return resultMissing("nvm has no default Node.js version yet"), nil
	}

	return resultInPlace(), nil
}

func (item NodeDefaultVersionItem) Apply() error {
	return item.NodeVersionManager.InstallLatestLongTermSupportAsDefault()
}

// UserServiceItem keeps a user service enabled and running. A user service is a background
// program Linux starts for one user when they log in, with no root. The service file itself is
// put in place by a LinkItem earlier in the list.
type UserServiceItem struct {
	// ServiceName is the file name of the service, for example "display-layout-watcher.service".
	ServiceName  string
	UserServices UserServices
}

func (item UserServiceItem) Name() string {
	return "service " + item.ServiceName
}

func (item UserServiceItem) Check() (CheckResult, error) {
	isSessionRunning, err := item.UserServices.IsSessionRunning()

	if err != nil {
		return CheckResult{}, err
	}

	if !isSessionRunning {
		detail := "no desktop session is running; log in to the desktop and run this again"

		return resultSkipped(detail), nil
	}

	isEnabled, err := item.UserServices.IsServiceEnabled(item.ServiceName)

	if err != nil {
		return CheckResult{}, err
	}

	if !isEnabled {
		return resultMissing("the service is not set to start at login"), nil
	}

	isRunning, err := item.UserServices.IsServiceRunning(item.ServiceName)

	if err != nil {
		return CheckResult{}, err
	}

	if !isRunning {
		detail := "the service is not running; read its log with: journalctl --user -u "

		return resultMissing(detail + item.ServiceName), nil
	}

	return resultInPlace(), nil
}

func (item UserServiceItem) Apply() error {
	// The service manager must read the service files again to see a file that was just linked.
	err := item.UserServices.ReloadServiceFiles()

	if err != nil {
		return err
	}

	return item.UserServices.EnableAndStartService(item.ServiceName)
}
