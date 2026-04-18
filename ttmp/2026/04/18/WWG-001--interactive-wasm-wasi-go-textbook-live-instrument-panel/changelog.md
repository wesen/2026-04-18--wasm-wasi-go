# Changelog

## 2026-04-18

- Initial workspace created


## 2026-04-18

Created ticket WWG-001; authored design-doc (§1–§11), investigation diary (steps 1–3), and phased tasks.md covering phases 0–9. Extended vocabulary with wasm/wasi/go/interactive-docs/education/wazero/frontend topics.

### Related Files

- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/ttmp/2026/04/18/WWG-001--interactive-wasm-wasi-go-textbook-live-instrument-panel/design-doc/01-wasm-wasi-go-interactive-textbook-analysis-and-implementation-guide.md — Primary analysis and implementation guide
- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/ttmp/2026/04/18/WWG-001--interactive-wasm-wasi-go-textbook-live-instrument-panel/reference/01-investigation-diary.md — Investigation diary with Prompt Context for every step
- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/ttmp/2026/04/18/WWG-001--interactive-wasm-wasi-go-textbook-live-instrument-panel/tasks.md — Implementation roadmap keyed to design-doc §8 phases


## 2026-04-18

Uploaded ticket bundle to reMarkable at /ai/2026/04/18/WWG-001/WWG-001 Interactive WASM WASI Go Textbook.pdf (verified via remarquee cloud ls).

### Related Files

- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/ttmp/2026/04/18/WWG-001--interactive-wasm-wasi-go-textbook-live-instrument-panel/reference/01-investigation-diary.md — Diary steps 4 and 5 record the bookkeeping + upload (including xelatex pitfalls)


## 2026-04-18

Phase 0 skeleton landed: Go server + Vite/React/TS SPA embed + Makefile. Exit criterion met (commit e9b7de7).

### Related Files

- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/cmd/textbook-server/main.go — Entrypoint
- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/internal/server/server.go — Handlers including wasm_exec.js passthrough


## 2026-04-18

Phase 1 landed: real go-build compile service with 5 passing integration tests (including //go:wasmexport reactor), POST /api/compile, GET /api/wasm/{id}, debounced Chapter playground (commit c82587e).

### Related Files

- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/internal/compile/compile.go — Compile service; real go build with GOOS=wasip1|js
- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/internal/compile/compile_test.go — 5 integration tests hitting real go toolchain
- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/internal/server/api_compile.go — POST /api/compile and GET /api/wasm/{id}


## 2026-04-18

Phase 2 landed: real wazero runner with typed Event stream, capability toggles, reactor counter test [1 2 3 3], CPU-timeout enforcement via runtime-close watcher. POST /api/run + Chapter behavior pane (commit 58c999a).

### Related Files

- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/internal/runwasm/run.go — wazero runner
- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/internal/runwasm/run_test.go — Integration tests


## 2026-04-18

Phase 3 landed: wasminspect section/import/export view + sizemap per-package attribution via wasm name section. Hello binary attributes 1.07 MB to runtime alone (3.1x user code). GET /api/wasm/{id}/inspect and /sizemap; new inspector + sizemap panels in Chapter page (commit 3066318).

### Related Files

- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/internal/sizemap/sizemap.go — Package attribution


## 2026-04-18

Phase 4 landed: wazero function listener observing every wasi_snapshot_preview1 call; POST /api/run/stream emits chunked NDJSON; live color-coded Timeline with coalesced WASI-burst view (commit 093f6a6).

### Related Files

- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/internal/runwasm/run.go — Listener + OnEvent


## 2026-04-18

Phase 5 landed: Preopen.Files inline content -> fstest.MapFS -> wazero WithFSMount. TestRun_Preopen_FilesRead proves capability flip (READ FAILED vs. READ OK). Frontend PreopensEditor + PreopenFiles components (commit 06e8e97).

### Related Files

- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/internal/runwasm/run_test.go — Preopen subtests


## 2026-04-18

Phase 6 landed: runwasm.Instance + internal/instances.Registry keep reactor modules alive across HTTP calls. POST /api/instance + /invoke + DELETE. ReactorPanel renders inc/get buttons; counter returns [1 2 3 3] across four independent POSTs (commit d9f4c66).

### Related Files

- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/internal/server/api_instance.go — Instance HTTP handlers


## 2026-04-18

Phase 7 landed: GOOS=js compiles + inspects (20 gojs imports, run/mem/resume/getsp exports) and runs in the browser via wasm_exec.js. Same <Timeline> renders both hosts (commit 661da68).

### Related Files

- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/web/src/browserRun.ts — Browser runner


## 2026-04-18

Phase 8 landed: content registry + first 3 centerpiece chapters (1.1, 2.1, 4.2). TestChapters_InvariantsHold compiles+runs each chapter; reactor invariants assert [1,2,3,3]. GET /api/chapters endpoint; frontend ToC + Chapter page load from it (commit 415e674).

### Related Files

- /home/manuel/code/wesen/2026-04-18--wasm-wasi-go/internal/content/chapters — Three authored chapters

