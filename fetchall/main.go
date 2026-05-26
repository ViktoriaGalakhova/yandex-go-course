//go:build !solution

package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

type result struct {
	dur  time.Duration
	size int64
	url  string
	err  error
}

func main() {
	urls := os.Args[1:]
	results := make(chan result, len(urls))
	totalStart := time.Now()
	for _, url := range urls {
		go func(url string) {

			res := result{url: url}
			start := time.Now()
			response, err := http.Get(url)
			res.dur = time.Since(start)

			if err != nil {
				res.err = err
				results <- res
				return
			}
			defer response.Body.Close()
			res.size = response.ContentLength
			results <- res
		}(url)
	}

	for i := 0; i < len(urls); i++ {
		res := <-results

		if res.err != nil {
			fmt.Fprintf(os.Stderr, "Get %s: %v\n", res.url, res.err)
		} else {
			fmt.Printf("%.2fs\t%d\t%s\n", res.dur.Seconds(), res.size, res.url)
		}
	}

	totalDur := time.Since(totalStart)
	fmt.Printf("%.2fs elapsed\n", totalDur.Seconds())
}
