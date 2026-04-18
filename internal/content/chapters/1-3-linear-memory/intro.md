# Linear memory

A WebAssembly module has one flat array of bytes, called linear memory, addressable as `u32` offsets from zero. The Go runtime, the Go heap, the string literal you just compiled, your goroutine stacks — they all live in this one array.

The starter exports `greetingPtr` and `greetingLen`. Press **greetingPtr** and **greetingLen** in the reactor pane. The first returns the byte offset at which the string `greeting` lives; the second returns its length.

Now scroll to the memory strip below the reactor panel. Enter the offset you just got back from `greetingPtr` and the length from `greetingLen`, press **read**. The hex grid renders those bytes and an ASCII column alongside — and the ASCII column spells out the starter's string, character by character.

What you're seeing is raw guest memory — the same byte addresses the Go runtime is using to hold that string. There's no separation between "your program" and "the runtime" in this address space; it's one memory, and the inspector shows you a 4 KB window into it.
