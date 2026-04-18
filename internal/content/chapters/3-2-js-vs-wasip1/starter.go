//go:build js

package main

import "syscall/js"

func main() {
	doc := js.Global().Get("document")
	el := doc.Call("getElementById", "textbook-dom")
	el.Set("innerText", "hello from js/wasm")
}
