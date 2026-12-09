package system

import (
	"fmt"
	"strings"
)

// dpkgInstalledStatus is the word dpkg (the Debian and Ubuntu package database) prints for a
// package that is fully installed. A package that was removed but left its config files behind
// prints "config-files" instead, and must count as missing.
const dpkgInstalledStatus = "installed"

// AptPackageManager installs Debian and Ubuntu packages with apt-get.
type AptPackageManager struct{}

func (packageManager AptPackageManager) ListMissingPackages(packages []string) ([]string, error) {
	// Prints one line per package dpkg knows, as "<name> <status>". A package dpkg has never
	// heard of gets no line at all, and makes the exit code non-zero. That is why the exit code
	// is not read here.
	queryArguments := append([]string{"-W", "-f", "${Package} ${db:Status-Status}\n"}, packages...)
	output, err := capture(command{program: "dpkg-query", arguments: queryArguments})

	if err != nil {
		return nil, err
	}

	return listPackagesNotInstalled(packages, output.stdout), nil
}

// listPackagesNotInstalled reads the lines dpkg-query printed and returns the wanted packages
// that have no "<name> installed" line, in the order they were asked for.
func listPackagesNotInstalled(packages []string, dpkgQueryOutput string) []string {
	isInstalledByPackage := map[string]bool{}

	for _, line := range strings.Split(dpkgQueryOutput, "\n") {
		fields := strings.Fields(line)
		hasNameAndStatus := len(fields) == 2

		if hasNameAndStatus && fields[1] == dpkgInstalledStatus {
			isInstalledByPackage[fields[0]] = true
		}
	}

	missingPackages := []string{}

	for _, packageName := range packages {
		if !isInstalledByPackage[packageName] {
			missingPackages = append(missingPackages, packageName)
		}
	}

	return missingPackages
}

// RefreshPackageLists downloads the newest package lists. apt-get reports an error when even
// one package source is broken, for example a source that has no packages for this Ubuntu
// version and answers "404 Not Found". The lists of all other sources are still updated.
func (packageManager AptPackageManager) RefreshPackageLists() error {
	err := runInTerminal(command{program: "sudo", arguments: []string{"apt-get", "update"}})

	if err != nil {
		return fmt.Errorf(
			"%w; the lines starting with \"E:\" above name the broken package source", err,
		)
	}

	return nil
}

func (packageManager AptPackageManager) InstallPackages(packages []string) error {
	installArguments := append([]string{"apt-get", "install", "-y"}, packages...)

	return runInTerminal(command{program: "sudo", arguments: installArguments})
}

// BrewPackageManager installs macOS packages with Homebrew ("brew").
type BrewPackageManager struct{}

func (packageManager BrewPackageManager) ListMissingPackages(packages []string) ([]string, error) {
	missingPackages := []string{}

	for _, packageName := range packages {
		// `brew list --formula <name>` ends with exit code 0 only when the package is installed.
		output, err := capture(
			command{program: "brew", arguments: []string{"list", "--formula", packageName}},
		)

		if err != nil {
			return nil, err
		}

		if output.exitCode != 0 {
			missingPackages = append(missingPackages, packageName)
		}
	}

	return missingPackages, nil
}

// RefreshPackageLists does nothing: `brew install` refreshes Homebrew's lists by itself.
func (packageManager BrewPackageManager) RefreshPackageLists() error {
	return nil
}

func (packageManager BrewPackageManager) InstallPackages(packages []string) error {
	installArguments := append([]string{"install"}, packages...)

	return runInTerminal(command{program: "brew", arguments: installArguments})
}
