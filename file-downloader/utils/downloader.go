package utils

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Result struct {
	URL      string
	Filename string
	Size     int64
	Duration time.Duration
	Error    error
}

func Downloader (url string, wg *sync.WaitGroup, limiter chan struct{}, destDir string, results chan Result) {
	defer wg.Done()

	limiter <- struct{}{}
	defer func() { <-limiter }()

	start := time.Now()
	filename := filepath.Base(url)
	path := filepath.Join(destDir, filename)

	out, err := os.Create(path)

	if err != nil {
		results <- Result{URL: url, Error: err}
		return
	}

	defer out.Close()

	resp, err := http.Get(url)
	if err != nil {
		results <- Result{URL: url, Error: err}
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		os.Remove(path)
		results <- Result{URL: url, Error: fmt.Errorf("bad Status: %s", resp.Status)}
		return
	}

	size, err := io.Copy(out, resp.Body)
	if err != nil {
		os.Remove(path)
		results <- Result{URL: url, Error: err}
		return
	}

	timeSince := time.Since(start)
	results <- Result{URL: url, Size: size, Duration: timeSince, Filename: filename, Error: err}

}