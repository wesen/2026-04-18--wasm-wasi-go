package main

//go:wasmexport greet
func greet() int32 {
	return 42
}

func main() {}
