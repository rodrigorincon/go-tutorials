package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// use case: call a blocking function that doesn't accept ctx and that we can't change (e.g. from an old library).
// 03-select-done.go shows the basics of select. Here we see what happens with the function after we stop waiting

// imagine that this function comes from an old library: we can't add ctx to it
func oldLibGenerateReport(name string) (string, error) {
	if name == "" {
		return "", errors.New("name is required")
	}
	for page := 1; page <= 3; page++ {
		time.Sleep(200 * time.Millisecond)
		fmt.Printf("    [library] %s: page %d done\n", name, page)
	}
	fmt.Printf("    [library] %s: proccess done\n", name)
	return name + ".pdf", nil
}

// a channel sends only one value, so we group the return values in a struct
type result struct {
	value string
	err   error
}

// runWithContext waits for "the return of fn OR the end of the context", what happens first.
func runWithContext(ctx context.Context, name string) (string, error) {
	var empty string

	// if the context has already ended, don't even start: after starting, it's impossible to stop fn
	if err := ctx.Err(); err != nil {
		return empty, err
	}

	// the buffer lets the goroutine send its result and finish, even if nobody is waiting anymore.
	// Without it, the goroutine would be blocked forever after a timeout (goroutine leak)
	done := make(chan result, 1)
	go func() {
		value, err := oldLibGenerateReport(name)
		// send the result by the channel. Writing in a variable of the outer function could cause a data race
		done <- result{value, err}
	}()

	select {
	case r := <-done: // receive some data from channel (old lib function ends and goroutine write the response there)
		return r.value, r.err
	case <-ctx.Done():
		return empty, ctx.Err() // we stopped waiting, but fn is STILL RUNNING
	}
}

func report(ctx context.Context, name string) {
	file, err := runWithContext(ctx, name)
	if err != nil {
		fmt.Println("no report:", err)
		return
	}
	fmt.Println("report ready:", file)
}

func main() {
	fmt.Println("--- enough time")
	long, cancelLong := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelLong()
	report(long, "sales") // report ready: sales.pdf

	fmt.Println("--- the function returns an error")
	report(long, "") // no report: name is required

	fmt.Println("--- the time ends in the middle")
	short, cancelShort := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancelShort()
	report(short, "stock") // no report: context deadline exceeded

	// the pages 2 and 3 are still generated, even after the timeout. Their result is discarded
	fmt.Println("main continues, but the library is still working:")
	time.Sleep(500 * time.Millisecond)

	fmt.Println("--- the context has already ended")
	report(short, "clients") // no report: context deadline exceeded. No page is generated
}
