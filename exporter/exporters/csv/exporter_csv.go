package csv

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"github.com/lukashonok/teamwork-go-test/types"
)

type ExporterCsv struct {
	Output io.Writer
}

func (ex *ExporterCsv) ExportData(domainStream []types.ProcessedRecord, logStream chan<- string) {
	writer := csv.NewWriter(ex.Output)
	defer writer.Flush()

	log := func(msg string) {
		if logStream != nil {
			logStream <- msg
		}
	}

	// Write header
	if err := writer.Write([]string{"domain", "customer_quantity"}); err != nil {
		log(fmt.Sprintf("error writing CSV header: %v", err))
		return
	}

	// Write each record
	for _, record := range domainStream {
		line := []string{
			record.Domain,
			strconv.FormatUint(record.CustomerQuantity, 10),
		}

		if err := writer.Write(line); err != nil {
			log(fmt.Sprintf("error writing domain %s: %v", record.Domain, err))
			continue
		}
	}

	log(fmt.Sprintf("- Successfully wrote %d processed records as CSV", len(domainStream)))
}
