# Binary size

The starter is a realistic program — string manipulation, `strings.Repeat`, `strings.Contains`, `strings.ToUpper`. Compile it and look at the size-by-package panel.

Two observations.

First, the `runtime` package is still the largest bucket — over a megabyte, just like the empty-main chapter (3.1). The runtime cost is fixed; you pay it even if your program does almost nothing.

Second, the *user bucket* (your package plus the stdlib packages you explicitly import) has grown, but modestly. `strings` is tens of kilobytes. `fmt` is tens. The marginal cost of "doing more stuff" is small relative to the fixed runtime baseline.

This is why Go-to-wasm binary sizes tend to cluster around 2–4 MB regardless of what you're doing. You're not paying for your program; you're paying for Go's runtime, and your program is sitting on top of it.

Try toggling the starter back to a single `fmt.Println` and watch the runtime bar barely change while the user bar shrinks to almost nothing.
