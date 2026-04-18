# A browser UI calling Wasm

The starter runs a three-tick timer that updates the page's DOM sink (the `<span id="textbook-dom">` element above these instructions). Target is `js`; the module is instantiated directly in this browser tab using the Go-bundled `wasm_exec.js` shim.

What makes this chapter different from 3.2 is that the code actually *talks back* — it writes to a DOM node on a schedule using `syscall/js`'s object proxy. Each `element.Set("innerText", …)` is a round-trip through the `gojs` import surface: the guest module hands a JS value reference plus a string to the host, the host looks up the DOM element, mutates it, and returns.

Watch the DOM sink as you press **run**. You'll see three successive updates over roughly 600 ms. The browser's own event loop is doing the scheduling; the Go runtime is a cooperative participant rather than an owner.

This is the upper bound of what WASI and the `gojs` ABI let you do today without the component model. For richer interop — callbacks from JS into Go, long-lived Go listeners — you'd use `js.FuncOf` and keep the Go runtime alive with `select {}`.
