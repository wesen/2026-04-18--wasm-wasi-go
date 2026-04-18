# GOOS=js vs GOOS=wasip1

The starter uses `syscall/js` to write into a DOM node. The target is set to `js` — Go compiles against the browser host rather than WASI, and when you press **run**, the module instantiates directly in this browser tab via the Go-bundled `wasm_exec.js` shim. Look below the page title: the DOM sink should now read "hello from js/wasm".

Flip the target selector to `wasip1` and try to recompile. You'll get a build error — `syscall/js` doesn't exist outside `GOOS=js`. Change the source to `fmt.Println` for a moment and flip between targets to see the inspector pane change dramatically:

- `js`: 20 imports from the `gojs` namespace; exports `run`, `mem`, `resume`, `getsp`.
- `wasip1`: 16 imports from `wasi_snapshot_preview1`; exports `_start`, `memory`.

Same compiler, same Go source, two radically different modules. The *host* is what determines the module's shape — not the language, not the compiler.
