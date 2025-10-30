package csv

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/lukashonok/teamwork-go-test/types"
)

func TestCustomerImporterCsv_ImportData(t *testing.T) {
	tests := []struct {
		name             string
		csvContent       string
		expectedRecords  int
		expectedLogCount int
		validateRecords  func(t *testing.T, records []types.Record)
	}{
		{
			name: "valid CSV with multiple records",
			csvContent: `first_name,last_name,email,gender,ip_address
John,Doe,john@example.com,Male,192.168.1.1
Jane,Smith,jane@test.org,Female,10.0.0.1
Bob,Johnson,bob@company.com,Male,172.16.0.1`,
			expectedRecords:  3,
			expectedLogCount: 1, // только финальное сообщение
			validateRecords: func(t *testing.T, records []types.Record) {
				if records[0].FirstName != "John" || records[0].Email != "john@example.com" {
					t.Errorf("first record mismatch")
				}
				if records[1].FirstName != "Jane" || records[1].Email != "jane@test.org" {
					t.Errorf("second record mismatch")
				}
				if records[2].FirstName != "Bob" || records[2].Email != "bob@company.com" {
					t.Errorf("third record mismatch")
				}
			},
		},
		{
			name:             "empty CSV (only header)",
			csvContent:       `first_name,last_name,email,gender,ip_address`,
			expectedRecords:  0,
			expectedLogCount: 1,
			validateRecords: func(t *testing.T, records []types.Record) {
				if len(records) != 0 {
					t.Errorf("expected no records, got %d", len(records))
				}
			},
		},
		{
			name: "CSV with malformed lines",
			csvContent: `first_name,last_name,email,gender,ip_address
John,Doe,john@example.com,Male,192.168.1.1
Invalid,Line
Jane,Smith,jane@test.org,Female,10.0.0.1`,
			expectedRecords:  2,
			expectedLogCount: 2, // одна ошибка + финальное сообщение
			validateRecords: func(t *testing.T, records []types.Record) {
				if len(records) != 2 {
					t.Errorf("expected 2 valid records, got %d", len(records))
				}
			},
		},
		{
			name: "CSV with special characters",
			csvContent: `first_name,last_name,email,gender,ip_address
Владимир,Петров,vladimir@example.ru,Male,192.168.1.1
José,García,jose@test.es,Male,10.0.0.1`,
			expectedRecords:  2,
			expectedLogCount: 1,
			validateRecords: func(t *testing.T, records []types.Record) {
				if records[0].FirstName != "Владимир" {
					t.Errorf("expected Владимир, got %s", records[0].FirstName)
				}
				if records[1].FirstName != "José" {
					t.Errorf("expected José, got %s", records[1].FirstName)
				}
			},
		},
		{
			name: "CSV with empty fields",
			csvContent: `first_name,last_name,email,gender,ip_address
John,,john@example.com,Male,
,Smith,jane@test.org,,10.0.0.1`,
			expectedRecords:  2,
			expectedLogCount: 1,
			validateRecords: func(t *testing.T, records []types.Record) {
				if records[0].LastName != "" {
					t.Errorf("expected empty LastName")
				}
				if records[1].FirstName != "" {
					t.Errorf("expected empty FirstName")
				}
			},
		},
		{
			name: "CSV with index verification",
			csvContent: `first_name,last_name,email,gender,ip_address
First,User,first@example.com,Male,192.168.1.1
Second,User,second@example.com,Female,10.0.0.1
Third,User,third@example.com,Male,172.16.0.1`,
			expectedRecords:  3,
			expectedLogCount: 1,
			validateRecords: func(t *testing.T, records []types.Record) {
				for i, record := range records {
					if record.Index != i {
						t.Errorf("record %d has wrong index: expected %d, got %d", i, i, record.Index)
					}
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Creating tmp file
			tmpFile := createTempCSV(t, tt.csvContent)
			defer os.Remove(tmpFile)

			// Creating importer
			importer := &CustomerImporterCsv{Path: tmpFile}

			// Create channel for logs
			logStream := make(chan string, 100)
			var logs []string
			go func() {
				for log := range logStream {
					logs = append(logs, log)
				}
			}()

			// Import data
			recordStream := importer.ImportData(logStream)

			// Get All records
			var records []types.Record
			for record := range recordStream {
				records = append(records, record)
			}

			close(logStream)
			time.Sleep(10 * time.Millisecond) // Let time for log stream

			// Checks
			if len(records) != tt.expectedRecords {
				t.Errorf("expected %d records, got %d", tt.expectedRecords, len(records))
			}

			if len(logs) < tt.expectedLogCount {
				t.Errorf("expected at least %d log messages, got %d", tt.expectedLogCount, len(logs))
			}

			// Additional Validation
			if tt.validateRecords != nil {
				tt.validateRecords(t, records)
			}
		})
	}
}

func TestCustomerImporterCsv_NonExistentFile(t *testing.T) {
	importer := &CustomerImporterCsv{Path: "/nonexistent/path/file.csv"}

	logStream := make(chan string, 10)
	var logs []string
	done := make(chan bool)

	go func() {
		for log := range logStream {
			logs = append(logs, log)
		}
		done <- true
	}()

	recordStream := importer.ImportData(logStream)

	// Channel should be empty
	var recordCount int
	for range recordStream {
		recordCount++
	}

	close(logStream)
	<-done

	if recordCount != 0 {
		t.Errorf("expected 0 records from non-existent file, got %d", recordCount)
	}

	if len(logs) == 0 {
		t.Error("expected error log for non-existent file")
	}
}

func TestCustomerImporterCsv_ChannelBuffering(t *testing.T) {
	// Check that channel works async and dnt block
	csvContent := `first_name,last_name,email,gender,ip_address`
	for i := 0; i < 200; i++ {
		csvContent += "\nUser" + strconv.Itoa(i) + ",Test,user@example.com,Male,192.168.1.1"
	}

	tmpFile := createTempCSV(t, csvContent)
	defer os.Remove(tmpFile)

	importer := &CustomerImporterCsv{Path: tmpFile}
	logStream := make(chan string, 100)
	go func() {
		for range logStream {
			// consume logs
		}
	}()

	recordStream := importer.ImportData(logStream)

	// Slow data read
	start := time.Now()
	count := 0
	for range recordStream {
		count++
		time.Sleep(1 * time.Millisecond)
	}
	duration := time.Since(start)

	close(logStream)

	if count != 200 {
		t.Errorf("expected 200 records, got %d", count)
	}

	// Проверяем, что импорт не блокировался
	t.Logf("Import took %v for %d records", duration, count)
}

// Additional Function for creating tmp csv
func createTempCSV(t *testing.T, content string) string {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.csv")

	err := os.WriteFile(tmpFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	return tmpFile
}

func BenchmarkCustomerImporterCsv(b *testing.B) {
	benchmarks := []struct {
		name        string
		recordCount int
	}{
		{"1K_records", 1000},
		{"10K_records", 10000},
		{"100K_records", 100000},
		{"500K_records", 500000},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			// New file with generated data
			tmpFile := createBenchmarkCSV(b, bm.recordCount)
			defer os.Remove(tmpFile)

			importer := &CustomerImporterCsv{Path: tmpFile}

			b.ResetTimer()
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				recordStream := importer.ImportData(nil)

				// Read All data
				count := 0
				for range recordStream {
					count++
				}
			}
		})
	}
}

func createBenchmarkCSV(b *testing.B, recordCount int) string {
	b.Helper()

	tmpDir := b.TempDir()
	tmpFile := filepath.Join(tmpDir, "benchmark.csv")

	file, err := os.Create(tmpFile)
	if err != nil {
		b.Fatalf("failed to create benchmark file: %v", err)
	}
	defer file.Close()

	// Пишем заголовок
	file.WriteString("first_name,last_name,email,gender,ip_address\n")

	// Пишем записи
	for i := 0; i < recordCount; i++ {
		line := fmt.Sprintf("User%d,Test%d,user%d@example%d.com,Male,192.168.%d.%d\n",
			i, i, i, i%100, i/256, i%256)
		file.WriteString(line)
	}

	return tmpFile
}
