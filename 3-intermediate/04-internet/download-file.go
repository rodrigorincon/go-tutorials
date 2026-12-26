package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	// do the http call (download the file)
	// BAD WAY: resp, err := http.Get("URLs")
	// http.Get has no timeout: if the server hangs, the program hangs forever
	client := http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get("https://www.w3.org/WAI/ER/tests/xhtml/testfiles/resources/pdf/dummy.pdf")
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

	// Create the file only after the checks: os.Create erases the content of an existing file
	file, err := os.Create("downloaded-pdf.pdf")
	if err != nil {
		fmt.Println("File can't be created:", err.Error())
		return
	}
	defer file.Close()

	// copy the stream data from the response body to the file
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		fmt.Println("Fail copying data to the file:", err.Error())
		return
	}

	// some write errors only appear when closing. The deferred Close above covers the early returns
	err = file.Close()
	if err != nil {
		fmt.Println("Fail closing the file:", err.Error())
		return
	}
	fmt.Println("File downloaded:", file.Name())
}
