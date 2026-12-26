package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

// use case: web request. Each request has its own context, r.Context(), that is canceled when:
// - the client disconnects (closed the page, for example)
// - the handler returns
// So we don't waste database and CPU with an answer that nobody will receive

// let's imagine here we have a database query. In a real system: db.QueryContext(ctx, "SELECT ...")
func queryReport(ctx context.Context, duration time.Duration) (string, error) {
	select { // waits for one of these options ends and execute the block of what ends first
	case <-time.After(duration): // after X seconds
		return "report ready", nil
	case <-ctx.Done(): // context finished (client closes the connection)
		return "", fmt.Errorf("querying report: %w", ctx.Err())
	}
}

func reportHandler(w http.ResponseWriter, r *http.Request) {
	duration, err := time.ParseDuration(r.URL.Query().Get("duration"))
	if err != nil {
		http.Error(w, "invalid duration", http.StatusBadRequest)
		return
	}

	// child of the request context: ends if the client leaves OR after 500ms
	ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
	defer cancel()

	report, err := queryReport(ctx, duration)
	switch {
	case err == nil:
		fmt.Fprint(w, report)
	case errors.Is(err, context.DeadlineExceeded):
		http.Error(w, "report took too long", http.StatusGatewayTimeout)
	case errors.Is(err, context.Canceled):
		fmt.Println("  [server] client left, query stopped") // there is nobody to answer
	default:
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

func callServer(url string, clientTimeout time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), clientTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		fmt.Println("  [client] error:", err)
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("  [client] gave up")
		return
	}
	defer resp.Body.Close()
	fmt.Println("  [client] status:", resp.StatusCode)
}

func main() {
	server := httptest.NewServer(http.HandlerFunc(reportHandler))
	defer server.Close() // waits for the running handlers

	fmt.Println("fast query:")
	callServer(server.URL+"?duration=50ms", 5*time.Second) // 200

	fmt.Println("slow query, the server limit ends first:")
	callServer(server.URL+"?duration=10s", 5*time.Second) // 504

	fmt.Println("slow query, the client leaves first:")
	callServer(server.URL+"?duration=10s", 100*time.Millisecond) // gave up, and the server notices it
}
