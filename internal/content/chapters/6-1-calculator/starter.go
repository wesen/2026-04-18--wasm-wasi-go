package main

//go:wasmexport add
func add(a, b int32) int32 { return a + b }

//go:wasmexport sub
func sub(a, b int32) int32 { return a - b }

//go:wasmexport mul
func mul(a, b int32) int32 { return a * b }

//go:wasmexport div
func div(a, b int32) int32 {
	if b == 0 {
		// A divide-by-zero in Go panics; here we return a sentinel so the
		// reactor keeps working rather than trapping. Try it and inspect the
		// timeline: export_call → export_return with the sentinel.
		return -1
	}
	return a / b
}

func main() {}
