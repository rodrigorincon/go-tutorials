package main

import (
	"context"
	"fmt"
	"time"
)

// close(ch) means "no more values will be sent". The values already in the buffer can still be received.
//
// what happens in each state of a channel:
//              open                       closed                                  nil (var ch chan int)
// send         sends or blocks            PANIC                                   blocks forever
// receive      receives or blocks         remaining values, then the zero value   blocks forever
// close        closes                     PANIC                                   PANIC
//
// RULES
// - only the SENDER closes, never the receiver
// - with many senders, no one of them can close alone. Wait for all with WaitGroup and close once (see 11-worker-pool.go)
// - closing is not mandatory, it's not like a file. Only close if the receiver needs to know that it's over

// chan<- int: this function can only SEND. Trying to receive is a compile error.
// The direction documents the function and avoids mistakes. A normal channel is converted automatically
func produce(senderCh chan<- int, total int) {
	defer close(senderCh) // tells the receiver that it's over
	for i := 1; i <= total; i++ {
		senderCh <- i
	}
}

// <-chan int: this function can only RECEIVE (and can't close)
func sumChannel(receiverCh <-chan int) int {
	total := 0
	for value := range receiverCh { // receives until the channel is closed. Without the close, it'd wait forever
		total += value
	}
	return total
}

// very common pattern: the function creates the channel, starts the goroutine that owns it and returns only the read side
func generate(words ...string) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		for _, word := range words {
			ch <- word
		}
	}()
	return ch
}

// a nil channel is a channel that was not instantiate (doesn't have a "make"). Just create a var and define the type
// but doesn't initialize with make
func nilChannel() {
	var ch chan int
	if ch == nil {
		fmt.Println("The channel is nil")
	}

	// context to avoid stuck forever on read/write
	ctx, cancelCtx := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancelCtx()

	fmt.Println("waiting forever for someone to read a data in a nil channel")
	// use select to avoid be stucked forever
	select {
	case ch <- 1: // write in the channel, stucks forever
		fmt.Println("it never runs")
	case <-ctx.Done(): // solution to don't be stucked forever
		fmt.Println("stoped by end of context")
	}

	// how to close a channel to avoid panic
	if ch != nil {
		close(ch) // never executed
	} else {
		fmt.Println("The correct way to close a channel: checking if it's not null before")
	}

	// forcing a panic just to show
	defer func() { fmt.Println("panic:", recover()) }()
	close(ch) // panic: send on closed channel
}

func main() {
	fmt.Println("--- range and direction")
	numbers := make(chan int)
	go produce(numbers, 5)
	fmt.Println("sum:", sumChannel(numbers)) // 15

	fmt.Println("--- function that returns a channel")
	for word := range generate("go", "is", "fun") { // for read each value in the channel
		fmt.Println(word)
	}

	fmt.Println("--- receiving from a closed channel")
	ch := make(chan int, 2)
	ch <- 0
	close(ch)
	value, ok := <-ch
	fmt.Println(value, ok) // 0 true: a real 0, that was sent
	value, ok = <-ch
	fmt.Println(value, ok) // 0 false: closed and empty. Without "ok", it's impossible to know the difference
	value, ok = <-ch
	fmt.Println(value, ok) // 0 false: it's return it forever

	fmt.Println("--- nil channel")
	nilChannel()

	fmt.Println("--- close as broadcast")
	// a value goes to only one receiver, but the close is seen by ALL of them. It's how ctx.Done() works
	start := make(chan struct{})
	finished := make(chan int)
	for id := 1; id <= 3; id++ {
		go func() {
			<-start // all wait here
			finished <- id
		}()
	}
	close(start) // releases the three at once
	fmt.Println("released:", <-finished, <-finished, <-finished)

	fmt.Println("--- sending to a closed channel")
	defer func() { fmt.Println("panic:", recover()) }()
	ch <- 1 // panic: send on closed channel
}
