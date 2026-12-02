// Real-world example: parallel web scraping with Fan-Out and Fan-In.
//
// A list of URLs is loaded into a job channel. Multiple scraper goroutines
// (fan-out) read from the channel concurrently. Results are collected via
// a merged channel (fan-in).
//
// In production, replace fetchPage() with a real http.Get + HTML parser.
// Add context cancellation to handle timeouts per request.
package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type scrapeJob struct {
	url string
}

type scrapeResult struct {
	url     string
	title   string
	words   int
	elapsed time.Duration
	err     error
}

// fetchPage simulates fetching and parsing a web page.
// In production: http.Get(url) + golang.org/x/net/html parsing.
func fetchPage(url string) (title string, words int, err error) {
	latency := time.Duration(rand.Intn(400)+100) * time.Millisecond
	time.Sleep(latency)

	if rand.Intn(10) == 0 { // 10% failure rate
		return "", 0, fmt.Errorf("connection timeout")
	}
	return fmt.Sprintf("Title of %s", url), rand.Intn(5000) + 500, nil
}

// scraper is one worker goroutine. It reads URLs from jobs, fetches each page,
// and sends the result to its output channel.
func scraper(jobs <-chan scrapeJob) <-chan scrapeResult {
	out := make(chan scrapeResult)
	go func() {
		defer close(out)
		for job := range jobs {
			start := time.Now()
			title, words, err := fetchPage(job.url)
			out <- scrapeResult{
				url:     job.url,
				title:   title,
				words:   words,
				elapsed: time.Since(start),
				err:     err,
			}
		}
	}()
	return out
}

// merge collects results from multiple scraper channels into one stream.
func merge(scrapers []<-chan scrapeResult) <-chan scrapeResult {
	merged := make(chan scrapeResult)
	var wg sync.WaitGroup
	wg.Add(len(scrapers))

	for _, s := range scrapers {
		go func(c <-chan scrapeResult) {
			defer wg.Done()
			for r := range c {
				merged <- r
			}
		}(s)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()

	return merged
}

func main() {
	urls := []string{
		"https://example.com/home",
		"https://example.com/about",
		"https://example.com/products",
		"https://example.com/pricing",
		"https://example.com/blog",
		"https://example.com/contact",
		"https://example.com/docs",
		"https://example.com/api",
	}

	const numWorkers = 3

	// Load all URLs into the job channel upfront.
	jobs := make(chan scrapeJob, len(urls))
	for _, u := range urls {
		jobs <- scrapeJob{url: u}
	}
	close(jobs)

	start := time.Now()
	fmt.Printf("scraping %d URLs with %d workers\n\n", len(urls), numWorkers)

	// Fan-out: start N scrapers, all reading from the same jobs channel.
	// start is set before launching scrapers so elapsed time includes all work.
	scrapers := make([]<-chan scrapeResult, numWorkers)
	for i := 0; i < numWorkers; i++ {
		scrapers[i] = scraper(jobs)
	}

	// Fan-in: collect all results.
	results := merge(scrapers)

	var success, failed int
	for r := range results {
		if r.err != nil {
			fmt.Printf("  FAIL  %-35s %v\n", r.url, r.err)
			failed++
		} else {
			fmt.Printf("  OK    %-35s %4d words  %dms\n",
				r.url, r.words, r.elapsed.Milliseconds())
			success++
		}
	}

	fmt.Printf("\n%d URLs done in %dms  (%d ok, %d failed)\n",
		len(urls), time.Since(start).Milliseconds(), success, failed)
}
