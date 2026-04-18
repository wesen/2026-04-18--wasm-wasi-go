# Persistent state in a reactor

Most WASI modules you've seen are *commands*: the host calls `_start`, your `main` runs, it returns, and the module is done. That matches the mental model of a Unix process.

A *reactor* is the other shape. The host calls `_initialize` once, and then calls your exported functions as many times as it likes — with the module still alive between calls. Package-level variables persist. This is much closer to a library than a process.

The starter is compiled with `-buildmode=c-shared`, which tells Go to emit an `_initialize` (instead of `_start`) and keep the exported `//go:wasmexport` symbols in the exports table. The reactor pane on the right shows those exports as buttons.

Press **inc** three times. Each click is a separate HTTP request to the server, but every request hits the *same* wazero module instance — the registry keeps it alive between calls. Then press **get**. You'll read back the count you just accumulated.

Switch BuildMode to **command** and you'll see the reactor pane disappear. A reactor's state lives in its instance; no instance, no state.
