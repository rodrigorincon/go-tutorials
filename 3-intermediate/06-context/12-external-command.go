package main

import(
	"context"
	"fmt"
	"os/exec"
	"time"
)

// use case: run a program of the operating system and kill it if it takes too long

func main(){
	ctx, cancel := context.WithTimeout(context.Background(), 300 * time.Millisecond)
	defer cancel()

	// "sleep 10" is a Linux/Mac command that waits 10 seconds
	start := time.Now()
	err := exec.CommandContext(ctx, "sleep", "10").Run()

	fmt.Println("command error:", err) // signal: killed

	// the command error doesn't tell about the timeout, so check the context
	fmt.Println("context error:", ctx.Err()) // context deadline exceeded
	fmt.Println("waited 10 seconds?", time.Since(start) > 10 * time.Second) // false
}
