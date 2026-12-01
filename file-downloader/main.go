package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const url = "https://images.pexels.com/photos/13628541/pexels-photo-13628541.jpeg"

var urls = []string{"https://images.pexels.com/photos/13628541/pexels-photo-13628541.jpeg", "https://images.pexels.com/photos/33116177/pexels-photo-33116177.jpeg"}

func DownloadFileUrl(url, destDir string) error {

	filename := filepath.Base(url)
	path := filepath.Join(destDir, filename)

	out, err := os.Create(path)

	if err != nil {
		return err
	}

	defer out.Close()

	fmt.Println("Downloading", url)
	start := time.Now()

	resp, err := http.Get(url)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		os.Remove(path)
		return fmt.Errorf("bad Status: %s", resp.Status)
	}

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return err
	}

	fmt.Printf("Download took: %s\n", time.Since(start))
	return nil
}

func sequentialDownload(urls []string, destDir string) error {
	if err := os.Mkdir(destDir, 0755); err != nil {
		return err
	}

	start := time.Now()

	for _, url := range urls {
		if err := DownloadFileUrl(url, destDir); err != nil {
			fmt.Println("Error downloading", url, err)
			continue
		}
	}

	fmt.Printf("Download took: %s\n", time.Since(start))
	return nil

}

type Result struct {
	URL      string
	Filename string
	Size     int64
	Duration time.Duration
	Error    error
}

func concurrentDownloader(urls []string, destDir string, maxConcurrent int) error {
	if err := os.Mkdir(destDir, 0755); err != nil {
		return err
	}

	results := make(chan Result)

	// limiter (to control concurrency)
	var wg sync.WaitGroup
	limiter := make(chan struct{}, maxConcurrent)

	// run the go routine
	for _, url := range urls {
		wg.Add(1)
		go func(url string) {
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

		}(url)
	}

	// run another routine to close 
	go func(){
		wg.Wait()
		close(results)
	}()

	var totalSize int64
	var errors []error
	start := time.Now()

	for result := range results {
		if result.Error != nil {
			fmt.Printf("Downloaded %s (%d bytes) in %s\n", result.Filename, result.Size, result.Duration)
			errors = append(errors, result.Error)
		} else {
			totalSize += result.Size
			fmt.Printf("Downloaded %s (%d bytes) in %s\n", result.Filename, result.Size, result.Duration)
		}
	}

	startedSince := time.Since(start)
	fmt.Printf("All Downloads completed in %s, Total: %d bytes\n", startedSince, totalSize)

	if len(errors) > 0 {
		return fmt.Errorf("Errors downloading: %+v", errors)
	}

	return nil
}

func main() {
	fmt.Println("Hello, World!")

	err := concurrentDownloader(urls, "./images", 3)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	log.Print("Done")
}
