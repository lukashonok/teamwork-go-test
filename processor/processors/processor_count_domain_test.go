package processors

import (
	"fmt"
	"sync"
	"testing"

	"github.com/lukashonok/teamwork-go-test/types"
)

func TestDomainCounterProcessor_ProcessData(t *testing.T) {
	tests := []struct {
		name             string
		records          []types.Record
		options          types.ProcessorOptions
		expectedDomains  map[string]uint64
		expectedLogCount int
	}{
		{
			name: "basic domain counting",
			records: []types.Record{
				{Email: "user1@example.com", Index: 0},
				{Email: "user2@example.com", Index: 1},
				{Email: "admin@test.org", Index: 2},
			},
			options: types.ProcessorOptions{},
			expectedDomains: map[string]uint64{
				"example.com": 2,
				"test.org":    1,
			},
			expectedLogCount: 0,
		},
		{
			name: "empty email handling",
			records: []types.Record{
				{Email: "", Index: 0},
				{Email: "   ", Index: 1},
				{Email: "user@example.com", Index: 2},
			},
			options: types.ProcessorOptions{},
			expectedDomains: map[string]uint64{
				"example.com": 1,
			},
			expectedLogCount: 2, // два пустых email
		},
		{
			name: "invalid email format",
			records: []types.Record{
				{Email: "notanemail", Index: 0},
				{Email: "also@not@valid", Index: 1},
				{Email: "valid@example.com", Index: 2},
			},
			options: types.ProcessorOptions{},
			expectedDomains: map[string]uint64{
				"example.com": 1,
			},
			expectedLogCount: 2, // два невалидных email
		},
		{
			name: "case insensitive domains",
			records: []types.Record{
				{Email: "user@Example.COM", Index: 0},
				{Email: "admin@example.com", Index: 1},
				{Email: "test@EXAMPLE.COM", Index: 2},
			},
			options: types.ProcessorOptions{},
			expectedDomains: map[string]uint64{
				"example.com": 3,
			},
			expectedLogCount: 0,
		},
		{
			name: "sorting by name ascending",
			records: []types.Record{
				{Email: "user@zeta.com", Index: 0},
				{Email: "user@alpha.com", Index: 1},
				{Email: "user@beta.com", Index: 2},
			},
			options: types.ProcessorOptions{
				Sort: stringPtr("+name"),
			},
			expectedDomains: map[string]uint64{
				"alpha.com": 1,
				"beta.com":  1,
				"zeta.com":  1,
			},
			expectedLogCount: 0,
		},
		{
			name: "sorting by count descending",
			records: []types.Record{
				{Email: "user1@rare.com", Index: 0},
				{Email: "user1@common.com", Index: 1},
				{Email: "user2@common.com", Index: 2},
				{Email: "user3@common.com", Index: 3},
			},
			options: types.ProcessorOptions{
				Sort: stringPtr("-count"),
			},
			expectedDomains: map[string]uint64{
				"common.com": 3,
				"rare.com":   1,
			},
			expectedLogCount: 0,
		},
		{
			name: "custom workers count",
			records: []types.Record{
				{Email: "user1@example.com", Index: 0},
				{Email: "user2@test.org", Index: 1},
				{Email: "user3@example.com", Index: 2},
			},
			options: types.ProcessorOptions{
				Workers: intPtr(2),
			},
			expectedDomains: map[string]uint64{
				"example.com": 2,
				"test.org":    1,
			},
			expectedLogCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Создаём канал для входных данных
			inputStream := make(chan types.Record, len(tt.records))
			for _, record := range tt.records {
				inputStream <- record
			}
			close(inputStream)

			// Канал для логов
			logStream := make(chan string, 100)
			var logs []string
			var wg sync.WaitGroup
			wg.Add(1)
			go func() {
				defer wg.Done()
				for log := range logStream {
					logs = append(logs, log)
				}
			}()

			// Выполняем обработку
			processor := DomainCounterProcessor{}
			result := processor.ProcessData(inputStream, logStream, tt.options)

			close(logStream)
			wg.Wait()

			// Проверяем количество доменов
			if len(result) != len(tt.expectedDomains) {
				t.Errorf("expected %d domains, got %d", len(tt.expectedDomains), len(result))
			}

			// Проверяем правильность подсчёта
			resultMap := make(map[string]uint64)
			for _, r := range result {
				resultMap[r.Domain] = r.CustomerQuantity
			}

			for domain, expectedCount := range tt.expectedDomains {
				if count, exists := resultMap[domain]; !exists {
					t.Errorf("domain %s not found in results", domain)
				} else if count != expectedCount {
					t.Errorf("domain %s: expected count %d, got %d", domain, expectedCount, count)
				}
			}

			// Проверяем логи
			if len(logs) != tt.expectedLogCount {
				t.Errorf("expected %d log messages, got %d", tt.expectedLogCount, len(logs))
			}

			// Проверяем сортировку, если указана
			if tt.options.Sort != nil {
				verifySorting(t, result, *tt.options.Sort)
			}
		})
	}
}

func TestDomainCounterProcessor_ConcurrentSafety(t *testing.T) {
	// Тест на race conditions
	processor := DomainCounterProcessor{}

	inputStream := make(chan types.Record, 1000)
	go func() {
		for i := 0; i < 1000; i++ {
			inputStream <- types.Record{
				Email: "user@example.com",
				Index: i,
			}
		}
		close(inputStream)
	}()

	logStream := make(chan string, 10)
	go func() {
		for range logStream {
			// Просто читаем логи
		}
	}()

	workers := 10
	result := processor.ProcessData(inputStream, logStream, types.ProcessorOptions{
		Workers: &workers,
	})
	close(logStream)

	if len(result) != 1 {
		t.Errorf("expected 1 domain, got %d", len(result))
	}

	if result[0].CustomerQuantity != 1000 {
		t.Errorf("expected count 1000, got %d", result[0].CustomerQuantity)
	}
}

// Вспомогательные функции
func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}

func verifySorting(t *testing.T, result []types.ProcessedRecord, sortOption string) {
	if len(result) < 2 {
		return
	}

	asc := true
	key := "name"

	if sortOption[0] == '-' {
		asc = false
	}

	if len(sortOption) > 0 && sortOption[len(sortOption)-5:] == "count" {
		key = "count"
	}

	for i := 0; i < len(result)-1; i++ {
		switch key {
		case "name":
			if asc && result[i].Domain > result[i+1].Domain {
				t.Errorf("sorting error: %s should be before %s (ascending)", result[i].Domain, result[i+1].Domain)
			}
			if !asc && result[i].Domain < result[i+1].Domain {
				t.Errorf("sorting error: %s should be after %s (descending)", result[i].Domain, result[i+1].Domain)
			}
		case "count":
			if asc && result[i].CustomerQuantity > result[i+1].CustomerQuantity {
				t.Errorf("sorting error: count %d should be before %d (ascending)", result[i].CustomerQuantity, result[i+1].CustomerQuantity)
			}
			if !asc && result[i].CustomerQuantity < result[i+1].CustomerQuantity {
				t.Errorf("sorting error: count %d should be after %d (descending)", result[i].CustomerQuantity, result[i+1].CustomerQuantity)
			}
		}
	}
}

func BenchmarkDomainCounterProcessor(b *testing.B) {
	benchmarks := []struct {
		name        string
		recordCount int
		workers     *int
	}{
		{"1K_records_default_workers", 1000, nil},
		{"10K_records_default_workers", 10000, nil},
		{"100K_records_default_workers", 100000, nil},
		{"10K_records_1_worker", 10000, intPtr(1)},
		{"10K_records_4_workers", 10000, intPtr(4)},
		{"10K_records_8_workers", 10000, intPtr(8)},
		{"10K_records_16_workers", 10000, intPtr(16)},
	}

	// Домены для разнообразия
	domains := []string{
		"gmail.com", "yahoo.com", "hotmail.com", "outlook.com", "example.com",
		"test.org", "company.net", "business.co", "mail.ru", "yandex.ru",
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			// Подготовка данных
			records := make([]types.Record, bm.recordCount)
			for i := 0; i < bm.recordCount; i++ {
				domain := domains[i%len(domains)]
				records[i] = types.Record{
					FirstName: "User",
					LastName:  "Test",
					Email:     fmt.Sprintf("user%d@%s", i, domain),
					Gender:    "Male",
					IpAddress: "192.168.1.1",
					Index:     i,
				}
			}

			processor := DomainCounterProcessor{}

			b.ResetTimer()
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				// Создаём канал для каждой итерации
				inputStream := make(chan types.Record, 1000)

				// Заполняем канал в отдельной goroutine
				go func() {
					for _, record := range records {
						inputStream <- record
					}
					close(inputStream)
				}()

				// Обрабатываем без логирования для чистоты бенчмарка
				options := types.ProcessorOptions{Workers: bm.workers}
				_ = processor.ProcessData(inputStream, nil, options)
			}
		})
	}
}
