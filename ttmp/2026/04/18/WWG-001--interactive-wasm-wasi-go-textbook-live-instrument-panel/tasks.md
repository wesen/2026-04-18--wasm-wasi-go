# Tasks

Phased implementation plan for the Interactive WASM/WASI/Go Textbook. Numbering mirrors the phases in §8 of the design-doc. Each checkbox is a small, demoable unit; a phase ends when all its boxes are checked and the phase's exit criterion (in italics below) has been demonstrated in a browser.

## Phase 0 — Project skeleton

*Exit criterion: `./bin/textbook-server` boots and serves a placeholder "hello" page from the embedded SPA.* ✅ (commit `e9b7de7`)

- [x] `go mod init github.com/wesen/wasm-wasi-go-textbook` (actual toolchain on the machine is go1.25.5; pin via `toolchain` line is a follow-up)
- [x] Create `cmd/textbook-server/main.go` that serves `:8080` with a single static page
- [x] Scaffold `web/` as Vite + React 18 + TypeScript + Tailwind + router with `/` and `/ch/:slug` placeholders (Monaco lands in Phase 1 with the source editor)
- [x] `go:embed` the `web/dist/` output into the Go binary (`web/embed.go`); `.gitignore` tracks a placeholder `web/dist/index.html` so `go build` works on a clean clone
- [x] Add `Makefile` targets: `build`, `build-web`, `build-server`, `run`, `dev`
- [x] Probe `$(go env GOROOT)/lib/wasm/wasm_exec.js` at server startup and route `/assets/wasm_exec.js` to it
- [ ] GitHub Actions: lint (golangci-lint), unit test, frontend typecheck + build
- [x] README with quickstart and development loop

## Phase 1 — Compile service (real `go build`)

*Exit criterion: reader types Go code in the browser and the backend returns a real `.wasm` (or a real compile error).* ✅

- [x] `internal/compile/compile.go` implementing the `Service` interface from design-doc §5.2.1
- [x] Hash-based cache keyed on `{source, target, buildMode, goFlags, go version}` (sha256 → 32 hex chars)
- [x] Scratch-directory build: write `main.go` + minimal `go.mod` (module `textbook/user`), shell out to `go build -o out.wasm`
- [x] Wire `GOOS=wasip1 GOARCH=wasm` env for WASI target (and `GOOS=js` path wired; exercised in Phase 7)
- [x] Capture stderr verbatim and surface compile errors to the client (folded stdout+stderr)
- [x] Resource limits: `context.WithTimeout` (default 30s), concurrent-build semaphore (defaults to `runtime.NumCPU()`); memory cap via cgroup is Phase 10 deployment work
- [x] Integration test: compile `fmt.Println("hi")` → `.wasm` nonzero; plus compile-error, cache, timeout, reactor-with-`//go:wasmexport` tests
- [x] `POST /api/compile` handler returning `{wasmId, size, stderr, exitCode, target, buildMode, durationMs, goVersion}`; `GET /api/wasm/:id` downloads the raw bytes
- [x] Minimal frontend page: Chapter playground with target + buildMode selectors, debounced recompile, compile output panel

## Phase 2 — Run service (wazero)

*Exit criterion: reader edits `fmt.Println("hello")`, hits run, sees `hello` in the behavior panel.* ✅

- [x] Add `github.com/tetratelabs/wazero` v1.11.0 dependency
- [x] `internal/runwasm/run.go` with `Runner` from design-doc §5.2.2
- [x] Integrate `wasi_snapshot_preview1.Instantiate` and build `ModuleConfig` from `RunConfig` (stdout/stderr/clock/random toggles, preopens, args, env)
- [x] Event stream: `instantiate_start`, `instantiate_ok`, `start_call`, `initialize_call`, `export_call`, `export_return`, `stdout`, `stderr`, `trap`, `exit`. Denied-capability writes still emit `{denied:true,bytes:N}` so the reader sees the attempt.
- [x] CPU-bound timeout enforcement via runtime-closing watcher (forces a trap on non-preemptive wasm loops)
- [x] `POST /api/run` returning final stdout/stderr + full event list; streaming follows in Phase 4
- [x] Frontend behavior panel: host capability toggles, stdout/stderr pre blocks, exit/trap badge, events log with offset timestamps
- [x] Integration tests (real `go build` + real wazero): hello, stdout-denied, reactor `inc`/`get` counter with persistent state, CPU-timeout trap

## Phase 3 — Module inspector + size treemap

*Exit criterion: reader sees imports/exports + a size-by-package treemap that makes the Go runtime's dominance visible on every compile.* ✅

- [x] `internal/wasminspect/inspect.go` — parse `.wasm` binary: sections (LEB128 parser), imports/exports/memories via wazero `CompiledModule` introspection, custom-section names
- [x] `internal/sizemap/sizemap.go` — parse the wasm `code` and `name` custom sections directly; correlate function indices to Go symbol names and bucket by package. (Avoids `go tool nm`, which rejects Go-produced wasm with "unrecognized object file.") Normalizes `internal_runtime_maps`-style mangling back to `internal/runtime/maps`.
- [x] `GET /api/wasm/{id}/inspect` returning `Module` JSON
- [x] `GET /api/wasm/{id}/sizemap` returning `Report` with `{totalBytes, codeBytes, attributedBytes, userBytes, runtimeBytes, unnamedBytes, buckets[]}`
- [x] React components: `<SectionsBar>` (colored horizontal strip), imports-by-namespace list, exports list, `<SizemapPanel>` with runtime-vs-user split bar + top-10 package bar list. A full D3 treemap is a polish follow-up.
- [x] E2E verified: `fmt.Println("hi")` hello binary attributes 1.07 MB to `runtime` alone (71 % of code section), 371 KB to user code — runtime/user ratio 3.1× as rendered in the panel. `TestAttribute_RuntimeDominatesHelloBinary` asserts `runtime ≥ 2× user`.

## Phase 4 — Event streaming + timeline

*Exit criterion: reader sees a live timeline `instantiate_start → wasi_call{fd_write} → stdout → exit` on a single run.* ✅

- [x] ~~WebSocket upgrade at `/api/ws`~~ → chunked NDJSON at `POST /api/run/stream` (simpler, no new dep, and the channel is one-way server→client)
- [x] Runner `RunConfig.OnEvent` callback fires per event as they happen; `Result.Events` still carries the full batch for the non-streaming `POST /api/run` path
- [x] Runner hooks: wazero `experimental.WithFunctionListenerFactory` observes every `wasi_snapshot_preview1.*` call; emits `wasi_call{name, params}` events. Go runtime init makes ~25 WASI calls before `fmt.Println` even runs — all visible on the timeline.
- [x] `<Timeline>` React component: color-coded vertical stripes per event kind, hover tooltips showing `{offsetMs}ms · {kind} · {summary}`
- [x] Client-side coalescing of consecutive same-name `wasi_call` events into `name ×N` rows so the reader sees the shape of the sequence rather than 6 copies of `clock_time_get`
- [x] Tests: `TestRun_WasiCallsObserved` (asserts `fd_write` fires for `fmt.Println`); `TestRun_StreamingOnEvent` (streamed count matches batch count and event-kind sequence is identical)

## Phase 5 — Capability toggles

*Exit criterion: Chapter 2.1 ("ambient authority denied") works fully; un-ticking stdout stops output; granting a preopen unblocks file reads.* ✅

- [x] Host toggles for stdout/stderr/clock/random already from Phase 2 + Phase 4; confirmed they flip the module's observed behavior on re-run without recompile
- [x] `<PreopensEditor>`: add/remove preopen entries with guest path + inline files map (name → contents) + read-only checkbox
- [x] `FSConfig` builder: `WithFSMount(fstest.MapFS, guestPath)` when inline `Files` are supplied; falls back to `WithDirMount`/`WithReadOnlyDirMount` for future host-path scenarios
- [x] ~~Sandboxed host-side scratch dir per session~~ → in-memory `fstest.MapFS` per run. Deterministic, no cleanup, no cross-run side effects. Host-dir mount is kept as a future option (e.g. for writable scratch chapters).
- [x] Host `Preopens []Preopen` shape carries `{guest, host?, files?, readOnly?}` with proper JSON tags
- [x] Integration test `TestRun_Preopen_FilesRead` — same `os.ReadFile("/data/hello.txt")` compile: "READ FAILED" with no preopen, "READ OK: world" with preopen
- [x] End-to-end via `POST /api/run/stream`: without preopen → `Bad file number`; with `{"guest":"/data","files":{"hello.txt":"world from preopen"}}` → `READ OK: world from preopen`
- [ ] `<CapabilityMap>` visualization (deferred — the stdout/preopen lines appear/disappear on the existing toggle row already gives the signal)
- [ ] Content registry (chapters `meta.json`/`starter.go`/`host.json`/`invariants.json`) deferred to Phase 8

## Phase 6 — Reactor mode + persistent state

*Exit criterion: Chapter 4.2 (persistent state reactor) works — `inc` returns 1, 2, 3 across separate invocations; switching to command mode destroys state.* ✅

- [x] Compile service: `BuildReactor` path (`-buildmode=c-shared`) already from Phase 1
- [x] Runner: the Phase 2 single-shot reactor path stays; new `runwasm.NewInstance` + `Instance.Invoke` keep a reactor live across multiple calls. Explicitly calls `_initialize` after `WithStartFunctions()` suppresses it (otherwise exports trap with `runtime.notInitialized`)
- [x] `internal/instances.Registry`: `map[string]*entry` with idle-TTL + max-count LRU eviction, background reaper goroutine, safe `Put`/`Get`/`Delete`/`Close`
- [x] `POST /api/instance` (create + get exports list), `POST /api/instance/{id}/invoke` (one export call), `DELETE /api/instance/{id}`
- [x] Frontend: BuildMode switch already exists; `<ReactorPanel>` added with per-export call buttons, invocation log showing `#1 inc() → [1]`, `#2 inc() → [2]`, …. Instance created lazily on first invoke, torn down automatically on compile change or BuildMode flip
- [x] Integration test `TestInstance_ReactorStatePersistsAcrossInvokes`: four separate `Invoke` calls through the same `Instance` return `[1, 2, 3, 3]`
- [x] End-to-end through curl: four separate HTTP POSTs to `/api/instance/{id}/invoke` return `inc→[1]`, `inc→[2]`, `inc→[3]`, `get→[3]`
- [ ] Content: Ch. 4.1 (split), Ch. 4.2 (counter), Ch. 4.3 (CLI → reactor) — deferred to Phase 8

## Phase 7 — `GOOS=js` in the browser

*Exit criterion: Chapter 3.2 works — reader toggles target and sees imports flip from `wasi_snapshot_preview1.*` to `gojs.*`; DOM interop example runs.* ✅

- [x] Compile service: `GOOS=js` path verified end-to-end (same `fmt.Println` source → 20 `gojs` imports + `run`/`mem`/`resume`/`getsp` exports; vs. wasip1's 16 `wasi_snapshot_preview1` imports + `_start`/`memory`)
- [x] Serve `wasm_exec.js` from `$(go env GOROOT)/lib/wasm/wasm_exec.js` — already from Phase 0, confirmed working
- [x] `web/src/browserRun.ts` dynamically loads wasm_exec.js via a single `<script>` tag on first use, fetches `/api/wasm/{id}` as ArrayBuffer, instantiates with `new Go()` + `WebAssembly.instantiate`, and calls `go.run(instance)`
- [x] Browser-side event capture: monkey-patches `console.log`/`console.error` for the duration of the run and emits `stdout`/`stderr` events matching the server's NDJSON shape; emits `instantiate_start`, `instantiate_ok`, `start_call`, `exit`/`trap`, and a final `done` frame. The same `<Timeline>` renders both hosts.
- [x] DOM sink: the Chapter page exposes `<span id="textbook-dom">` so js/wasm code can write via `js.Global().Get("document").Call("getElementById","textbook-dom").Set("innerText", …)`
- [x] Reactor mode auto-disabled under js target (Go's `-buildmode=c-shared` is wasip1-only)
- [x] Test `TestInspect_JSTarget_HasGojsImports` in `internal/wasminspect/inspect_test.go` — asserts no wasi_snapshot_preview1 imports, presence of gojs namespace, presence of the `run` export
- [ ] Content: Ch. 3.2 full; Ch. 6.5 case study (browser UI calling Wasm) — deferred to Phase 8

## Phase 8 — Content (chapters 1–6)

*Exit criterion: full 6-part book readable end-to-end with invariants passing in content CI.* 🟡 (infra ready; 16 of ~22 chapters authored, all passing invariants)

- [x] `internal/content` content registry — `embed.FS` of `chapters/*/` (meta/intro/starter/host/invariants); `Load` walks + parses + sorts by (Part, Order); `BySlug` lookup
- [x] `GET /api/chapters` (index) + `GET /api/chapters/{slug}` (bundle with intro markdown, starter, host defaults)
- [x] Frontend `<TableOfContents>` loads from `/api/chapters`, groups by Part
- [x] Frontend `<Chapter>` loads from `/api/chapters/{slug}` on mount, resets source/target/buildMode/host to chapter defaults; falls back to the free playground if the slug is unknown
- [x] `TestChapters_InvariantsHold` test exercises every chapter: real `go build` → invariant check (compile success, expected exports, expected import namespaces, size bounds, stdout contains/absent, reactor-invoke returns)
- [x] Part 1 — Ch. 1.1 "The smallest module", Ch. 1.2 "Imports and exports", Ch. 1.4 "Instantiation boundaries"
- [x] Part 2 — Ch. 2.1 "Ambient authority, denied"
- [x] Part 3 — Ch. 3.1 "The runtime is always there", Ch. 3.2 "GOOS=js vs GOOS=wasip1", Ch. 3.3 "//go:wasmexport type rules"
- [x] Part 4 — Ch. 4.1 "_start vs _initialize", Ch. 4.2 "Persistent state in a reactor", Ch. 4.3 "From CLI to reactor"
- [x] Part 5 — Ch. 5.1 "Binary size", Ch. 5.2 "Startup latency", Ch. 5.3 "Wrong mental models"
- [x] Part 6 — Ch. 6.3 "A CLI command with args", Ch. 6.5 "A browser UI calling Wasm", Ch. 6.6 "A bad-fit example"
- [ ] Blocked on new infra: Ch. 1.3 (memory strip), Ch. 2.2 (writable preopens), Ch. 2.3 (native-vs-WASI split), Ch. 3.4 (goroutine reentry viz), Ch. 4.4 (host-provided imports), Ch. 6.1 (reactor param UI), Ch. 6.2 (multi-file compile), Ch. 6.4 (≈ 4.2 with a real library)
- [ ] GitHub Actions "content CI" job running `go test ./internal/content/` nightly against `go@latest` so toolchain drift flags the specific chapter that breaks

## Phase 9 — Polish

*Exit criterion: public-ready.*

- [ ] Keyboard navigation (arrow keys for chapter, ctrl+enter to rerun, etc.)
- [ ] Shareable URLs: serialize source + target + buildMode + host config into URL hash
- [ ] "Fork this example" button producing a stable URL
- [ ] Accessibility pass (focus rings, ARIA for timeline, high-contrast mode)
- [ ] Footer surfacing toolchain versions (Go, wazero) that produced the current artifact

## Phase 10+ — Deferred

- [ ] WASI preview 2 / component-model chapter (open question §10.3.1)
- [ ] TinyGo optional toolchain + size comparison
- [ ] Hosted multi-user deployment with proper isolation (gVisor/Firecracker)
- [ ] i18n

## Cross-cutting

- [ ] Test strategy per design-doc §9 — content invariants, runner tests, frontend tests, manual per-phase demos
- [ ] Risks per design-doc §10 acknowledged in the README
- [ ] All external claims anchored in design-doc §11 references
