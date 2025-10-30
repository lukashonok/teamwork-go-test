// cmd/app_test.go
package cmd

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"
)

func TestAction_FullWorkflow(t *testing.T) {
	tests := []struct {
		name             string
		inputCSV         string
		flags            map[string]string
		expectedDomains  []string
		shouldContain    []string
		shouldNotContain []string
	}{
		{
			name: "basic CSV processing with domain counting",
			inputCSV: `first_name,last_name,email,gender,ip_address
John,Doe,john@example.com,Male,192.168.1.1
Jane,Smith,jane@example.com,Female,10.0.0.1
Bob,Johnson,bob@test.org,Male,172.16.0.1`,
			flags: map[string]string{
				"sort":           "+name",
				"extension-from": "csv",
				"extension-to":   "csv",
				"mode":           "domain",
			},
			expectedDomains: []string{"example.com", "test.org"},
			shouldContain:   []string{"domain,customer_quantity", "example.com,2", "test.org,1"},
		},
		{
			name: "CSV with invalid emails",
			inputCSV: `first_name,last_name,email,gender,ip_address
Valid,User,valid@example.com,Male,1.1.1.1
Invalid,User1,invalid-email,Female,2.2.2.2
Invalid,User2,@no-local.com,Male,3.3.3.3
Valid,User2,another@example.com,Female,4.4.4.4`,
			flags: map[string]string{
				"sort":           "+count",
				"extension-from": "csv",
				"extension-to":   "csv",
				"mode":           "domain",
			},
			expectedDomains: []string{"example.com"},
			shouldContain:   []string{"example.com,2"},
		},
		{
			name: "sorting by count descending",
			inputCSV: `first_name,last_name,email,gender,ip_address
User1,Test,user1@popular.com,Male,1.1.1.1
User2,Test,user2@popular.com,Female,2.2.2.2
User3,Test,user3@popular.com,Male,3.3.3.3
User4,Test,user4@rare.com,Female,4.4.4.4`,
			flags: map[string]string{
				"sort":           "-count",
				"extension-from": "csv",
				"extension-to":   "csv",
				"mode":           "domain",
			},
			shouldContain: []string{"popular.com,3"},
		},
		{
			name: "case insensitive domain handling",
			inputCSV: `first_name,last_name,email,gender,ip_address
User1,Test,user1@Example.COM,Male,1.1.1.1
User2,Test,user2@example.com,Female,2.2.2.2
User3,Test,user3@EXAMPLE.COM,Male,3.3.3.3`,
			flags: map[string]string{
				"sort":           "+name",
				"extension-from": "csv",
				"extension-to":   "csv",
				"mode":           "domain",
			},
			shouldContain: []string{"example.com,3"},
		},
		{
			name: "empty and whitespace emails",
			inputCSV: `first_name,last_name,email,gender,ip_address
User1,Test,,Male,1.1.1.1
User2,Test,   ,Female,2.2.2.2
User3,Test,valid@example.com,Male,3.3.3.3`,
			flags: map[string]string{
				"sort":           "+name",
				"extension-from": "csv",
				"extension-to":   "csv",
				"mode":           "domain",
			},
			shouldContain: []string{"example.com,1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Tmp files
			tmpDir := t.TempDir()
			inputFile := filepath.Join(tmpDir, "input.csv")
			outputFile := filepath.Join(tmpDir, "output.csv")
			logFile := filepath.Join(tmpDir, "test.log")

			// Enter data
			err := os.WriteFile(inputFile, []byte(tt.inputCSV), 0644)
			if err != nil {
				t.Fatalf("failed to create input file: %v", err)
			}

			// Creating command with flags
			app := &cli.Command{
				Name:   "customerimporter",
				Flags:  Flags,
				Action: Action,
			}

			args := []string{
				"customerimporter",
				"-i", inputFile,
				"-o", outputFile,
				"--logFile", logFile,
			}

			// Additional flags
			for key, value := range tt.flags {
				args = append(args, "--"+key, value)
			}

			// Run command
			err = app.Run(context.Background(), args)
			if err != nil {
				t.Fatalf("Action failed: %v", err)
			}

			// Check output file
			output, err := os.ReadFile(outputFile)
			if err != nil {
				t.Fatalf("failed to read output file: %v", err)
			}

			outputStr := string(output)

			// Check expected lines
			for _, expected := range tt.shouldContain {
				if !strings.Contains(outputStr, expected) {
					t.Errorf("output should contain '%s'\nGot:\n%s", expected, outputStr)
				}
			}

			// Check ignoring unneccesary lines
			for _, unexpected := range tt.shouldNotContain {
				if strings.Contains(outputStr, unexpected) {
					t.Errorf("output should not contain '%s'\nGot:\n%s", unexpected, outputStr)
				}
			}

			// Check log file
			logContent, err := os.ReadFile(logFile)
			if err != nil {
				t.Fatalf("failed to read log file: %v", err)
			}

			if len(logContent) == 0 {
				t.Error("log file is empty")
			}

			logStr := string(logContent)
			if !strings.Contains(logStr, "Starting processing data") {
				t.Error("log should contain 'Starting processing data'")
			}
		})
	}
}

func TestAction_WithTestData(t *testing.T) {
	// Тест с реальным файлом test_data.csv из проекта
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "output.csv")
	logFile := filepath.Join(tmpDir, "test.log")

	app := &cli.Command{
		Name:   "customerimporter",
		Flags:  Flags,
		Action: Action,
	}

	args := []string{
		"customerimporter",
		"-i", "test/test_data.csv", // путь к реальному файлу
		"-o", outputFile,
		"--logFile", logFile,
		"-s", "-count",
	}

	err := app.Run(context.Background(), args)
	if err != nil {
		t.Fatalf("Action failed: %v", err)
	}

	// Проверяем что файл создан
	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	outputStr := string(output)

	// Проверяем структуру CSV
	lines := strings.Split(strings.TrimSpace(outputStr), "\n")
	if len(lines) < 2 {
		t.Errorf("expected at least 2 lines (header + data), got %d", len(lines))
	}

	// Проверяем заголовок
	if lines[0] != "domain,customer_quantity" {
		t.Errorf("incorrect header: %s", lines[0])
	}

	// Проверяем что есть домены
	expectedDomains := []string{"github.io", "hubpages.com", "360.cn", "statcounter.com"}
	for _, domain := range expectedDomains {
		if !strings.Contains(outputStr, domain) {
			t.Errorf("output should contain domain %s", domain)
		}
	}
}

func TestAction_WithInvalidData(t *testing.T) {
	// Invalid data test
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "invalid.csv")
	outputFile := filepath.Join(tmpDir, "output.csv")
	logFile := filepath.Join(tmpDir, "test.log")

	invalidCSV := `first_name,last_name,email,gender,ip_address
Valid,User,valid@example.com,Male,1.1.1.1
Invalid,Line
Another,Valid,another@test.org,Female,2.2.2.2
Bad,Email,not-an-email,Male,3.3.3.3
Empty,Email,,Female,4.4.4.4`

	err := os.WriteFile(inputFile, []byte(invalidCSV), 0644)
	if err != nil {
		t.Fatalf("failed to create input file: %v", err)
	}

	app := &cli.Command{
		Name:   "customerimporter",
		Flags:  Flags,
		Action: Action,
	}

	args := []string{
		"customerimporter",
		"-i", inputFile,
		"-o", outputFile,
		"--logFile", logFile,
		"-s", "+name",
	}

	err = app.Run(context.Background(), args)
	if err != nil {
		t.Fatalf("Action failed: %v", err)
	}

	// Check domains in output
	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	outputStr := string(output)

	// Only valid domains
	if !strings.Contains(outputStr, "example.com,1") {
		t.Error("should contain example.com,1")
	}
	if !strings.Contains(outputStr, "test.org,1") {
		t.Error("should contain test.org,1")
	}

	// Check logs for errors
	logContent, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	logStr := string(logContent)

	// Should be errors in log file
	if !strings.Contains(logStr, "malformed") && !strings.Contains(logStr, "can't parse") {
		t.Error("log should contain error messages about invalid data")
	}
}

func TestAction_LargeDataset(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping large dataset test in short mode")
	}

	// Test with benchmark10k.csv
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "output.csv")
	logFile := filepath.Join(tmpDir, "test.log")

	// Existing
	benchmarkFile := "test/benchmark10k.csv"
	if _, err := os.Stat(benchmarkFile); os.IsNotExist(err) {
		t.Skip("benchmark10k.csv not found, skipping test")
	}

	app := &cli.Command{
		Name:   "customerimporter",
		Flags:  Flags,
		Action: Action,
	}

	args := []string{
		"customerimporter",
		"-i", benchmarkFile,
		"-o", outputFile,
		"--logFile", logFile,
		"-s", "-count",
	}

	err := app.Run(context.Background(), args)
	if err != nil {
		t.Fatalf("Action failed: %v", err)
	}

	// File not empty
	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	if len(output) == 0 {
		t.Error("output file is empty")
	}

	// Headers
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) < 2 {
		t.Errorf("expected multiple lines, got %d", len(lines))
	}

	t.Logf("Processed %d records, output contains %d unique domains", 10000, len(lines)-1)
}
