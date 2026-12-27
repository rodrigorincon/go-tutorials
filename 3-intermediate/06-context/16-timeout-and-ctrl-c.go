package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// use case: a long task that must stop when the time is over or when the user presses ctrl+c, whichever comes first

func longTask(ctx context.Context) error {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			fmt.Println("working...")
		case <-ctx.Done(): // closed in both cases: timeout or ctrl+c
			return ctx.Err()
		}
	}
}

func main() {
	// parent: canceled by ctrl+c (SIGINT) or by a kill (SIGTERM)
	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop() // stops listening to the signals, ctrl+c goes back to its default behavior

	// child: canceled after 5s, or when the parent is canceled
	ctx, cancel := context.WithTimeout(sigCtx, 5*time.Second)
	defer cancel()

	fmt.Println("press ctrl+c to interrupt, or wait 5s")
	err := longTask(ctx)

	// ctx.Err() tells the reason of the cancellation
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		fmt.Println("time is over")
	case errors.Is(err, context.Canceled):
		fmt.Println("interrupted by a signal")
	}
}
