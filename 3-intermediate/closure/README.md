# Closures in Go

### What is a closure

A closure is a function that uses variables and functions declared outside its own body, within the function where it was created. It retains access to these variables even after the external function has finished.

In other words, closure is an anonymous function that accesses data from its parent function. Not every anonymous function is a closure, it's only a closure if it uses something from the outside.

> A fundamental characteristic of a closure is their ability to **continue accessing variables even after the parent function ends**. Th data are not removed from memory along with their original function, but they are not moved from inside the closure. They passed to work like a pseudo-global variable, accessed only by this closure.

```go
min := 5

// NOT a closure: only uses its own param
isEven := func(value int) bool { return value%2 == 0 }

// closure: uses "min", that is declared outside
isBigger := func(value int) bool { return value > min }
```

### Simple example

```go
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
```

### How does it work?

Usually, a local variable lives in the **stack**, and its space is released when the function returns. In `newCounter`, this would destroy `count`.

But the compiler analyses the code and sees that the returned function still needs `count`. So it stores the variable in the **heap**, a memory area that doesn't depend on the function being running. This analysis is called **escape analysis**.

The function value returned by `newCounter` keeps two things:

1. the code to be executed
2. a reference to the captured variable (`count`, in the `heap` memory)

```
a ──> [ code | reference ] ──> count = 3   (heap)
b ──> [ code | reference ] ──> count = 1   (heap)
```

Each call of `newCounter` creates a new `count`, that's why `a` and `b` are independent. While `a` is in use, its `count` stays alive. When nobody uses it anymore, the garbage collector can release the memory.

To see the compiler decision, run `go build -gcflags=-m myfile.go` and look for `moved to heap: count`.

**OBS:** the closure captures the variable, not a copy of its value. If the variable changes, the closure sees the new value:

```go
x := 10
show := func() { fmt.Println(x) }
x = 20
show() // 20
```

### Where it's used

- **HTTP middleware**: the returned handler captures the next handler (see the real example below)
- **Filter, map and sort**: `sort.Slice(people, func(i, j int) bool { return people[i].age < people[j].age })` captures `people`
- **defer**: `defer func() { ... }()` can read and change variables of the function that is ending
- **Goroutines**: `go func() { ... }()` uses data from the outside. If many goroutines change the same variable, it must be protected (e.g. with `sync.Mutex`)
- **Tests**: `t.Run("name", func(t *testing.T) { ... })` uses the data of the test case
- **Private state**: in `newCounter`, nobody can change `count` directly, only by calling the function

### Real example: HTTP middleware

A middleware runs some code before and/or after a request. Here, one checks an API token and another logs how long the request took. The handler `hello` doesn't need to know about any of them.

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// the returned function captures "next"
func withLog(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		log.Println(r.Method, r.URL.Path, time.Since(start))
	}
}

// the returned function captures "token" and "next"
func withToken(token string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Token") != token {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello!")
}

func main() {
	// in a real system the token comes from an environment variable, never from the code
	http.HandleFunc("/hello", withLog(withToken("my-token", hello)))
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
```

`withLog` and `withToken` run only once, when the server starts. But the functions they returned are executed in every request, and still remember `token` and `next`. This is the closure working.

To test it, run the file and execute in another terminal:

```
curl localhost:8080/hello                             # invalid token
curl -H "X-Api-Token: my-token" localhost:8080/hello  # hello!
```
