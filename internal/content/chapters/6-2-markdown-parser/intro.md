# A Markdown parser

A reactor split across two files: `main.go` declares the `//go:wasmexport` entry point; `parser.go` holds the parser state and line-at-a-time tokenizer. The compile service writes both files into the same scratch directory and runs one `go build` — the Go toolchain sees them as one package.

Multi-file is the first real case-study format. Your editor now has a tab bar at the top; click between `main.go` and `parser.go` to see each. Edit either — the single debounced compile covers both. The reactor pane exposes two exports: `lineCount` tells you how many lines the parser found, and `firstHeading` returns the byte offset of the first `#` heading so you can grab it from the memory strip.

The input is a hard-coded Markdown string at the top of `parser.go`. Edit it, recompile, call `lineCount` and `firstHeading` — the numbers update. This is the primitive a real editor-side Markdown preview would use: keep the reactor alive, send edits, ask for parse results.

Look at the size panel. This binary is noticeably larger than the minimal-reactor chapter (4.2) because of the string operations, but the `runtime` bar is still dominant. Multi-file doesn't change the weight story; it just lets your user code grow.
