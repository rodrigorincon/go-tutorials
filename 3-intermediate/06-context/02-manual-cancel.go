package main

import(
	"context"
	"errors"
	"fmt"
	"time"
)

// use case: stop a long task because someone asked (e.g. a "cancel" button)
// this code doesn't work for CTRL+C, just for a explicit cancel() call inside the system

func fakeProcessFiles(ctx context.Context, total int)(int, error){
	for i := 0; i < total; i++ {
		// context doesn't stop the function by force! The function needs to check it and decide to stop.
		// ctx.Err() is nil while the context is active. In a loop, check it in each iteration
		err := ctx.Err()
		if err != nil {
			// if doesn't do this verification (or comment this return) the loop will run until the end
			return i, fmt.Errorf("processing files: %w", err)
		}
		time.Sleep(100 * time.Millisecond) // let's imagine here we process a file
	}
	return total, nil
}

func main(){
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // calling cancel twice is not a problem

	// simulates the user clicking in "cancel" after 350ms
	time.AfterFunc(350 * time.Millisecond, cancel)

	done, err := fakeProcessFiles(ctx, 100)
	fmt.Println("files processed:", done) // about 4 of 100
	fmt.Println("error:", err)            // processing files: context canceled

	// the two possible reasons:
	fmt.Println(errors.Is(err, context.Canceled))         // true  (someone called cancel)
	fmt.Println(errors.Is(err, context.DeadlineExceeded)) // false (the time is over)
}
