# Goroutines under host reentry

The starter launches a background goroutine that increments a counter every 10 ms via `time.Sleep`. On Linux you'd expect the counter to climb by about a hundred per second regardless of what the rest of the program is doing.

Press **startCounter** once to spawn the goroutine. Then press **readCounter** a few times in rapid succession. Wait a few seconds. Press **readCounter** again.

What you'll see is more extreme than you might expect: the counter stays at **0**. It doesn't advance between calls, and it doesn't advance *during* calls either. Each `readCounter` invocation is fast enough that the Go scheduler never returns to the sleeping goroutine — the sleep is routed through wazero's `poll_oneoff` WASI call, which has nothing to do with real wall-clock time between invocations, and the goroutine hasn't finished even its first 10 ms sleep before your export returns.

This is the subtlest lesson in the book. A Go program on Linux has two clocks — wall-clock time and program time — that march together because the process has threads owned by the kernel scheduler. A Go program under wasip1 has *only* program time, and program time only advances while the host has explicitly handed control to the module. Background work that assumes wall-clock progress either needs host cooperation (a recurring `invoke` from a scheduler) or it doesn't happen.

Try replacing `time.Sleep(10 * time.Millisecond)` with a yield-heavy loop — `runtime.Gosched()` inside a busy check — and the behavior shifts: the goroutine *can* run when the export is active, but still not between exports. The host/guest boundary is where all the time is spent, not inside the module.

Look at the timeline's new `wasi_call` / `wasi_return` spans (added in this chapter). Each `poll_oneoff` call from the goroutine's `time.Sleep` shows up as a stripe on the timeline — but only during an export invocation. Between invocations, there are no stripes at all because there is no module activity.
