package internal

import (
	"net/http"
	"sync"
	"time"
)

type Result struct {
	TotalRequests int
	StatusCount   map[int]int
	Duration      time.Duration
	Errors        int
}

func RunTest(url string, requests int, concurrency int) Result {
	var wg sync.WaitGroup
	jobs := make(chan int, requests)

	result := Result{
		TotalRequests: requests,
		StatusCount:   make(map[int]int),
	}

	var mux sync.Mutex

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	start := time.Now()

	for i := 0; i < concurrency; i++ {
		go func() {
			for range jobs {
				resp, err := client.Get(url)
				//status := 0
				//if err == nil {
				//	status = resp.StatusCode
				//	resp.Body.Close()
				//}

				mux.Lock()
				if err != nil {
					result.Errors++
				} else {
					result.StatusCount[resp.StatusCode]++
					resp.Body.Close()
				}
				mux.Unlock()

				wg.Done()

			}
		}()
	}

	for i := 0; i < requests; i++ {
		wg.Add(1)
		jobs <- i
	}

	close(jobs)
	wg.Wait()
	result.Duration = time.Since(start)

	return result

}
