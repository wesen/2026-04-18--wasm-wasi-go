# Wrong mental models

Things that are true of a Unix process and are not true of a WASI module. Edit the starter to try each one:

**"I can always find my own binary."** The starter reads `/proc/self/exe` — standard on Linux, nonexistent under wasip1 because there is no `/proc`, no "self", and no file on disk that corresponds to the module.

**"I can fork/exec."** Replace the body with `exec.Command("/bin/ls").Run()`. Compiles, fails at runtime because WASI preview 1 has no fork/exec syscalls. This is Ch. 6.6.

**"I can handle signals."** Try `signal.Notify`. Under wasip1 the channel is constructed but nothing ever arrives; there are no signals to deliver.

**"I can listen on any port I want."** Wazero actually implements `sock_accept` as an extension, so `net.Listen` may work — but that's a wazero-specific grace. A strict WASI preview 1 host would not offer it. Don't rely on it.

**"My program starts at `main` and owns execution."** Only in command mode. Flip to reactor and `main` runs exactly once (as `_initialize`) — after that, the host drives.

**"Filesystem access exists by default."** It doesn't. See Ch. 2.1.

**"WASI is Linux in the browser."** It isn't. The `gojs` namespace under `GOOS=js` has nothing in common with WASI; see Ch. 3.2.

The starter demonstrates the `/proc/self/exe` case by default — its stdout output names the mental-model mismatch explicitly.
