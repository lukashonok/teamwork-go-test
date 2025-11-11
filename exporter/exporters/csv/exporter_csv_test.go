package csv

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/lukashonok/teamwork-go-test/types"
)

func TestExporterCsv_ExportData(t *testing.T) {
	tests := []struct {
		name             string
		records          []types.ProcessedRecord
		expectedLines    []string
		expectedLogCount int
	}{
		{
			name: "basic export",
			records: []types.ProcessedRecord{
				{Domain: "example.com", CustomerQuantity: 100},
				{Domain: "test.org", CustomerQuantity: 50},
			},
			expectedLines: []string{
				"domain,customer_quantity",
				"example.com,100",
				"test.org,50",
			},
			expectedLogCount: 1,
		},
		{
			name:    "empty records",
			records: []types.ProcessedRecord{},
			expectedLines: []string{
				"domain,customer_quantity",
			},
			expectedLogCount: 1,
		},
		{
			name: "single record",
			records: []types.ProcessedRecord{
				{Domain: "single.com", CustomerQuantity: 1},
			},
			expectedLines: []string{
				"domain,customer_quantity",
				"single.com,1",
			},
			expectedLogCount: 1,
		},
		{
			name: "large numbers",
			records: []types.ProcessedRecord{
				{Domain: "popular.com", CustomerQuantity: 9999999999},
				{Domain: "huge.com", CustomerQuantity: 18446744073709551615}, // max uint64
			},
			expectedLines: []string{
				"domain,customer_quantity",
				"popular.com,9999999999",
				"huge.com,18446744073709551615",
			},
			expectedLogCount: 1,
		},
		{
			name: "domains with special characters",
			records: []types.ProcessedRecord{
				{Domain: "example-test.com", CustomerQuantity: 10},
				{Domain: "sub.domain.org", CustomerQuantity: 20},
				{Domain: "test_domain.net", CustomerQuantity: 30},
			},
			expectedLines: []string{
				"domain,customer_quantity",
				"example-test.com,10",
				"sub.domain.org,20",
				"test_domain.net,30",
			},
			expectedLogCount: 1,
		},
		{
			name: "zero quantities",
			records: []types.ProcessedRecord{
				{Domain: "zero.com", CustomerQuantity: 0},
				{Domain: "also-zero.com", CustomerQuantity: 0},
			},
			expectedLines: []string{
				"domain,customer_quantity",
				"zero.com,0",
				"also-zero.com,0",
			},
			expectedLogCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Buffer for output
			var output bytes.Buffer
			exporter := &ExporterCsv{Output: &output}

			// Channel for logs
			logStream := make(chan string, 100)
			var logs []string
			done := make(chan bool)
			go func() {
				for log := range logStream {
					logs = append(logs, log)
				}
				done <- true
			}()

			// Export data
			exporter.ExportData(tt.records, logStream)

			close(logStream)
			<-done

			// Check output
			outputStr := output.String()
			lines := strings.Split(strings.TrimSpace(outputStr), "\n")

			if len(lines) != len(tt.expectedLines) {
				t.Errorf("expected %d lines, got %d", len(tt.expectedLines), len(lines))
				t.Logf("Output:\n%s", outputStr)
			}

			for i, expectedLine := range tt.expectedLines {
				if i >= len(lines) {
					t.Errorf("missing line %d: expected '%s'", i, expectedLine)
					continue
				}
				actualLine := strings.TrimSpace(lines[i])
				if actualLine != expectedLine {
					t.Errorf("line %d mismatch:\nexpected: %s\ngot:      %s", i, expectedLine, actualLine)
				}
			}

			// Check logs
			if len(logs) != tt.expectedLogCount {
				t.Errorf("expected %d log messages, got %d", tt.expectedLogCount, len(logs))
			}
		})
	}
}

func TestExporterCsv_LargeDataset(t *testing.T) {
	// Test with big amount of data
	recordCount := 10000
	records := make([]types.ProcessedRecord, recordCount)
	for i := 0; i < recordCount; i++ {
		records[i] = types.ProcessedRecord{
			Domain:           "example" + strconv.Itoa(i) + ".com",
			CustomerQuantity: uint64(i),
		}
	}

	var output bytes.Buffer
	exporter := &ExporterCsv{Output: &output}
	logStream := make(chan string, 10)
	go func() {
		for range logStream {
			// consume logs
		}
	}()

	exporter.ExportData(records, logStream)
	close(logStream)

	// Lines count (header + records)
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	expectedLines := recordCount + 1 // +1 for header

	if len(lines) != expectedLines {
		t.Errorf("expected %d lines, got %d", expectedLines, len(lines))
	}

	// Check head
	if lines[0] != "domain,customer_quantity" {
		t.Errorf("incorrect header: %s", lines[0])
	}
}

func TestExporterCsv_NilLogStream(t *testing.T) {
	// Check that export works without logStream
	records := []types.ProcessedRecord{
		{Domain: "example.com", CustomerQuantity: 100},
	}

	var output bytes.Buffer
	exporter := &ExporterCsv{Output: &output}

	// No panic on nil logStream
	exporter.ExportData(records, nil)

	// Check that data was written anyway
	outputStr := output.String()
	if !strings.Contains(outputStr, "example.com") {
		t.Error("data was not exported when logStream is nil")
	}
}

func TestExporterCsv_CSVFormatting(t *testing.T) {
	// Check validity of CSV
	records := []types.ProcessedRecord{
		{Domain: "test.com", CustomerQuantity: 123},
	}

	var output bytes.Buffer
	exporter := &ExporterCsv{Output: &output}

	logStream := make(chan string, 10)
	go func() {
		for range logStream {
		}
	}()

	exporter.ExportData(records, logStream)
	close(logStream)

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")

	// Check spaces
	if lines[1] != "test.com,123" {
		t.Errorf("incorrect CSV formatting: got '%s'", lines[1])
	}
}

func TestExporterCsv_OutputBuffering(t *testing.T) {
	// Check Flush
	records := make([]types.ProcessedRecord, 100)
	for i := 0; i < 100; i++ {
		records[i] = types.ProcessedRecord{
			Domain:           "domain" + strconv.Itoa(i) + ".com",
			CustomerQuantity: uint64(i * 10),
		}
	}

	var output bytes.Buffer
	exporter := &ExporterCsv{Output: &output}

	logStream := make(chan string, 10)
	go func() {
		for range logStream {
		}
	}()

	exporter.ExportData(records, logStream)
	close(logStream)

	// After ExportData all data should be in buffer
	outputStr := output.String()
	lines := strings.Split(strings.TrimSpace(outputStr), "\n")

	if len(lines) != 101 { // 100 records + 1 header
		t.Errorf("expected 101 lines, got %d", len(lines))
	}
}

func BenchmarkExporterCsv(b *testing.B) {
	benchmarks := []struct {
		name        string
		recordCount int
	}{
		{"100_records", 100},
		{"1K_records", 1000},
		{"10K_records", 10000},
		{"100K_records", 100000},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			// Creating Data
			records := make([]types.ProcessedRecord, bm.recordCount)
			for i := 0; i < bm.recordCount; i++ {
				records[i] = types.ProcessedRecord{
					Domain:           fmt.Sprintf("example%d.com", i),
					CustomerQuantity: uint64(i * 10),
				}
			}

			b.ResetTimer()
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				// Use io.Discard for removing hard output to buffer
				exporter := &ExporterCsv{Output: io.Discard}
				exporter.ExportData(records, nil)
			}
		})
	}
}
