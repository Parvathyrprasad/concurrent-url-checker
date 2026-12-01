package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {

	// Command-line flags.
	fileName := flag.String("file", "urls.txt", "Input file containing URLs")
	workers := flag.Int("workers", 3, "Number of concurrent workers")

	flag.Parse()

	if *workers <= 0 {
		fmt.Println("Error: workers must be greater than zero")
		os.Exit(1)
	}

	// Open the input file.
	file, err := os.Open(*fileName)
	if err != nil {
		fmt.Println("Error opening file:", err)
		os.Exit(1)
	}
	defer file.Close()

	// Read URLs from the file.
	var urls []string

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		url := strings.TrimSpace(scanner.Text())

		if url != "" {
			urls = append(urls, url)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		os.Exit(1)
	}

	if len(urls) == 0 {
		fmt.Println("No URLs found in the input file.")
		return
	}

	// Start measuring total execution time.
	start := time.Now()

	// Execute concurrent URL checks.
	results := runWorkers(urls, *workers)

	totalTime := time.Since(start)

	// Summary counters.
	up := 0
	down := 0
	timeout := 0

	// Display individual results.
	for _, result := range results {

		switch {
		case errors.Is(result.Err, contextDeadlineExceeded()):
			timeout++
			fmt.Printf("TIMEOUT %s\n", result.URL)

		case result.Err != nil:
			down++
			fmt.Printf("DOWN %s\n", result.URL)
			fmt.Println(result.Err)

		default:
			up++
			fmt.Printf("UP %s %v\n", result.URL, result.Duration)
		}
	}

	// Display summary.
	fmt.Printf("\nChecked %d URLs in %v\n", len(results), totalTime)
	fmt.Printf("%d up | %d down | %d timed out\n", up, down, timeout)
}

// Returns the context deadline exceeded error.
func contextDeadlineExceeded() error {
	return context.DeadlineExceeded
}
