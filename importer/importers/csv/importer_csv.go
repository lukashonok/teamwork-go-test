package csv

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"

	"github.com/lukashonok/teamwork-go-test/types"
)

type CustomerImporterCsv struct {
	Path string
}

func (ci CustomerImporterCsv) ImportData(logStream chan<- string) <-chan types.Record {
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

		reader := csv.NewReader(file)

		// Skip header
		if _, err := reader.Read(); err != nil {
			log(fmt.Sprintf("error reading header: %v", err))
			return
		}

		index := 0
		for {
			record, err := reader.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				log(fmt.Sprintf("error reading record: %v", err))
				continue
			}

			if len(record) < 5 {
				log(fmt.Sprintf("malformed line #%d: %v", index+1, record))
				continue
			}

			outputStream <- types.Record{
				FirstName: record[0],
				LastName:  record[1],
				Email:     record[2],
				Gender:    record[3],
				IpAddress: record[4],
				Index:     index,
			}
			index++
		}

		log(fmt.Sprintf("- Finished reading file: %s, %d records processed\n", ci.Path, index))
	}()

	return outputStream
}
