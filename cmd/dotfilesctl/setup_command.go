package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"

	"github.com/sendyhalim/dotfiles/internal/model"
	"github.com/sendyhalim/dotfiles/internal/setup"
	"github.com/sendyhalim/dotfiles/internal/system"
)

// shellsFilePath is the system's list of shells a user is allowed to switch to.
const shellsFilePath = "/etc/shells"

// runSetupCommand runs `install` or `healthcheck` and returns the exit code.
func runSetupCommand(commandName string, commandArguments []string) int {
	flags := flag.NewFlagSet(commandName, flag.ExitOnError)
	repositoryDirectory := flags.String(
		"repository", defaultRepositoryDirectory, "folder of the dotfiles repository",
	)
	// ExitOnError makes Parse print the problem and end the program, so it never returns one.
	_ = flags.Parse(commandArguments)

	items, err := buildItems(*repositoryDirectory)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Stopped:", describeSetupError(err))

		return exitCodeWrongUsage
	}

	report := runItems(commandName, items)
	writeReport(os.Stdout, report)

	if !report.HasProblem() {
		return exitCodeSuccess
	}

	if commandName == commandHealthcheck {
		fmt.Println("Run `dotfilesctl install` to put the missing items in place.")
	}

	return exitCodeProblemFound
}

func runItems(commandName string, items []setup.Item) setup.Report {
	if commandName == commandHealthcheck {
		return setup.Healthcheck(items)
	}

	return setup.Install(setup.InstallInput{
		Items: items,
		OnItemInstallStarting: func(itemName string) {
			fmt.Println("Installing:", itemName)
		},
	})
}

// buildItems reads the facts about this laptop, connects the real data layer, and asks the
// service layer for the list of items.
func buildItems(repositoryDirectory string) ([]setup.Item, error) {
	// The links must hold a full path. A link to "./zsh/zshrc" would break as soon as it is
	// read from another folder.
	repositoryDirectoryPath, err := filepath.Abs(repositoryDirectory)

	if err != nil {
		return nil, err
	}

	operatingSystem, err := detectOperatingSystem()

	if err != nil {
		return nil, err
	}

	currentUser, err := user.Current()

	if err != nil {
		return nil, err
	}

	machine := buildMachine(buildMachineInput{
		operatingSystem:   operatingSystem,
		homeDirectoryPath: currentUser.HomeDir,
	})
	err = setup.ValidateRepository(setup.ValidateRepositoryInput{
		RepositoryDirectoryPath: repositoryDirectoryPath,
		FileSystem:              machine.FileSystem,
	})

	if err != nil {
		return nil, err
	}

	return setup.BuildItems(setup.BuildItemsInput{
		Environment: setup.Environment{
			OperatingSystem:         operatingSystem,
			HomeDirectoryPath:       currentUser.HomeDir,
			RepositoryDirectoryPath: repositoryDirectoryPath,
			UserName:                currentUser.Username,
		},
		Machine: machine,
		Warn: func(message string) {
			fmt.Println("Warning:", message)
		},
	}), nil
}

type buildMachineInput struct {
	operatingSystem   model.OperatingSystem
	homeDirectoryPath string
}

// buildMachine picks the real implementation of every data layer interface.
func buildMachine(input buildMachineInput) setup.Machine {
	return setup.Machine{
		FileSystem:     system.FileSystem{},
		PackageManager: pickPackageManager(input.operatingSystem),
		GitClient:      system.Git{},
		FileDownloader: system.Curl{},
		LoginShells: system.LoginShells{
			OperatingSystem: input.operatingSystem,
			ShellsFilePath:  shellsFilePath,
		},
		Programs:     system.Programs{},
		UserServices: system.SystemdUserServices{},
		NodeVersionManager: system.Nvm{
			DirectoryPath: filepath.Join(input.homeDirectoryPath, setup.NvmFolderName),
		},
		WindowShortcuts: system.GnomeWindowShortcuts{},
	}
}

func pickPackageManager(operatingSystem model.OperatingSystem) setup.PackageManager {
	if operatingSystem == model.OperatingSystemMacos {
		return system.BrewPackageManager{}
	}

	return system.AptPackageManager{}
}

func detectOperatingSystem() (model.OperatingSystem, error) {
	// runtime.GOOS is the system this program was built for. Go calls macOS "darwin".
	if runtime.GOOS == "linux" {
		return model.OperatingSystemLinux, nil
	}

	if runtime.GOOS == "darwin" {
		return model.OperatingSystemMacos, nil
	}

	return "", errors.New("these dotfiles only support Linux and macOS, not " + runtime.GOOS)
}

// describeSetupError turns an error into the line shown to the person. A wrong repository
// folder gets a hint about the option that fixes it; that hint belongs here because
// "--repository" is a command line detail the service layer does not know about.
func describeSetupError(err error) string {
	var notDotfilesRepositoryError setup.NotDotfilesRepositoryError

	if errors.As(err, &notDotfilesRepositoryError) {
		return err.Error() + "; pass --repository <folder>"
	}

	return err.Error()
}
