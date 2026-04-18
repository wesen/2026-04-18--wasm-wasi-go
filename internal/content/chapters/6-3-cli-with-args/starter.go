package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: prog <name>")
		os.Exit(1)
	}
	fmt.Printf("hello, %s!\n", os.Args[1])
}
