package main

import (
	"fmt"
	"os"
)

func main() {
	// "I can always find my own binary."  That's true of a Unix process;
	// it reads /proc/self/exe.  A WASI module is not a process — there is
	// no /proc, no self, no exe.
	_, err := os.Readlink("/proc/self/exe")
	if err != nil {
		fmt.Printf("readlink failed: %v\n", err)
		fmt.Println("Lesson: a WASI module has no /proc and no process identity.")
		return
	}
	fmt.Println("unexpected: readlink succeeded")
}
