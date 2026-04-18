package main

import (
	"fmt"
	"strings"
)

func main() {
	greeting := strings.Repeat("hello ", 3)
	upper := strings.ToUpper(greeting)
	if strings.Contains(upper, "HELLO") {
		fmt.Println(upper)
	}
}
