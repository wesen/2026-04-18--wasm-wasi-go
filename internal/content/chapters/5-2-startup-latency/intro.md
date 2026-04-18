# Startup latency

Three costs hide behind a single "press run" click.

First: **compile**. The compile service invokes the real `go` toolchain; on a cold cache it's ~hundreds of milliseconds. Subsequent presses return immediately because the server caches the wasm bytes keyed on source hash.

Second: **module compile** inside wazero. Wazero's wazevo engine turns the wasm into native machine code on first instantiation. This also runs once per binary (not per invocation) because the server reuses the compiled module across instances.

Third: **instantiation and _start** proper. The Go runtime's init — that burst of ~25 `wasi_call` events you see at the start of every timeline — happens every time. You cannot amortize it across invocations of a *command*; command modules die at `_start` exit. Reactors amortize it across invocations of their *exports*, but not across separate instances.

Press **run** several times. The first run's `durationMs` in the compile output will be noticeably higher than subsequent runs; the behavior pane's timeline's first `instantiate_ok` event will also be slower. These two deltas are the caching paying off.
