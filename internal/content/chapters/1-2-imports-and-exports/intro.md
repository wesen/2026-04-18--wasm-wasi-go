# Imports and exports

A Wasm module's interface to the host is two lists: the imports it requires and the exports it offers.

The starter declares an `//go:wasmexport add`. Compile it — the inspector's exports pane should now list `add` alongside the usual wasip1 exports. Switch to command mode and back to reactor to see the list change: in command mode, `add` is eligible for the exports table only if the build keeps it (reactor does, command may not).

Now delete the `//go:wasmexport` comment — just the comment — and recompile. `add` disappears from the exports list even though the function body is unchanged. That single comment is what tells the Go linker to put the function in the module's export table at all.

Press **add** in the reactor pane to call it across the host/guest boundary.
