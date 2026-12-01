package main

import (
	"golang.org/x/sync/errgroup"
)

// runWorkersWithErrGroup checks URLs concurrently
// using errgroup with a concurrency limit.
func runWorkersWithErrGroup(urls []string, workerCount int) []Result {
	if workerCount <= 0 {
		workerCount = 1
	}

	results := make([]Result, len(urls))

	var group errgroup.Group
	group.SetLimit(workerCount)

	for i, url := range urls {
		i, url := i, url

		group.Go(func() error {
			results[i] = checkURL(url)
			return nil
		})
	}

	_ = group.Wait()

	return results
}
