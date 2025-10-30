package processors

import (
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/lukashonok/teamwork-go-test/types"
)

type DomainCounterProcessor struct {
}

func (ci DomainCounterProcessor) ProcessData(inputStream <-chan types.Record, logStream chan<- string, options types.ProcessorOptions) []types.ProcessedRecord {
	var (
		mu        sync.Mutex
		domainMap = make(map[string]uint64)
		wg        sync.WaitGroup
	)

	numWorkers := runtime.NumCPU()
	if options.Workers != nil {
		numWorkers = *options.Workers
	}

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for record := range inputStream {
				email := strings.TrimSpace(record.Email)
				if email == "" {
					if logStream != nil {
						logStream <- fmt.Sprintf("%d - empty email", record.Index)
					}
					continue
				}
				parts := strings.Split(email, "@")
				if len(parts) != 2 {
					if logStream != nil {
						logStream <- fmt.Sprintf("%d - can't parse email", record.Index)
					}
					continue
				}
				domain := strings.ToLower(parts[1])

				mu.Lock()
				domainMap[domain]++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	// Convert map to slice
	result := make([]types.ProcessedRecord, 0, len(domainMap))
	for domain, count := range domainMap {
		result = append(result, types.ProcessedRecord{
			Domain:           domain,
			CustomerQuantity: count,
		})
	}

	// Sorting logic
	asc := true
	key := "name"

	if options.Sort != nil {
		switch (*options.Sort)[0] {
		case '-':
			asc = false
		case '+':
			asc = true
		}

		if strings.Contains(*options.Sort, "count") {
			key = "count"
		}
	}

	sort.Slice(result, func(i, j int) bool {
		switch key {
		case "name":
			if asc {
				return result[i].Domain < result[j].Domain
			}
			return result[i].Domain > result[j].Domain
		case "count":
			if asc {
				return result[i].CustomerQuantity < result[j].CustomerQuantity
			}
			return result[i].CustomerQuantity > result[j].CustomerQuantity
		default:
			return true
		}
	})

	return result
}
