package exporter

import (
	"fmt"
	"io"

	"github.com/lukashonok/teamwork-go-test/exporter/exporters/csv"
	"github.com/lukashonok/teamwork-go-test/exporter/exporters/json"
	"github.com/lukashonok/teamwork-go-test/types"
)

type Exporter interface {
	ExportData(domainStream []types.ProcessedRecord, logStream chan<- string)
}

func NewExporter(extension string, output io.Writer) (Exporter, error) {
	switch extension {
	case "csv":
		return &csv.ExporterCsv{Output: output}, nil
	case "json":
		return &json.ExporterJson{Output: output}, nil
	default:
		return nil, fmt.Errorf("invalid extension provided")
	}
}
