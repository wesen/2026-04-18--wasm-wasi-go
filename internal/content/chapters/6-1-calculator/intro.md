# A calculator

Four `//go:wasmexport` functions, each with two `int32` parameters and an `int32` return. The reactor pane shows them as buttons with inline input fields — type numbers, press the button, read the result.

The typed parameter surface is what distinguishes a reactor from a command. A command reads its input from `os.Args` (strings, parsed by the guest); a reactor receives values directly through the Wasm ABI. Look at an export's row — `(i32, i32) → (i32)` — and note that those are raw WebAssembly types, not Go types. Go's `int32` and `i32` happen to line up here; when you want something richer (strings, structs with `HostLayout`) you're leaning on Go 1.24's `//go:wasmexport` type rules (Ch. 3.3).

`div` guards against zero — try `div(10, 0)` to see the error path emit a trap event on the timeline instead of a return value.
