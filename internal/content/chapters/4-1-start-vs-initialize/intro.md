# _start vs _initialize

A WASI module exports exactly one lifecycle entry point: either `_start` (it's a command — the host runs it, it terminates) or `_initialize` (it's a reactor — the host initializes it, then calls into it repeatedly).

The starter is a command. Press **run** and the timeline is linear: `instantiate_start` → a burst of WASI init calls → `start_call` → `fd_write` of the greeting → `exit 0`. The module is gone after that.

Now flip BuildMode from **command** to **reactor**. The timeline's shape changes. The compile service invokes `go build -buildmode=c-shared`; the output module has `_initialize` instead of `_start` and is kept alive by the runtime's instance registry. The behavior pane switches from a run button to a list of exported functions — except there are no `//go:wasmexport` functions here, so the reactor pane just shows the empty instance.

To make reactor mode useful, annotate a function with `//go:wasmexport`. Try replacing the body of `main` with nothing, and above `main`, add:

```go
//go:wasmexport tick
func tick() int32 { return int32(time.Now().Unix()) }
```

Now the reactor pane offers a `tick` button you can press over and over.
