package setup

// Outcome is what happened to one item during an install or a healthcheck.
type Outcome string

const (
	// OutcomeOK means the item was already in place.
	OutcomeOK Outcome = "ok"
	// OutcomeInstalled means the install put the item in place just now.
	OutcomeInstalled Outcome = "installed"
	// OutcomeSkipped means the item cannot be checked right now, and that this is expected.
	OutcomeSkipped Outcome = "skipped"
	// OutcomeMissing means the healthcheck found the item not in place. An install would put it
	// in place.
	OutcomeMissing Outcome = "missing"
	// OutcomeBlocked means the item is not in place and an install cannot put it there until
	// the person clears what is in the way. An install does not touch a blocked item.
	OutcomeBlocked Outcome = "blocked"
	// OutcomeFailed means the check itself broke, or the install tried and the item is still
	// not in place.
	OutcomeFailed Outcome = "failed"
)

// ItemReport is the result for one item.
type ItemReport struct {
	ItemName string
	Outcome  Outcome
	// Detail says what is missing or what went wrong. It is empty for OutcomeOK.
	Detail string
}

// Report is the result of running every item once.
type Report struct {
	ItemReports []ItemReport
}

// HasProblem is true when at least one item is missing, blocked or failed.
func (report Report) HasProblem() bool {
	return report.HasOutcome(OutcomeMissing) ||
		report.HasOutcome(OutcomeBlocked) ||
		report.HasOutcome(OutcomeFailed)
}

// HasOutcome is true when at least one item ended with this outcome.
func (report Report) HasOutcome(outcome Outcome) bool {
	for _, itemReport := range report.ItemReports {
		if itemReport.Outcome == outcome {
			return true
		}
	}

	return false
}

// Healthcheck looks at every item and changes nothing. It is also the dry run of Install: an
// item reported as missing is one Install would put in place, and an item reported as blocked
// is one Install would leave alone.
func Healthcheck(items []Item) Report {
	report := Report{}

	for _, item := range items {
		report.ItemReports = append(report.ItemReports, checkItem(item))
	}

	return report
}

// InstallInput is what Install needs.
type InstallInput struct {
	Items []Item
	// OnItemInstallStarting is called with an item's name right before that item is installed.
	// The caller can use it to show which item the output of apt-get or git belongs to.
	OnItemInstallStarting func(itemName string)
}

// Install puts every missing item in place. One item that fails does not stop the others:
// a broken package source must not keep the links from being created. A blocked item is
// reported and left alone.
func Install(input InstallInput) Report {
	report := Report{}

	for _, item := range input.Items {
		itemReport := checkItem(item)

		if itemReport.Outcome == OutcomeMissing {
			input.OnItemInstallStarting(item.Name())
			itemReport = applyItem(item)
		}

		report.ItemReports = append(report.ItemReports, itemReport)
	}

	return report
}

func checkItem(item Item) ItemReport {
	checkResult, err := item.Check()

	if err != nil {
		return ItemReport{
			ItemName: item.Name(),
			Outcome:  OutcomeFailed,
			Detail:   "could not check: " + err.Error(),
		}
	}

	if checkResult.Status == StatusSkipped {
		return ItemReport{ItemName: item.Name(), Outcome: OutcomeSkipped, Detail: checkResult.Detail}
	}

	if checkResult.Status == StatusMissing {
		return ItemReport{ItemName: item.Name(), Outcome: OutcomeMissing, Detail: checkResult.Detail}
	}

	if checkResult.Status == StatusBlocked {
		return ItemReport{
			ItemName: item.Name(),
			Outcome:  OutcomeBlocked,
			Detail:   checkResult.Detail,
		}
	}

	return ItemReport{ItemName: item.Name(), Outcome: OutcomeOK}
}

func applyItem(item Item) ItemReport {
	err := item.Apply()

	if err != nil {
		return ItemReport{ItemName: item.Name(), Outcome: OutcomeFailed, Detail: err.Error()}
	}

	// Check again instead of trusting Apply. A command can end with "success" and still not
	// have done the job. The old install.sh had exactly this problem: it reported nothing while
	// four packages stayed missing on every run.
	itemReport := checkItem(item)

	if itemReport.Outcome == OutcomeMissing {
		return ItemReport{
			ItemName: item.Name(),
			Outcome:  OutcomeFailed,
			Detail:   "still not in place after installing: " + itemReport.Detail,
		}
	}

	if itemReport.Outcome == OutcomeOK {
		itemReport.Outcome = OutcomeInstalled
	}

	return itemReport
}
