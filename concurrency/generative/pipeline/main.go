package main

import (
	"fmt"
	"math"
)

// Pipeline: generate -> filterOdd -> square -> half -> print
//
// Input values:  0 1 2 3 4 5 6 7 8
// After filter:  0   2   4   6   8   (odd numbers removed)
// After square:  0   4  16  36  64
// After half:    0   2   8  18  32

func main() {
	source := generate(0, 1, 2, 3, 4, 5, 6, 7, 8)

	// Each stage takes the previous stage's output channel as its input.
	// Stages run concurrently: square starts processing 0 while filterOdd
	// is still filtering 1, 2, 3, etc.
	evens := filterOdd(source)
	squared := square(evens)
	halved := half(squared)

	fmt.Println("Pipeline: filter-even -> square -> halve")
	for v := range halved {
		fmt.Printf("  %d\n", v)
	}
}

// generate emits a fixed list of integers.
// It is the source stage: it has no input channel, only an output.
func generate(values ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out) // closing tells the next stage no more values are coming
		for _, v := range values {
			out <- v
		}
	}()
	return out
}

// filterOdd discards odd numbers, passing only even numbers downstream.
// It reads from in until in closes, then closes out.
// This "close propagation" is how the pipeline terminates stage by stage.
func filterOdd(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			if v%2 == 0 {
				out <- v // only even numbers pass through
			}
			// odd numbers are silently dropped
		}
	}()
	return out
}

// square raises each value to the power of 2.
func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- int(math.Pow(float64(v), 2))
		}
	}()
	return out
}

// half divides each value by 2 using integer division.
func half(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- v / 2
		}
	}()
	return out
}
