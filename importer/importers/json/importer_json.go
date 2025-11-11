package json

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/lukashonok/teamwork-go-test/types"
)

type CustomerImporterJson struct {
	Path string
}

func (ci CustomerImporterJson) ImportData(logStream chan<- string) <-chan types.Record {
	log := func(msg string) {
		if logStream != nil {
			logStream <- msg
		}
	}

	outputStream := make(chan types.Record, 100)

	go func() {
		defer close(outputStream)

		file, err := os.Open(ci.Path)
		if err != nil {
			log(fmt.Sprintf("error opening file %s: %v", ci.Path, err))
			return
		}
		defer file.Close()

		var records []types.Record
		if err := json.NewDecoder(file).Decode(&records); err != nil {
			log(fmt.Sprintf("error decoding JSON file %s: %v", ci.Path, err))
			return
		}

		for i, rec := range records {
			rec.Index = i
			outputStream <- rec
		}

		log(fmt.Sprintf("- Finished reading JSON file: %s, %d records processed", ci.Path, len(records)))
	}()

	return outputStream
}
