package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// use case: multi-goroutines. Many goroutines (workers) share the same tasks, and a single context stops all of them.
// The same context can be used by many goroutines at the same time, it's safe

// jobs: channel that inform new data (read). results: channel to write the response (write)
func worker(ctx context.Context, id int, jobs <-chan int, results chan<- string) {
	// infinity loop to be always waiting for a new thing be written in the jobs channel or end of context
	for {
		// a channel without buffer (like here) blocks the goroutine when goroutine tries to send or receives a data
		// and a blocked goroutine doesn't know the context is closed, because it's freezed waiting the channel free it,
		// so it needs to use select to be informed and stop in every blocked action (write and read from channel)
		select { // read from channel. waits for a new job to do in the channel or for the context ends, what happen first
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			} // channel closed: there are no more jobs

			// simulates the work, that can be interrupted too
			select {
			case <-ctx.Done():
				return
			case <-time.After(100 * time.Millisecond):
			}

			// write in the channel. wait the channel be free to send a message and goroutine is freezed until channel be released.
			// if the context is ended while waits, the select finish the worker.
			select {
			case <-ctx.Done():
				return
			case results <- fmt.Sprintf("worker %d finished job %d", id, job):
			}
		}
	}
}

// workers: number of goroutines to do the work. totalJobs: number of things to be done by the goroutines
func runPool(ctx context.Context, workers int, totalJobs int) int {
	jobs := make(chan int)       // jobs to do. Write here and read in workers
	results := make(chan string) // jobs done. Write in workers and read here

	// creates the jobs. The "go" word execute it in a separated goroutine, allowing write in the channel while the next lines
	// creates the workers that will read from it
	go func() {
		defer close(jobs) // tells the workers that there are no more jobs
		for i := 1; i <= totalJobs; i++ {
			select { // waits until some worker get the new data written in the channel
			case jobs <- i: // writes in the channel, freeze the program until some worker read it
			case <-ctx.Done(): // context was done, stops to write in the channel
				return
			}
		}
	}() // execute the block and close the channel (defer), informing the workers that no one data will comes and they can finish.

	// WaitGroup counts how many goroutines are still running
	var wg sync.WaitGroup
	// create new goroutines when the workers will run. Important: the code DOESN'T WAIT for their ends and still running for next line
	for id := 1; id <= workers; id++ {
		wg.Add(1)   // add 1 in counter
		go func() { // creates a new goroutine, where the worker will run
			defer wg.Done()                // subtract 1 in counter
			worker(ctx, id, jobs, results) // run the worker in the new goroutine, passing the channel to read (jobs) and channel to write (results)
		}()
	}

	// when all the workers finish, close results channel to end the "for range" below
	go func() {
		wg.Wait() // wait until the counter be 0
		close(results)
	}()

	finished := 0
	// infinity loop until the channel be closed in above line. Every time a info is written in the channel it's executed
	// in other words, freezes waiting for next data be written in the channel
	for result := range results {
		fmt.Println(result)
		finished++
	}
	return finished
}

func main() {
	fmt.Println("--- enough time")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	fmt.Println("finished:", runPool(ctx, 3, 6), "of 6") // 3 goroutines to do 6 thongs

	fmt.Println("--- the time ends in the middle")
	shortCtx, cancelShort := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancelShort()
	fmt.Println("finished:", runPool(shortCtx, 3, 100), "of 100") // 3 goroutines to do 100 things
	fmt.Println("reason:", shortCtx.Err())
}
