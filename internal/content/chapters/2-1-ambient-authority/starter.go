package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("/data/hello.txt")
	if err != nil {
		fmt.Printf("READ FAILED: %v\n", err)
		return
	}
	fmt.Printf("READ OK: %s", data)
}
