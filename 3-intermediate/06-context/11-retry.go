package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// use case: try again when an API fails, with a limit for each try and a limit for everything

var ErrUnstable = errors.New("api is unstable")

// the ctx is not used inside tas function here, but in a real case it will be used. retry function just coordinates the retries and
// manage the actions that stop it
func retry(ctx context.Context, maxTries int, task func(ctx context.Context) error) error {
	wait := 100 * time.Millisecond
	var err error

	for try := 1; try <= maxTries; try++ {
		// limit of this try. It's a child, so the total limit is respected too
		tryCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
		err = task(tryCtx)
		cancel() // no defer here: defer only runs in the end of the function, not of the iteration

		if err == nil {
			return nil // breaks when some try works
		}
		fmt.Printf("try %d failed: %v\n", try, err)
		if try == maxTries {
			break // don't sleep in the end of last loop
		}

		// wait before trying again, but stop if the total limit ends
		select {
		case <-time.After(wait):
			wait *= 2 // wait more each time (exponential backoff), to not overload the API
		case <-ctx.Done():
			return fmt.Errorf("retry interrupted: %w", ctx.Err())
		}
	}
	return fmt.Errorf("all %d tries failed: %w", maxTries, err)
}

func main() {
	fmt.Println("--- works in the third try")
	calls := 0
	err := retry(context.Background(), 5, func(ctx context.Context) error {
		// count the number of tries and the 2 firsts fail
		calls++
		if calls < 3 {
			return ErrUnstable
		}
		return nil
	})
	fmt.Println("result:", err) // <nil>

	fmt.Println("--- all tries fails")
	err = retry(context.Background(), 5, func(ctx context.Context) error {
		return ErrUnstable
	})
	fmt.Println("result:", err) // all 5 tries failed: api is unstable

	fmt.Println("--- the total time ends before the tries")
	// keep trying for 500ms and no one try works in this time, closing the context before some try works
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	err = retry(ctx, 100, func(ctx context.Context) error {
		return ErrUnstable
	})
	fmt.Println("result:", err) // retry interrupted: context deadline exceeded
}
