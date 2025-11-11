package json

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/lukashonok/teamwork-go-test/types"
)

type ExporterJson struct {
	Output io.Writer
}

func (ex *ExporterJson) ExportData(domainStream []types.ProcessedRecord, logStream chan<- string) {
	log := func(msg string) {
		if logStream != nil {
			logStream <- msg
		}
	}

	encoder := json.NewEncoder(ex.Output)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(domainStream); err != nil {
		log(fmt.Sprintf("error encoding JSON: %v", err))
		return
	}

	log(fmt.Sprintf("- Successfully wrote %d processed records as JSON", len(domainStream)))
}
