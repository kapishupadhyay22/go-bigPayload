package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func main() {
	// To disable keep-alive, we create a custom Transport for our client
	// and set the `DisableKeepAlives` field to true.
	client := &http.Client{
		Transport: &http.Transport{
			// MaxIdleConns controls the maximum number of idle (keep-alive)
			// connections. Since we are hitting one host, 1 is sufficient.
			MaxIdleConns: 1,
			DisableKeepAlives: true,
			// IdleConnTimeout is the maximum amount of time an idle
			// connection will remain open before closing itself.
			IdleConnTimeout: 30 * time.Second,
		},
	}

	// The target URL for our API server.
	url := "http://localhost:8082"

	log.Println("Starting client (Keep-Alive DISABLED)...")
	log.Printf("Sending 10 requests to %s with a 500ms delay between each.\n", url)

	// Loop 10 times to send the requests.
	for i := 1; i <= 100 ; i++ {
		fmt.Println(time.Now().Unix())
		// Create a new GET request for each iteration.
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			log.Fatalf("Error creating request: %v", err)
		}

		// Record the start time to measure latency.
		startTime := time.Now()

		// Execute the request. A new connection will be made for this call.
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Error sending request #%d: %v", i, err)
			// Sleep even if there's an error to maintain the 500ms rhythm.
			time.Sleep(500 * time.Millisecond)
			continue // a "continue" is better than a fatal error in a loop.
		}

		defer resp.Body.Close()

		// We still need to read the body to completion.
		bytesRead, err := io.Copy(io.Discard, resp.Body)
		if err != nil {
			log.Fatalf("Error reading response body for request #%d: %v", i, err)
		}

		// Calculate how long the request took.
		duration := time.Since(startTime)

		log.Printf(
			"Request #%d: Status=%s, Body=%d bytes, Duration=%s",
			i,
			resp.Status,
			bytesRead,
			duration,
		)

		if i < 1000 {
			time.Sleep(300 * time.Millisecond)
		}
	}

	log.Println("\nFinished sending 10 requests.")
}

