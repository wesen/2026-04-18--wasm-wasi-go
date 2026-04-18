---
Title: WASM/WASI/Go Interactive Textbook — Analysis and Implementation Guide
Ticket: WWG-001
Status: active
Topics:
    - wasm
    - wasi
    - go
    - interactive-docs
    - education
    - wazero
    - frontend
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ttmp/2026/04/18/WWG-001--interactive-wasm-wasi-go-textbook-live-instrument-panel/tasks.md
      Note: Phased implementation roadmap derived from design-doc §8
    - Path: ttmp/vocabulary.yaml
      Note: Topic vocabulary extended with wasm/wasi/go/interactive-docs/education/wazero/frontend slugs
ExternalSources:
    - https://go.dev/blog/wasmexport
    - https://go.dev/blog/wasi
    - https://tip.golang.org/doc/go1.24
    - https://wazero.io/
    - https://dylibso.com/blog/wasi-command-reactor/
Summary: Analysis and implementation guide for an interactive, Victor-style WASM/WASI/Go textbook in which every example is compiled and executed for real (no simulation). Defines the pedagogy, the four-pane model, the backend/frontend architecture, per-chapter content with exact code/capability toggles, and a phased implementation plan.
LastUpdated: 2026-04-18T00:00:00Z
WhatFor: Guide implementers building the interactive textbook and its runtime harness.
WhenToUse: Reference when designing UI panes, the Go+wazero execution backend, chapter content, or the reader interaction model.
---



# WASM/WASI/Go Interactive Textbook — Analysis and Implementation Guide

## 1. Executive Summary

This document specifies an interactive textbook on WebAssembly, WASI, and Go that reads as a **live instrument panel** rather than a static reference. Every example is compiled and executed for real:

1. The reader's Go source is fed to the real `go` toolchain (`GOOS=wasip1 GOARCH=wasm` or `GOOS=js GOARCH=wasm`).
2. The resulting `.wasm` is instantiated in a real runtime — `wazero` on the backend for WASI, and the browser's native `WebAssembly` with `wasm_exec.js` for the `js/wasm` chapters.
3. Capability grants (`stdout`, `clock`, `random`, preopened directories) are real `wazero.ModuleConfig` / `wazero.FSConfig` options, not mocked.
4. The four synchronized panes — Go source, compiled module structure, host/runtime view, and observable behavior — read from the same running instance; changing one updates the others because they all derive from the same artifact, not parallel narratives.

The book is organized as a sequence of progressively richer sandboxes, with dedicated chapters on **command vs. reactor** semantics, **`GOOS=js` vs `GOOS=wasip1`**, **goroutines under host reentry**, **`//go:wasmexport` type restrictions**, and **wrong mental models carried over from Linux**. Each claim the text makes is demonstrated by a runnable counterexample the reader can perturb.

Deliverable is a single-binary Go web application (`textbook-server`) that embeds a React/Vite SPA and a compile+run service built on `wazero`. Readers navigate chapters, edit code in Monaco, flip capability toggles, and watch a unified timeline/memory/binary inspector update in real time.

## 2. Problem Statement and Scope

### 2.1 The problem with existing WASM/WASI/Go teaching material

The WASM/WASI/Go stack is pedagogically unusual because most of its interesting ideas live at **boundaries** rather than inside any single layer:

1. What is compiled into the module vs. what the host must provide.
2. What "syscall" means inside a sandbox with no ambient authority.
3. What initialization means when there is no process.
4. Where Go's runtime model maps onto Wasm cleanly and where it does not.
5. What a module can and cannot see.

Layered textbooks — source, compiler, binary, runtime, host — narrate this stack as if it were a stack. It is not. It is a set of **negotiated interfaces between a guest module and a host**, and the reader's intuition needs to be trained on those negotiations, not on passive diagrams.

### 2.2 Scope

In scope:

1. The pedagogical model — what the book teaches, in what order, and how each point is demonstrated.
2. The runtime harness — the Go+wazero backend that compiles and instantiates reader code.
3. The UI — the four-pane design, timeline, memory strip, capability map.
4. Chapter content — exact starter code, exact transforms, exact host configurations.
5. A phased implementation plan with file-level guidance.

Out of scope (for this document):

1. A production deployment story (auth, multi-tenant sandboxing beyond a per-request ephemeral container, CDN distribution).
2. Content translation or localization.
3. Comprehensive coverage of the WASI preview 2 component model — we touch it but center on preview 1, which Go 1.24 supports first-class.

### 2.3 Design goals

1. **Real execution only.** No simulated "what would happen if…" text. If we discuss a failure mode, the reader can trigger it.
2. **Boundaries are visible.** Every example renders what is host-provided vs. module-provided vs. Go-runtime-provided.
3. **Counterfactuals are one click away.** Remove stdout, toggle reactor mode, add a preopen — all without leaving the page.
4. **Go-specific friction is featured, not hidden.** The Go runtime's weight, the `syscall/js` boundary, the quiet behavior of goroutines under host reentry — these are where readers get confused, so this is where we dwell.
5. **Onboarding-friendly.** A systems-literate engineer with no prior Wasm exposure should be able to read the first three chapters and build intuition about where to go next.

## 3. Current-State Analysis

### 3.1 Repository starting point

The repository (`/home/manuel/code/wesen/2026-04-18--wasm-wasi-go`) is empty apart from the docmgr scaffolding:

1. `.ttmp.yaml` — docmgr configuration.
2. `ttmp/` — documentation root with `_guidelines`, `_templates`, `vocabulary.yaml`.
3. `.git/` — fresh repository, one initial commit (`ea58b8f`).

There is no existing Go module, frontend, or build tooling. The implementation plan assumes greenfield and introduces all scaffolding explicitly.

### 3.2 Anchored facts about the Go/WASM/WASI toolchain (as of April 2026)

These are the fixed points the design takes as given; each is sourced and verified.

| Feature | Introduced | Flag / directive | Source |
| --- | --- | --- | --- |
| `GOOS=wasip1 GOARCH=wasm` port | Go 1.21 (Aug 2023) | `GOOS=wasip1 GOARCH=wasm go build` | [go.dev/blog/wasi](https://go.dev/blog/wasi) |
| `//go:wasmimport` directive | Go 1.21 | annotates Go function stub as a Wasm import | [go.dev/blog/wasi](https://go.dev/blog/wasi) |
| `//go:wasmexport` directive | Go 1.24 (Feb 2025) | annotates a Go function as a Wasm export | [go.dev/blog/wasmexport](https://go.dev/blog/wasmexport) |
| Reactor build (`_initialize`, no `_start`) | Go 1.24 | `-buildmode=c-shared` under `GOOS=wasip1` | [tip.golang.org/doc/go1.24](https://tip.golang.org/doc/go1.24) |
| Relaxed type rules for `wasmimport`/`wasmexport` | Go 1.24 | `bool`, `string`, pointer to `int32`, pointer to struct with `structs.HostLayout` | [tip.golang.org/doc/go1.24](https://tip.golang.org/doc/go1.24) |
| `GOOS=js GOARCH=wasm` port | Go 1.11 | `syscall/js` for DOM interop via `wasm_exec.js` | [go.dev/blog/wasi](https://go.dev/blog/wasi) |
| `wazero` pure-Go Wasm runtime | 1.0 March 2023 | embedded as a Go library; no CGO | [wazero.io](https://wazero.io/) |
| WASI command semantics (`_start`) | WASI preview 1 | host calls `_start`; module exits | [dylibso.com/blog/wasi-command-reactor](https://dylibso.com/blog/wasi-command-reactor/) |
| WASI reactor semantics (`_initialize`) | WASI preview 1 | host calls `_initialize`; exports remain callable; state persists | [dylibso.com/blog/wasi-command-reactor](https://dylibso.com/blog/wasi-command-reactor/) |

These facts ground the book. If any one of them regresses — e.g., Go changes the reactor build flag — the affected chapter can be regenerated from this table.

### 3.3 What "real execution" actually requires

Running **real** WASM/WASI/Go examples in a textbook imposes three non-negotiable requirements:

1. **A real Go toolchain, reachable from a service the reader's browser can hit.** The Go compiler does not run in the browser, and even if it did via a WASM port we would need to include it in the bundle. It is simpler and more faithful to compile on a backend.
2. **A real Wasm runtime with configurable capabilities.** `wazero` is the only option that is (a) pure Go, (b) production-ready, (c) embeddable as a library, (d) exposes capability configuration (preopens, clocks, stdin/stdout/stderr) via a typed API. Alternatives — `wasmtime-go` (CGO), `wasmer-go` (CGO) — would couple the reader's server to native runtimes and complicate deployment.
3. **A real browser host for the `GOOS=js` examples.** The browser's native `WebAssembly.instantiate` plus Go's bundled `wasm_exec.js` is the only faithful way to demonstrate `syscall/js` and DOM interop. We serve `wasm_exec.js` verbatim from the installed Go toolchain (`$(go env GOROOT)/lib/wasm/wasm_exec.js` in Go 1.24+).

### 3.4 What the Go runtime forces us to render honestly

Every `.wasm` produced by the Go toolchain contains substantial runtime code — goroutine scheduler, garbage collector, signal handling shims, package init graph. The book must surface this rather than hide it, because it is the single largest source of confusion for newcomers. The four-pane view makes it unavoidable: even a `fmt.Println("hello")` shows as a multi-megabyte binary with hundreds of exports and imports, and the size treemap makes it obvious that the reader's two lines contribute almost nothing.

## 4. Gap Analysis — from starting repo to finished textbook

| Required capability | Exists today | Gap |
| --- | --- | --- |
| Go web server with embedded SPA | no | build scaffolding, `go:embed`, `go generate` pipeline |
| Go source → `.wasm` compile service | no | sandboxed `go build` runner, caching, diagnostics capture |
| Wasm instantiation with configurable capabilities | no | `wazero` integration, WASI config builder, stdio capture |
| Wasm binary introspection | no | imports/exports/memory/function-type parser |
| Size attribution (treemap) | no | parse DWARF or `go tool nm` output, group by package |
| Timeline/event tracing | no | wazero function-call hooks, WASI call logging, goroutine events |
| Monaco-based code editor + live re-compile | no | React + Vite SPA, debounced compile trigger |
| Capability toggle UI | no | React state bound to config builder on each recompile/rerun |
| Reactor vs. command chapter | no | second compilation mode `-buildmode=c-shared`, state-persistence demo |
| `GOOS=js` chapter | no | serve `wasm_exec.js`, instantiate in browser with `syscall/js` |
| Chapter content | no | written prose + 15–25 executable examples across 6 parts |

## 5. Proposed Architecture

### 5.1 Component map

```
┌───────────────────────────────────────────────────────────────────┐
│                         Browser (React SPA)                       │
│                                                                   │
│  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────┐ │
│  │  Go source   │ │ Wasm struct  │ │ Host/runtime │ │ Behavior │ │
│  │   (Monaco)   │ │  (inspector) │ │  (toggles)   │ │ (timeline│ │
│  │              │ │              │ │              │ │  + stdio)│ │
│  └──────┬───────┘ └──────┬───────┘ └──────┬───────┘ └────┬─────┘ │
│         │                │                │              │       │
│         └────────────────┴────────────────┴──────────────┘       │
│                   WebSocket / fetch to backend                    │
└────────────────────────────────┬──────────────────────────────────┘
                                 │
┌────────────────────────────────▼──────────────────────────────────┐
│                     textbook-server (Go binary)                   │
│                                                                   │
│  ┌────────────┐ ┌──────────────┐ ┌──────────────────────────────┐ │
│  │  HTTP /   │ │ compile svc  │ │ run svc                      │ │
│  │  WebSocket │ │ (go build)   │ │ (wazero instantiate + hooks) │ │
│  └────────────┘ └──────────────┘ └──────────────────────────────┘ │
│         │              │                     │                     │
│         │              ▼                     ▼                     │
│         │      ┌───────────────┐   ┌──────────────────┐           │
│         │      │ binary parser │   │ capability config│           │
│         │      │ (imports/     │   │ (FS, clocks,     │           │
│         │      │  exports/mem/ │   │  stdio, random)  │           │
│         │      │  size map)    │   │                  │           │
│         │      └───────────────┘   └──────────────────┘           │
│         ▼                                                          │
│  ┌───────────────────────────────────────────────────────┐        │
│  │ content registry (chapters, starter code, answers)    │        │
│  └───────────────────────────────────────────────────────┘        │
└───────────────────────────────────────────────────────────────────┘
```

### 5.2 Backend: `textbook-server`

A single Go binary. It embeds the compiled SPA via `go:embed`, exposes an API for compile+run, and instantiates `.wasm` modules in-process with `wazero`.

Primary packages:

1. `cmd/textbook-server` — entrypoint, flag parsing, HTTP listener.
2. `internal/content` — chapter registry, starter code, per-example metadata (capability defaults, expected output, etc.).
3. `internal/compile` — runs `go build` in a temp directory with a pool of goroutines; results are cached by source hash + build flags.
4. `internal/runwasm` — wazero-based module runner, exposing `Run(ctx, wasm []byte, cfg Config) (Result, <-chan Event)`.
5. `internal/wasminspect` — parses a `.wasm` file into a structural view: imports, exports, memories, function signatures, custom sections, size-by-section.
6. `internal/sizemap` — attributes binary size to Go packages via `go tool nm` + `go tool objdump` + symbol demangling.
7. `internal/api` — HTTP handlers and WebSocket upgrader; translates between JSON and the runner's channel events.

#### 5.2.1 Compile service

API sketch:

```go
// internal/compile/compile.go
package compile

type Target int

const (
    TargetWASIP1 Target = iota // GOOS=wasip1 GOARCH=wasm
    TargetJS                    // GOOS=js     GOARCH=wasm
)

type BuildMode int

const (
    BuildCommand BuildMode = iota // default
    BuildReactor                  // -buildmode=c-shared (wasip1 only)
)

type Request struct {
    Source    string
    Target    Target
    BuildMode BuildMode
    GoFlags   []string // e.g. -ldflags="-s -w"
}

type Result struct {
    Wasm     []byte
    Stderr   string
    ExitCode int
    CacheKey string
}

type Service interface {
    Build(ctx context.Context, req Request) (Result, error)
}
```

Implementation notes:

1. Hash `{Source, Target, BuildMode, GoFlags, go version}` → cache key.
2. Write `main.go` into a scratch directory with a fixed, minimal `go.mod` (module `textbook/user`, Go toolchain version pinned).
3. Shell out to `go build -o out.wasm` with the appropriate env vars.
4. Reactor path: confirm `-buildmode=c-shared` is set *and* `//go:wasmexport` symbols are present.
5. Capture stderr verbatim — compile errors are a first-class teaching surface, not noise.
6. Apply hard CPU/memory/time limits via `context.WithTimeout` and (optionally) Linux namespaces. For a local instructor setup these are lightweight; for a hosted deployment see §10 (risks).

#### 5.2.2 Run service (wazero)

API sketch:

```go
// internal/runwasm/run.go
package runwasm

type RunConfig struct {
    IsReactor   bool          // reactor: call _initialize, leave instance alive
    Args        []string      // os.Args[1:] for commands
    Env         []string
    Preopens    []Preopen     // {Guest: "/data", Host: "/tmp/sandbox/data"}
    Stdin       io.Reader
    AllowStdout bool
    AllowStderr bool
    AllowClock  bool
    AllowRandom bool
    // Reactor-only:
    Exports     []InvokeSpec  // list of exported function calls to make after _initialize
    CallTimeout time.Duration
}

type InvokeSpec struct {
    Name   string
    Params []uint64
}

type Event struct {
    Kind    string // "instantiate_start" | "initialize_call" | "start_call" |
                   // "export_call" | "export_return" | "wasi_call" |
                   // "stdout" | "stderr" | "trap" | "exit"
    At      time.Time
    Payload map[string]any
}

type Runner interface {
    Run(ctx context.Context, wasm []byte, cfg RunConfig) (<-chan Event, func() error)
}
```

The runner:

1. Uses `wazero.NewRuntime(ctx)`.
2. Installs `wasi_snapshot_preview1.Instantiate(ctx, runtime)` — even if capabilities are off, so the module can import the namespace; capability *denial* is enforced by the `ModuleConfig` (no stdout writer, no clock override, etc.), which causes WASI calls to return ENOTCAPABLE/ENOENT rather than silently succeed.
3. Builds a `wazero.ModuleConfig` from `RunConfig`:
   - stdout → `io.Discard` if denied, else a channel-backed writer that emits `{Kind:"stdout"}` events.
   - clock: `WithSysWalltime()` / `WithSysNanotime()` only if `AllowClock`.
   - random: `WithRandSource()` only if `AllowRandom`.
4. Builds a `wazero.FSConfig` from `Preopens` — each becomes `WithDirMount(host, guest)` (or `WithReadOnlyDirMount` for the capability-variation chapters).
5. Command path: `module, err := runtime.InstantiateWithConfig(ctx, wasm, cfg)`. `wazero` automatically calls `_start`. On return, emit `exit`.
6. Reactor path: `cfg.WithStartFunctions()` (empty slice) to suppress `_start`; `wazero` still calls `_initialize` if present. Then for each `InvokeSpec`, `module.ExportedFunction(spec.Name).Call(ctx, spec.Params...)` → emit `export_call`/`export_return`.
7. For every event, include monotonic timestamp relative to instantiation.

#### 5.2.3 Binary inspector

```go
// internal/wasminspect/inspect.go
package wasminspect

type Module struct {
    Types     []FuncType
    Imports   []Import
    Exports   []Export
    Functions []Function // type index, size in code section
    Memories  []Memory
    Globals   []Global
    Start     *uint32
    Customs   []CustomSection
    Sections  []SectionSummary // name, offset, size, % of total
}
```

The inspector reads the `.wasm` binary directly (WebAssembly is a stable, documented format; we bypass wazero's internal types for display purposes). For display, the frontend renders:

1. A **sections treemap**: code, data, function, type, custom (including `name` and `.debug_*`), import, export.
2. An **imports list** grouped by module namespace — `wasi_snapshot_preview1.*`, `gojs.*`, etc.
3. An **exports list** with types — `_start`, `_initialize`, `memory`, reader's `//go:wasmexport` symbols.
4. A **memory bar** showing initial vs. max pages.
5. A **size-by-package** drill-down (see §5.2.4).

#### 5.2.4 Size attribution (`sizemap`)

Go's linker emits symbol names with their package path (`github.com/user/pkg.Func`). The attribution pipeline:

1. `go tool nm -sort size out.wasm` — list every symbol with its code size.
2. Split each symbol into `{package, name}` using the last `.` before a `(`.
3. Aggregate by package; bucket the runtime/internal packages under a `runtime/*` rollup.
4. Emit a flat `[]Bucket` that the frontend renders as a treemap.

This pipeline gives the honest "your code is 0.3% of this binary" visualization the book depends on.

### 5.3 Frontend: React SPA

Stack: Vite + React 18 + TypeScript + Tailwind + Monaco editor.

Primary routes:

1. `/` — table of contents.
2. `/ch/:slug` — chapter page with four panes.

Shared components:

1. `<FourPaneLayout>` — CSS grid, resizable splits.
2. `<SourceEditor>` — Monaco, Go language mode, debounced onChange (≈400 ms).
3. `<ModuleInspector>` — renders imports/exports/memory/sections treemap.
4. `<HostPanel>` — capability toggles (stdout, stderr, clock, random), preopen editor, args/env inputs, reactor/command switch.
5. `<BehaviorPanel>` — stdio stream, event timeline, export-call panel, trap banner.
6. `<Timeline>` — horizontal strip of typed events keyed by their `Kind` from §5.2.2.
7. `<MemoryStrip>` — horizontal bar of linear memory with host reads/writes highlighted.
8. `<CapabilityMap>` — boxed module with lines to `fs` / `clock` / `random` / `stdout`; lines appear only when granted.
9. `<SizeTreemap>` — D3/observable-plot treemap of size-by-section and size-by-package.

Client-side state (Zustand store per chapter):

```ts
type ChapterState = {
  source: string;
  target: "wasip1" | "js";
  buildMode: "command" | "reactor";
  goFlags: string[];
  host: {
    stdout: boolean;
    stderr: boolean;
    clock: boolean;
    random: boolean;
    args: string[];
    env: Record<string, string>;
    preopens: { guest: string; host: string }[];
    exportsToCall: { name: string; params: number[] }[];
  };
  lastBuild?: BuildResult;
  events: Event[];
  stdout: string;
  stderr: string;
};
```

### 5.4 The four-pane contract

All four panes are derived from two facts: **the source** and **the host config**. The contract is:

1. Edit source → backend recompiles → inspector pane + size treemap refresh.
2. Toggle a host option → backend re-runs the already-compiled `.wasm` → behavior pane + timeline refresh.
3. Change `BuildMode` → backend both recompiles **and** re-runs → all four panes refresh.
4. Click an exported function in the inspector → backend adds it to `exportsToCall`, re-runs → behavior pane shows the new call.

No pane is ever shown with stale data from a previous compile/run. Every pane carries the short hash of the `.wasm` it reflects; if they disagree the UI blocks input until they match.

## 6. Pseudocode and Key Flows

### 6.1 Flow A — reader edits source, command module

```
reader types in Monaco
  → store.update({source})
  → debounce 400ms
    → POST /api/compile {source, target, buildMode, goFlags}
      → server: compile.Build(req) → {wasm, stderr}
      → if err:  behavior panel shows compile error
      → else:    POST /api/run   {wasm_id, host_config}
                   → server: runwasm.Run(ctx, wasm, cfg)
                     → wazero runtime + WASI
                     → _start invoked
                     → events streamed over WebSocket:
                         instantiate_start
                         wasi_call{name:"fd_write", args:[1, ...]}   [stdout]
                         stdout{chunk:"hello\n"}
                         exit{code:0}
                     → behavior pane appends events to timeline
```

### 6.2 Flow B — reactor module with persistent state

```
reader clicks "reactor mode"
  → store.update({buildMode:"reactor"})
  → full recompile (adds -buildmode=c-shared)
  → server: compile succeeds; exports now include `inc`, `get`; no `_start`
  → POST /api/run with {exportsToCall: [{name:"inc"},{name:"inc"},{name:"get"}]}
    → wazero: _initialize invoked
      → event initialize_call
    → loop over exportsToCall
      → event export_call{name:"inc"}
      → event export_return{name:"inc", result:[1]}
      → event export_call{name:"inc"}
      → event export_return{name:"inc", result:[2]}
      → event export_call{name:"get"}
      → event export_return{name:"get", result:[2]}
    → instance remains alive on server for N seconds
reader clicks "inc" button again
  → POST /api/invoke {instance_id, name:"inc"}
  → server re-uses the same instance → state persists → returns 3
```

### 6.3 Flow C — capability denial

```
reader unticks "stdout"
  → host.stdout = false
  → re-run only (no recompile)
  → server: cfg.Stdout = nil (wazero default = discard)
  → module runs; fd_write returns errno=8 (ENOTCAPABLE) in strict mode
     or silently succeeds but output goes nowhere (default)
  → timeline shows: wasi_call{name:"fd_write", result:"-EBADF"}
                    stdout{} remains empty
```

(Exact WASI errno behavior depends on the wazero version; we pin it in the Go dependencies and document the exact errno shown. The educational value is "the module doesn't get output," which is robust across versions.)

### 6.4 Flow D — `GOOS=js` in the browser

```
reader selects target = "js" on the "GOOS=js vs wasip1" chapter
  → server compiles with GOOS=js GOARCH=wasm
  → server responds with {wasm_id, wasm_exec_url:"/assets/wasm_exec.js"}
  → frontend: dynamically import wasm_exec.js (served from Go's bundled copy)
  → new Go(); runtime instantiate via WebAssembly.instantiateStreaming
  → runtime.run(inst)  // sets up syscall/js bridge
  → reader code that calls js.Global().Call("alert", "hi") runs for real
  → timeline shows: js_import{name:"syscall/js.valueCall"} events
```

## 7. Chapter-by-Chapter Plan

Each chapter is a folder under `internal/content/<slug>/` with:

1. `meta.json` — title, summary, prereqs.
2. `intro.md` — prose section.
3. `starter.go` — reader's initial source.
4. `host.json` — default host config.
5. `invariants.json` — assertions the book makes ("size > 1MB", "exports include _start", etc.), checked at content CI.

### Part 1 — The shape of a module

**Chapter 1.1 "The smallest module."**
Starter: `fmt.Println("hello")`, `GOOS=wasip1`. Reader sees a 1–2 MB binary, one export `_start`, imports from `wasi_snapshot_preview1`. Takeaway: a "program" here is a module that only exists in relation to a host.

**Chapter 1.2 "Imports and exports."**
Reader adds `//go:wasmexport add` returning `int32`. Inspector shows `add` appear. Reader removes it; it disappears. Click `add` → behavior pane invokes it with a slider for the argument.

**Chapter 1.3 "Linear memory."**
Starter writes a string to memory via `unsafe.Pointer`. Memory strip shows bytes. Reader drags memory growth slider; inspector shows initial/max page changes.

**Chapter 1.4 "Instantiation fails."**
Reader removes the stdout writer from host config; the module still instantiates, but `fd_write` returns an error code. Reader adds a bogus `//go:wasmimport somehost.foo` — instantiation now fails. Error message is rendered in full.

### Part 2 — Hosts and capabilities

**Chapter 2.1 "Ambient authority, denied."**
Starter tries to `os.Open("/etc/hosts")`, `time.Now()`, `crypto/rand.Read`. All fail. One by one, reader grants capabilities (preopen, clock, random). Each grant immediately flips the call from ENOTCAPABLE to success.

**Chapter 2.2 "Preopens."**
Reader adds `/data` preopen pointing to `/tmp/sandbox-XXXX/data`. Reader writes a file; it appears in a file browser pane. Reader changes it to read-only; the write now fails.

**Chapter 2.3 "Split comparison — Linux vs WASI."**
Same starter runs in two views: native (`go run`) vs. wasip1 (`wazero`). Differences are highlighted: `/proc`, network, signals, fork/exec — all absent or stubbed.

### Part 3 — Go in the sandbox

**Chapter 3.1 "The runtime is always there."**
Starter: `package main; func main(){}`. Reader sees a multi-megabyte binary. Size treemap shows runtime >> user code. Reader toggles `-ldflags="-s -w"` to see the small (but not huge) improvement. Reader toggles `-tags=purego` — inspector unaffected (placeholder for future TinyGo chapter).

**Chapter 3.2 "wasm_exec.js."**
Target switches to `GOOS=js`. The bundled `wasm_exec.js` is served from Go's toolchain. The imports list is radically different — no `wasi_snapshot_preview1`; instead, `gojs.*`. Host pane shows a DOM-access toggle that works only under `js`.

**Chapter 3.3 "`//go:wasmexport` type rules."**
Reader edits an exported function to return `int32` → works. Changes to `string` → works under Go 1.24. Changes to a struct without `structs.HostLayout` → compile error, rendered verbatim. Each failure is teaching material, not a bug.

**Chapter 3.4 "Goroutines under host reentry."**
Starter: exported function spawns a goroutine that increments a counter every 10 ms. Between host calls the goroutine's progress is visibly paused on the timeline. Reader calls the export again; progress resumes. Reader moves work from a goroutine into the direct export path and notices the timeline flatten.

### Part 4 — Commands, reactors, and embedding

**Chapter 4.1 "The `_start` / `_initialize` split."**
Side-by-side timelines — command runs and exits; reactor initializes and idles. Reader flips `buildMode` toggle and watches the timeline change shape.

**Chapter 4.2 "Persistent state in a reactor."**
The centerpiece example from the research brief:

```go
package main

var count int

//go:wasmexport inc
func inc() int32 {
    count++
    return int32(count)
}

//go:wasmexport get
func get() int32 {
    return int32(count)
}
```

Reader invokes `inc` three times, `get` once; observes `count == 3`. Switches to command mode (reader has to remove the `wasmexport` and add a `main`); observes that `main` runs once and the counter is irrelevant.

**Chapter 4.3 "From CLI to reactor."**
The "turn a Go CLI into a WASI command, then into a reactor" transformation in two clicks. Taught as the principal way to think about Go modules for Wasm: they are not processes, they are libraries that a host calls into.

### Part 5 — Design constraints

**Chapter 5.1 "Binary size."**
Size treemap of a realistic (markdown parser) module. Reader tries `-ldflags`, `go tool trim`, removing unused imports. Rough comparisons to TinyGo are shown as a read-only reference (running TinyGo in the compile service is a later phase — see §8.3).

**Chapter 5.2 "Startup latency."**
Instantiate the same module 10 times; show the cold vs. warm timing difference in wazero (first instantiation compiles; subsequent share the compiled code).

**Chapter 5.3 "Unsupported assumptions from Linux."**
The "wrong mental models" page. Each of the following is a clickable row that opens a minimal counterexample:

1. "My program starts at `main` and owns execution." — partially valid (command only).
2. "I can do background work after returning to the host." — often false; link to Ch. 3.4.
3. "Filesystem access exists by default." — false; link to Ch. 2.1.
4. "A Wasm module is like a container." — misleading; show the module has no init system, no `/proc`, no signal delivery, no `exec`.
5. "WASI is Linux in the browser." — false; show reactor semantics and capability model.
6. "A reactor is a server process." — not quite; show no independent scheduler, host drives all execution.

### Part 6 — Case studies

**Chapter 6.1 "A calculator."** Reactor with `add`, `sub`, `mul`, `div`. Exercises `//go:wasmexport` argument types.

**Chapter 6.2 "A Markdown parser."** CLI → reactor. Shows realistic binary size.

**Chapter 6.3 "A CLI turned into a WASI command."** Teaches args/env propagation.

**Chapter 6.4 "A Go library turned into a WASI reactor."** Teaches `-buildmode=c-shared` end-to-end.

**Chapter 6.5 "A browser UI calling a Wasm module."** `GOOS=js`; DOM interop via `syscall/js`.

**Chapter 6.6 "A bad-fit example."** A starter that needs file-range locking, forks, or signal handling — shows why forcing this into Wasm is a mistake.

## 8. Implementation Phases

All phases assume a single developer working sequentially. Each phase ends at a demoable state so progress is visible.

### 8.1 Phase 0 — Project skeleton

1. `go mod init github.com/wesen/wasm-wasi-go-textbook`
2. `cmd/textbook-server/main.go` — `net/http` server that serves `index.html`.
3. `web/` — Vite + React + TS + Tailwind scaffold, one placeholder route.
4. `go generate` → `make build` pipeline: `pnpm build` into `web/dist`, then `go:embed` into the Go binary. Pattern mirrors the `go-web-frontend-embed` skill conventions.
5. CI: `make build && ./bin/textbook-server --dry-run`.

**Exit criterion:** `./bin/textbook-server` boots, serves "hello" from the embedded SPA.

### 8.2 Phase 1 — compile service

1. `internal/compile` package with the API from §5.2.1.
2. Integration test that builds `fmt.Println("hi")` for `wasip1` and verifies `out.wasm` is nonzero.
3. HTTP handler `POST /api/compile`.
4. Minimal frontend page that POSTs source from a `<textarea>` and displays `stderr` + wasm size.

**Exit criterion:** reader can type Go code in the browser and see a real `.wasm` produced.

### 8.3 Phase 2 — run service

1. `internal/runwasm` with wazero integration.
2. `POST /api/run` returns final stdout/stderr + event list (not streamed yet).
3. Frontend displays stdout, stderr, exit code.

**Exit criterion:** reader edits `fmt.Println("hello")`, hits run, sees "hello" in the behavior panel.

### 8.4 Phase 3 — module inspector and size treemap

1. `internal/wasminspect` with binary parser.
2. `internal/sizemap` wrapping `go tool nm` + demangling.
3. Inspector pane on the frontend.
4. D3/observable-plot treemap component.

**Exit criterion:** reader sees imports, exports, and size-by-package for every compile.

### 8.5 Phase 4 — event streaming and timeline

1. WebSocket upgrade in the API layer.
2. Runner emits events over a channel; API serializes to JSON frames.
3. Frontend timeline component consumes the stream.

**Exit criterion:** reader sees `instantiate_start → wasi_call{fd_write} → stdout → exit` on the timeline.

### 8.6 Phase 5 — capability toggles

1. Host panel with stdout/stderr/clock/random/preopen editors.
2. Re-run path (no recompile) wired to toggle changes.
3. WASI capability enforcement verified end-to-end (stdout off → no output).

**Exit criterion:** Chapter 2.1 ("ambient authority denied") works fully.

### 8.7 Phase 6 — reactor mode and persistent state

1. Compile service supports `-buildmode=c-shared`.
2. Runner's reactor path: suppress `_start`, call `_initialize`, keep instance alive for N invocations.
3. `POST /api/invoke/{instance_id}` for repeated export calls.
4. Frontend's BuildMode switch.

**Exit criterion:** Chapter 4.2 ("persistent state in a reactor") works with the `inc`/`get` example.

### 8.8 Phase 7 — `GOOS=js` in the browser

1. Compile service supports `GOOS=js`.
2. Serve `$(go env GOROOT)/lib/wasm/wasm_exec.js` as `/assets/wasm_exec.js`.
3. Frontend switches from backend run path to browser instantiation for js targets.
4. DOM interop example.

**Exit criterion:** Chapter 3.2 works; reader flips target and sees imports change.

### 8.9 Phase 8 — content

1. Author all chapters per §7.
2. `invariants.json` per chapter checked in content CI (the "size > 1 MB" claim is verified programmatically so the book doesn't lie).

**Exit criterion:** full 6-part book readable end-to-end.

### 8.10 Phase 9 — polish

1. Keyboard navigation.
2. Shareable URLs (chapter + source + host config serialized into the hash).
3. "Fork this example" → stable URL.
4. Accessibility pass.

**Exit criterion:** public-ready.

## 9. Testing and Validation Strategy

### 9.1 Content-correctness tests

Every chapter registers invariants. Content CI builds and runs each starter and checks:

1. Compile succeeds (except for chapters that deliberately fail).
2. Expected exports/imports are present.
3. Expected stdout appears (or absence is confirmed for capability-denied chapters).
4. Binary size is within declared bounds.

This is the mechanism by which the book keeps up with Go toolchain changes: if Go 1.25 changes the reactor-mode symbol layout, Ch. 4.1's invariants flag it on the next CI run.

### 9.2 Runner tests

1. Command module with stdout — expected `stdout` events.
2. Command module without stdout — `fd_write` produces a `wasi_call` event with non-zero errno and no `stdout`.
3. Reactor module with `inc`/`get` — state persists across invocations.
4. Reactor module where `_start` is unexpectedly present — runner refuses to treat it as a reactor and surfaces a helpful error.
5. Timeout — `CallTimeout` expiration produces a `trap` event.

### 9.3 Frontend tests

1. Monaco integration — typing triggers debounced compile.
2. Capability toggle — unticking stdout re-runs without recompiling.
3. Target switch — JS target changes run path; WASI target restores it.
4. Shareable URL — load a stored URL reconstructs source, target, host config.

### 9.4 Manual verification per phase

Each phase exit criterion from §8 is demoed in a browser before moving on. "Tests pass" is not sufficient; the book is a UX artifact and every phase ends with a 30-second narrated recording.

## 10. Risks, Alternatives, Open Questions

### 10.1 Risks

1. **Untrusted code execution.** If hosted publicly, the compile service executes arbitrary Go source — a large attack surface even before the wasm runs. Mitigation: ship the textbook as a locally-run binary (`go install .../textbook-server && textbook-server --open-browser`) as the primary mode; a hosted deployment is explicitly scoped to Phase 10+ and requires proper isolation (gVisor, Firecracker, per-user time+resource quotas, network egress blocked).
2. **Go toolchain drift.** `//go:wasmexport` type rules and reactor support are recent (Go 1.24, Feb 2025). Anchoring chapters on these facts means a toolchain regression could invalidate content overnight. Mitigation: content CI invariants (§9.1); pin the Go version in the Docker image and update deliberately.
3. **wazero semantic changes.** wazero's WASI error-code surface and compile-cache behavior are technically subject to change. Mitigation: pin `github.com/tetratelabs/wazero` in `go.mod`; surface the version in the UI footer; snapshot event outputs in tests.
4. **`wasm_exec.js` fragility.** Go's bundled `wasm_exec.js` is version-tied to the toolchain. Mitigation: serve the *exact* copy from the installed toolchain (not a pinned snapshot), and run an integration test that calls `js.Global().Get("document")` and checks truthy.
5. **Large binaries make the SPA feel slow.** Multi-MB `.wasm` over the wire on every edit. Mitigation: cache by source hash; only stream the *inspector view* over the wire for browser-side rendering, not the raw binary (unless the JS target needs it for browser instantiation).
6. **Reactor instances leak resources.** Long-lived reactor instances consume backend memory. Mitigation: TTL per instance, LRU cap, explicit "close instance" button.

### 10.2 Alternatives considered

1. **All-browser, wazero compiled to Wasm.** Would let us drop the backend, but (a) the Go toolchain still can't run in the browser in any practical way, (b) wazero's own footprint as a Wasm-compiled-from-Go artifact is large and defeats the "real" story.
2. **`wasmtime` / `wasmer` instead of wazero.** Both are mature, but they pull in CGO, constrain the deploy story to native targets with matching libc, and add build complexity with no pedagogical benefit.
3. **Static recordings instead of live execution.** Would be easier and faster to build but fundamentally contradicts the brief: "real Go real WASM real WASI."
4. **TinyGo as the primary toolchain.** TinyGo has a very different runtime story (no goroutine scheduler by default, different GC, smaller binaries). Valuable for a later chapter/extension but not the baseline — the book's audience is Go-Wasm, and Go's own runtime is the subject that confuses readers most.
5. **Per-chapter isolated modules vs. one runtime.** Running each chapter's examples inside the same `textbook-server` process is simpler; isolating each chapter in a separate subprocess would be more defensive. We defer subprocess isolation until the hosted-deployment phase.

### 10.3 Open questions

1. **WASI preview 2 and the component model.** Go does not yet ship first-class preview 2 support (as of Go 1.24). Do we reserve a chapter as a "this is where the stack is going" preview, using `wit-bindgen` + `wasm-tools`? Proposed: yes, but scoped to Phase 10.
2. **`//go:wasmimport` chapter.** The research brief focuses on `//go:wasmexport`; the symmetric direction (Go code calling host-provided imports) is arguably more common in practice. Proposed: add as Ch. 4.4.
3. **Goroutine chapter depth.** The research brief proposes a timeline that shows host reentry resuming paused goroutines. This is subtle and may require custom wazero hooks. Proposed: prototype in Phase 4 and only ship if the timeline is legible.
4. **TinyGo opt-in chapter.** If we add TinyGo, it roughly doubles the compile-service complexity. Proposed: defer until after Phase 9.
5. **Multi-user hosting.** Out of scope for now; flag as future work.

## 11. References

1. [Extensible Wasm Applications with Go (`//go:wasmexport`)](https://go.dev/blog/wasmexport) — authoritative source on the directive and its type rules.
2. [WASI support in Go](https://go.dev/blog/wasi) — `GOOS=wasip1 GOARCH=wasm`, `//go:wasmimport`.
3. [Go 1.24 Release Notes](https://tip.golang.org/doc/go1.24) — reactor build mode (`-buildmode=c-shared`), relaxed type rules.
4. [wazero documentation](https://wazero.io/) — runtime APIs, WASI config, preopens, stdio.
5. [WASI Command and Reactor Modules](https://dylibso.com/blog/wasi-command-reactor/) — clear explanation of `_start` vs `_initialize`.
6. [Commands and Reactors — WebAssembly/WASI issue #13](https://github.com/WebAssembly/WASI/issues/13) — primary source for the semantics.
7. [Go 1.24 expands support for Wasm — Google Cloud Blog](https://cloud.google.com/blog/products/application-development/go-1-24-expands-support-for-wasm) — narrative overview.
8. Ticket bookkeeping: `ttmp/2026/04/18/WWG-001--interactive-wasm-wasi-go-textbook-live-instrument-panel/`.
