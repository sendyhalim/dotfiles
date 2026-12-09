package main

import (
	"fmt"
	"io"

	"github.com/sendyhalim/dotfiles/internal/setup"
)

// reportedOutcomes is the order the summary line counts the outcomes in.
var reportedOutcomes = []setup.Outcome{
	setup.OutcomeOK,
	setup.OutcomeInstalled,
	setup.OutcomeSkipped,
	setup.OutcomeMissing,
	setup.OutcomeBlocked,
	setup.OutcomeFailed,
}

// writeReport prints one line per item and a summary line with the count of each outcome.
func writeReport(output io.Writer, report setup.Report) {
	countByOutcome := map[setup.Outcome]int{}

	for _, itemReport := range report.ItemReports {
		countByOutcome[itemReport.Outcome]++
		// %-11s pads the tag to 11 characters, the length of "[installed]", so the item names
		// line up in one column.
		line := fmt.Sprintf("%-11s %s", "["+string(itemReport.Outcome)+"]", itemReport.ItemName)

		if itemReport.Detail != "" {
			line += ": " + itemReport.Detail
		}

		fmt.Fprintln(output, line)
	}

	summary := "Summary:"

	for _, outcome := range reportedOutcomes {
		summary += fmt.Sprintf(" %d %s,", countByOutcome[outcome], outcome)
	}

	// Cuts the comma after the last count.
	fmt.Fprintln(output, summary[:len(summary)-1]+".")
}
