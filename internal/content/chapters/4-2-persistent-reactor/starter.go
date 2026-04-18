package main

var count int32

//go:wasmexport inc
func inc() int32 {
	count++
	return count
}

//go:wasmexport get
func get() int32 {
	return count
}

func main() {}
