package main

import (
	"fmt"
	"time"
)

// WHAT IS A CHANNEL
// - a channel is a typed pipe between goroutines: one side puts a value, the other side takes it
// - "ch <- value" sends. "value := <-ch" receives. The arrow shows the direction of the data
// - each value is delivered to only ONE receiver. It's a queue (first in, first out), not a broadcast
// - it does two things at once: transports the data AND synchronizes the goroutines (one waits for the other)
// - it's safe to use by many goroutines at the same time, without mutex
//
// WITHOUT BUFFER: make(chan int)
//   like handing a package in person: who delivers waits for who receives, and vice versa. Both must be there.
//
// WITH BUFFER: make(chan int, 3)
//   like a mailbox with 3 places: who sends only waits if it's full, who receives only waits if it's empty.
//
//                      send blocks when...              receive blocks when...
// without buffer       nobody is receiving              nobody is sending
// with buffer          the buffer is full               the buffer is empty

func elapsed(start time.Time) time.Duration {
	return time.Since(start).Round(10 * time.Millisecond)
}

// 1. the simplest use: receive the result of a goroutine
func resultOfGoroutine() {
	ch := make(chan int) // without buffer

	go func() { // sender side
		time.Sleep(100 * time.Millisecond)
		ch <- 42 // sends the result, because a goroutine can't return a value
	}()

	// main blocks here until the value arrives. So we don't need sleep neither WaitGroup
	returnedVal := <-ch
	fmt.Println("result:", returnedVal)
}

// 2. without buffer, the sender waits for the receiver
func withoutBuffer() {
	ch := make(chan string)     // without buffer
	done := make(chan struct{}) // struct{} uses no memory. It's used when only the signal matters, not the value
	start := time.Now()

	go func() { // sender side
		ch <- "package"
		fmt.Println("sender released after", elapsed(start)) // ~100ms: it was blocked until main received
		close(done)                                          // finish channel for receiver know will not come new values
	}()

	time.Sleep(100 * time.Millisecond) // main is busy, the sender waits
	returnedVal := <-ch
	fmt.Println("received:", returnedVal)
	<-done // wait for the goroutine to finish this function
}

// 3. with buffer, the sender only waits when it's full
func withBuffer() {
	ch := make(chan string, 2)
	done := make(chan struct{})
	start := time.Now()

	go func() {
		ch <- "first"
		ch <- "second"
		fmt.Println("two sent after", elapsed(start))   // ~0s: there was space for both, nobody needed to be receiving
		ch <- "third"                                   // buffer is full: blocks until someone takes a value
		fmt.Println("third sent after", elapsed(start)) // ~100ms
		close(done)
	}()

	time.Sleep(100 * time.Millisecond)
	fmt.Println("len:", len(ch), "cap:", cap(ch)) // len: how many values are waiting. cap: size of the buffer
	first := <-ch
	second := <-ch
	fmt.Println("len:", len(ch), "cap:", cap(ch)) // len: how many values are waiting. cap: size of the buffer
	third := <-ch
	fmt.Println(first, second, third) // same order they were sent
	<-done
}

// 4. goroutine leak: a goroutine blocked forever. It uses memory until the program ends.
// Here we want only the first answer, so the other two senders have no receiver. The buffer gives place to all of them.
func firstAnswer() string {
	servers := []string{"server 1", "server 2", "server 3"}
	ch := make(chan string, len(servers)) // with make(chan string), two goroutines would be blocked forever
	for i, server := range servers {
		go func() {
			time.Sleep(time.Duration(i+1) * 20 * time.Millisecond)
			ch <- server
		}()
	}
	return <-ch // read only the first and the other are never read
}

func main() {
	fmt.Println("--- 1. result of a goroutine")
	resultOfGoroutine()
	fmt.Println("--- 2. without buffer")
	withoutBuffer()
	fmt.Println("--- 3. with buffer")
	withBuffer()
	fmt.Println("--- 4. first answer")
	fmt.Println(firstAnswer())

	// WHICH ONE TO USE: start without buffer. Use buffer when you know exactly how many values will be sent (like above)
	// or to absorb peaks. A bigger buffer never fixes a deadlock, it only makes it appear later
}
