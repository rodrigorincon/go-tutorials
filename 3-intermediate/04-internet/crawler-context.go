package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	// another way to do requests with timeout: using contexts
	// context will close the connection and stop the process after a defined time or when a specified time comes
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.google.com", nil)
	if err != nil {
		fmt.Println("fail to create request:", err.Error())
		return
	}

	// req doesn't do the call, it's necessary use other object to do it
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("fail to connect with URL:", err.Error())
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println("Fail in http call. Status:", resp.StatusCode)
		return
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("fail to read the response body:", err.Error())
		return
	}

	textToSearch := []byte(`name="q"`)
	textFound := bytes.Contains(bodyBytes, textToSearch)

	fmt.Println("Text found:", textFound)
}
