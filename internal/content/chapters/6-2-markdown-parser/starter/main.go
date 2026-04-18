package main

//go:wasmexport lineCount
func lineCount() int32 {
	return int32(parseAll())
}

//go:wasmexport firstHeading
func firstHeading() int32 {
	return int32(firstHeadingOffset())
}

func main() {}
