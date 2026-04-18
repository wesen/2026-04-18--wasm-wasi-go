# Ambient authority, denied

On a normal Linux process, every program inherits access to the filesystem whether it asked for it or not. Your Go program might not be planning to touch `/etc/passwd`, but nothing stops it. This is *ambient authority*: the authority is already there, just by virtue of being a process.

WASI flips this. A WASI module has no filesystem unless the host preopens one for it.

The starter opens `/data/hello.txt` and prints its contents. Under the default host config (no preopens), `os.ReadFile` fails with `Bad file number`. Add a preopen — in the host pane, click **+ add**, leave the guest path as `/data`, and the default `hello.txt` → `world\n` — and press **run** again. The same compiled `.wasm` now prints `READ OK: world`.

Nothing changed about the module. What changed is what the host chose to reveal to it.
