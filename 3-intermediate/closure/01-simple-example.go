package main

import "fmt"

// newCounter returns a function
func newCounter() func() int {
	count := 0
	return func() int {
		count++ // "count" belongs to newCounter, not to this function
		return count
	}
}

func main() {
	a := newCounter()
	fmt.Println(a()) // 1
	fmt.Println(a()) // 2

	b := newCounter()
	fmt.Println(b()) // 1 (b has its own "count")
	fmt.Println(a()) // 3 (a was not affected by b)
}