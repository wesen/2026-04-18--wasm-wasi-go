# A bad-fit example

The starter is a tiny process manager: it spawns a subprocess, waits for it, reports the exit code, and cleans up. On Linux this is a five-line `os/exec.Cmd.Run()` call. Under wasip1 it compiles without complaint — but at runtime it fails in a way that names the mismatch explicitly: "exec /bin/echo: no such file or directory" or similar, depending on what the wazero process-table shim decides to return.

This is the shape of a "bad fit" program. The clues:

- It needs to *create* resources that have no sandbox-side representation (processes, threads, signal handlers).
- It coordinates across a capability boundary that WASI preview 1 doesn't expose (`fork`, `exec`, `signalfd`, `timerfd`, `eventfd`).
- It relies on ambient authority the host won't grant even if asked (`/proc`, `/sys`, raw sockets).

When a Go program is mostly one of these, the right move is not to force it into Wasm. Use a regular OS process; use containers if you need isolation. If you still want Wasm-like isolation for compute-heavy parts of such a program, extract the *pure* parts (parsing, transformation, computation) and expose *those* as a reactor, while the process orchestration stays on the host.

Try other Linux-isms in the starter's body — `signal.Notify`, `os.Readlink("/proc/self/exe")` — and watch the runtime errors land one by one. None of them hide the lesson.
