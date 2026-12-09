package displaylayout

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// shippedLaptopPrimaryListFilePath is the list the watcher really uses, seen from this folder.
const shippedLaptopPrimaryListFilePath = "../../linux/display-layout-watcher/" +
	"laptop-primary-monitors.json"

func assertInvalidLaptopPrimaryList(t *testing.T, listText string, wantedProblemPart string) {
	t.Helper()

	_, err := ParseLaptopPrimaryModels([]byte(listText))

	var invalidListError InvalidLaptopPrimaryListError

	if !errors.As(err, &invalidListError) {
		t.Fatalf("InvalidLaptopPrimaryListError was expected, but got %v", err)
	}

	if !strings.Contains(invalidListError.Problem, wantedProblemPart) {
		t.Errorf(
			"the problem is %q, wanted it to contain %q",
			invalidListError.Problem, wantedProblemPart,
		)
	}
}

func TestParseLaptopPrimaryModelsReadsEveryMonitor(t *testing.T) {
	laptopPrimaryModels, err := ParseLaptopPrimaryModels([]byte(`{
		"monitors": [
			{"vendor": "XMI", "product": "Mi Monitor", "note": "work"},
			{"vendor": "POL", "product": "POLYTRON"}
		]
	}`))

	if err != nil {
		t.Fatalf("the list should be accepted, but got %v", err)
	}

	wantedFirstModel := MonitorModel{Vendor: "XMI", Product: "Mi Monitor", Note: "work"}
	wantedSecondModel := MonitorModel{Vendor: "POL", Product: "POLYTRON"}
	isAsWanted := len(laptopPrimaryModels) == 2 &&
		laptopPrimaryModels[0] == wantedFirstModel &&
		laptopPrimaryModels[1] == wantedSecondModel

	if !isAsWanted {
		t.Errorf("the monitor models are %+v", laptopPrimaryModels)
	}
}

func TestParseLaptopPrimaryModelsAcceptsAnEmptyList(t *testing.T) {
	laptopPrimaryModels, err := ParseLaptopPrimaryModels([]byte(`{"monitors": []}`))

	if err != nil || len(laptopPrimaryModels) != 0 {
		t.Errorf(
			"an empty list should give no monitor models and no error, but got %+v and %v",
			laptopPrimaryModels, err,
		)
	}
}

func TestParseLaptopPrimaryModelsRejectsAMisspelledField(t *testing.T) {
	assertInvalidLaptopPrimaryList(
		t,
		`{"monitors": [{"vender": "XMI", "product": "Mi Monitor"}]}`,
		"vender",
	)
}

func TestParseLaptopPrimaryModelsRejectsAMonitorWithoutAProduct(t *testing.T) {
	assertInvalidLaptopPrimaryList(
		t,
		`{"monitors": [
			{"vendor": "XMI", "product": "Mi Monitor"},
			{"vendor": "POL"}
		]}`,
		`monitor 2: "vendor" and "product" must both be filled`,
	)
}

func TestParseLaptopPrimaryModelsRejectsTextThatIsNotJSON(t *testing.T) {
	assertInvalidLaptopPrimaryList(t, `monitors: none`, "invalid character")
}

// The watcher reads this file at every start. A mistake in it would stop the watcher, so the
// file itself is checked here. An empty list is valid.
func TestShippedLaptopPrimaryListIsValid(t *testing.T) {
	listText, err := os.ReadFile(shippedLaptopPrimaryListFilePath)

	if err != nil {
		t.Fatalf("could not read %s: %v", shippedLaptopPrimaryListFilePath, err)
	}

	_, err = ParseLaptopPrimaryModels(listText)

	if err != nil {
		t.Fatalf("%s is not valid: %v", shippedLaptopPrimaryListFilePath, err)
	}
}
