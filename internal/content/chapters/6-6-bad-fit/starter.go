package main

import (
	"fmt"
	"os/exec"
)

func main() {
	cmd := exec.Command("/bin/echo", "hello from a subprocess")
	out, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("exec failed: %v\n", err)
		fmt.Println("Lesson: WASI preview 1 has no fork/exec. A program that needs subprocesses is a bad fit.")
		return
	}
	fmt.Printf("unexpected success: %q\n", out)
}
