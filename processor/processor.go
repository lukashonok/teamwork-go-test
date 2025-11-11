package processor

import (
	"fmt"

	"github.com/lukashonok/teamwork-go-test/processor/processors"
	"github.com/lukashonok/teamwork-go-test/types"
)

type Processor interface {
	ProcessData(inputStream <-chan types.Record, logStream chan<- string, options types.ProcessorOptions) []types.ProcessedRecord
}

func NewProcessor(mode string) (Processor, error) {
	switch mode {
	case "domain":
		return &processors.DomainCounterProcessor{}, nil
	default:
		return nil, fmt.Errorf("invalid extension provided")
	}
}
