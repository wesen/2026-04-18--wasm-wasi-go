# A CLI command with args

WASI commands receive their positional arguments the same way Linux processes do — through what Go exposes as `os.Args`. The `args_get` / `args_sizes_get` pair of WASI calls supplies them at runtime; you can watch those fire on the timeline during `_start`.

The starter expects a name and prints a greeting. The host pane's `args` field is preset to `["world"]`, so the module prints `hello, world!`.

Change `args` to `["Ada"]`. The binary doesn't recompile — the capability changed, not the code — and the run produces `hello, Ada!`. Remove the args entirely and the module prints the usage line and exits non-zero.

Worth noticing: `os.Args[0]` is always `"module"` (set by the runner), because the module has no filename identity to carry into itself. That's a small but concrete reminder that a WASI module is not a process launched from a path.
