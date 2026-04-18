# From CLI to reactor

The starter is a classic Go CLI: read `os.Args`, print them. Under the default wasip1 command target, it runs the way you'd expect — you can even edit the host pane's `args` field to pass positional arguments.

Now do the two-step transformation that turns this code into a WASI library.

**Step one:** keep the same code, but rename `main` to `run` and annotate it:

```go
//go:wasmexport greetAll
func greetAll() int32 {
    // note: os.Args isn't meaningful here because the reactor isn't
    // a process — there are no command-line args.
    fmt.Println("reactor: greetAll called")
    return 0
}

func main() {}  // stays empty; required by the Go toolchain
```

**Step two:** flip BuildMode to `reactor`. Compile. The reactor pane shows `greetAll`; press it and watch the event timeline.

What you've done in three edits is turn a process into a library. Same Go, same runtime, but the host now calls your logic instead of running a program against it. That's the shift the WASI component model builds on.
