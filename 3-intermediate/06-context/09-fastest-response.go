package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// use case: ask the same thing to many servers, use the first successful answer and cancel the others

type answer struct {
	server string
	err    error
}

// return an Answer struct, only with server if does right or with server and error if context is canceled
func askServer(ctx context.Context, name string, duration time.Duration) answer {
	select {
	case <-time.After(duration):
		return answer{server: name}
	case <-ctx.Done():
		return answer{server: name, err: ctx.Err()}
	}
}

func fastest(ctx context.Context, servers map[string]time.Duration) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // when we return with the first answer, the other calls are canceled

	// buffer with space for everyone, so the slow ones can send the answer and finish even with nobody receiving
	answers_channel := make(chan answer, len(servers))
	for name, duration := range servers {
		go func() { // creates a goroutine for each server
			answer_response := askServer(ctx, name, duration)
			fmt.Println("Finishing", answer_response.server, "routine:", answer_response.err)
			// write an Answer struct in the channel, even if the context is finished and no one will read this channel anymore
			answers_channel <- answer_response
		}()
	}

	var errs error
	for range servers {
		// Receives 1 response by time, in order the servers sent
		a := <-answers_channel
		if a.err == nil {
			// if it works, returns and defer cancels the context and stop the other goroutines (by select in askServer)
			return a.server, nil
		}
		// after some server works and the function is returned, this loop is not executed anymore and no one listen the channel anymore,
		// so the canceled goroutines write in the channel, but no one read (he's already finished)
		//
		// if an error happens, all errors are grouped in a single message to know what and why all servers failed
		errs = errors.Join(errs, fmt.Errorf("%s: %w", a.server, a.err))
	}
	return "", errs // everyone failed
}

func main() {
	servers := map[string]time.Duration{
		"brazil": 50 * time.Millisecond,
		"usa":    200 * time.Millisecond,
		"japan":  400 * time.Millisecond,
	}

	fmt.Println("---- when some routine returns at time")
	fmt.Println(fastest(context.Background(), servers)) // brazil <nil>

	time.Sleep(1 * time.Second)
	fmt.Println("---- when no one routine returns at time")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	fmt.Println(fastest(ctx, servers)) // the 3 servers with "context deadline exceeded"
}
