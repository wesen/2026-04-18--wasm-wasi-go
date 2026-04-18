# Writable preopens

Ch 2.1 showed that a module has no filesystem unless the host grants one. This chapter goes the next step: when the host grants a *writable* preopen, the guest's writes land in a real directory — and those writes persist for as long as the reactor instance is alive.

The starter exports two functions: `writeNote(n int32) int32` appends a line to `/data/notes.txt` with a count, and `readNote() int32` prints the file's contents to stdout. Press **writeNote(1)**, **writeNote(2)**, **writeNote(3)**, then **readNote** — the stdout in the behavior panel shows all three lines. These four export calls are four separate HTTP requests to the reactor instance; between them the module is inert, but the file in the scratch dir isn't.

The preopen config (see the host pane) is `{guest: "/data", files: {"notes.txt": ""}, writable: true}`. Behind the scenes the server materialises a temp directory, seeds it with the initial files, and mounts it read/write via `wazero.FSConfig.WithDirMount`. When you tear down the instance (the "tear down instance" button in the reactor pane) the temp directory is removed — state does not survive the instance.

This is the shape of a reactor-as-service: the host grants it a small writable scratch, and the module uses it to keep work across calls. For longer persistence you'd upgrade to a real backing store on the host side, but the preopen boundary stays the same.
