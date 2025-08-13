// GOROUTINES AND CHANNELS (Go's concurrency model)
package main

import (
	"fmt"
	"time"
)

func concurrencyExample() {
	// Channel for communication between goroutines
	messages := make(chan string)

	// Start a goroutine (like async function but different)
	go func() {
		time.Sleep(1 * time.Second)
		messages <- "Hello from goroutine!" // Send to channel
	}()

	// Receive from channel (blocks until message arrives)
	msg := <-messages
	fmt.Println(msg)
}

// Buffered channel example
func bufferedChannelExample() {
	// Buffer of 2 - can send 2 messages without receiver
	jobs := make(chan int, 2)
	results := make(chan int, 2)

	// Worker goroutine
	go func() {
		for job := range jobs {
			results <- job * job // Square the number
		}
		close(results)
	}()

	// Send jobs
	jobs <- 1
	jobs <- 2
	close(jobs)

	// Receive results
	for result := range results {
		fmt.Printf("Result: %d\n", result)
	}
}

func main() {
	concurrencyExample()
	bufferedChannelExample()
}
