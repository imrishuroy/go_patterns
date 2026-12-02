package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	basicHandoff()
	signaling()
	pipelining()
}

// basicHandoff shows the core synchronization property of unbuffered channels.
// The sender blocks on "ch <- value" until a receiver calls "<-ch".
// Notice the 500ms pause: that is Goroutine A waiting for the receiver.
func basicHandoff() {
	fmt.Println("=== Basic Handoff ===")

	// make(chan T) with no second argument creates an unbuffered channel.
	ch := make(chan string)

	go func() {
		time.Sleep(500 * time.Millisecond)
		fmt.Println("  goroutine: about to send")
		ch <- "hello from goroutine" // blocks here until main receives
		fmt.Println("  goroutine: send complete (receiver took it)")
	}()

	fmt.Println("  main: waiting for value...")
	msg := <-ch // blocks here until the goroutine sends
	fmt.Println("  main: received:", msg)
}

// signaling uses a done channel to notify that a goroutine has finished.
// Closing a channel is a broadcast: every goroutine blocked on <-done
// unblocks at the same time. This is the idiomatic Go "done" pattern.
func signaling() {
	fmt.Println("\n=== Signaling with done channel ===")

	// struct{} uses zero bytes of memory -- the value itself carries no information.
	// We only care about the channel being closed, not any value sent through it.
	done := make(chan struct{})

	go func() {
		fmt.Println("  worker: starting")
		time.Sleep(300 * time.Millisecond)
		fmt.Println("  worker: finished")
		close(done) // broadcast to all listeners that work is done
	}()

	<-done // block until the goroutine signals done
	fmt.Println("  main: worker finished, continuing")
}

// pipelining chains goroutines using unbuffered channels.
// Each stage blocks when the next stage is not ready.
// This keeps memory flat: at most one value is in-flight at any time.
//
// Flow: produce --> double --> print (main goroutine acts as the final stage)
func pipelining() {
	fmt.Println("\n=== Pipelining ===")

	nums := make(chan int)
	doubled := make(chan int)

	var wg sync.WaitGroup
	wg.Add(2)

	// Stage 1: produce integers 1 to 5.
	// defer close(nums) tells stage 2 that no more values are coming.
	go func() {
		defer wg.Done()
		defer close(nums)
		for i := 1; i <= 5; i++ {
			nums <- i
		}
	}()

	// Stage 2: double each integer.
	// range nums reads until nums is closed. Then close(doubled) signals stage 3.
	go func() {
		defer wg.Done()
		defer close(doubled)
		for n := range nums {
			doubled <- n * 2
		}
	}()

	// Stage 3: consume in the main goroutine.
	// range doubled reads until doubled is closed by stage 2.
	for n := range doubled {
		fmt.Printf("  %d\n", n)
	}

	wg.Wait()
}
