package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func BenchmarkRunWorkers(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, "OK")
		},
	))
	defer server.Close()

	urls := make([]string, 100)
	for i := range urls {
		urls[i] = server.URL
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		runWorkers(urls, 3)
	}
}
