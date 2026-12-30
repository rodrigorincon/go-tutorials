package main

import (
	"fmt"
	"runtime"
	"time"
)

// WHAT IS A GOROUTINE
// - a goroutine is a function that runs at the same time as the rest of the program, without blocking who called it.
// - It's similar a thread, but it's not exactly one. A thread can run many goroutines and a goroutine can swap between threads
// and even between process to ensure the best process usage. For it every go program has internally a goroutine scheduler, becoming
// the executable bigger than usual.
// - a normal call "work()" stops the current line until work ends. "go work()" starts work and goes to the next line immediately.
// - main also runs inside a goroutine, called main goroutine. So every Go program has at least one.
// - It's much lighter than a thread, and Go distributes many goroutines over a few threads
//   (see 14-process-thread-goroutine.go)
//
// THREE RULES TO REMEMBER
// 1. when main ends, the program ends, and ALL the goroutines die in the middle of what they were doing
// 2. there is no guarantee about the order. The Go scheduler decides who runs and when
// 3. "go" discards the return of the function. To receive a result, use a channel (see 03-channels-buffer.go)

func work(name string, duration time.Duration) {
	fmt.Println(name, "started")
	time.Sleep(duration) // simulates something slow, like an API call. Only this goroutine sleeps, not the entire program
	fmt.Println(name, "finished")
}

func main() {
	fmt.Println("--- 1. sequential: one after another")
	start := time.Now()
	work("A", 100*time.Millisecond)
	work("B", 100*time.Millisecond)
	fmt.Println("total:", time.Since(start).Round(10*time.Millisecond)) // ~200ms, the sum of the times

	fmt.Println("--- 2. concurrent: at the same time")
	start = time.Now()
	go work("C", 100*time.Millisecond)
	go work("D", 100*time.Millisecond)
	fmt.Println("this line runs without waiting for C and D")
	// sleep is a BAD way to wait: if the work takes longer, we lose it. If it's faster, we waste time.
	// It's here only to show the problem. The right way is in 02-waitgroup.go
	time.Sleep(150 * time.Millisecond)
	fmt.Println("total:", time.Since(start).Round(10*time.Millisecond)) // ~150ms, all of it from our sleep. C and D took 100ms together

	fmt.Println("--- 3. the order changes in each execution")
	for i := 1; i <= 5; i++ {
		// anonymous function: the most common way to start a goroutine. The () in the end calls it
		go func() {
			// since Go 1.22, each iteration has its own "i". Before it, all goroutines shared the same variable and
			// usually printed the last value. In old code you will see "go func(i int) { ... }(i)" to avoid this
			fmt.Print(i, " ")
		}()
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Println() // to break line

	fmt.Println("--- 4. params are evaluated before the goroutine starts")
	value := "original"
	for i := 1; i <= 5; i++ {
		go func() {
			value += " " + fmt.Sprint(i)
		}()
	}
	time.Sleep(100 * time.Millisecond)
	fmt.Println("origianl value:", value)

	fmt.Println("--- 5. numbers of this program")
	fmt.Println("goroutines alive:", runtime.NumGoroutine())                // 1: only main, the others have already finished
	fmt.Println("goroutines executing in parallel:", runtime.GOMAXPROCS(0)) // maximum, usually the number of CPU cores. 0 = only read the value

	fmt.Println("--- 6. main ends and kills everyone")
	go work("E", 1*time.Second) // "E finished" is never printed. Maybe not even "E started"
	time.Sleep(50 * time.Millisecond)
	fmt.Println("end of main")
}
