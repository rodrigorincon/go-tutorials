package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// use case: web request. Call an external api and stop processing in any place when raises the timeout
// We check if the context ends between each step of the process to finish it, because the functions doesn't use context stop
// a context doesn't stop the function that is using it. Use select doesn't solve it, because select says where stop wait, doesn't
// stop anything. And it's impossible stops a goroutine (used with select) outside it.

// To summarize, we have 2 options when we have a long workflow:
// goroutine + select (doesn't stop the routine outside and select doesn't stop anything)
// check if context between every step (used here)

type step struct {
	name string
	run  func() error
}

// runSteps is the only place that checks the context: when it ends, the next steps are not executed.
// A step that is already running is only interrupted if it uses ctx (like the http call does)
func runSteps(ctx context.Context, steps []step) error {
	for _, s := range steps {
		// check context before start every step. If ctx ends in the middle of a step, the step will do until the end unless it uses some
		// functions that use ctx internally (as http call ou response body read)
		err := ctx.Err()
		if err != nil {
			return fmt.Errorf("before %s: %w", s.name, err)
		}

		fmt.Println("---", s.name)
		err = s.run() // execute step
		if err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
	}
	return nil
}

func doMultiStepsAction(ctx context.Context) error {
	// this function was splitted in many steps. The steps share these variables (each step is a closure).
	// As these vars are shared, each one writes on the, and the next step can use them, as they're passing their values each other
	var (
		req       *http.Request
		resp      *http.Response
		bodyBytes []byte
		textFound bool
	)
	defer func() {
		if resp != nil { // it's nil if the call failed or didn't happen
			resp.Body.Close()
		}
	}()

	var steps = []step{
		{"creating request", func() (err error) {
			req, err = http.NewRequestWithContext(ctx, http.MethodGet, "https://www.google.com", nil)
			return err
		}},
		{"calling URL", func() (err error) {
			// req doesn't do the call, it's necessary use other object to do it.
			// As req has the ctx, the call is interrupted in the middle when the ctx ends
			resp, err = http.DefaultClient.Do(req)
			return err
		}},
		{"checking status", func() error {
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("unexpected status: %s", resp.Status)
			}
			return nil
		}},
		{"reading body", func() (err error) {
			// the ctx of the request also interrupts the reading of the body in the middle
			bodyBytes, err = io.ReadAll(resp.Body)
			return err
		}},
		{"searching for a part of the text", func() error {
			textFound = bytes.Contains(bodyBytes, []byte(`name="q"`))
			return nil
		}},
		{"showing the result", func() error {
			fmt.Println("Text found:", textFound)
			return nil
		}},
	}

	return runSteps(ctx, steps)
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()

	err := doMultiStepsAction(ctx)
	if err != nil {
		fmt.Println("request stopped:", err)
	}
}
