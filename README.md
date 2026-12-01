# Concurrent URL Checker

A concurrent URL health checker built using Go. It checks multiple URLs simultaneously using goroutines, channels, and a worker pool.

## Features

- Concurrent URL checking
- Worker pool implementation
- Goroutines and channels
- HTTP request handling
- Context-based timeout handling
- Invalid URL and network error handling
- Execution time measurement
- Summary of UP, DOWN, and TIMEOUT URLs

## Technologies Used

- Go
- Goroutines and Channels
- HTTP Client
- Context Package
- Go Testing Package

## Project Structure

```text
urlcheck/
├── checker.go
├── checker_test.go
├── go.mod
├── main.go
├── urls.txt
├── README.md
└── .gitignore
```

## Worker Count

The application uses 3 workers by default. I chose this count to allow multiple URLs to be checked concurrently while keeping resource usage manageable. The worker count can also be customized using the `-workers` command-line flag.

## Run the Application

```bash
go run . -file=urls.txt -workers=3
```

## Run Tests

```bash
go test -v ./...
```

## Run Race Detector

```bash
go test -race ./...
```

## Build

```bash
go build ./...
```

## Sample Output

```text
UP https://go.dev
UP https://gobyexample.com
UP https://google.com
TIMEOUT https://pkg.go.dev

Checked 5 URLs
3 up | 1 down | 1 timed out
```

## Bonus Features

- Benchmarking using Go's testing package.
- Alternative concurrent URL checking using `errgroup.SetLimit`.
- Graceful shutdown handling for Ctrl+C using `os/signal`.

## Run Benchmark

```bash
go test -bench=BenchmarkRunWorkers -benchmem
```
