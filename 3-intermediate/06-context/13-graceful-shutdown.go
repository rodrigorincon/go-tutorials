package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// use case: finish the program without interrupting who is being served.
// Docker and Kubernetes send SIGTERM before killing the program. Ctrl+C sends SIGINT

// to test:
// 1. run this file
// 2. in another terminal: curl localhost:8080
// 3. press Ctrl+C here before the 5 seconds. The curl still receives the answer

func main() {
	// this context is canceled when the program receives one of these signals
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := &http.Server{
		Addr: "localhost:8080",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Println("request received") // printed in server
			time.Sleep(5 * time.Second)
			fmt.Fprintln(w, "finished!") // print in client
		}),
	}

	// create a goroutine to listen requests and write errors in the channel. Error happens when close or do a shutdown.
	// Requests and responses are not written in the channel, only the error type when is finished
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()
	fmt.Println("running server in http://localhost:8080 - press Ctrl+C to stop")

	// waits for context done or server error. Context is done with CTRL+C (SIGINT directly in OS or SIGTERM in containers)
	select {
	case err := <-serverErr: // e.g. the port is already in use
		fmt.Println("server failed:", err)
		return
	case <-ctx.Done(): //CTRL+C does system enters here and continues after the select
		stop() // from now on, a second Ctrl+C kills the program immediately
		fmt.Println("shutting down, waiting for the open requests")
	}

	// ctx is already canceled, so we need a new one, created from Background.
	// Shutdown stops accepting new requests and waits up to 10 seconds for the open ones
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Println("server code stucks here waiting for the completed shutdown signal")
	if err := server.Shutdown(shutdownCtx); err != nil {
		fmt.Println("some requests were interrupted:", err)
		return
	}

	err := <-serverErr // read what was the error type that shutdown returns
	// ErrServerClosed is the expected result after Shutdown
	if !errors.Is(err, http.ErrServerClosed) {
		fmt.Println("server error:", err)
	}
	fmt.Println("everything finished")
}
