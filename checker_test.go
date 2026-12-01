package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Test checkURL using table-driven tests.
func TestCheckURL(t *testing.T) {

	// Create a test HTTP server.
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	tests := []struct {
		name       string
		url        string
		wantStatus int
		wantErr    bool
	}{
		{
			name:       "Successful request",
			url:        server.URL,
			wantStatus: http.StatusOK,
			wantErr:    false,
		},
		{
			name:       "Invalid URL",
			url:        "://invalid-url",
			wantStatus: 0,
			wantErr:    true,
		},
		{
			name:       "Server not reachable",
			url:        "http://127.0.0.1:1",
			wantStatus: 0,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			result := checkURL(tt.url)

			if (result.Err != nil) != tt.wantErr {
				t.Errorf("Expected error: %v, got: %v",
					tt.wantErr, result.Err)
			}

			if result.Status != tt.wantStatus {
				t.Errorf("Expected status %d, got %d",
					tt.wantStatus, result.Status)
			}
		})
	}
}

// Test timeout handling.
func TestCheckURLTimeout(t *testing.T) {

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
				return
			case <-time.After(4 * time.Second):
				w.WriteHeader(http.StatusOK)
			}
		},
	))
	defer server.Close()

	result := checkURL(server.URL)

	if !errors.Is(result.Err, context.DeadlineExceeded) {
		t.Errorf("Expected timeout error, got: %v", result.Err)
	}
}

// Test concurrent worker execution.
func TestRunWorkers(t *testing.T) {

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	urls := []string{
		server.URL,
		server.URL,
		server.URL,
	}

	results := runWorkers(urls, 2)

	if len(results) != len(urls) {
		t.Fatalf("Expected %d results, got %d",
			len(urls), len(results))
	}

	for _, result := range results {
		if result.Err != nil {
			t.Errorf("Unexpected error: %v", result.Err)
		}

		if result.Status != http.StatusOK {
			t.Errorf("Expected status 200, got %d", result.Status)
		}
	}
}
