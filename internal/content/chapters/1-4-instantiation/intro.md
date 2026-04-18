# Instantiation boundaries

Instantiation is the moment a `.wasm` file becomes a live module. Three things have to match up for it to succeed: the imports the module requires, the host functions the runtime offers, and the memory layout both sides agree on. If any of those slip out of alignment, the module doesn't run.

Press **run** and the starter prints `hello, world`. Now untick **stdout** in the host pane and run again. The module still instantiates — instantiation only checks the import surface, not the semantics — but the `fd_write` call observably drops its bytes. The timeline's `stdout` event carries `denied: true`.

Stdout denial is soft. Instantiation failure is hard. You can trigger a hard failure yourself by editing the source to `//go:wasmimport unknown_host foo` — the module will declare an import the host doesn't provide, and the instantiate step refuses it with a typed error. Try it; the compile output's exit code flips to non-zero before you even get to the behaviour pane.
