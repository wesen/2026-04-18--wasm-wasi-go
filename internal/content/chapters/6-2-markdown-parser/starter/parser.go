package main

import (
	"strings"
	"unsafe"
)

var input = `# hello

Some prose here.

## Sub-heading

- a bullet
- another

Trailing paragraph.
`

// parseAll counts non-empty lines. Realistic parsers would emit a token
// stream; for this chapter the count is enough to prove the multi-file
// build works end-to-end.
func parseAll() int {
	n := 0
	for _, line := range strings.Split(input, "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n
}

// firstHeadingOffset returns the byte offset within linear memory at
// which the first '#' heading line begins, or -1 if none. The reader
// can type that offset into the memory strip and see the heading text.
func firstHeadingOffset() int {
	base := uintptr(unsafe.Pointer(unsafe.StringData(input)))
	for i, line := range strings.Split(input, "\n") {
		if strings.HasPrefix(line, "#") {
			return int(base) + lineStartOffset(i)
		}
	}
	return -1
}

func lineStartOffset(line int) int {
	off := 0
	for i, r := range input {
		if line == 0 {
			return i
		}
		if r == '\n' {
			line--
			off = i + 1
		}
	}
	return off
}
