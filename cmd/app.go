package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/lukashonok/teamwork-go-test/exporter"
	"github.com/lukashonok/teamwork-go-test/importer"
	"github.com/lukashonok/teamwork-go-test/processor"
	"github.com/lukashonok/teamwork-go-test/types"
	"github.com/urfave/cli/v3"
)

func Run() error {
	app := &cli.Command{
		Name:   "customerimporter",
		Usage:  "Read customers from CSV and count email domains",
		Flags:  Flags,
		Action: Action,
	}

	return app.Run(context.Background(), os.Args)
}

func defaultLogFile() string {
	ts := time.Now().Format("20060102_150405")
	return fmt.Sprintf("./logs/%s.log", ts)
}

func defaultOutputFile() string {
	return "./output"
}

func Action(ctx context.Context, cmd *cli.Command) error {
	inputFile := cmd.String("inputFile")
	outputFile := cmd.String("outputFile")
	logFile := cmd.String("logFile")
	sort := cmd.String("sort")
	extensionFrom := cmd.String("extension-from")
	extensionTo := cmd.String("extension-to")
	mode := cmd.String("mode")

	// Opening output file for write
	var outputWriter io.Writer = os.Stderr
	if outputFile != "" {
		openedOutputFile, err := os.OpenFile(outputFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
		if err != nil {
			return err
		}
		defer openedOutputFile.Close()
		outputWriter = openedOutputFile
	}

	// 0. Log stream for errors or other logs
	openedLogFile, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
	if err != nil {
		return err
	}
	defer openedLogFile.Close()
	logStream := make(chan string, 100)
	defer close(logStream)
	go func() {
		for log := range logStream {
			openedLogFile.Write(fmt.Append([]byte(log), "\r\n"))
		}
	}()

	logStream <- "- Starting processing data"
	logStream <- "inputFile: " + inputFile
	logStream <- "outputFile: " + outputFile
	logStream <- "logFile: " + logFile
	logStream <- "sort: " + sort
	logStream <- "extension-from: " + extensionFrom
	logStream <- "extension-to: " + extensionTo
	logStream <- "mode: " + mode
	logStream <- "\r\n"

	// 1. Creating Importer with chan for reading
	dataImporter, err := importer.NewImporter(extensionFrom, inputFile)
	if err != nil {
		return err
	}
	dataChannel := dataImporter.ImportData(logStream)

	// 2. Creating Processor for data
	dataProcessor, err := processor.NewProcessor(mode)
	if err != nil {
		return err
	}
	processedData := dataProcessor.ProcessData(dataChannel, logStream, types.ProcessorOptions{Sort: &sort})

	// 3. Creating Exporter for writing result
	dataExporter, err := exporter.NewExporter(extensionTo, outputWriter)
	if err != nil {
		return err
	}
	dataExporter.ExportData(processedData, logStream)

	return nil
}
