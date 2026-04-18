package main

import (
	"fmt"
	"os"
)

const path = "/data/notes.txt"

//go:wasmexport writeNote
func writeNote(n int32) int32 {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Printf("open: %v\n", err)
		return -1
	}
	defer f.Close()
	if _, err := fmt.Fprintf(f, "note #%d\n", n); err != nil {
		fmt.Printf("write: %v\n", err)
		return -1
	}
	return n
}

//go:wasmexport readNote
func readNote() int32 {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("read: %v\n", err)
		return -1
	}
	fmt.Printf("--- %s (%d bytes) ---\n%s", path, len(data), data)
	return int32(len(data))
}

func main() {}
