package system

import (
	"path/filepath"
)

// installDefaultNodeScript loads nvm into a bash shell, installs the newest long-term-support
// ("LTS") version of Node.js, and makes it the default for new terminals. nvm is a set of shell
// functions, not a program, so it can only be used from inside a shell that loaded nvm.sh.
const installDefaultNodeScript = `. "$NVM_DIR/nvm.sh" &&
	nvm install --lts &&
	nvm alias default 'lts/*'`

// Nvm talks to nvm, the Node.js version manager, which is a git copy in one folder.
type Nvm struct {
	// DirectoryPath is where nvm is cloned, normally ~/.nvm.
	DirectoryPath string
}

func (nvm Nvm) IsInstalled() (bool, error) {
	return FileSystem{}.DoesPathExist(filepath.Join(nvm.DirectoryPath, "nvm.sh"))
}

// HasDefaultVersion says whether nvm knows which Node.js version a new terminal should use.
// nvm saves that as one small text file, alias/default.
func (nvm Nvm) HasDefaultVersion() (bool, error) {
	return FileSystem{}.DoesPathExist(filepath.Join(nvm.DirectoryPath, "alias", "default"))
}

func (nvm Nvm) InstallLatestLongTermSupportAsDefault() error {
	return runInTerminal(
		command{
			program:          "bash",
			arguments:        []string{"-c", installDefaultNodeScript},
			extraEnvironment: []string{"NVM_DIR=" + nvm.DirectoryPath},
		},
	)
}
