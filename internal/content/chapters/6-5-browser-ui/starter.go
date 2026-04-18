//go:build js

package main

import (
	"fmt"
	"syscall/js"
	"time"
)

func main() {
	doc := js.Global().Get("document")
	el := doc.Call("getElementById", "textbook-dom")
	start := time.Now()
	for i := 0; i < 3; i++ {
		msg := fmt.Sprintf("tick %d (+%dms)", i, time.Since(start).Milliseconds())
		el.Set("innerText", msg)
		time.Sleep(200 * time.Millisecond)
	}
	el.Set("innerText", "done.")
}
