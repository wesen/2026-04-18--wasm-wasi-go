package main

import "unsafe"

var greeting = "hello in linear memory"

//go:wasmexport greetingPtr
func greetingPtr() int32 {
	return int32(uintptr(unsafe.Pointer(unsafe.StringData(greeting))))
}

//go:wasmexport greetingLen
func greetingLen() int32 {
	return int32(len(greeting))
}

func main() {}
