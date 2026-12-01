package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	// Handle Ctrl+C gracefully.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	fileName := flag.String("file", "urls.txt", "Input file containing URLs")
	workers := flag.Int("workers", 3, "Number of concurrent workers")
	flag.Parse()

	if *workers <= 0 {
		fmt.Println("Error: workers must be greater than zero")
		return
	}

	file, err := os.Open(*fileName)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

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
		return
	}

	if len(urls) == 0 {
		fmt.Println("No URLs found in the input file.")
		return
	}

	fmt.Println("Starting URL checks... Press Ctrl+C to stop.")

	start := time.Now()

	// Stop before starting checks if Ctrl+C was already pressed.
	if ctx.Err() != nil {
		fmt.Println("\nShutdown requested. Exiting.")
		return
	}

	results := runWorkers(urls, *workers)

	if ctx.Err() != nil {
		fmt.Println("\nShutdown requested. Existing checks have finished.")
	}

	totalTime := time.Since(start)

	up, down, timeout := 0, 0, 0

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

	fmt.Printf("\nChecked %d URLs in %v\n", len(results), totalTime)
	fmt.Printf("%d up | %d down | %d timed out\n", up, down, timeout)

	if ctx.Err() != nil {
		fmt.Println("Application shut down after current checks completed.")
	}
}

func contextDeadlineExceeded() error {
	return context.DeadlineExceeded
}
