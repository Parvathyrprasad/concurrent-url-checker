package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Result stores the health-check information for a URL.
type Result struct {
	URL      string
	Status   int
	Duration time.Duration
	Err      error
}

// checkURL checks whether a URL is accessible.
func checkURL(url string) Result {

	// Create a context with a 3-second timeout.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	// Create an HTTP GET request.
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)

	if err != nil {
		return Result{
			URL: url,
			Err: fmt.Errorf("%s: %w", url, err),
		}
	}

	// Start measuring request duration.
	start := time.Now()

	// Send the HTTP request.
	resp, err := http.DefaultClient.Do(req)

	duration := time.Since(start)

	if err != nil {
		return Result{
			URL:      url,
			Duration: duration,
			Err:      fmt.Errorf("%s: %w", url, err),
		}
	}

	defer resp.Body.Close()

	// Return the successful HTTP response.
	return Result{
		URL:      url,
		Status:   resp.StatusCode,
		Duration: duration,
	}
}

// runWorkers executes URL checks concurrently.
func runWorkers(urls []string, workerCount int) []Result {

	jobs := make(chan string, len(urls))
	results := make(chan Result, len(urls))

	var wg sync.WaitGroup

	// Start workers.
	for i := 0; i < workerCount; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for url := range jobs {
				result := checkURL(url)
				results <- result
			}
		}()
	}

	// Send URLs to workers.
	for _, url := range urls {
		jobs <- url
	}

	close(jobs)

	// Wait until all workers finish.
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results.
	var allResults []Result

	for result := range results {
		allResults = append(allResults, result)
	}

	return allResults
}
