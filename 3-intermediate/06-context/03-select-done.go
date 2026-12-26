package main

import(
	"context"
	"fmt"
	"time"
)

// the minimum about channels to understand this exercise:
// - a goroutine is a function running concurrently. We start it with "go myFunction()"
// - a channel is a pipe to send values between goroutines: "ch <- value" sends and "value := <-ch" receives
// - receiving blocks: the code stops in that line until a value arrives (or the channel is closed)
// - select waits for many channels at the same time and runs the case of the first one that is ready
//
// ctx.Done() returns a channel that is closed when the context ends. So "<-ctx.Done()" means "wait until the end"
// ctx.Done() is dispatched by timeout, closed chanel, cancel() or parent context ended. Whatever the reason, if the context is done, 
// this function dispatch

func slowCalculation()int{
	time.Sleep(1 * time.Second)
	return 42
}

// slowCalculation doesn't know context, so we wait for "the result OR the end of the context"
func calculate(ctx context.Context)(int, error){
	// the 1 is the buffer size: it can store 1 value even if nobody is receiving.
	// Without it, after a timeout the goroutine would be blocked forever in "result <-" (goroutine leak)
	result := make(chan int, 1)

	go func(){
		result <- slowCalculation() // creates a thread that will work by 1 second
	}()

	select { // select waits for one of these things. What happens first is executed
	case value := <-result: // if everything finished alright
		return value, nil
	case <-ctx.Done(): // if it's stopped in the middle
		// OBS: we stopped waiting, but slowCalculation is still running until its end,
		// because it doesn't receive ctx
		return 0, ctx.Err()
	}
}

// how to do a "sleep" that can be interrupted. time.Sleep ignores the context
func sleep(ctx context.Context, duration time.Duration)error{
	select { // select waits for one of these things. What happens first is executed
	case <-time.After(duration):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func main(){
	short, cancelShort := context.WithTimeout(context.Background(), 200 * time.Millisecond)
	defer cancelShort()
	fmt.Println(calculate(short)) // 0 context deadline exceeded. time ends before thread finishess

	long, cancelLong := context.WithTimeout(context.Background(), 3 * time.Second)
	defer cancelLong()
	fmt.Println(calculate(long)) // 42 <nil>

	start := time.Now()
	err := sleep(short, 10 * time.Second) // this context is already ended, so it returns immediately
	fmt.Println(err, "- waited for", time.Since(start))

	opened, cancelOpen := context.WithTimeout(context.Background(), 3 * time.Second)
	defer cancelOpen()
	start = time.Now()
	err = sleep(opened, 10 * time.Second) // this context is open, so it runs and it's finished by timeout context
	fmt.Println(err, "- waited for", time.Since(start))

	opened2, cancelOpen2 := context.WithTimeout(context.Background(), 3 * time.Second)
	defer cancelOpen2()
	start = time.Now()
	err = sleep(opened2, 1 * time.Second) // this context is open, so it runs until finishes the work
	fmt.Println(err, "- waited for", time.Since(start))
}
