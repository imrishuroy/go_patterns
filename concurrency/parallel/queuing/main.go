package main

import (
	"fmt"
	"sync"
	"time"
)

// process acquires a semaphore slot on the calling goroutine (blocking if full),
// then spawns a goroutine to do the work and release the slot when done.
//
// Acquiring BEFORE go func() is what enforces the limit: the caller cannot
// submit a new task until an existing goroutine frees a slot.
func process(payload int, queue chan struct{}, wg *sync.WaitGroup) {
	queue <- struct{}{} // acquire: blocks if numWorkers slots are all taken

	go func() {
		defer wg.Done()
		defer func() { <-queue }() // release slot when goroutine exits

		fmt.Printf("  start  %2d  (active slots: %d/%d)\n", payload, len(queue), cap(queue))
		time.Sleep(300 * time.Millisecond)
		fmt.Printf("  finish %2d\n", payload)
	}()
}

func main() {
	const numWorkers = 3  // at most 3 goroutines run at once
	const numMessages = 10 // total tasks to process

	var wg sync.WaitGroup
	wg.Add(numMessages)

	// Buffered channel with capacity numWorkers acts as the semaphore.
	// Sending = acquire a slot. Receiving = release a slot.
	queue := make(chan struct{}, numWorkers)

	fmt.Printf("queuing: %d tasks, max %d concurrent\n\n", numMessages, numWorkers)

	for i := 1; i <= numMessages; i++ {
		process(i, queue, &wg)
	}

	wg.Wait()
	fmt.Println("\nall tasks complete")
}
