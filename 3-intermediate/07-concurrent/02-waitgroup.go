package main

import (
	"fmt"
	"sync"
	"time"
)

// WaitGroup is a counter of goroutines that are still running. It's the right way to wait for many goroutines:
// - wg.Add(n): adds n to the counter
// - wg.Done(): subtracts 1
// - wg.Wait(): blocks until the counter is 0
// - wg.Go(func): does Add(1), starts the goroutine and calls Done in the end (Go 1.25 or later)

func download(file string) string {
	time.Sleep(100 * time.Millisecond) // simulates the download
	return file + " content"
}

// the classic way. You will see it in older codes
func classicWay(files []string) {
	var wg sync.WaitGroup // the zero value is ready to use

	for _, file := range files {
		// Add must be BEFORE the "go", never inside the goroutine. Inside, Wait could run before Add,
		// see the counter in 0 and return without waiting for anyone
		wg.Add(1)
		go func() {
			defer wg.Done() // with defer, it runs even if the function returns earlier. Without Done, Wait blocks forever
			fmt.Println("downloaded:", download(file))
		}()
	}

	wg.Wait()
}

// the modern way: there is no way to forget Add or Done. Prefer this one
func modernWay(files []string) {
	var wg sync.WaitGroup
	for _, file := range files {
		wg.Go(func() {
			fmt.Println("downloaded:", download(file))
		})
	}
	wg.Wait()
}

// getting results without channel: each goroutine writes ONLY in its own position of the slice.
// It's safe because different positions are different memory addresses, and we only read after Wait.
// OBS: using append inside the goroutines would be a race condition, because all of them change the same slice header
func withResults(files []string) []string {
	results := make([]string, len(files)) // already with the final size
	var wg sync.WaitGroup
	for i, file := range files {
		wg.Go(func() {
			results[i] = download(file)
		})
	}
	wg.Wait() // after this line, everything the goroutines wrote is visible here
	return results
}

// a WaitGroup must be passed as pointer. A copy has its own counter, so Done in the copy doesn't affect the original
func workerWithParam(wg *sync.WaitGroup, id int) {
	defer wg.Done()
	fmt.Println("worker", id)
}

func main() {
	files := []string{"a.txt", "b.txt", "c.txt"}

	fmt.Println("--- classic way")
	classicWay(files)

	fmt.Println("--- modern way")
	modernWay(files)

	fmt.Println("--- with results, in the original order")
	result := withResults(files)
	for _, val := range result {
		fmt.Println(val)
	}

	fmt.Println("--- as param")
	var wg sync.WaitGroup
	wg.Add(2) // it's possible to add more than 1 at once
	go workerWithParam(&wg, 1)
	go workerWithParam(&wg, 2)
	wg.Wait()

	// WaitGroup only waits. It doesn't transport errors and doesn't cancel the others when one fails.
	// For it, see errgroup in ../06-context/07-first-error-cancels-all.go
}
