package main

import (
	"sync/atomic"
	"time"
)

var (
	counter atomic.Int32
	started atomic.Bool
)

//go:wasmexport startCounter
func startCounter() int32 {
	if started.Swap(true) {
		return counter.Load()
	}
	go func() {
		for {
			counter.Add(1)
			time.Sleep(10 * time.Millisecond)
		}
	}()
	return 0
}

//go:wasmexport readCounter
func readCounter() int32 {
	return counter.Load()
}

func main() {}
