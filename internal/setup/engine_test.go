package setup

import (
	"errors"
	"strings"
	"testing"
)

// fakeItem is an item whose state the test sets directly.
type fakeItem struct {
	name   string
	status Status
	// statusAfterApply is what Check answers once Apply ran without an error.
	statusAfterApply Status
	checkError       error
	applyError       error
}

func (item *fakeItem) Name() string {
	return item.name
}

func (item *fakeItem) Check() (CheckResult, error) {
	if item.checkError != nil {
		return CheckResult{}, item.checkError
	}

	if item.status == StatusInPlace {
		return resultInPlace(), nil
	}

	return CheckResult{Status: item.status, Detail: "detail of " + item.name}, nil
}

func (item *fakeItem) Apply() error {
	if item.applyError != nil {
		return item.applyError
	}

	item.status = item.statusAfterApply

	return nil
}

func assertOutcomes(t *testing.T, report Report, wantedOutcomes []Outcome) {
	t.Helper()

	outcomes := []Outcome{}

	for _, itemReport := range report.ItemReports {
		outcomes = append(outcomes, itemReport.Outcome)
	}

	if len(outcomes) != len(wantedOutcomes) {
		t.Fatalf("outcomes are %v, wanted %v", outcomes, wantedOutcomes)
	}

	for index, wantedOutcome := range wantedOutcomes {
		if outcomes[index] != wantedOutcome {
			t.Fatalf("outcomes are %v, wanted %v", outcomes, wantedOutcomes)
		}
	}
}

func installQuietly(items []Item) Report {
	return Install(InstallInput{Items: items, OnItemInstallStarting: ignoreItemInstallStarting})
}

func TestHealthcheckReportsEachItemAndChangesNothing(t *testing.T) {
	missingItem := &fakeItem{name: "missing", status: StatusMissing, statusAfterApply: StatusInPlace}
	items := []Item{
		&fakeItem{name: "in place", status: StatusInPlace},
		missingItem,
		&fakeItem{name: "skipped", status: StatusSkipped},
		&fakeItem{name: "broken", checkError: errors.New("permission denied")},
	}

	report := Healthcheck(items)

	assertOutcomes(t, report, []Outcome{OutcomeOK, OutcomeMissing, OutcomeSkipped, OutcomeFailed})

	if !report.HasProblem() {
		t.Error("a report with a missing item should have a problem")
	}

	if report.ItemReports[3].Detail != "could not check: permission denied" {
		t.Errorf("detail of the broken item is %q", report.ItemReports[3].Detail)
	}

	// Had Healthcheck called Apply, this item would be in place now.
	assertStatus(t, missingItem, StatusMissing)
}

func TestHealthcheckHasNoProblemWhenItemsAreInPlaceOrSkipped(t *testing.T) {
	report := Healthcheck([]Item{
		&fakeItem{name: "in place", status: StatusInPlace},
		&fakeItem{name: "skipped", status: StatusSkipped},
	})

	if report.HasProblem() {
		t.Error("in place and skipped items are not a problem")
	}
}

func TestInstallPutsMissingItemsInPlace(t *testing.T) {
	report := installQuietly([]Item{
		&fakeItem{name: "in place", status: StatusInPlace},
		&fakeItem{name: "missing", status: StatusMissing, statusAfterApply: StatusInPlace},
		&fakeItem{name: "skipped", status: StatusSkipped},
	})

	assertOutcomes(t, report, []Outcome{OutcomeOK, OutcomeInstalled, OutcomeSkipped})

	if report.HasProblem() {
		t.Error("an install that fixed everything has no problem")
	}
}

func TestInstallAnnouncesOnlyTheItemsItInstalls(t *testing.T) {
	announcedItemNames := []string{}

	Install(InstallInput{
		Items: []Item{
			&fakeItem{name: "in place", status: StatusInPlace},
			&fakeItem{name: "missing", status: StatusMissing, statusAfterApply: StatusInPlace},
			&fakeItem{name: "skipped", status: StatusSkipped},
			&fakeItem{name: "broken", status: StatusMissing, applyError: errors.New("no network")},
		},
		OnItemInstallStarting: func(itemName string) {
			announcedItemNames = append(announcedItemNames, itemName)
		},
	})

	if strings.Join(announcedItemNames, ",") != "missing,broken" {
		t.Errorf("announced items are %v, wanted [missing broken]", announcedItemNames)
	}
}

func TestInstallRunASecondTimeInstallsNothing(t *testing.T) {
	items := []Item{
		&fakeItem{name: "missing", status: StatusMissing, statusAfterApply: StatusInPlace},
	}

	installQuietly(items)
	secondReport := installQuietly(items)

	assertOutcomes(t, secondReport, []Outcome{OutcomeOK})
}

func TestInstallKeepsGoingAfterOneItemFails(t *testing.T) {
	report := installQuietly([]Item{
		&fakeItem{name: "broken", status: StatusMissing, applyError: errors.New("no network")},
		&fakeItem{name: "missing", status: StatusMissing, statusAfterApply: StatusInPlace},
	})

	assertOutcomes(t, report, []Outcome{OutcomeFailed, OutcomeInstalled})

	if report.ItemReports[0].Detail != "no network" {
		t.Errorf("detail of the failed item is %q", report.ItemReports[0].Detail)
	}

	if !report.HasProblem() {
		t.Error("a report with a failed item should have a problem")
	}
}

func TestInstallFailsAnItemThatIsStillMissingAfterApply(t *testing.T) {
	report := installQuietly([]Item{
		&fakeItem{name: "stubborn", status: StatusMissing, statusAfterApply: StatusMissing},
	})

	assertOutcomes(t, report, []Outcome{OutcomeFailed})

	wantedDetail := "still not in place after installing: detail of stubborn"

	if report.ItemReports[0].Detail != wantedDetail {
		t.Errorf("detail is %q, wanted %q", report.ItemReports[0].Detail, wantedDetail)
	}
}

func TestHealthcheckReportsABlockedItemAsAProblem(t *testing.T) {
	report := Healthcheck([]Item{
		&fakeItem{name: "in place", status: StatusInPlace},
		&fakeItem{name: "blocked", status: StatusBlocked},
	})

	assertOutcomes(t, report, []Outcome{OutcomeOK, OutcomeBlocked})

	if !report.HasProblem() {
		t.Error("a report with a blocked item should have a problem")
	}

	if report.ItemReports[1].Detail != "detail of blocked" {
		t.Errorf("detail of the blocked item is %q", report.ItemReports[1].Detail)
	}
}

func TestInstallDoesNotTouchABlockedItem(t *testing.T) {
	announcedItemNames := []string{}
	// Had Install called Apply, this item would be in place afterwards.
	blockedItem := &fakeItem{
		name: "blocked", status: StatusBlocked, statusAfterApply: StatusInPlace,
	}

	report := Install(InstallInput{
		Items: []Item{
			blockedItem,
			&fakeItem{name: "missing", status: StatusMissing, statusAfterApply: StatusInPlace},
		},
		OnItemInstallStarting: func(itemName string) {
			announcedItemNames = append(announcedItemNames, itemName)
		},
	})

	// The blocked item does not stop the item after it.
	assertOutcomes(t, report, []Outcome{OutcomeBlocked, OutcomeInstalled})
	assertStatus(t, blockedItem, StatusBlocked)

	if strings.Join(announcedItemNames, ",") != "missing" {
		t.Errorf("announced items are %v, wanted [missing]", announcedItemNames)
	}

	if !report.HasProblem() {
		t.Error("a report with a blocked item should have a problem")
	}
}

func TestReportHasOutcomeOnlyForOutcomesThatHappened(t *testing.T) {
	report := Healthcheck([]Item{
		&fakeItem{name: "missing", status: StatusMissing},
	})

	if !report.HasOutcome(OutcomeMissing) {
		t.Error("the report has a missing item")
	}

	if report.HasOutcome(OutcomeBlocked) {
		t.Error("the report has no blocked item")
	}
}
