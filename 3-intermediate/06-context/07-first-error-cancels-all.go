package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup" // to install, run go mod init MODULE_NAME and go get LIBRARY
)

// use case: a page needs data from many services, called at the same time.
// If one fails the page can't be built, so we cancel the others instead of waiting for them

var ErrServiceOffline = errors.New("service offline")

// let's imagine here we have an http call
func callService(ctx context.Context, name string, duration time.Duration, fail bool) error {
	select {
	case <-time.After(duration):
		if fail {
			fmt.Println(name, "fail")
			return fmt.Errorf("calling %s: %w", name, ErrServiceOffline)
		}
		fmt.Println(name, "ok")
		return nil
	case <-ctx.Done():
		fmt.Println(name, "canceled")
		return ctx.Err()
	}
}

func loadPage(ctx context.Context) error {
	// WithCancelCause stores only the first reason. The next calls to cancel are ignored
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	services := []struct {
		name     string
		duration time.Duration
		fail     bool
	}{
		{"user", 50 * time.Millisecond, false},
		{"payment", 150 * time.Millisecond, true},
		{"recommendation", 10 * time.Second, false},
	}

	var wg sync.WaitGroup
	for _, s := range services {
		wg.Add(1)   // add 1 in counter of how much opening threads we have
		go func() { // create a new thread
			defer wg.Done() // decrease 1 in counter
			if err := callService(ctx, s.name, s.duration, s.fail); err != nil {
				cancel(err) // tells all the others to stop
			}
		}()
	}
	wg.Wait() // waits counter comes to 0 (all threads be finished)

	return context.Cause(ctx) // nil if nobody canceled
}

// repeat the above function, but using errgroup function
func loadPageWithErrgroup(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)
	// errgroup doesnt need defer cancel, it does internally

	services := []struct {
		name     string
		duration time.Duration
		fail     bool
	}{
		{"user", 50 * time.Millisecond, false},
		{"payment", 150 * time.Millisecond, true},
		{"recommendation", 10 * time.Second, false},
	}

	for _, s := range services {
		s := s
		g.Go(func() error {
			// as cancel context is done internally in errgroup, doesn't need to do it here, just need to pass the error (returns nil if not)
			return callService(ctx, s.name, s.duration, s.fail)
		})
	}

	return g.Wait() // errgroup do all WaitGroup setup, counts and waits internally
}

func main() {
	fmt.Println("---- running without lib")
	start := time.Now()
	err := loadPage(context.Background())

	fmt.Println("error:", err)                                                            // calling payment: service offline
	fmt.Println("waited for the 10 seconds service?", time.Since(start) > 10*time.Second) // false

	// professional code using errgroup library, that do the same as above, but wrap some things, allowing do with less code and
	// worry with less things

	fmt.Println("---- using errgroup")
	start = time.Now()
	err = loadPageWithErrgroup(context.Background())

	fmt.Println("error:", err)
	fmt.Println("waited for the 10 seconds service?", time.Since(start) > 10*time.Second)
}
