package main

import(
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

// use case: call an external API without waiting forever.
// http.Get has no timeout. If the server never answers, the program is stuck

const ctxIdKey = "id"

// ctx is always the first param
func fetch(ctx context.Context, url string)(string, error){
	id, ok := ctx.Value(ctxIdKey).(string)
	if !ok {
		return "", fmt.Errorf("Context ID not found")
	}
	fmt.Println("---------\nStarting call " + id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if( err != nil ){
		return "", fmt.Errorf("CTX %v, creating request: %w", id, err)
	}
	fmt.Println("CTX "+ id +", Request object created")

	resp, err := http.DefaultClient.Do(req)
	if( err != nil ){
		return "", fmt.Errorf("CTX %v, calling api: %w", id, err)
	}
	defer resp.Body.Close()
	fmt.Println("CTX "+ id +", Server answered")

	// the timeout is valid for reading the body too, not only for the connection
	body, err := io.ReadAll(resp.Body)
	if( err != nil ){
		return "", fmt.Errorf("CTX %v, reading body: %w", id, err)
	}
	fmt.Println("CTX "+ id +", Finish to read body")
	return string(body), nil
}

func fetchWithTimeout(url string, ctxId string, timeout time.Duration){
	// context.Background() is the empty context, the origin of all the others
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	// context.WithDeadline has the same behavior, but receives the final time instead of a duration:
	// ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(3 * time.Second))
	defer cancel() // always call cancel, even when everything works. It releases the internal timer

	// define an ID for the context
	ctx = context.WithValue(ctx, ctxIdKey, ctxId)

	body, err := fetch(ctx, url)
	if( errors.Is(err, context.DeadlineExceeded) ){
		fmt.Println("CTX "+ ctxId +", timeout of", timeout, "-> gave up")
		return
	}
	if( err != nil ){
		fmt.Println("CTX "+ ctxId +", other error:", err)
		return
	}
	fmt.Println("CTX "+ ctxId +", timeout of", timeout, "->", body)
}

func main(){
	// fake local API that takes 1 second to answer
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		time.Sleep(1 * time.Second)
		fmt.Fprint(w, "hello from api")
	}))
	defer server.Close()

	fetchWithTimeout(server.URL, "1", 300 * time.Millisecond) // gave up. Context finishes after 300ms and server takes 1s to finish
	fetchWithTimeout(server.URL, "2", 3 * time.Second)        // hello from api
}
