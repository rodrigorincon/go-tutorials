package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
)

// use case: carry data of the request (request id, logged user) through all the functions.
// With the request id in all the logs, we can find everything that happened in a single request

// the key has its own private type, so other packages can't overwrite our value by accident
type contextKey struct{}

///// GETTER AND SETTER FROM CONTEXT ID. IT'S NOT REQUIRED, BUT I WANT TO USE IT TO ORGANIZE

// only these two functions touch the key. The rest of the code uses them
func withRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}

func requestID(ctx context.Context) string {
	id, ok := ctx.Value(contextKey{}).(string) // Value returns any, so we need to convert
	if !ok {
		return "unknown"
	}
	return id
}

///// USUAL CODE

func log(ctx context.Context, message string) {
	fmt.Printf("[request %s] %s\n", requestID(ctx), message)
}

// middleware: adds the id before calling the handler
func withID(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := withRequestID(r.Context(), r.Header.Get("X-Request-Id"))
		next(w, r.WithContext(ctx)) // a context never changes, we always create a new one
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	log(r.Context(), "handler started")
	// GOOD: the product is a normal param. BAD: hide it in the context
	saveOrder(r.Context(), "book")
}

func saveOrder(ctx context.Context, product string) {
	log(ctx, "saving order of "+product)
}

func main() {
	for _, id := range []string{"abc", "xyz"} {
		req := httptest.NewRequest(http.MethodPost, "/orders", nil)
		req.Header.Set("X-Request-Id", id)
		withID(handler)(httptest.NewRecorder(), req)
	}

	log(context.Background(), "without id") // [request unknown] without id
}
