package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// contexts form a tree: each With... function creates a child from a parent.
// Canceling the parent cancels all the children. Canceling a child doesn't affect the parent

var ErrUserLoggedOut = errors.New("user logged out")

func main() {
	fmt.Println("--- canceling the child")
	parent, cancelParent := context.WithCancel(context.Background()) // his parent is the main context
	child1, cancelChild1 := context.WithCancel(parent)               // his parent is the specified context
	child2, cancelChild2 := context.WithCancel(parent)
	defer cancelChild2()

	cancelChild1()
	fmt.Println("child1:", child1.Err())                                           // context canceled
	fmt.Println("child2:", child2.Err())                                           // <nil>
	fmt.Println("parent:", parent.Err())                                           // <nil>
	fmt.Println("Child1 was canceled?", errors.Is(child1.Err(), context.Canceled)) // true

	fmt.Println("--- canceling the parent")
	cancelParent()
	fmt.Println("parent:", parent.Err())                                           // context canceled
	fmt.Println("child2:", child2.Err())                                           // context canceled
	fmt.Println("Child2 was canceled?", errors.Is(child2.Err(), context.Canceled)) // true
	fmt.Println("Parent was canceled?", errors.Is(parent.Err(), context.Canceled)) // true

	fmt.Println("--- a child can't live more than its parent")
	short, cancelShort := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancelShort()
	long, cancelLong := context.WithTimeout(short, 1*time.Hour) // the shortest time always wins
	defer cancelLong()
	deadline, _ := long.Deadline()
	fmt.Println("less than 1 second to finish?", time.Until(deadline) < time.Second) // true

	fmt.Println("--- telling the reason")
	ctxWithCause, cancelCause := context.WithCancelCause(context.Background())
	cancelCause(ErrUserLoggedOut)            // cancel the new context, passing the reason as parameter
	fmt.Println(ctxWithCause.Err())          // context canceled
	fmt.Println(context.Cause(ctxWithCause)) // user logged out

	fmt.Println("--- a task that must continue after the parent ends")
	// e.g. saving a log after the response was sent. It keeps the parent values, but not the cancellation
	independent := context.WithoutCancel(parent)
	fmt.Println("parent:", parent.Err())           // context canceled
	fmt.Println("independent:", independent.Err()) // <nil>
}
