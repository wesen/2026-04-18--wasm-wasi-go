# The smallest module

The starter on the left is as small as a useful Go program gets. Compile it — the server runs the real `go build` under `GOOS=wasip1 GOARCH=wasm` — and look at what lands in the compiled-module pane on the right.

Two things should surprise you:

1. The binary is larger than 2 MB. For a single `fmt.Println`. That weight is not your code; the inspector will show that almost all of it belongs to `runtime` and the standard library.
2. There are only two exports: `_start` and `memory`. And sixteen imports, all from the `wasi_snapshot_preview1` namespace. Those imports are *everything* your program knows how to ask the world for.

Press **run**. The behavior pane's timeline will show the `wasi_snapshot_preview1` calls your module makes before the `fd_write` that prints "hello" — roughly 25 of them, for timers, randomness, args, the fd‑flags dance, and the preopen probe. The Go runtime starts loud.
