package displaylayout

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// MonitorModel names one monitor model on the laptop-primary list. With a monitor of a listed
// model plugged in, the laptop screen stays the primary screen. The external monitor still goes
// above the laptop screen.
type MonitorModel struct {
	// Vendor and Product identify the model, exactly as `gdctl show` prints them, for example
	// "XMI" and "Mi Monitor". The serial number is left out on purpose, so every unit of the
	// model matches.
	Vendor  string `json:"vendor"`
	Product string `json:"product"`
	// Note is free text for the person reading the list, for example "The monitors at work.".
	// The watcher ignores it.
	Note string `json:"note"`
}

// laptopPrimaryListFile is the shape of the JSON file that holds the laptop-primary list.
type laptopPrimaryListFile struct {
	Monitors []MonitorModel `json:"monitors"`
}

// InvalidLaptopPrimaryListError means the laptop-primary list cannot be used. Problem says what
// to fix.
type InvalidLaptopPrimaryListError struct {
	Problem string
}

func (err InvalidLaptopPrimaryListError) Error() string {
	return "the laptop-primary monitor list is not valid: " + err.Problem
}

// ParseLaptopPrimaryModels reads the text of the laptop-primary list. An empty list is fine: it
// means every external monitor becomes the primary screen. It returns
// InvalidLaptopPrimaryListError for anything that would make an entry silently match nothing,
// such as a misspelled field name.
func ParseLaptopPrimaryModels(listText []byte) ([]MonitorModel, error) {
	decoder := json.NewDecoder(bytes.NewReader(listText))
	// Without this, a misspelled field such as "vender" would be ignored without any message,
	// and the entry would be read as having no vendor.
	decoder.DisallowUnknownFields()

	var file laptopPrimaryListFile

	err := decoder.Decode(&file)

	if err != nil {
		return nil, InvalidLaptopPrimaryListError{Problem: err.Error()}
	}

	for index, monitorModel := range file.Monitors {
		if monitorModel.Vendor == "" || monitorModel.Product == "" {
			// Entries are counted from 1 in the message, the way a person counts them in the
			// file.
			problem := fmt.Sprintf(`monitor %d: "vendor" and "product" must both be filled`, index+1)

			return nil, InvalidLaptopPrimaryListError{Problem: problem}
		}
	}

	return file.Monitors, nil
}

// isLaptopPrimaryModel says whether the monitor's model is on the laptop-primary list.
func isLaptopPrimaryModel(laptopPrimaryModels []MonitorModel, monitor model.Monitor) bool {
	for _, laptopPrimaryModel := range laptopPrimaryModels {
		isSameModel := laptopPrimaryModel.Vendor == monitor.Vendor &&
			laptopPrimaryModel.Product == monitor.Product

		if isSameModel {
			return true
		}
	}

	return false
}
