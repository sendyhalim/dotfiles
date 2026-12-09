package setup

import (
	"strings"
)

// PackagesItem keeps a list of packages installed with the machine's package manager.
type PackagesItem struct {
	// Label is the item's name in the report, for example "apt packages".
	Label          string
	Packages       []string
	PackageManager PackageManager
	// Warn is called with a message when the package lists could not be refreshed.
	Warn func(message string)
}

func (item PackagesItem) Name() string {
	return item.Label
}

func (item PackagesItem) Check() (CheckResult, error) {
	missingPackages, err := item.PackageManager.ListMissingPackages(item.Packages)

	if err != nil {
		return CheckResult{}, err
	}

	if len(missingPackages) > 0 {
		return resultMissing("not installed: " + strings.Join(missingPackages, ", ")), nil
	}

	return resultInPlace(), nil
}

func (item PackagesItem) Apply() error {
	missingPackages, err := item.PackageManager.ListMissingPackages(item.Packages)

	if err != nil {
		return err
	}

	// A failed refresh must not stop the install. On Ubuntu the refresh reports an error when
	// even one package source is broken, while the lists of all other sources are still
	// updated, so the install usually works. Stopping here would leave the packages missing on
	// every run with no message saying why. That happened with the old install.sh on 2026-12-07.
	refreshError := item.PackageManager.RefreshPackageLists()

	if refreshError != nil {
		item.Warn(
			"Could not refresh the package lists: " + refreshError.Error() +
				". Trying to install the packages anyway.",
		)
	}

	return item.PackageManager.InstallPackages(missingPackages)
}
