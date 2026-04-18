# The runtime is always there

The starter is as small as a Go program can be: an empty `main`. No imports, no prints, no allocations. And yet the binary inspector on the right will show well over a megabyte of wasm. The size-by-package panel makes the cause visible: the `runtime` package alone accounts for more than a megabyte, and the attendant machinery (`internal/runtime/*`, `reflect`, `internal/bisect`) adds several hundred kilobytes more.

This weight is not incidental. It is the Go runtime — the goroutine scheduler, the garbage collector, the memory allocator, the defer stack, the panic handler, the type descriptor tables. Your `main` doesn't use any of that, but the linker cannot prove that statically, so it ships the whole thing.

Press **run** and the timeline shows roughly two dozen `wasi_call` events before `main` returns. Those are the runtime's init calls: `random_get` for the hash seed, `clock_time_get` for the monotonic clock, `args_sizes_get` / `args_get` for `os.Args`, and the `fd_fdstat_*` dance that sets up stdin/stdout/stderr as non-blocking. This is what "a reactor is ready" looks like before any reader code runs.
