# //go:wasmexport type rules

Wasm function signatures only speak four primitive types: `i32`, `i64`, `f32`, `f64`. Go's `//go:wasmexport` has to map each exported function onto that limited surface, which means the types you can use are constrained.

The starter exports `greet() int32`. That's the simplest case. Try these edits and recompile:

1. Change the return type to `string` — Go 1.24+ added support for strings across the boundary; it compiles.
2. Change the return type to `[]byte` — fails. Slices aren't permitted.
3. Add a parameter `user struct{ Name string }` without `structs.HostLayout` — fails with a clear error about `go:wasmexport` type restrictions.
4. Wrap the struct field in `_ structs.HostLayout` + `Name string` — compiles again.

The failure modes are the pedagogy. Read the verbatim compile errors in the output pane below the source — they tell you the exact rule being enforced.
