package system

import (
	"github.com/sendyhalim/dotfiles/internal/model"
)

// settingsFilePermissions is "root may read and write; everybody else may only read". The other
// files in NetworkManager's settings folder have it too.
const settingsFilePermissions = "644"

// NetworkManager changes the settings of NetworkManager, the Linux service that connects the
// laptop to wifi and wired networks. Its settings folder belongs to root, so every change runs
// under sudo and may ask for the person's password.
type NetworkManager struct{}

// InstallSettingsFile copies a settings file into NetworkManager's settings folder. The copy
// belongs to root.
func (networkManager NetworkManager) InstallSettingsFile(request model.FileCopyRequest) error {
	// `install` copies the file and sets its permission in one step, so the copy is never
	// readable or writable by the wrong people, not even for a moment. -D creates the folder
	// when it is missing.
	return runInTerminal(
		command{
			program: "sudo",
			arguments: []string{
				"install", "-D", "-m", settingsFilePermissions,
				request.SourcePath, request.DestinationPath,
			},
		},
	)
}

// ReloadSettings makes NetworkManager read its settings files again. The connections that are
// up stay up.
func (networkManager NetworkManager) ReloadSettings() error {
	return runInTerminal(
		command{program: "sudo", arguments: []string{"nmcli", "general", "reload", "conf"}},
	)
}
