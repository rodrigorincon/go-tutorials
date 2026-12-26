package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	// do the http call (download the page)
	// BAD WAY: resp, err := http.Get("https://www.google.com")
	// http.Get has no timeout: if the server hangs, the program hangs forever
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("https://www.google.com")
	if err != nil {
		fmt.Println("fail to connect with URL:", err.Error())
		return
	}
	defer resp.Body.Close()

	// check if http code = 200
	if resp.StatusCode != http.StatusOK {
		fmt.Println("Fail in http call. Status:", resp.StatusCode)
		return
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("fail to read the response body:", err.Error())
		return
	}

	// search by the name of the field
	textToSearch := []byte(`name="q"`)
	textFound := bytes.Contains(bodyBytes, textToSearch)

	fmt.Println("Text found:", textFound)
}
