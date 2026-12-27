package main

import (
	"context"
	"fmt"
	"time"
)

// use case: a background task that runs from time to time (clean cache, check a queue) until the program ends

func cleanCache(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval) // sends a value in ticker.C in each interval
	defer ticker.Stop()

	for { // infinity loop, interrupted only by context ending
		select { // wait by context closing or the ticker
		case <-ticker.C:
			fmt.Println("cleaning cache")
		case <-ctx.Done():
			fmt.Println("stopping the task:", ctx.Err())
			return
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	myChannel := make(chan struct{}) // struct{} uses no memory. Here we only want the signal, not a value
	go func() {                      // creates a goroutine to run the background job every 100ms
		defer close(myChannel) // close the channel when finished
		cleanCache(ctx, 100*time.Millisecond)
		time.Sleep(2 * time.Second) // Just stalling so the main goroutine hangs while waiting for the channel to close.
	}()

	time.Sleep(350 * time.Millisecond) // the program does other things
	cancel()                           // context canceled, but takes a time to goroutines process it and decides to auto-finished

	// cancel only sends the warning. We need to wait for the goroutine to really finish
	<-myChannel // wait until something be written in the channel to read. In this code, means wait until the channel be closed (receives the close signal)
	fmt.Println("end")
}
