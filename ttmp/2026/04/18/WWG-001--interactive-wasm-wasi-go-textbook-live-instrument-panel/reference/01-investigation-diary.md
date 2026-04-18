---
Title: Investigation Diary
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
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: Makefile
      Note: build/run/dev targets (commit e9b7de7)
    - Path: cmd/textbook-server/main.go
      Note: Phase 0 entrypoint (commit e9b7de7)
    - Path: internal/content/content.go
      Note: Chapter registry (commit 415e674)
    - Path: internal/content/content_test.go
      Note: Per-chapter invariants test (commit 415e674)
    - Path: internal/instances/registry.go
      Note: LRU + idle-TTL session registry (commit d9f4c66)
    - Path: internal/runwasm/instance.go
      Note: Long-lived reactor Instance + Invoke (commit d9f4c66)
    - Path: internal/runwasm/run.go
      Note: |-
        wazero runner; WASI + capability toggles (commit 58c999a)
        Preopen.Files + fstest.MapFS mount (commit 06e8e97)
    - Path: internal/runwasm/run_test.go
      Note: 'Four integration tests: hello/denied/reactor/timeout (commit 58c999a)'
    - Path: internal/server/api_run.go
      Note: POST /api/run (commit 58c999a)
    - Path: internal/server/api_run_stream.go
      Note: Chunked NDJSON streaming (commit 093f6a6)
    - Path: internal/server/server.go
      Note: 'Phase 0 handlers: /'
    - Path: internal/sizemap/sizemap.go
      Note: Per-package attribution via name section (commit 3066318)
    - Path: internal/wasminspect/inspect.go
      Note: Section parser + wazero introspection (commit 3066318)
    - Path: internal/wasminspect/inspect_test.go
      Note: gojs-vs-wasi_snapshot_preview1 import test (commit 661da68)
    - Path: ttmp/2026/04/18/WWG-001--interactive-wasm-wasi-go-textbook-live-instrument-panel/design-doc/01-wasm-wasi-go-interactive-textbook-analysis-and-implementation-guide.md
      Note: Design decisions audited against the real-execution constraint
    - Path: ttmp/2026/04/18/WWG-001--interactive-wasm-wasi-go-textbook-live-instrument-panel/tasks.md
      Note: Tasks mirror design-doc phases 0-9
    - Path: web/embed.go
      Note: go:embed of the built SPA (commit e9b7de7)
    - Path: web/src/browserRun.ts
      Note: Browser-native wasm_exec.js runner (commit 661da68)
ExternalSources: []
Summary: Chronological investigation diary for WWG-001. Captures how the Victor-style textbook brief was turned into an evidence-anchored design, which facts were verified, what tradeoffs were considered, and how future steps should pick up.
LastUpdated: 2026-04-18T00:00:00Z
WhatFor: Record the thinking behind the design so the next implementer (or future-me) can resume without re-discovering.
WhenToUse: Read end-to-end before touching the design-doc; add a new step whenever a non-trivial decision is made.
---











# Diary

## Goal

Capture the decisions, verified facts, and open questions that produced the design-doc at
`ttmp/2026/04/18/WWG-001--interactive-wasm-wasi-go-textbook-live-instrument-panel/design-doc/01-wasm-wasi-go-interactive-textbook-analysis-and-implementation-guide.md`.
The book must execute *real* Go, WASM, and WASI — no simulation — so every architectural choice here is audited against that constraint.

## Step 1: Ticket and vocabulary setup

Set up the docmgr workspace before writing anything substantive, so the documents have a stable home and the topic taxonomy is in place for search/doctor. Extended the repository's empty vocabulary (only `chat`/`backend`/`websocket` shipped from the template) with the topics this ticket actually talks about.

### Prompt Context

**User prompt (verbatim):**

```
Create a new docmgr to create a wasm/wasi/go textbook. I am attaching the research we did on its structure.

I want you to implement it so that the textbook is executing real go code real wasm real wasi. It shouldn't simulate anything.

Create a detailed analysis and implementation guide and upload i tot eh re markable tablet. Then add all the necessary tasks to the ticket.

As you work, commit at appropriate intervals and keep a diary.
```


**Assistant interpretation:** Create a docmgr ticket for an interactive WASM/WASI/Go textbook, write a comprehensive analysis + implementation guide anchored to real-execution (Go toolchain + wazero + browser host), add tasks, commit as work progresses, and publish the bundle to reMarkable.

**Inferred user intent:** The user wants a concrete, actionable long-form brief they can drive the project from — not a sketch. The "real execution only" constraint is load-bearing: the book must not have static placeholders presented as if they were running.

### What I did

1. `docmgr status --summary-only` — confirmed the ttmp root is set up and empty.
2. `docmgr vocab add --category topics --slug {wasm,wasi,go,interactive-docs,education,wazero,frontend}` — added the topic slugs the rest of the ticket would need.
3. `docmgr ticket create-ticket --ticket WWG-001 --title "Interactive WASM/WASI/Go Textbook — Live Instrument Panel" --topics wasm,wasi,go,interactive-docs,education,wazero,frontend` — materialized the directory tree at `ttmp/2026/04/18/WWG-001--interactive-wasm-wasi-go-textbook-live-instrument-panel/`.
4. `docmgr doc add --doc-type design-doc` and `--doc-type reference` — created the two primary documents this ticket hangs off of.

### Why

The docmgr skill's contract is that every claim in a deliverable can be located via the ticket's index + changelog + frontmatter. Without matching topic vocabulary, `docmgr doctor` flags unknown slugs and search misses the ticket. Adding the slugs up front avoids fighting the tooling.

### What worked

The template-generated tree (index/tasks/changelog plus `design-doc/`, `reference/`, `playbooks/`, `scripts/` subdirectories) fits this project without modification. The autogenerated doc paths (`01-...`) give room for follow-up documents (`02-...`) later.

### What didn't work

Nothing notable at this step.

### What I learned

`docmgr vocab add` is incremental — each call appends one slug, so scripting the additions as separate invocations is acceptable and the tool rewrites the YAML in place.

### What was tricky to build

Not yet — this step is pure scaffolding.

### What warrants a second pair of eyes

Confirm the `WWG-` ticket prefix is acceptable (I chose it from the repo directory name `2026-04-18--wasm-wasi-go` — "Wasm–Wasi–Go"). If the user wants a different prefix, rename is cheap at this point.

### What should be done in the future

N/A — move straight into research.

### Code review instructions

1. Start at `ttmp/2026/04/18/WWG-001--.../index.md` to see the ticket layout.
2. Confirm `ttmp/vocabulary.yaml` lists the seven new slugs.

### Technical details

Vocabulary entries added:

```yaml
- {slug: wasm,             description: "WebAssembly modules, ABI, instantiation"}
- {slug: wasi,             description: "WebAssembly System Interface (wasip1/wasip2) capabilities and hosts"}
- {slug: go,               description: "Go language, toolchain, runtime, and compilation targets"}
- {slug: interactive-docs, description: "Bret-Victor-style interactive/executable explanatory documents"}
- {slug: education,        description: "Teaching materials, tutorials, textbooks, and pedagogy"}
- {slug: wazero,           description: "wazero pure-Go WebAssembly runtime"}
- {slug: frontend,         description: "Frontend UI, React/Vite, web application surfaces"}
```

## Step 2: Anchor the design on verified toolchain facts

Before committing to an architecture I verified the Go/WASM/WASI facts the rest of the design would lean on. The brief assumes recent features (`//go:wasmexport`, reactor build mode). If either had not shipped, the centerpiece chapter would need a different shape.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Check the state of the Go toolchain's WASM/WASI support — specifically `GOOS=wasip1`, `//go:wasmexport`, `//go:wasmimport`, `-buildmode=c-shared` (reactor), and `GOOS=js` — so the design doesn't lean on aspirational features.

**Inferred user intent:** Real execution is not negotiable; I need confidence that every example in the book can be compiled and run on an off-the-shelf Go toolchain.

### What I did

Ran four parallel `WebSearch` queries:

1. Go 1.24 release notes for `wasmexport` and reactor mode.
2. Go 1.21 `GOOS=wasip1` port history.
3. wazero preopen/WASI preview 1 capabilities.
4. `_start` vs. `_initialize` semantics in WASI.

Compiled the results into §3.2 of the design-doc as a table of anchored facts.

### Why

If I had assumed reactor support exists without checking, the centerpiece chapter (Ch. 4.2) would have been built on a false premise. Worse, the book advertises "real execution" — a reader who hits compile errors because the feature isn't actually available loses trust immediately.

### What worked

The web results were unambiguous and mutually corroborating:

1. `GOOS=wasip1 GOARCH=wasm` landed in Go 1.21 (Aug 2023). Source: go.dev/blog/wasi.
2. `//go:wasmexport` landed in Go 1.24 (Feb 2025). Source: go.dev/blog/wasmexport, tip.golang.org/doc/go1.24.
3. `-buildmode=c-shared` for reactor modules landed in Go 1.24, alongside relaxed type rules for `wasmimport`/`wasmexport` (now: `bool`, `string`, `*int32`, `*struct{ _ structs.HostLayout; … }`).
4. wazero 1.0 shipped March 2023, supports WASI preview 1 via `wasi_snapshot_preview1.Instantiate`, exposes preopens via `wazero.FSConfig` and stdio via `ModuleConfig`.
5. Command vs reactor: command modules export `_start` and terminate; reactor modules export `_initialize` and remain callable afterward.

### What didn't work

The exact errno wazero returns when a WASI capability is denied varies by version. I deferred pinning the version until implementation (§10.3 of the design-doc flags this as an open question rather than an assumption).

### What I learned

The brief's "centerpiece chapter" (command → reactor with persistent state) maps 1:1 onto real Go 1.24 features. No simulation is required to teach it — `go build -buildmode=c-shared` produces a real reactor, and wazero invokes `_initialize` for it automatically when `_start` is absent.

### What was tricky to build

Reconciling the two ways capability denial can manifest: (a) wazero's `ModuleConfig.WithStdout(nil)` silently drops output (the default), versus (b) some WASI hosts return `ENOTCAPABLE`. For teaching purposes we want the reader to see denial as an observable event, so the runner will emit `wasi_call{result: "-ENOENT"}` events regardless of whether the underlying runtime behaves loudly or silently. I noted this as an implementation detail in §6.3.

### What warrants a second pair of eyes

The fact table in §3.2 — if a reviewer knows a feature regressed between Go 1.24 and the toolchain we actually pin, we need to update the affected chapter. The invariants-based content CI in §9.1 is designed to catch this, but a human should eyeball it before Phase 8 starts.

### What should be done in the future

1. At Phase 0, pin `GOTOOLCHAIN=go1.24.x` (latest patch) in the Makefile and in CI, and surface the pinned version in the UI footer so readers know which toolchain produced the examples.
2. Write a small "toolchain matrix" CI job that tries the newest Go release nightly and flags broken invariants.

### Code review instructions

1. Read §3.2 of the design-doc (the fact table) — that is the part most likely to rot.
2. Each row cites an authoritative URL (go.dev or the WebAssembly repo). If the cited URL changes structure, re-verify.

### Technical details

Commands run:

```bash
# (via WebSearch tool, not shell)
WebSearch("Go 1.24 go:wasmexport reactor buildmode wasip1 release notes")
WebSearch("Go wasip1 GOOS wasip1 //go:wasmexport directive release history 2024 2025")
WebSearch("wazero pure Go WebAssembly runtime WASI preview 1 preopen capabilities")
WebSearch("Go WebAssembly reactor command _start _initialize difference WASI")
```

## Step 3: Write the primary design-doc

Turned the brief and the verified facts into a single long-form design-doc. The controlling idea is the "four-pane contract" (§5.4): all four panes in the UI are derived from exactly two facts — the reader's source and the host config — so they can't drift apart. Every chapter in §7 maps onto a concrete starter + host-config pair that the backend can actually produce.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Produce an exhaustive, implementation-ready design-doc: pedagogy, architecture, chapter-by-chapter plan, phased roadmap, test strategy, risks.

**Inferred user intent:** A document the user can hand to themselves (or a collaborator) next week and start building from, without re-deriving architecture.

### What I did

1. Wrote the full design-doc covering: executive summary, problem/scope, current state, gap analysis, architecture (backend + frontend + four-pane contract), key flows (A–D), chapter-by-chapter plan (6 parts, ~22 chapters), 10 implementation phases (0–9), testing strategy, risks + alternatives + open questions, and references.
2. Organized chapter content so each chapter cites a starter file, a default host config, and a set of invariants the content CI will verify.
3. Selected the concrete tech stack: Go + wazero on the backend; React + Vite + TypeScript + Tailwind + Monaco on the frontend; native browser `WebAssembly` + Go-bundled `wasm_exec.js` for the `GOOS=js` chapter.

### Why

The research brief was concrete about pedagogy (four panes, command vs reactor centerpiece, "wrong mental models" page) but left the implementation architecture open. Without anchoring every pedagogical claim to a specific build/run path in real code, the "real execution" constraint is impossible to honor.

### What worked

1. The four-pane contract (§5.4) made the UI state machine tractable: two inputs (source, host config) define all four panes, with explicit recompile-vs-rerun triggers.
2. Choosing wazero avoided a CGO-dependent runtime (`wasmtime-go`/`wasmer-go`), which matters for single-binary distribution (§5.1, §10.2).
3. The "content invariants" mechanism (§9.1) gives the book a way to survive Go toolchain drift — if a future Go release changes the reactor symbol layout, the relevant chapter's invariants fail in CI instead of rotting silently in prose.

### What didn't work

Initial draft tried to generate every chapter's starter file inline. Too much noise. Replaced with a content-registry pattern (§7) where each chapter is a folder with `meta.json`/`intro.md`/`starter.go`/`host.json`/`invariants.json` — authoring is separable from infrastructure.

### What I learned

"Real execution" splits cleanly into three subsystems that were worth distinguishing:

1. **Compile service** (Go source → `.wasm`): calls the real `go build`. The only reason it's a subsystem is sandboxing and caching, not simulation.
2. **Run service** (`.wasm` → events): wazero on the backend for WASI, browser-native for `js`. Different hosts *because the book teaches the difference* — running both in the same host would be simulation.
3. **Inspector** (`.wasm` → structure): pure binary parsing, no runtime dependency. This is the only pane that's computed from the artifact alone.

Keeping these three subsystems separate in §5.2 made the phasing in §8 fall out naturally.

### What was tricky to build

1. Deciding where to draw the line between "real" and "mediated." The timeline, for example, has to compute event ordering from wazero callbacks; the rendered timeline is interpretation, not simulation. The design-doc makes this explicit by describing exactly which event kinds are emitted and from which wazero hook (§5.2.2).
2. The `GOOS=js` chapter requires the browser to actually instantiate the `.wasm` — otherwise it's not "really" running in a JS host. The design serves `wasm_exec.js` verbatim from the installed toolchain (`$(go env GOROOT)/lib/wasm/wasm_exec.js`) rather than pinning a snapshot. This is an operational subtlety (Phase 0 has to probe the Go install) but is the only way the `js/wasm` pane is honest.
3. Goroutines-under-host-reentry (Ch. 3.4) is the subtlest chapter. The timeline needs to visibly freeze and resume goroutine progress across host calls, which requires custom wazero hooks on function entry/exit. Flagged as an open question in §10.3.3 because the timeline may not be legible enough to ship.

### What warrants a second pair of eyes

1. §5.2.2 — the `Event` taxonomy. If the reader can't interpret the event stream, the behavior pane is just noise. A reviewer should challenge the kinds (`instantiate_start`, `initialize_call`, `export_call`, `wasi_call`, `stdout`, `stderr`, `trap`, `exit`) — too many is overwhelming, too few is under-informative.
2. §7 (chapter plan) — is the ordering correct? Specifically, Ch. 2.1 (capability denial) comes before Ch. 3.x (Go-specific). Does that help or hurt readers who know Go but not Wasm?
3. §10.1 (risks) — the hosted-deployment story is deferred. If the user intends to ship this publicly, that needs its own phase.

### What should be done in the future

1. Phase 10: WASI preview 2 / component model chapter (currently open question §10.3.1).
2. Phase 11: TinyGo as an optional toolchain (size comparison chapter has a ref-only placeholder).
3. Public hosting story with proper isolation.

### Code review instructions

1. Read §2 (problem statement) and §5.4 (four-pane contract) first — they constrain everything else.
2. §7 (chapter plan) is the book's spine; read it against the research brief the user attached and verify every element of the brief has a chapter-and-demo.
3. §8 (phases) should pass the "each phase is demoable at its exit criterion" test — if a phase ends with no demo, the plan is wrong.
4. §9 (testing) and §10 (risks) should be read together — the content-invariants mechanism in §9.1 is the primary mitigation for the "toolchain drift" risk in §10.1.2.

### Technical details

Design-doc sections and their length targets:

| Section | Purpose | Why it has to exist |
| --- | --- | --- |
| §1 Executive summary | one-paragraph pitch | Reader should decide in 60s whether to read further |
| §2 Problem statement | why layered textbooks fail here | Distinguishes this book from the existing ones |
| §3 Current-state | facts the design leans on | Anchors claims; survives toolchain drift via CI |
| §4 Gap analysis | what's missing from the empty repo | Drives §8 phase list |
| §5 Architecture | backend + frontend + contract | The four-pane contract is the keystone |
| §6 Pseudocode | the four key flows | Shows the contract running |
| §7 Chapter plan | 6 parts, ≈22 chapters | The book's spine |
| §8 Phases | 10 phases, each demoable | Project plan |
| §9 Testing | invariants + runner + frontend | Drift defense |
| §10 Risks | untrusted exec, drift, wazero changes | Deployment-mode decisions |
| §11 References | 7 URLs + internal | Traceability |

## Step 4: Populate tasks.md and wire up bookkeeping

Turned design-doc §8 (the phased implementation plan) into a concrete `tasks.md` checklist, one checkbox per small demoable unit. Related the design-doc + diary to their supporting files via `docmgr doc relate`, wrote a changelog entry summarizing the ticket bundle, and ran `docmgr doctor`.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Translate the phased plan into trackable tasks, connect the docs to each other and to supporting files, and validate the ticket is consistent.

**Inferred user intent:** The user explicitly asked to "add all the necessary tasks to the ticket" — so `tasks.md` has to be concrete enough to start from without re-reading the design-doc cover to cover.

### What I did

1. Wrote `tasks.md` with Phase 0 – Phase 9 + Deferred + Cross-cutting sections, each with explicit exit criteria.
2. `docmgr doc relate` on design-doc → tasks.md + vocabulary.yaml; on diary → design-doc + tasks.md.
3. `docmgr changelog update` with the creation summary and three `--file-note` relations.
4. `docmgr doctor --ticket WWG-001 --stale-after 30` → "All checks passed."
5. Committed as `9713c50 :memo: Create WWG-001 ticket with analysis, diary, and phased tasks`.

### Why

Tasks.md is the hand-off artifact for Phase 0 kickoff; the related-files graph is what lets future-me reconstruct "why is that file relevant to this design decision?" without replaying the conversation.

### What worked

Doctor passed clean on first try. Vocabulary-first setup from Step 1 paid off: no warnings about unknown topic slugs.

### What didn't work

N/A at this step.

### What I learned

Relating files early — not at the end — keeps the frontmatter's `RelatedFiles` accurate as the design evolves. A doc whose relations are added in a last-minute burst misses the "design decisions audited against" semantics that the relations are *for*.

### What was tricky to build

N/A — straightforward bookkeeping.

### What warrants a second pair of eyes

The task-level granularity in `tasks.md`. Each checkbox should be a 0.5–3 hour unit; a reviewer should scan for boxes that are secretly multi-day ("Part 1 — The shape of a module: Ch. 1.1–1.4" contains four independent chapters, for example).

### What should be done in the future

1. Before Phase 0 kickoff, split the mega-tasks in Phase 8 into one task per chapter.
2. Consider adding dependency arrows in the TaskCreate system (the phases have a strict order).

### Code review instructions

1. Open `tasks.md` and verify each phase's exit criterion matches the design-doc §8 criterion.
2. Open `changelog.md` and verify the commit hash in the latest entry exists in `git log --oneline`.

### Technical details

Changelog entry format (as written by docmgr):

```
### 2026-04-18T...Z
- Created ticket WWG-001; authored design-doc (§1–§11), investigation diary (steps 1–3), and phased tasks.md covering phases 0–9. Extended vocabulary with wasm/wasi/go/interactive-docs/education/wazero/frontend topics.
```

## Step 5: Upload the bundle to reMarkable

Bundled the four ticket documents (index, design-doc, diary, tasks) into a single PDF via `remarquee upload bundle` with a depth-2 ToC, and uploaded it to `/ai/2026/04/18/WWG-001`. Hit two small pandoc/xelatex pitfalls and fixed them.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Deliver the analysis to the reMarkable tablet so the user can read it away from the keyboard.

**Inferred user intent:** The user explicitly asked to "upload i tot eh re markable tablet" — the book design is long-form, so delivery on a reading device matters.

### What I did

1. `remarquee status` → `ok`. `remarquee cloud account --non-interactive` → authenticated as `wesen@ruinwesen.com`.
2. `remarquee upload bundle --dry-run …` — verified the layout, bundle name, remote dir, and ordering.
3. First upload attempt failed with `pandoc failed: Error producing PDF. ! Undefined control sequence. l.1724 structure.\n`. Traced to a literal `\n` inside the verbatim user prompt in this diary — xelatex treats `\n` in non-code-block context as an unknown macro.
4. Rewrote the verbatim prompt into a fenced code block with real newlines.
5. Second attempt failed with `pandoc failed: ... withBinaryFile: does not exist`. Traced to the em dash (`—`) in `--name "WWG-001 — Interactive…"` interacting badly with remarquee's pandoc template or tmp-path handling.
6. Re-ran with ASCII-only name `WWG-001 Interactive WASM WASI Go Textbook`; upload succeeded.
7. `remarquee cloud ls /ai/2026/04/18/WWG-001 --long --non-interactive` confirmed `[f] WWG-001 Interactive WASM WASI Go Textbook`.

### Why

The reMarkable is the intended read-through surface; `remarquee bundle` produces a single PDF with clickable ToC which is what the user asked for ("upload it to the remarkable tablet").

### What worked

Manual diagnosis by running `pandoc combined.md -o out.pdf --pdf-engine=xelatex` against the concatenated markdown — that bypassed remarquee's wrapper and surfaced the "Missing character U+250C" warnings (harmless) plus confirmed the real source of the failure was the bundle name/title interaction.

### What didn't work

1. **Literal `\n` in markdown prose.** xelatex parses `\n` outside code blocks as a control sequence. Lesson: verbatim multi-line inputs go in fenced code blocks, not inline strings.
2. **Em dashes in the `--name` argument.** Failure was silent at the pandoc layer (no PDF produced) and misleading at the remarquee layer ("withBinaryFile: does not exist" pointed at the output file, not the input). Stripping to ASCII fixed it. The diary + design-doc contents themselves still contain em dashes in prose — those render fine because pandoc handles them inline; only the outer filename path was the problem.

### What I learned

1. `remarquee upload bundle` failures mask the underlying pandoc stderr; a direct `pandoc combined.md -o out.pdf --pdf-engine=xelatex` reproduction is the fastest path to the real error.
2. Bundle *filename* characters get a second pass through shell + tmp path logic that is pickier than the *content* character set. Keep the `--name` ASCII.

### What was tricky to build

Root-causing a two-layer failure (pandoc/xelatex → remarquee) when both layers swallowed the real stderr. Manual reproduction below the tool boundary broke the deadlock.

### What warrants a second pair of eyes

1. Verify the uploaded PDF renders the four-pane architecture diagram (§5.1) legibly on the reMarkable — those box-drawing characters (`┌`, `─`) produced "Missing character" warnings in xelatex even though the PDF built. If they show up as tofu on-device, we need a font fallback (DejaVu Sans Mono supports them).
2. Consider switching `remarquee`'s default `--pdf-engine` to `lualatex` if box-drawing glyphs keep failing.

### What should be done in the future

1. Add a lint pass that flags `\n` (literal) outside code blocks before handing a doc to `remarquee`.
2. Add a lint pass that flags non-ASCII in `--name` arguments.

### Code review instructions

1. Confirm `/ai/2026/04/18/WWG-001/WWG-001 Interactive WASM WASI Go Textbook.pdf` exists on-device and opens.
2. Page through the ToC (should have 2-level depth per `--toc-depth 2`) and confirm §5.1 diagram renders cleanly.

### Technical details

Commands run:

```bash
remarquee status
remarquee cloud account --non-interactive
remarquee upload bundle --dry-run \
  "$TICKET_DIR/index.md" \
  "$TICKET_DIR/design-doc/01-…-implementation-guide.md" \
  "$TICKET_DIR/reference/01-investigation-diary.md" \
  "$TICKET_DIR/tasks.md" \
  --name "WWG-001 Interactive WASM WASI Go Textbook" \
  --remote-dir "/ai/2026/04/18/WWG-001" \
  --toc-depth 2

# Real upload — same command without --dry-run
remarquee cloud ls /ai/2026/04/18/WWG-001 --long --non-interactive
```

## Step 6: Phase 0 skeleton — Go server + embedded Vite SPA

Stood up the single-binary Go server with an embedded Vite/React/TS placeholder SPA, matching the Phase 0 exit criterion in the design-doc (§8.1) and `tasks.md`. The server exposes `/`, `/api/health`, and `/assets/wasm_exec.js` — the last one served verbatim from `$(go env GOROOT)/lib/wasm/wasm_exec.js` so the `GOOS=js` chapter will be able to instantiate Go-compiled `.wasm` in the browser without any pinned shim.

### Prompt Context

**User prompt (verbatim):** "continue"

**Assistant interpretation:** With the planning artifacts delivered, actually begin implementation — start with Phase 0 (the scaffold) so the repo is ready for Phase 1 (compile service) work.

**Inferred user intent:** The original prompt said "I want you to implement it," and the phased plan exists; Phase 0 is the smallest demoable step that proves the plan is real.

**Commit (code):** `e9b7de7` — ":sparkles: Phase 0 skeleton: Go server, Vite/React/TS SPA, Makefile"

### What I did

1. `go mod init github.com/wesen/wasm-wasi-go-textbook`.
2. `cmd/textbook-server/main.go` — `net/http` server with graceful shutdown on SIGINT/SIGTERM.
3. `internal/server/server.go` — mux with `GET /api/health`, `GET /assets/wasm_exec.js` (probed from GOROOT), and `GET /` serving the embedded SPA via `fs.Sub` + `http.FileServerFS`.
4. `internal/server/goenv.go` — helper that shells out to `go env GOROOT` if `$GOROOT` isn't in the environment.
5. `web/embed.go` — `//go:embed all:dist` into a package-level `embed.FS`.
6. `web/dist/index.html` — placeholder HTML tracked via `.gitignore` negation so `go:embed` always has something to bake in.
7. `web/` — Vite + React 18 + TS + Tailwind + react-router scaffold with `TableOfContents` (includes a small `/api/health` badge) and `Chapter` placeholder.
8. `Makefile` with `build`, `build-web`, `build-server`, `run`, `dev`, `tidy`, `test`, `clean` targets.
9. `README.md` quickstart + layout notes.
10. Verified: built `./bin/textbook-server`, started on `:28082`, `curl /` returns the placeholder HTML, `curl /api/health` returns `{"ok":true}`, `curl /assets/wasm_exec.js` streams the toolchain's copy.

### Why

Phase 0's only job is proving the single-binary deployment story works: one Go build, one SPA embed, no external static-file dependency. Getting this right early means Phases 1–9 add code on a known-good spine instead of fighting embed paths.

### What worked

1. `fs.Sub(web.Dist, "dist")` + `http.FileServerFS` is the minimum-code path for embedded SPAs in Go 1.25 and works cleanly.
2. The `go env GOROOT` probe resolved `/home/manuel/.local/share/mise/installs/go/1.25.5/go/lib/wasm/wasm_exec.js` on this machine; no fallback needed.
3. `.gitignore` with `/web/dist/*` + `!/web/dist/index.html` negation keeps Vite build artifacts out of VCS while keeping the embed-required placeholder tracked.

### What didn't work

1. `pnpm install` failed with `ERR_PNPM_EROFS` inside the sandbox because `~/.local/share/pnpm/store` is mounted read-only. The scaffold files themselves are correct; installation will succeed outside the sandbox. Documented in README's quickstart.
2. First `./bin/textbook-server` run hit a port collision with a process still bound to `:28080`; retried on `:28082`. Not a code issue, just an environment.

### What I learned

1. Go 1.25.5 is actually available on this box — newer than the Go 1.24 baseline in the design-doc §3.2. All `//go:wasmexport` features and reactor build mode are supported, so Phase 6 will work out of the box.
2. Keeping `web/dist/index.html` tracked (via `.gitignore` negation) is important: without it, `go:embed all:dist` fails `go build` on a fresh clone before `pnpm build` has ever run. A reader who pulls the repo and tries `go build ./...` should not have to run `pnpm build` first just to compile the Go side.

### What was tricky to build

1. Getting the `.gitignore` rules right for the embed placeholder took one iteration. First pass gitignored all of `/web/dist/`, which made the placeholder untracked and `go build` fine locally but broken on a clean checkout. Second pass uses `!/web/dist/index.html` to negate.
2. First draft of `TableOfContents.tsx` used a CJS `require("react")` fallback that doesn't work under ESM/Vite. Rewrote with a normal `useState`/`useEffect` health-probe pattern.

### What warrants a second pair of eyes

1. The embed strategy — `//go:embed all:dist` — means every Go build reads whatever is currently in `web/dist/`. If CI runs `go build` before `pnpm build`, the binary ships the placeholder. Phase 0's Makefile handles this by making `build-server` depend on `build-web` through `build`, but reviewers should eyeball the CI pipeline when it's added in Phase 0's last checkbox.
2. The server's handler tree uses `GET /` as the SPA fallback. When Phase 4 adds `/api/ws`, confirm the prefix match still works (it should; Go's `ServeMux` prefers longer matches, and `GET /api/ws` is more specific than `GET /`).

### What should be done in the future

1. Install node_modules and run `pnpm build` in an environment where the pnpm store is writable, commit the resulting placeholder index stub if it's substantially different, and add a `Makefile` check that warns if `web/dist/index.html` is older than `web/src/**`.
2. Phase 0's remaining tasks from `tasks.md` — GitHub Actions (lint/typecheck/build), pinning `GOTOOLCHAIN=go1.25.x` in the Makefile or `go.mod`'s `toolchain` line.

### Code review instructions

1. Start at `cmd/textbook-server/main.go` — trivial entrypoint that delegates to `internal/server.New()`.
2. Read `internal/server/server.go` — three handlers, one `fs.Sub` call, one GOROOT probe.
3. Read `web/embed.go` — one line that's load-bearing for production builds.
4. `make build-server && ./bin/textbook-server -addr :8080`, then `curl localhost:8080/`, `/api/health`, `/assets/wasm_exec.js`.

### Technical details

Server verification transcript (trimmed):

```bash
$ make build-server
go build -o bin/textbook-server ./cmd/textbook-server

$ ./bin/textbook-server -addr :28082 &
time=2026-04-18T13:24:27-04:00 level=INFO msg="textbook-server listening" addr=:28082

$ curl -s http://localhost:28082/ | head -3
<!doctype html>
<html lang="en">
  <head>

$ curl -s http://localhost:28082/api/health
{"ok":true}

$ curl -s http://localhost:28082/assets/wasm_exec.js | head -c 100
// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a B
```

## Step 7: Phase 1 — Real `go build` compile service

Built the compile service that takes the reader's Go source and returns a real `.wasm` (or a real compile error). No shim, no simulation: `exec.CommandContext` runs the system's `go build` with `GOOS=wasip1 GOARCH=wasm` (or `GOOS=js` for Phase 7) against a scratch dir containing `main.go` + a minimal `go.mod`. Wired it through `POST /api/compile` and a Chapter playground that recompiles on every keystroke (400 ms debounce).

### Prompt Context

**User prompt (verbatim):** "continue" (see also Step 6)

**Assistant interpretation:** With Phase 0 skeleton landed, execute Phase 1 — the compile service — so the "reader types Go in the browser and gets real `.wasm`" promise is actually honored in running code, not just in a design doc.

**Inferred user intent:** The original brief was explicit that the book must execute real Go/WASM/WASI. Phase 1 is where that stops being a promise and starts being a tested code path.

**Commits (code):** `<pending>` — ":sparkles: Phase 1: real go-build compile service + Chapter playground"

### What I did

1. `internal/compile/compile.go` — `Service` with `Build(ctx, Request) (*Result, error)`, sha256 cache keyed on `{source, target, buildMode, goFlags, go version}`, `runtime.NumCPU()`-sized concurrency semaphore, configurable timeout (default 30s), `CGO_ENABLED=0` and `GOFLAGS=-mod=mod` in the invocation env.
2. `internal/compile/compile_test.go` — 5 integration tests that hit the real `go` on the machine:
   - `TestBuild_WASIP1_Hello` — compiles `fmt.Println("hi")`, verifies the `.wasm` magic bytes `\x00asm`.
   - `TestBuild_WASIP1_CompileError` — compiles `notAFunction()`, verifies `stderr` mentions the missing symbol and no `.wasm` is produced.
   - `TestBuild_Cache` — second build with identical input returns the same `*Result` pointer.
   - `TestBuild_Timeout` — 1 ms timeout produces non-zero exit.
   - `TestBuild_Reactor_WithExport` — `//go:wasmexport` + `-buildmode=c-shared` compiles successfully.
3. `internal/server/api_compile.go` — `POST /api/compile` + `GET /api/wasm/{id}` handlers with JSON decoding, input size cap (64 KiB), wrapped response including `durationMs` and `goVersion`.
4. Wired the handlers into `internal/server/server.go`; upgraded `/api/health` to return the Go version alongside `ok:true`.
5. `web/src/pages/Chapter.tsx` — compile playground with target/buildMode selectors, debounced recompile, output panel showing exit code, size, duration, wasmId (with download link), and raw stderr.
6. End-to-end curl smoke-test on `:28083`: command `fmt.Println` → 2.48 MB wasm in 85 ms; reactor `//go:wasmexport inc` → 1.67 MB wasm in 58 ms; broken source → exit 1 with `./main.go:4:2: undefined: bogus` verbatim.
7. `go test ./...` clean, `go vet ./...` clean.

### Why

Phase 1 is the point where "real execution" stops being aspirational. The API contract established here (`{wasmId, size, stderr, exitCode, target, buildMode, durationMs, goVersion}`) is the one every subsequent phase consumes: Phase 2 (runner) takes `wasmId` and runs it; Phase 3 (inspector) takes `wasmId` and parses it; Phase 7 (JS target) changes the target selector on the frontend without any other code touching the backend.

### What worked

1. Letting the Go compiler's own `stderr` be the authoritative error surface. No interpretation, no rewriting — the reader sees `./main.go:4:2: undefined: bogus` exactly as `go build` emitted it. That is what the book wants: the real diagnostic, not a pedagogical paraphrase.
2. Scratch-dir per build with a fresh `go.mod` (module `textbook/user`, Go version matching the system toolchain). The module's name is irrelevant — it just has to satisfy `go build`'s expectations.
3. The cache dedupes identical source+target pairs, so the Chapter playground's debounced recompile feels free on repeated builds.
4. `-trimpath` strips the scratch directory from the binary so reader-visible paths never leak into `.wasm` debug info.

### What didn't work

Nothing outright failed. Two notes:

1. I initially thought `stdout` and `stderr` might need separate capture, but `go build` emits all diagnostics to `stderr`; folding both into one buffer is simpler and matches what a CLI user sees.
2. The `modernize` linter suggested `strings.FieldsSeq` over `strings.Fields` in `detectGoVersion`. Left as-is for readability; will address in a lint sweep.

### What I learned

1. `exec.CommandContext` with `ctx.Done()` firing on timeout produces a `*exec.ExitError` whose `ExitCode()` returns -1; distinguishing timeout from a real compile error requires inspecting `context.Cause(ctx)`/`errors.Is(..., context.DeadlineExceeded)` separately. The current code does both.
2. `go build -buildmode=c-shared` under `GOOS=wasip1` works out of the box on Go 1.25.5 — no toolchain gymnastics, no extra flags. The reactor centerpiece is load-bearing and stable.
3. For in-sandbox builds where the pnpm store is read-only, the Go compile path is completely unaffected because the compile cache defaults to `$HOME/.cache/go-build`, which is writable.

### What was tricky to build

1. Deciding where to put the mutex/semaphore boundary. Initial draft acquired the semaphore inside `Build`, then checked the cache; that caused serialization on cache hits. Fixed by read-locking the cache first, then acquiring the semaphore, then re-checking the cache after acquiring. Net: cache hits are lock-free in the common case; only cache misses burn a build slot.
2. The `buildEnv` helper has to be careful not to wipe inherited env (it preserves `PATH`, `HOME`, etc.) while still forcing `CGO_ENABLED=0`, `GOOS`, `GOARCH`. Used an `appendOrSet` helper so the override-or-append logic is explicit.
3. Surfacing compile errors as HTTP 200 rather than 500. A "real compile error" is a successful *interaction* with the compile service; it is the reader's code that is broken, not the service. HTTP 200 + `exitCode != 0` is the contract.

### What warrants a second pair of eyes

1. Sandboxing: this is `exec.Command` with user source as input. Standard `go build` doesn't execute user code at compile time — but `//go:generate` directives, cgo, and build plugins can. We disable cgo (`CGO_ENABLED=0`) and note that `go build` alone doesn't run `//go:generate` (that's `go generate`). For a locally-run instructor setup this is fine; for hosted deployment Phase 10 must wrap each invocation in gVisor/Firecracker/cgroups.
2. The 64 KiB input cap is arbitrary. Revisit after real chapter content is authored — might need to raise for multi-file case studies.
3. The cache is unbounded. Memory grows with unique source values. Add an LRU cap before public deployment.

### What should be done in the future

1. LRU cap / TTL on the cache (design-doc §10.1.6).
2. Multi-file compilation support for case-study chapters (accept `map[string]string` → files).
3. Instructor-friendly hot-reload: when the toolchain upgrades (`go version` changes), invalidate the cache automatically. Currently a server restart is required.
4. Forward compile diagnostics as structured events on the Phase 4 WebSocket stream so a future "compile error" timeline event is possible.

### Code review instructions

1. Read `internal/compile/compile.go` top-to-bottom — ~290 lines, no fancy patterns.
2. Read `internal/compile/compile_test.go` — 5 tests; they really do shell out to `go build`, which is the point.
3. Read `internal/server/api_compile.go` — thin HTTP envelope.
4. Reproduce end-to-end:
   ```bash
   go test ./internal/compile/... -count=1 -v
   make build-server && ./bin/textbook-server -addr :8080
   curl -s -X POST http://localhost:8080/api/compile \
     -H 'Content-Type: application/json' \
     -d '{"source":"package main\nfunc main(){}\n","target":"wasip1"}'
   ```

### Technical details

Live API smoke test output (Go 1.25.5 on this machine):

```
$ curl -s -X POST http://localhost:28083/api/compile \
    -H 'Content-Type: application/json' \
    -d '{"source":"package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"hi\") }\n","target":"wasip1"}'
{"wasmId":"5ac4d1a5d6b836fd6c4e4b47e6a3f40b","size":2478200,"stderr":"","exitCode":0,"target":"wasip1","buildMode":"command","durationMs":85,"goVersion":"go1.25.5"}

$ curl -s -X POST http://localhost:28083/api/compile \
    -H 'Content-Type: application/json' \
    -d '{"source":"package main\n\n//go:wasmexport inc\nfunc inc() int32 { return 42 }\n\nfunc main() {}\n","target":"wasip1","buildMode":"reactor"}'
{"wasmId":"9fefa783b571b4e7862aa431702c5020","size":1674817,"stderr":"","exitCode":0,"target":"wasip1","buildMode":"reactor","durationMs":58,"goVersion":"go1.25.5"}

$ curl -s -X POST http://localhost:28083/api/compile \
    -H 'Content-Type: application/json' \
    -d '{"source":"package main\nfunc main(){ bogus() }\n","target":"wasip1"}'
{"wasmId":"b87f48f520b5d3cbc217384b078cdae2","size":0,"stderr":"# textbook/user\n./main.go:4:2: undefined: bogus\n","exitCode":1,"target":"wasip1","buildMode":"command","durationMs":23,"goVersion":"go1.25.5"}
```

## Step 8: Phase 2 — Real wazero run service

Implemented the wazero-based run service so the compile output from Phase 1 actually executes — in a real Wasm runtime with real WASI imports, real capability gating, and real exit/trap semantics. Centerpiece demonstration: compile a `//go:wasmexport inc`/`get` reactor, invoke both exports four times (`inc inc inc get`), and read back `[1 2 3 3]` from the event stream — confirming wasip1 reactor state persistence across host calls, end-to-end, with nothing simulated.

### Prompt Context

**User prompt (verbatim):** "continue" (see also Step 7)

**Assistant interpretation:** Proceed into Phase 2 — execution — so the "reader sees their Go code run in a real WASI host" promise is live.

**Inferred user intent:** The compile service is cheap without the runner; Phase 2 is where the reactor/command distinction and the capability model stop being abstract and start being observable.

**Commits (code):** `<pending>` — ":sparkles: Phase 2: wazero run service + Chapter behavior pane"

### What I did

1. `go get github.com/tetratelabs/wazero@latest` → v1.11.0 pinned in `go.sum`.
2. `internal/runwasm/run.go` — `Runner.Run(ctx, wasm, RunConfig)` that:
   - Instantiates a fresh `wazero.Runtime`.
   - Attaches `wasi_snapshot_preview1`.
   - Builds `ModuleConfig` from `RunConfig` (stdout/stderr writers, clock, rand source, args, env, preopens via `FSConfig`).
   - For reactor mode: suppresses `_start` via `WithStartFunctions()`, calls `_initialize`, then iterates `Exports` invoking each.
   - Emits typed `Event`s (`instantiate_start`, `start_call`, `initialize_call`, `export_call`, `export_return`, `stdout`, `stderr`, `exit`, `trap`, `instantiate_ok`).
   - Uses a watcher goroutine that calls `runtime.CloseWithExitCode(..., 137)` when the deadline fires, to force CPU-bound modules to trap.
3. Denied-capability writes still emit a `stdout{denied:true, bytes:N}` event — the whole design point is that the reader *sees* the attempt, not just its absence.
4. `internal/runwasm/run_test.go` — four integration tests (real `go build` + real wazero):
   - `TestRun_Command_Hello` — `fmt.Println("hello")` produces a `stdout` event and `stdout` buffer containing "hello".
   - `TestRun_Command_StdoutDenied` — same source with `AllowStdout:false` produces an empty stdout and a `stdout{denied:true}` event.
   - `TestRun_Reactor_Counter` — `//go:wasmexport inc` + `get` with 4 invocations returns `[1 2 3 3]`.
   - `TestRun_Timeout` — infinite stderr-print loop traps within 300 ms.
5. `internal/server/api_run.go` — `POST /api/run` that looks up `wasmId` in the compile cache and runs it with the client's host config.
6. `web/src/pages/Chapter.tsx` — added host capability toggles, Run button, behavior panel with exit/trap badge, stdout/stderr pre blocks, and a scrollable event log with offset-in-ms column.

### Why

Phase 2's exit criterion is that the reader types `fmt.Println("hello")`, hits run, sees "hello". That's trivially satisfied now. But more importantly, the runner emits a typed event stream from real wazero callbacks — not a re-narration. Every subsequent pane (timeline in Phase 4, capability map in Phase 5, export-call panel in Phase 6) consumes this stream, so getting the event taxonomy right here unblocks everything.

### What worked

1. Wazero's `WithStartFunctions()` (no args) is documented as "suppress automatic invocation of `_start`" — exactly what a reactor run needs. No flag-chasing required.
2. `ModuleConfig.WithRandSource(rand.Reader)` vs. a zero reader gave a clean capability-on/off split for randomness that's observable via content (not just metadata).
3. The denied-write path: short-circuit in the `eventCapturingWriter.Write`, emit `{denied:true, bytes:N}`, discard the bytes, return the full length so the module thinks the write succeeded. This matches what WASI hosts often do in practice (silent drop) while still giving the reader an event to inspect.

### What didn't work

1. **The first draft of `TestRun_Timeout` used a bare `for {}` loop.** wazero's `wazevo` compiler emits native machine code with no periodic context check; the loop ran until the outer test deadline killed the whole process. Fix: switch to a loop that calls a WASI import (`fmt.Fprintf(os.Stderr, ...)`) so the runtime sees the deadline between invocations. But this still wasn't enough for the `wazevo` back-end, because even the WASI wrapper doesn't re-check context mid-call.
2. **Second draft used `time.Sleep`.** That routes through `poll_oneoff`, which internally calls wazero's `platform.Nanosleep` — itself a plain `time.Sleep` that ignores context cancellation. Test hung until the Go test framework's own timeout killed it (3 minutes).
3. **Third attempt added a watcher goroutine that called `runtime.CloseWithExitCode` on deadline.** Worked, but racing during `CompileModule` caused a "panic: assignment to entry in nil map" inside wazero's internal cache. Moved the watcher start to *after* `CompileModule` returns. Now timeout enforcement is reliable and compile is race-free.

### What I learned

1. Wazero v1.11 has three cancellation regimes with different preemption characteristics:
   - *Between host calls* — respected. If your wasm makes frequent WASI calls, context cancellation works naturally.
   - *During a WASI call* — not respected. WASI wrappers complete their call before returning.
   - *Inside pure wasm code* — not respected by the `wazevo` compiler. Only `runtime.Close` will trap the module.

   The documented escape hatch is closing the runtime from a watcher goroutine. That's what the final implementation does.
2. The difference between "denied stdout" and "no stdout" matters pedagogically. If the reader unchecks `stdout` and sees a blank behavior panel, they might conclude the module didn't try to write. Emitting a `{denied:true}` event makes the difference visible and teaches the real WASI mental model: capabilities are about *what the host does with the call*, not *whether the call happens*.
3. Wazero's `CompileModule` is not safe against concurrent runtime mutation. The nil-map panic in `addCompiledModuleToMemory` on concurrent `Close` is a reminder that wazero's runtime-level APIs assume single-writer semantics.

### What was tricky to build

1. **Timeout enforcement** — documented above. Two failed approaches before landing on the watcher-goroutine pattern.
2. **Event ordering** under reactor mode. `InstantiateModule` does both `_initialize` (implicit) and then returns. I emit `initialize_call` *before* `InstantiateModule` rather than wrapping it, because there's no wazero hook to observe the implicit call. The order matches what the reader reasonably expects: "the host tells the module to initialize, then invokes exports."
3. **The `sys.ExitError` type** — when a wasip1 module calls `os.Exit(N)`, wazero returns this specific error from `InstantiateModule`. The `finalize` helper unwraps it to populate `Result.ExitCode` rather than reporting it as a trap.

### What warrants a second pair of eyes

1. The `Exports` invocation loop (reactor path) iterates in-order with no concurrency. That matches the design, but reviewers should confirm that ordering this way doesn't foreclose a future "invoke with client-specified concurrency" option. If that ever lands, the event stream needs per-export-call IDs, not just names.
2. The watcher goroutine's `runtime.CloseWithExitCode(..., 137)` uses POSIX-ish code 137 (SIGKILL + 128) as a convention for "killed by host." Reviewers familiar with other WASI hosts should sanity-check that this doesn't collide with anything meaningful in wasip1.
3. The `eventCapturingWriter` uses a per-writer mutex and emits events inline from `Write`. For chatty stdout this could become a contention hotspot — not a concern at current scale, but flag it if we see runaway event volumes.

### What should be done in the future

1. Streaming events over a WebSocket (design-doc §8.5 / Phase 4) so the reader sees the timeline build up rather than waiting for run completion.
2. Persistent reactor instances behind the run service so the reactor chapter can truly demonstrate state surviving between separate button-presses on the frontend (Phase 6 / tasks.md Phase 6 step 3).
3. A preopen editor in the frontend (Phase 5). The backend already accepts `Preopens` in `POST /api/run`; the UI needs guest-path/host-path fields.
4. Swap the two primitive `for {}` / `time.Sleep` timeout samples in tests with `testing/synctest` once wazero supports interruptible sleeps (tracked upstream).

### Code review instructions

1. Read `internal/runwasm/run.go` top-to-bottom — ~230 lines, one public `Runner.Run` with all the branching.
2. Focus on the watcher goroutine around `CompileModule` — it's the deadline-enforcement mechanism.
3. Read `internal/runwasm/run_test.go`; all four tests really do `go build` + `wazero instantiate`. This is the contract: no mocks.
4. `go test -timeout 180s ./internal/runwasm/ -v` — should complete in < 4 seconds.
5. Reproduce end-to-end:
   ```bash
   make build-server && ./bin/textbook-server -addr :8080
   # open http://localhost:8080/ch/1-1 in a browser after pnpm build
   # or via curl:
   WASM_ID=$(curl -s -X POST localhost:8080/api/compile -H 'Content-Type: application/json' \
     -d '{"source":"package main\nimport \"fmt\"\nfunc main(){ fmt.Println(\"hi\") }\n"}' \
     | jq -r .wasmId)
   curl -s -X POST localhost:8080/api/run -H 'Content-Type: application/json' \
     -d "{\"wasmId\":\"$WASM_ID\",\"allowStdout\":true,\"allowClock\":true}" | jq .
   ```

### Technical details

Event taxonomy (final):

| kind | when emitted | payload |
| --- | --- | --- |
| `instantiate_start` | before `wazero.NewRuntime` returns | — |
| `instantiate_ok` | after `InstantiateModule` returns without error | — |
| `start_call` | command path, before `InstantiateModule` | — |
| `initialize_call` | reactor path, before `InstantiateModule` (which invokes `_initialize`) | — |
| `export_call` | reactor path, before each `ExportedFunction(name).Call` | `{name, params}` |
| `export_return` | reactor path, after each call returns successfully | `{name, result}` |
| `stdout` | every `Write` to module stdout (allowed or denied) | `{chunk}` or `{denied:true, bytes:N}` |
| `stderr` | same as stdout | same |
| `trap` | runtime returned an error that isn't a `sys.ExitError` | `{reason}` |
| `exit` | command returned, reactor exports finished, or `sys.ExitError` unwrapped | `{code}` |

Live run output (from end-to-end curl, 28084):

```json
{
  "events": [
    {"kind":"instantiate_start","offsetMs":0},
    {"kind":"start_call","offsetMs":735},
    {"kind":"stdout","offsetMs":740,"payload":{"chunk":"hello from real wasm\n"}},
    {"kind":"instantiate_ok","offsetMs":740},
    {"kind":"exit","offsetMs":740,"payload":{"code":0}}
  ],
  "stdout": "hello from real wasm\n",
  "stderr": "",
  "exitCode": 0
}
```

And the same compiled artifact re-run with stdout denied:

```json
{
  "events": [
    {"kind":"instantiate_start","offsetMs":0},
    {"kind":"start_call","offsetMs":737},
    {"kind":"stdout","offsetMs":741,"payload":{"bytes":21,"denied":true}},
    {"kind":"instantiate_ok","offsetMs":741},
    {"kind":"exit","offsetMs":741,"payload":{"code":0}}
  ],
  "stdout": "",
  "exitCode": 0
}
```

Same wasm, same Go source — observable behavior flips on a capability toggle.

## Step 9: Phase 3 — Module inspector + size attribution

Built the third pane: "compiled module structure." Two subsystems behind it — `wasminspect` for section/import/export/memory view, and `sizemap` for per-package byte attribution. Pivoted sizemap off `go tool nm` mid-flight after discovering the tool rejects Go-produced wasm as "unrecognized object file"; instead, parse the wasm `code` and `name` custom sections directly. Reader now sees at a glance that a trivial `fmt.Println("hi")` binary is 3.1× runtime by weight.

### Prompt Context

**User prompt (verbatim):** "continue" (see also Step 8)

**Assistant interpretation:** Execute Phase 3 — the inspector pane and size attribution — so the "runtime is always there" pedagogy is observable on every compile, not just asserted in prose.

**Inferred user intent:** Chapter 3.1 ("the runtime is always there") and Chapter 5.1 ("binary size") from the design-doc both depend on this panel. Without size attribution, the book's single most distinctive claim — the Go runtime's dominance over user code — is unverifiable.

**Commit (code):** `3066318` — ":sparkles: Phase 3: module inspector + size-by-package attribution"

### What I did

1. `internal/wasminspect/inspect.go` — parses the wasm binary's section table (LEB128 + section headers), then uses `wazero.CompiledModule` introspection for imports, exports, memories, and function signatures. Returns a `Module` with section sizes, imports grouped by namespace, exports with kind + signature, memory limits.
2. `internal/sizemap/sizemap.go` — initially tried `exec.Command("go", "tool", "nm", "-size", ...)`. Failed with `open out.wasm: unrecognized object file`. Rewrote to parse the wasm binary directly: walk the `code` section for per-function body sizes, walk the `name` custom section for function index → symbol name mapping, correlate and bucket by package.
3. `internal/wasminspect/inspect_test.go` — asserts section sizes sum to total, `_start` appears in exports, `wasi_snapshot_preview1` appears in import namespaces, memory is present.
4. `internal/sizemap/sizemap_test.go` — compiles `fmt.Println("hi")`, asserts `runtime ≥ 2× user` as the book's pedagogical claim.
5. `internal/server/api_inspect.go` — `GET /api/wasm/{id}/inspect` and `GET /api/wasm/{id}/sizemap`.
6. `web/src/pages/Chapter.tsx` — added a `<SectionsBar>` (horizontal colored strip with hover tooltips), an imports-by-namespace list, an exports list, and a `<SizemapPanel>` that shows the runtime-vs-user split bar plus a top-10 package bar list with byte sizes.
7. Measured on the hello binary: 2.48 MB total → 1.52 MB code section → 1.07 MB in `runtime` alone → user code 371 KB → runtime/user ratio 3.1×.

### Why

The book's thesis in Part 3 (and later in §5.1) is that Go Wasm binaries are dominated by runtime code. That claim needs to be observable per-compile, not footnoted. This phase makes the evidence live on every run.

### What worked

1. Using `wazero.CompiledModule.ImportedFunctions()` / `ExportedFunctions()` / `ImportedMemories()` / `ExportedMemories()` for introspection saves writing a validator from scratch. Signatures come out as typed `[]api.ValueType`.
2. The direct wasm binary parser (LEB128 + section header walk) is short — about 50 lines — and gives byte-accurate section sizes. Correlated with `wazero`'s type-accurate view, this is strictly better than either alone.
3. The pedagogical "runtime vs user" split: collapsing any package matching `runtime*`, `internal/*`, or `reflect` into the runtime bucket gives a clean two-color bar that matches the book's claim.
4. Post-mangling normalization (`internal_runtime_maps` → `internal/runtime/maps`): simple, applies only to recognized stdlib prefixes, and doesn't disturb user package names.

### What didn't work

1. **`go tool nm -size` on wasm.** First draft of `sizemap` shelled out to nm. Failed with `unrecognized object file` on a binary `go` had just produced. `go tool nm` reads Go's own archive formats (ELF, Mach-O, PE, plan9) and doesn't recognize plain wasm. Dropped that approach and parsed the wasm binary directly. The net effect is better — no external dependency, no process fork per attribution, and the data comes from the same file the reader inspects.
2. Tried to pull `//go:embed`-style size data from `go tool objdump -s ""`; similar rejection. Stopped chasing.

### What I learned

1. The wasm `name` custom section (subsection id=1) is the canonical function-index-to-symbol mapping for Go-produced binaries. The linker writes this by default; reading it doesn't require debug info or DWARF.
2. Function body sizes in the `code` section are the right unit for the "where is the binary spending bytes" pedagogical point. Metadata sections (types, imports, exports) are small; data section is medium; the rest is function bodies, which are what `nm` would have attributed anyway.
3. Go's wasm linker replaces some structural characters in symbol names — I hit `internal_runtime_maps` where I expected `internal/runtime/maps`. Not a general reversible encoding, so reversing is a heuristic restricted to known prefixes.
4. Runtime:user ratio on the simplest hello-world is ~3:1. Going higher (reactor with `//go:wasmexport`, stdlib imports) doesn't change the shape much because the runtime is a roughly-fixed cost and user code grows slowly.

### What was tricky to build

1. The LEB128 parser. Off by one between the size uvarint and the body. Settled on: each `Section{Offset, Size}` reports the range *including* the ID byte and the size uvarint, so `sum(section.Size) + 8 == len(wasm)`. The test `TestInspect_HelloHasExpectedShape` asserts exactly that identity.
2. Walking the import section to count imported functions (which offsets the function-index space for code-section attribution). Had to handle all four import kinds: func, table, memory, global — each with its own trailing encoding (type index for func, reftype+limits for table, limits for memory, valtype+mut for global).
3. Decision about scope: ship a full D3 treemap or a flat bar list. Chose the bar list. The pedagogical signal — "runtime dwarfs user code" — is carried by the runtime-vs-user split bar *plus* the top-10 list. A treemap is visually richer but adds a heavy dep for zero additional pedagogical clarity. Flagged as polish.

### What warrants a second pair of eyes

1. The runtime-vs-user classifier in `sizemap.isRuntimeLike`. Any `internal/*` or `runtime*` package counts as runtime; `reflect` too. If Go ever moves the `fmt` scaffolding under `internal/fmt`, user code numbers will appear to shrink. Probably fine; worth a test comment.
2. Import section parser's treatment of the multi-memory proposal (WASM 2.0, not yet used by Go). Only one memory is the current Go output, but reviewers should confirm the parser doesn't choke if the binary ever has multiple memories.
3. The attribution pipeline is per-request rather than cached. Sub-100 ms on this machine — fine for now. If chapter content drives many compiles, consider caching alongside the compile result.

### What should be done in the future

1. True D3/observable-plot treemap (tasks.md Phase 3 polish). The dependency is heavy but the visual is what the design-doc calls for in §5.3.
2. DWARF-aware inline function attribution for the `go build -gcflags="all=-l"` variant — useful in a later "what did the inliner do" chapter.
3. A "diff between two compiles" view: show what changed in the size map when the reader flips a flag like `-ldflags="-s -w"`. The current UI shows only the current state.
4. Wire the hex/ascii memory strip (`<MemoryStrip>` from §5.3) — deferred to Phase 5 because it's most useful under capability-denied runs.

### Code review instructions

1. `internal/wasminspect/inspect.go` — section parser is ~60 lines near the bottom. The wazero introspection section is the top half.
2. `internal/sizemap/sizemap.go` — start at `Attribute`, then read `parseWasm` → `parseImportSection` / `parseCodeSection` / `parseNameCustom` / `parseFunctionNameMap`. `packageOf` + `normalizePackage` handle the symbol → package mapping.
3. Tests: `go test -timeout 120s ./internal/wasminspect/ ./internal/sizemap/ -v`.
4. Live: `./bin/textbook-server -addr :8080`, then `curl -s -X POST localhost:8080/api/compile -d '{"source":"package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"hi\")}\n"}' | jq -r .wasmId`, then `curl -s localhost:8080/api/wasm/$ID/sizemap | jq .`.

### Technical details

Wasm binary layout parsed by `sizemap.parseWasm`:

```
magic: 00 61 73 6d
version: 01 00 00 00
section ID=2  (import)   -> populate importedFuncCount
section ID=10 (code)     -> append each function's bodySize uvarint
section ID=0  (custom)   -> if name == "name", read subsection id=1
                               (function-name map, idx -> name)
...other sections ignored for attribution...
```

Per-function attribution loop:

```go
for i, size := range funcBodySizes {
    fnIndex := importedFuncCount + i
    name    := funcNames[fnIndex]
    pkg     := packageOf(name)    // "runtime.mallocgc" -> "runtime"
    pkg      = normalizePackage(pkg) // "internal_runtime_maps" -> "internal/runtime/maps"
    byPkg[pkg].Bytes += size
    byPkg[pkg].Count++
}
```

Live measurement on the hello binary (2.48 MB):

```
total 2478181  code 1515179  attributed 1511241
user 371303  runtime 1139938  unnamed 740
runtime/user ratio = 3.1x
top 8:
   1071246  (1157)  runtime
     89771  (  39)  fmt
     68692  (  72)  reflect
     52620  (  28)  strconv
     35194  (  32)  internal/runtime/maps
     24081  (  81)  type_
     18735  (   8)  internal/bisect
     16487  (  26)  internal/poll
```

## Step 10: Phase 4 — Event streaming + WASI-call timeline

Ditched the WebSocket plan for chunked NDJSON, added a wazero `experimental.FunctionListenerFactory` so every `wasi_snapshot_preview1.*` call becomes a `wasi_call` event, and rebuilt the behavior pane around a live color-coded timeline. The pedagogical win is specific: a trivial `fmt.Println("hi")` command module makes ~25 WASI calls — clock probes, `random_get` for hash seeding, `args_get`/`environ_sizes_get`, the `fd_fdstat_get`/`fd_fdstat_set_flags` dance to set stdio nonblocking flags, `fd_prestat_get` probing for preopens, and only then the `fd_write`. Every one of those is now a stripe on the reader's timeline. The "runtime is always there" claim is observable at the call level, not just in byte-size attribution.

### Prompt Context

**User prompt (verbatim):** "continue" (see also Step 9)

**Assistant interpretation:** Execute Phase 4 — streaming + timeline — so events the runner already computes land in the UI as they happen, and WASI calls (which weren't observed at all in Phase 2) become part of the behavior view.

**Inferred user intent:** Chapter 3.1 ("the runtime is always there") needs the reader to feel the runtime's weight in execution, not just in binary size. Seeing 25 `wasi_call` stripes before the Go `fmt.Println` reaches its `fd_write` is the most concise way to make that land.

**Commit (code):** `<pending>` — ":sparkles: Phase 4: streaming events + wazero listener + live timeline"

### What I did

1. **Added `RunConfig.OnEvent`** — optional per-event callback. Keeps `Result.Events` populated for the non-streaming path. `emit` both appends and fans out synchronously.
2. **Wazero function listener.** `experimental.WithFunctionListenerFactory` returns a per-function listener; I filter by `def.ModuleName() == "wasi_snapshot_preview1"` and emit a `wasi_call{name, params[:4]}` event in the `Before` hook. Params are capped at 4 raw `uint64`s to keep payload sizes bounded.
3. **`POST /api/run/stream`** in `internal/server/api_run_stream.go`. Chunked NDJSON (`application/x-ndjson`), one JSON object per line, terminating `{kind: "done", stdout, stderr, exitCode, trapped}` frame. Uses a `writeMu` + `http.Flusher` so concurrent events don't tear and each frame flushes immediately.
4. **Two new runner tests.** `TestRun_WasiCallsObserved` asserts a `wasi_call{name:"fd_write"}` event fires for `fmt.Println`. `TestRun_StreamingOnEvent` asserts that the `OnEvent` callback sees the same count + kind sequence as `Result.Events`.
5. **Frontend rewrite of the behavior pane.** `fetch` + `ReadableStream` + `TextDecoder` consumes NDJSON line-by-line. `<Timeline>` component renders a horizontal bar of color-coded vertical stripes keyed to event kind (`wasi_call`=grey, `stdout`=blue, `stderr`=rose, `trap`=red, `exit`=green, export calls=purple, instantiate events=amber). Hover tooltips show `{offsetMs}ms · {kind} · {summary}`.
6. **Client-side coalescing.** Consecutive `wasi_call` events with the same name collapse to `name ×N` rows. Toggleable in the host bar. Keeps the event list readable without losing the ability to zoom in.

### Why

The research brief's §6.3 timeline ("Critical for reactors and goroutine behavior") requires event visibility and ordering. The Phase 2 batch-response path gave both but only post-hoc; the reader couldn't *see* the module working. Streaming + visible WASI calls converts the behavior pane from "log of what happened" to "instrument panel showing what is happening."

The pivot from WebSocket to NDJSON was cost/benefit: WS adds a dep and an upgrade handshake, but the channel is one-way server→client with no reconnection needs for a 1-second run. Chunked NDJSON is stdlib-only, parses cleanly with `fetch` + `ReadableStream`, and has the same latency profile.

### What worked

1. `experimental.WithFunctionListenerFactory` is straightforward: return a listener from the factory when the function's module matches, return `nil` otherwise. No need to wrap the runtime or modify the WASI imports.
2. `json.NewEncoder(w).Encode(v)` already appends `\n`, so it pairs with NDJSON naturally. Paired with `http.Flusher.Flush()` after each encode, events reach the browser within the same RTT they're emitted.
3. The `coalesce` function on the frontend isn't destructive — it collapses consecutive events with the same `wasi_call{name}` but leaves the raw event array in React state, so the toggle can flip between views without re-running.
4. `ReadableStream.getReader()` + `TextDecoder({stream:true})` + buffered split on `\n` is the three-line NDJSON parser every project eventually writes.

### What didn't work

Nothing hard-broke, but two things wasted a few minutes:

1. First draft of the runtime wiring used `runCtx` for `CompileModule` and `InstantiateModule` after installing the listener factory on `listenerCtx`. The listener fires through `api.Module` methods, which read their listener out of the call's context — so if `runCtx` was passed to `CompileModule`/`InstantiateModule` instead of `listenerCtx`, the listener would never see the calls. Fixed by replacing `runCtx` with `listenerCtx` throughout the code paths that enter wazero.
2. The `goroutine 34 [sleep]` hang from Phase 2's `time.Sleep` timeout test briefly reappeared during Phase 4 refactoring — I had copy-pasted the wrong timeout test over top of the fixed one. Re-applied the `fmt.Fprintf(os.Stderr, ...)` loop + watcher-close pattern and it went back to passing.

### What I learned

1. Go's wasip1 runtime init is chatty. A `fmt.Println("hi")` module walks `clock_time_get` several times (timer init), `random_get` (map hash seed), `args_sizes_get`+`args_get`, `environ_sizes_get`, then per-fd `fd_fdstat_get` + `fd_fdstat_set_flags` to put 0/1/2 into non-blocking mode, then `fd_prestat_get` for fd 3 (the preopen probe), and only *then* does the actual `fmt.Println` reach `fd_write`. That's the exact sequence the Ch. 3.1 prose claims in the design-doc and it's now demonstrable with a single click.
2. Wazero's function listener `params []uint64` are raw `uint64`s — it's up to the consumer to know each WASI call's signature and interpret them. For the timeline stripe and tooltip, the raw ints are fine (they're useful for the curious reader and harmless for the uncurious). A future enhancement could decode fd numbers and errno return values against a table.
3. The `prelude` / per-event / `done` / `error` NDJSON framing is flexible enough to extend with future event kinds (e.g. memory-growth, goroutine-schedule) without breaking the client parser.

### What was tricky to build

1. **Ensuring the listener factory context reaches every wazero entry point.** `CompileModule`, `InstantiateModule`, and every `ExportedFunction.Call` must be invoked with a context that carries the factory. Missing one means "observations silently drop at that boundary." Found-by-test when the initial `fd_write` event didn't fire because I passed `runCtx` (not `listenerCtx`) to `fn.Call` in the reactor path.
2. **Avoiding tearing on concurrent writes.** `OnEvent` can be called from the wazero listener goroutine (for WASI calls) *and* from the runtime goroutine (for stdout/stderr writes, since wazero calls them inline on the guest thread). Both wrote to the same `http.ResponseWriter` via `json.Encoder`. Fixed with a plain `sync.Mutex` around the encode+flush; the encoder+flusher pair is cheap enough that contention isn't a concern.
3. **Coalescing without hiding signal.** Consecutive `wasi_call{fd_write}` events with *different* `chunk` values (when the module writes two distinct strings back-to-back) should *not* coalesce. The current logic coalesces only when `name` matches; payload content and `params` are ignored, which is right for the Go-runtime-init burst but would be wrong if we ever added structured payload diffing. Left as a note.

### What warrants a second pair of eyes

1. The NDJSON response never sets `Transfer-Encoding: chunked` explicitly — Go's stdlib adds it automatically when you don't set `Content-Length` and call `Flush`. Confirm in a tcpdump before relying on this through proxies. (Setting `X-Accel-Buffering: no` should cover nginx-style proxies but hasn't been tested.)
2. The client uses `AbortController` to cancel in-flight streams when a new run starts. In the current single-run-button UI this can't race, but once we add auto-run on host-toggle change (Phase 5 plan), the abort-and-replace pattern must not strand a half-completed run on the server. Worth a session-id scheme.
3. The `wasiCallListener`'s `After` and `Abort` hooks are no-ops. For the Ch. 3.4 ("goroutines under host reentry") chapter we'll want `After` to emit a `wasi_return{duration, result}` event; queued for that phase.

### What should be done in the future

1. Add a `wasi_return` event (listener's `After` hook) for the Ch. 3.4 chapter. Durations will make the "goroutines freeze between host calls" observable on the timeline.
2. Server-side per-fd coalescing of `stdout` events so the timeline doesn't explode when a module writes byte-by-byte. Currently `eventCapturingWriter` emits one event per `Write`, which is usually fine (`fmt.Println` buffers) but could hurt with `os.Stdout.Write([]byte{b})` loops.
3. Decode WASI call args server-side (fd number, errno, named flags) into a richer payload, rendered as a human-readable summary in the tooltip.
4. A `/api/run/ws` WebSocket variant if we ever need bidirectional control (e.g. interactive stdin for a REPL-style module).

### Code review instructions

1. `internal/runwasm/run.go` — new `OnEvent` field on `RunConfig`, new `EventWasiCall` kind, `experimental.WithFunctionListenerFactory` wiring, and the `wasiCallListener` at the bottom.
2. `internal/server/api_run_stream.go` — ~100 lines; `POST /api/run/stream` handler. Start at the `writeFrame` helper.
3. `web/src/pages/Chapter.tsx` — `doRun` now uses `getReader()` + `TextDecoder` to parse NDJSON; new `<Timeline>` component and `coalesce()` helper at the bottom.
4. Reproduce:
   ```bash
   go test -timeout 180s -run "TestRun_(WasiCallsObserved|StreamingOnEvent)" ./internal/runwasm/ -v
   make build-server && ./bin/textbook-server -addr :8080
   WASM_ID=$(curl -s -X POST localhost:8080/api/compile \
     -H 'Content-Type: application/json' \
     -d '{"source":"package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"hi\")}\n"}' | jq -r .wasmId)
   curl -s --no-buffer -N -X POST localhost:8080/api/run/stream \
     -H 'Content-Type: application/json' \
     -d "{\"wasmId\":\"$WASM_ID\",\"allowStdout\":true,\"allowClock\":true}"
   ```

### Technical details

Stream framing (live capture from `curl --no-buffer -N`):

```ndjson
{"kind":"prelude","wasmId":"..."}
{"kind":"instantiate_start","offsetMs":0}
{"kind":"start_call","offsetMs":970}
{"kind":"wasi_call","offsetMs":972,"payload":{"name":"clock_time_get", ...}}
... (≈20 more wasi_call frames: random_get, args_sizes_get, fd_fdstat_get, ...)
{"kind":"wasi_call","offsetMs":977,"payload":{"name":"fd_write", ...}}
{"kind":"stdout","offsetMs":977,"payload":{"chunk":"streamed hi\n"}}
{"kind":"wasi_call","offsetMs":977,"payload":{"name":"proc_exit", ...}}
{"kind":"instantiate_ok","offsetMs":977}
{"kind":"exit","offsetMs":977,"payload":{"code":0}}
{"kind":"done","exitCode":0,"stdout":"streamed hi\n","stderr":"","trapped":""}
```

Event kinds → timeline stripe colors:

| kind | color |
| --- | --- |
| `instantiate_*`, `start_call`, `initialize_call` | amber |
| `export_call`, `export_return` | purple |
| `wasi_call` | neutral-300 |
| `stdout` | blue |
| `stderr` | rose |
| `trap` | red |
| `exit` | green |

## Step 11: Phase 5 — Capability toggles + preopen editor

Built the preopen editor into the Chapter page and wired the backend to mount inline file contents via an `fstest.MapFS`. The Ch. 2.1 pedagogical claim — "ambient authority doesn't exist in a sandbox; the host has to grant it" — is now demonstrable in two clicks: the same compiled `os.ReadFile("/data/hello.txt")` returns `Bad file number` with no preopen, and the file's contents once the reader adds `{guest:"/data", files:{"hello.txt":"world from preopen"}}` to the host config.

### Prompt Context

**User prompt (verbatim):** "continue" (see also Step 10)

**Assistant interpretation:** Execute Phase 5 — give the reader first-class control over the capabilities granted to each run, not just the on/off of stdout.

**Inferred user intent:** Part 2 of the book is about capabilities, and the centerpiece demo is "grant a preopen and watch the module's behavior flip." Without a live preopen editor, that claim is a static tutorial rather than an instrument.

**Commit (code):** `<pending>` — ":sparkles: Phase 5: preopen editor + fs.FS inline mounts"

### What I did

1. **Extended `runwasm.Preopen`** with `Files map[string]string` and JSON tags so clients can POST `{guest, files, readOnly}` directly.
2. **Backend**: when `Files` is non-empty, build an `fstest.MapFS` from the map and mount it at the guest path via `wazero.FSConfig.WithFSMount`. Host-path mounts (`WithDirMount`/`WithReadOnlyDirMount`) are kept for future writable-scratch chapters but not used yet.
3. **Integration test** `TestRun_Preopen_FilesRead` with two subtests: "without preopen" asserts `READ FAILED` in stdout; "with /data preopen" asserts `READ OK: world`. Same compiled `.wasm` in both cases; only `RunConfig.Preopens` differs.
4. **Frontend**: `HostConfig` grew `preopens`, `args`, `env` fields. `<PreopensEditor>` adds/removes preopen entries (guest path, read-only checkbox, nested file list with name + inline contents textarea). Sends the full shape to `/api/run/stream`.
5. **End-to-end smoke test** through the real server: capability flip observably changes the streamed `{kind:"stdout"}` chunk and the final `{kind:"done",stdout:...}` frame.

### Why

Phase 5's headline claim is the book's foundational one — "a WASI module only has what the host gives it." That needs to be demonstrable, not narrated. Any time the reader can flip a capability and see different bytes, the capability model is taught.

### What worked

1. **Pivoting from host scratch dirs to `fstest.MapFS`.** Earlier plan was a per-session scratch directory under `/tmp`, with an LRU manager and cleanup lifecycle. `fstest.MapFS` + `WithFSMount` side-steps the entire session-lifetime problem: each run builds its own `MapFS` in memory, wazero reads through `fs.FS`, no host-disk state, no cleanup. Read-only is a good match for the capability-grant story we're teaching; writable preopens are a later concern.
2. **Keeping the `Preopen` struct's existing `Host` field.** Future chapters that need writable preopens or real host paths (e.g. "mount a tmpfs") can use `Host` without reshuffling the JSON shape.
3. **wazero's error surface**: the guest sees `open /data/hello.txt: Bad file number` (WASI errno EBADF) when the preopen isn't there. Recognizable Unix-ish error, which matches the book's "WASI is not Linux syscalls in a different syntax" chapter intent — close enough to look familiar, different enough to teach the lesson.

### What didn't work

1. First smoke-test script embedded multi-line Go source via `-d "..."` with backslash escaping; the JSON got mangled and the compile returned no wasmId. Switched to `--data-binary @file.json` with a hand-authored JSON body. Not a code issue, just a shell issue.

### What I learned

1. `fs.FS` is the right abstraction for "inline content the module can read." A small `fstest.MapFS{"hello.txt": &fstest.MapFile{Data: ...}}` is exactly one line. `wazero.FSConfig.WithFSMount(fsys, guest)` handles the rest.
2. wazero treats the guest path as a pre-opened directory (`fd_prestat_get` finds it during runtime init — visible on the timeline). The module then opens files under it via relative paths. No special routing required on the host side.
3. `fstest.MapFS` preserves the read-only property of `fs.FS` naturally — guest writes to the preopen fail with a WASI error code. Good default for Phase 5; if we later want writable inline preopens, we'd need a custom `fs.FS` + `experimental.WithSysFSMount`.

### What was tricky to build

1. Deciding what the JSON shape of a preopen should be. Considered `{guest, contents: {name: string}}` vs. `{guest, files: [{path, contents}]}` vs. `{guest, files: {path: contents}}`. Picked the map form because it's the natural shape of `fstest.MapFS` and round-trips cleanly through JSON.
2. The frontend `<PreopenFiles>` component had to handle rename-in-place for file names. Done with an `oldName/nextName` pair in the update helper — if they differ, delete the old key before setting the new one. Otherwise editing the filename loses the content on every keystroke.
3. Resisted the temptation to add a `<CapabilityMap>` diagram right now. The existing toggle row + preopen list makes the capability set obvious; adding an SVG diagram would be visual sugar without new information. Left as a polish follow-up.

### What warrants a second pair of eyes

1. The `Preopen.Files` map — guest paths are interpreted by `fstest.MapFS` as paths under the mount root. If a reader writes `files: {"/etc/passwd": "..."}` expecting absolute-path semantics, they'd be confused. Tooltip in the editor explains but a pattern validator could be clearer.
2. The Chapter page's `host` state now has ~8 fields. We may want to promote this to a small Zustand store when we add URL persistence (design-doc §8.10, Phase 9).
3. The runner still ignores `RunConfig.Env` entirely in the command path's `WithEnv` loop? Check: yes, the existing loop iterates `cfg.Env` and calls `WithEnv(k, v)`. Good. But the frontend currently sends an empty `env: {}` — once we add an env editor, make sure it stops being an empty map when empty.

### What should be done in the future

1. `<CapabilityMap>`: a boxed module with lines to `fs`, `clock`, `random`, `stdout`. Lines appear only when granted. Pure CSS-SVG, zero deps.
2. Args/env editor UI (backend already accepts both).
3. Content registry bootstrap: author `internal/content/2-1-ambient-authority/` with `starter.go`, `host.json`, `invariants.json`. This is Phase 8 work but the capability-denial demo is the right first chapter to convert.
4. Writable inline preopens via a custom `fs.FS` implementation, so the reader can see guest writes land back in the UI.

### Code review instructions

1. `internal/runwasm/run.go` — new imports (`testing/fstest`), extended `Preopen` struct, branch in the preopen loop to pick MapFS vs. DirMount.
2. `internal/runwasm/run_test.go` — `TestRun_Preopen_FilesRead` with two subtests covering the pedagogical contrast.
3. `web/src/pages/Chapter.tsx` — extended `HostConfig`, `<PreopensEditor>` + `<PreopenFiles>` components at the bottom, and the body of the `/api/run/stream` POST now sends `preopens`/`args`/`env`.
4. Reproduce:
   ```bash
   go test -timeout 60s -run TestRun_Preopen_FilesRead ./internal/runwasm/ -v
   make build-server && ./bin/textbook-server -addr :8080
   # curl snippet: see technical details below
   ```

### Technical details

The capability-grant demo via `curl` (works against the running server):

```bash
cat > /tmp/src.json <<'JSON'
{"source":"package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc main() {\n\tdata, err := os.ReadFile(\"/data/hello.txt\")\n\tif err != nil {\n\t\tfmt.Printf(\"READ FAILED: %v\\n\", err)\n\t\treturn\n\t}\n\tfmt.Printf(\"READ OK: %s\", data)\n}\n","target":"wasip1"}
JSON
ID=$(curl -s -X POST localhost:8080/api/compile -H 'Content-Type: application/json' --data-binary @/tmp/src.json | jq -r .wasmId)

# Denied:
curl -s --no-buffer -N -X POST localhost:8080/api/run/stream \
  -H 'Content-Type: application/json' \
  -d "{\"wasmId\":\"$ID\",\"allowStdout\":true,\"allowClock\":true}" \
  | jq -c 'select(.kind=="stdout") | .payload.chunk'
# -> "READ FAILED: open /data/hello.txt: Bad file number\n"

# Granted:
curl -s --no-buffer -N -X POST localhost:8080/api/run/stream \
  -H 'Content-Type: application/json' \
  -d "{\"wasmId\":\"$ID\",\"allowStdout\":true,\"allowClock\":true,\"preopens\":[{\"guest\":\"/data\",\"files\":{\"hello.txt\":\"world from preopen\n\"}}]}" \
  | jq -c 'select(.kind=="stdout") | .payload.chunk'
# -> "READ OK: world from preopen"
```

## Step 12: Phase 6 — Persistent reactor instances

The book's centerpiece example — a WASI reactor whose state survives across host calls — is now demonstrable end-to-end. Four *independent* HTTP requests to `POST /api/instance/{id}/invoke` with `{name:"inc"}`, `{name:"inc"}`, `{name:"inc"}`, `{name:"get"}` return `[1]`, `[2]`, `[3]`, `[3]`. Same wazero module, same memory, reused across requests. Switching BuildMode back to command tears the instance down and the counter is gone.

### Prompt Context

**User prompt (verbatim):** "continue" (see also Step 11)

**Assistant interpretation:** Execute Phase 6 — make reactor instances persistent so the reader can literally press "inc" three times on separate button clicks and see state persist.

**Inferred user intent:** Ch. 4.2 of the design-doc is the single most distinctive pedagogical moment in the book. The Phase 2 reactor path ran and died within one HTTP call, which is semantically a "runtime with a counter that happens to survive one run" — not the point of a reactor at all. Phase 6 closes the gap.

**Commit (code):** `<pending>` — ":sparkles: Phase 6: persistent reactor instances with session registry"

### What I did

1. **`runwasm.Instance`** — long-lived reactor module. `NewInstance(ctx, wasm, cfg)` instantiates, calls `_initialize` explicitly (because `WithStartFunctions()` suppresses both `_start` and `_initialize`), and returns the init-time event slice plus an `*Instance`. `Invoke(ctx, name, params, onEvent)` calls one export with a mutex-serialized lock, captures per-invocation stdout/stderr via `TakeBuffered()` + reset, and emits `export_call`/`export_return` or `trap`/`exit`. `Close()` tears down the module and runtime.
2. **`eventCapturingWriter.TakeBuffered`** — reads and resets the capture buffer so each Invoke's stdout/stderr is the delta for that call, not cumulative.
3. **`internal/instances.Registry`** — ~130 lines. `Put` generates a hex id, caps at `MaxN` by LRU on the oldest idle entry, and stores. `Get` touches `lastUsed`. `Delete` closes + removes. A background reaper runs every minute evicting entries idle longer than `MaxIdle` (default 10m).
4. **HTTP handlers**: `POST /api/instance` (body: `{wasmId, host…}` → `{instanceId, exports, events}`), `POST /api/instance/{id}/invoke` (body: `{name, params?}` → `InvokeResult`), `DELETE /api/instance/{id}`.
5. **Frontend `<ReactorPanel>`**: shown in place of the command-mode timeline when `buildMode === "reactor"`. Renders one button per non-lifecycle export, an invocation log, and a "tear down instance" control. Instance is created lazily on first invoke; auto-torn-down on compile change or BuildMode flip.
6. **Integration tests** `TestInstance_ReactorStatePersistsAcrossInvokes` (counter returns 1/2/3/3 across four invokes) and `TestInstance_ExportedFunctions_FiltersLifecycleEntries` (exports list hides `_initialize`/`_start`).

### Why

Ch. 4.2 is the lesson the whole book orbits around: "a reactor is not a process; it's a library the host keeps around and calls into." In Phase 2, the reactor module was torn down after a single `Run` call — the counter incremented within one HTTP request but the next request got a fresh instance. That works as a test fixture; it doesn't teach the lesson. Phase 6 makes state-across-requests real.

### What worked

1. Splitting the concern. `Instance` is the wazero side; `Registry` is the HTTP-layer lifetime side. They don't need to know about each other beyond `*runwasm.Instance`. Tests at both layers pass independently.
2. The LRU + idle-TTL approach is the minimal correct scheme: cap the number of live runtimes (each holds native compiled code, a small but real memory cost) and prune those nobody's touched in a while.
3. Lazy instance creation in the frontend. Readers flipping code in reactor mode don't pay for a new instance until they click a button, so iteration stays cheap.
4. `module.ExportedFunctionDefinitions()` gave a clean list of user-defined exports to render as buttons, easy to filter against the lifecycle names.

### What didn't work

1. **First try: counter traps with `runtime.notInitialized`.** After `WithStartFunctions()` (no args) suppresses the auto-call, wazero's documented behavior is that `InstantiateModule` doesn't invoke either `_start` or `_initialize`. The Go runtime inside a reactor-built wasm really needs `_initialize` to run before any exported function is safe to call — otherwise `runtime.mallocgc` trips on uninitialized state. Fix: after the instantiate call, find and manually invoke `_initialize` if present. One five-line block; test went green.
2. **Almost designed per-call concurrency.** Briefly considered letting multiple `Invoke`s run in parallel on the same `Instance`. Reverted — wazero's `api.Module` is safe for sequential calls but nothing promises concurrent-call safety on the Go module's memory, and sequential semantics match "the host drives execution" which is the pedagogical claim we want to preserve. `invokeMu` enforces.

### What I learned

1. The `_initialize` discipline under Go's c-shared reactor build: Go emits the init sequence inside a function it expects the host to call before any `//go:wasmexport` entry point runs. Miss it and user code traps on the first allocation (`runtime.notInitialized` / `runtime.abort`).
2. Wazero v1.11 keeps a compiled module associated with the runtime, not the `api.Module`. Each `Instance` gets its own `wazero.Runtime` so closing one doesn't disturb another. A future optimization could pool runtimes, but the per-instance overhead is small (~MB) and the simplicity of "one runtime per instance" is worth it.
3. `TakeBuffered` (read + reset) is subtle in a concurrent setting. My implementation holds the writer's mutex while snapshotting the buffer to a string and calling `Reset` — OK because no other goroutine writes to the buffer once this `Invoke`'s wazero call returns. In a truly concurrent-writes scenario (multiple guest threads all invoking `fd_write`), we'd need a different design, but Go's wasip1 is single-threaded anyway.

### What was tricky to build

1. **Wiring capture writers through Instance.** The writers are bound at `NewInstance` time (they live on the `ModuleConfig`); we can't swap them per-invoke. Solution: keep per-writer buffers, call `TakeBuffered()` at the end of each `Invoke`, and scope the returned `Stdout`/`Stderr` to that call. Cumulative view is still available via the original `.Buffered()`.
2. **Frontend instance lifecycle.** The hooks had to correctly fire a tear-down when `compileResult.wasmId` changed *or* `buildMode` flipped, and correctly re-create on the next invoke click. The initial draft forgot the `buildMode` dep in the effect array, which left orphan instances on the server after switching from reactor to command.
3. **Deciding when to create the instance.** Eager creation on mode-flip makes pedagogic sense ("here's a reactor, ready to call") but costs a full `InstantiateModule` per compile iteration. Lazy creation on first invoke is cheaper and matches reader intent. Chose lazy.

### What warrants a second pair of eyes

1. The `Registry.reap` fires every minute. For production-like usage this is fine; for teaching environments where instances might sit idle for an hour on a reader's screen, the `MaxIdle` default (10 minutes) means the "inc" button can silently start returning 404 when the reader comes back from coffee. Consider a longer default, or auto-re-create on 404 from the frontend.
2. `Instance.Invoke` captures stdout/stderr via `TakeBuffered()` after the call. If an export spawns a goroutine that writes to stdout *after* the call returns, those bytes would leak into the *next* invoke's capture. wasip1 Go is effectively single-threaded at the WASI-call boundary so this shouldn't happen, but worth a test if we ever move the runner to a setup where async work persists.
3. The reactor tests don't exercise the HTTP path end-to-end; I smoke-tested with `curl`. Consider promoting the curl script into an `httptest`-based Go test in `internal/server/*_test.go`.

### What should be done in the future

1. **Parameter UX.** `<ReactorPanel>` renders each export as `name()` but doesn't expose parameter inputs yet. Ch. 4.2's `inc`/`get` are nullary; the calculator/case-study chapters will need number fields + proper i32/i64 → param encoding.
2. **Streaming the invoke events.** The invoke endpoint is synchronous. When exports get slow (content chapters with long loops) we'll want to reuse Phase 4's NDJSON machinery.
3. **Test promotion.** Convert the curl end-to-end into an `httptest`-based regression test so the handler wiring is covered.
4. **Content.** Ch. 4.1/4.2/4.3 starters and invariants. Now that the runtime supports them, the book can be authored.

### Code review instructions

1. `internal/runwasm/instance.go` — ~250 lines; the Phase 6 delta lives almost entirely here.
2. `internal/instances/registry.go` — session manager. Reaper + LRU are straightforward.
3. `internal/server/api_instance.go` — thin HTTP wrappers.
4. `web/src/pages/Chapter.tsx` — `instance`/`invokeLog` state, `teardownInstance`/`ensureInstance`/`doInvoke` hooks, and `<ReactorPanel>` component at the bottom.
5. Reproduce:
   ```bash
   go test -timeout 180s -run TestInstance ./internal/runwasm/ -v
   make build-server && ./bin/textbook-server -addr :8080
   # curl: see technical details below
   ```

### Technical details

End-to-end `curl` transcript (live on :28090):

```
wasmId=26980892e611af62b72ce676291dd5b8
=== create instance ===
exports=['get', 'inc']
instanceId=ef9e949bb5bfcdff2222cb32
=== 4 separate invokes (each is a distinct HTTP request) ===
inc -> [1]
inc -> [2]
inc -> [3]
get -> [3]
=== cleanup ===
delete status: 204
```

The reactor's state — `var count int32` — persisted across the four independent POSTs because the `wazero.Module` stayed alive in `internal/instances.Registry` between requests. Destroying the instance (or recompiling / switching to command mode) resets the counter.

## Step 13: Phase 7 — GOOS=js in the browser

Wired the frontend to actually instantiate GOOS=js wasm in the browser tab, not on the server. When the reader flips the target selector, the module's imports and exports change measurably and visibly — and the execution path changes too: the wasip1 flow streams events from backend wazero, and the js flow runs in the user's own browser via the Go-bundled `wasm_exec.js` shim. Same Go source, two hosts, two radically different module shapes.

### Prompt Context

**User prompt (verbatim):** "continue" (see also Step 12)

**Assistant interpretation:** Execute Phase 7 — prove that "the host is the thing that matters" is a real claim by compiling the same source for two different hosts and running it in both places.

**Inferred user intent:** Ch. 3.2 of the design-doc is the chapter that teaches the single biggest mental-model switch for readers coming from either web-Wasm or server-Wasm alone. Readers who only know one target will generalize from it wrongly. Phase 7 makes the two hosts sit next to each other.

**Commit (code):** `<pending>` — ":sparkles: Phase 7: GOOS=js target runs in the browser via wasm_exec.js"

### What I did

1. **Verified the compile+inspect contract for `GOOS=js`.** Added `TestInspect_JSTarget_HasGojsImports` to `internal/wasminspect/inspect_test.go` asserting that the js-target binary has `gojs` imports, no `wasi_snapshot_preview1` imports, and a `run` export (the wasm_exec.js entrypoint).
2. **`web/src/browserRun.ts`.** New file with `browserRunWasm(wasmId, onEvent)`: loads `/assets/wasm_exec.js` via a single-shot `<script>` tag (cached by a module-level Promise), fetches the wasm bytes, instantiates with `new Go()` + `WebAssembly.instantiate`, monkey-patches `console.log`/`console.error` for the run's duration to capture stdio, emits `instantiate_start`/`instantiate_ok`/`start_call`/`stdout`/`stderr`/`exit`/`trap` events in the same shape the backend NDJSON stream produces, and returns a `done` frame.
3. **`web/src/pages/Chapter.tsx`.** `doRun` now branches on `compileResult.target`: js → `browserRunWasm`, wasip1 → existing `/api/run/stream` fetch. The `<Timeline>` and events list are target-agnostic and render both without change.
4. **Small DOM sink on the Chapter page** (`<span id="textbook-dom">`) so js/wasm code can demonstrate `syscall/js` interop without needing reader-authored DOM nodes.
5. **Auto-correct invalid combinations**: target=js + buildMode=reactor gets nudged back to command, because Go's `-buildmode=c-shared` is wasip1-only.
6. **Live verification** via curl + inspect:
   - wasip1 `fmt.Println("hello")`: imports `wasi_snapshot_preview1` × 16, exports `_start` + `memory`, 2,478,199 bytes.
   - js `fmt.Println("hello")`: imports `gojs` × 20, exports `run`/`mem`/`resume`/`getsp`, 2,506,971 bytes.

### Why

Ch. 3.2 ("same code, different host") is only teachable when the reader can actually run the same source in both places. A text description "imports would be different" is a tutorial; flipping a radio button and watching the imports list and the exports list change is an experiment. Phase 7 is that flip.

### What worked

1. Loading `wasm_exec.js` via a one-shot `<script>` tag + module-level Promise cache is the right tradeoff. `wasm_exec.js` is not an ES module — it installs `globalThis.Go` — so `import()` would fail. A `<script>` load is cheap and happens at most once per page session.
2. Reusing the backend's event-shape for browser-side events means one `<Timeline>` component works for both hosts. The reader sees the same kind of visualization regardless of where execution is happening.
3. `compileResult.target` lives in the object the `/api/compile` handler already returns. I didn't need to plumb a new "where does this run" concept — the compile result already says what host it targets, and the runner branches naturally.

### What didn't work

1. **The `_js_test.go` trap.** First attempt put the GOOS=js test in its own file, `inspect_js_test.go`. Go's build constraints treat filename suffixes as implicit GOOS/GOARCH markers — `_js_test.go` compiles only when `GOOS=js`, which is *never* for a test of our server code. The test silently disappeared from `go test` output; `go test -list` showed only the unrelated test. Moved the function body into the main `inspect_test.go`; both tests now run. Lesson: avoid `_js`/`_linux`/`_windows`/`_wasm`/`_amd64`/`_arm64` suffixes on non-GOOS-specific files.

### What I learned

1. Go 1.25's `GOOS=js GOARCH=wasm` module uses the `gojs` import namespace, *not* `go` (which older Go versions used). Go 1.21's switch to `gojs` is documented but easy to get wrong from memory. The test anchors on the real value.
2. The `run` export is how `wasm_exec.js` enters the module (think of it as the js equivalent of `_start`). `mem`/`resume`/`getsp` are supporting exports the shim uses for scheduling.
3. Browser-side `WebAssembly.instantiate` accepts an `ArrayBuffer` directly; no need for `instantiateStreaming` (which requires a `Response` and a correctly-MIME'd server). Simpler and more portable.
4. Monkey-patching `console.log` during a run is the idiomatic way to capture Go's `fmt.Println` output under the js target — `wasm_exec.js` pipes writes through `globalThis.fs.writeSync` which eventually reaches `console.log`.

### What was tricky to build

1. **Matching event shapes across radically different runtimes.** The wazero backend emits `wasi_call` events; the browser host can't because there's no analog — `syscall/js` calls go through a different (and private) path. I elected not to emulate `wasi_call` events under js; the Timeline naturally renders fewer stripes for a js run, which itself is pedagogically correct: "under js there are no WASI calls because there is no WASI host."
2. **Knowing where the capture writers sit.** `wasm_exec.js` provides its own `fs` shim that routes guest writes to `console.log`. To capture them I patched `console.log` at run start and restored on completion. A more robust option would be to swap `globalThis.fs.writeSync` directly; left for polish.
3. **Keeping the existing timeline/component tree unchanged.** Both paths emit the same event shapes (`{kind, offsetMs, payload}`); the Chapter page stores them in the same `events` state; `<Timeline>` doesn't need to know which host produced them. A cleanup follow-up would be to annotate each event with `source: "wazero" | "browser"` for debugging, but isn't needed for the exit criterion.

### What warrants a second pair of eyes

1. The monkey-patch of `console.log`. If another tab/window or React component writes to `console.log` during the wasm run, it will be captured as module stdout. In practice nothing else writes during the ~1s of a typical `fmt.Println` module, but reviewers should flag if we ever see spurious stdout chunks from unrelated code.
2. The auto-nudge from reactor→command when switching to js target. An alternate design is to show an inline "reactor is wasip1-only" note and leave the reader's selection alone. The current "silently fix" is less informative; consider switching.
3. `wasm_exec.js` is loaded from the server (`$(go env GOROOT)/lib/wasm/wasm_exec.js`). If the server's Go toolchain ever diverges from the one that compiled the wasm (e.g. caching a wasm blob that was built by an older Go, then upgrading the server's Go), the ABI between the module and the shim can mismatch. Current code always uses the system toolchain for both, so in practice fine, but worth a note.

### What should be done in the future

1. Annotate `js_import` events when wasm_exec.js's shim receives a `syscall/js.valueCall` — would give the js timeline a `wasi_call`-equivalent.
2. Let readers toggle between the two targets with a single switch on the Chapter page (currently they can, but there's no "compare side-by-side" view). A split pane showing both imports/exports at once would be the definitive §3.2 experience.
3. Phase 8 content for Ch. 3.2 and Ch. 6.5 (browser UI calling wasm) — both chapters have their infra now.
4. If the `go.run(instance)` promise is still pending after the reader navigates away, orphan runtime. Consider a `finally { go.exit(0) }` or AbortController equivalent.

### Code review instructions

1. `web/src/browserRun.ts` — ~110 lines, single function.
2. `web/src/pages/Chapter.tsx` — `doRun` branching on `compileResult.target === "js"`; DOM sink `<span id="textbook-dom">`; the `useEffect` that un-selects reactor when target flips to js.
3. `internal/wasminspect/inspect_test.go` — `TestInspect_JSTarget_HasGojsImports` is the regression anchor.
4. Reproduce without a browser:
   ```bash
   go test -timeout 120s -count=1 ./internal/wasminspect/ -v
   make build-server && ./bin/textbook-server -addr :8080
   # compare the two targets via the inspect endpoint (see technical details)
   ```

### Technical details

Side-by-side inspection (same `fmt.Println("hello")` source):

```
=== GOOS=js ===
importNamespaces: {'gojs': 20}
exports: ['getsp', 'mem', 'resume', 'run']
totalBytes: 2,506,971

=== GOOS=wasip1 ===
importNamespaces: {'wasi_snapshot_preview1': 16}
exports: ['_start', 'memory']
totalBytes: 2,478,199
```

Two hosts, two lifecycle protocols (`run(instance)` vs. auto-`_start`), two completely different import surfaces. No simulation — both are real Go 1.25.5 `go build` outputs inspected by parsing the wasm binary directly.

## Step 14: Phase 8 — Content registry + first chapters

Shipped the content registry and authored the three centerpiece chapters (1.1 smallest module, 2.1 ambient authority, 4.2 persistent reactor). Every chapter carries an `invariants.json` that gets exercised in CI — if the Go toolchain regresses on `//go:wasmexport` or changes the reactor's symbol layout, the specific chapter that no longer teaches truth will fail a real compile+run assertion, by name.

### Prompt Context

**User prompt (verbatim):** "continue" (see also Step 13)

**Assistant interpretation:** Execute Phase 8 — turn the Phase 0–7 infrastructure into an authored book. Build the content registry, author the three chapters that exercise the major primitives (command, capability, reactor), and lock their pedagogical claims to tested invariants.

**Inferred user intent:** Every phase so far added a runtime capability; Phase 8 is the first phase that makes the book *be a book* rather than a playground. And the invariants-as-tests mechanism is how the book stays true over time.

**Commit (code):** `<pending>` — ":sparkles: Phase 8: content registry + first three centerpiece chapters"

### What I did

1. **`internal/content` package.** `embed.FS` holds `chapters/*/` (meta.json, intro.md, starter.go, host.json, invariants.json). `Load` reads and sorts by (Part, Order). `BuildIndex` returns a compact frontend view. `BySlug` for per-chapter lookup.
2. **`internal/content/content_test.go`.** `TestChapters_InvariantsHold` walks every chapter: real `go build` via the compile service, inspect for expected exports/imports/size, and either a command run (stdout/exit assertions) or a reactor session (expected exports + invoke-return sequence). The test compiles and runs every authored chapter on every test invocation.
3. **Three authored chapters:**
   - `1-1-smallest-module` — `fmt.Println("hello from wasm")`. Invariants: `_start`+`memory` exports, `wasi_snapshot_preview1` imports, 1–4 MB, stdout contains "hello from wasm", exit 0.
   - `2-1-ambient-authority` — `os.ReadFile("/data/hello.txt")`. Invariants: stdout contains `READ FAILED`, stdout absent of `READ OK` (because the chapter's default host has no preopens; the reader unlocks success by adding one).
   - `4-2-persistent-reactor` — `//go:wasmexport inc`/`get`. Invariants: reactor exports `inc`+`get`; four independent invokes return `[1]`, `[2]`, `[3]`, `[3]`.
4. **Server**: `GET /api/chapters` (index), `GET /api/chapters/{slug}` (bundle with intro markdown + starter + host defaults).
5. **Frontend**: `<TableOfContents>` lists chapters from the API, grouped by Part. `<Chapter>` loads from `/api/chapters/{slug}` on mount and resets source/target/buildMode/host to the chapter's defaults; unknown slugs fall back to the free playground. Chapter header now shows the chapter title + summary + a collapsible intro markdown block.

### Why

Phases 0–7 proved "this system can teach every pedagogical primitive the book needs." Phase 8 is where "can" starts becoming "does." The three chapters aren't an exhaustive book but they are the three that exercise the three primitive categories — command + capability + reactor — and lock them to invariants so the book doesn't silently rot.

### What worked

1. **Invariants-as-tests.** A chapter's `invariants.json` is read once by `Load`, passed straight to the test without duplication, and asserted against a real compile+run. A future toolchain that drops `fmt.Println("hi")` size below 1 MB will fail `1-1-smallest-module/minBytes` with a named, actionable failure — not a silent prose rot.
2. **`embed.FS` of chapter dirs.** `//go:embed chapters` bundles everything into the `textbook-server` binary. No external assets at runtime; same deploy story as Phase 0.
3. **Reusing the `HostDefaults`/`Invariants` JSON shape directly from the frontend's `HostConfig`.** Chapter authoring feels like filling in a form; `host.json` round-trips through the same `POST /api/run/stream` shape the reader's edits would send.
4. **Chapter 2.1's invariants capture the pedagogy in the negative.** `runExpectStdoutAbsent: "READ OK"` ensures the denied state is what the chapter starts in — if a future change lets the read succeed by default, the invariant fires and the chapter author has to decide whether to update the lesson.

### What didn't work

Nothing hard-broke. One note:

1. **`starter.go` files are Go source.** When placed alongside the embedded FS, each `starter.go` becomes its own Go package under `internal/content/chapters/*/`. `go build ./...` compiles them too — they happen to be valid Go, so it works, but the test output includes `[no test files]` lines for each chapter package. Acceptable noise; an alternative (renaming to `starter.go.txt`) would cost pedagogical fidelity (readers inspecting the repo wouldn't see syntax-highlighted Go). Kept.

### What I learned

1. Go's `embed.FS` + `fs.ReadDir` with a per-chapter dir-walk is the cleanest authoring model I've seen. Authors get one directory per chapter, drop in five files, and the registry picks them up without registration code.
2. Coupling `host.json` to the frontend's request shape means I didn't have to invent a translation layer. Chapter authors think in terms of what the reader will see.
3. The reactor-invariant shape (`reactorInvokeReturns: [{name, params, expect: [i64]}]`) works for every nullary-int32 export. Once we need byte-slice / string exports (case-study chapters), we'll extend the assertion shape.

### What was tricky to build

1. **Getting the Go embed pattern right.** First draft used `//go:embed chapters/*` which didn't recurse deeply enough. Settled on `//go:embed chapters` (directory embed), then `fs.ReadDir` for traversal. Works.
2. **Keeping the Chapter page's state machine sane across slug changes.** The load effect needs to reset source, target, buildMode, and host all at once, and the existing compile/run machinery has to re-trigger. Achieved via a single effect that fires on `[slug]`; the existing `[source]` debounce kicks in for the recompile.
3. **Deciding where `invariants.json` lives logically.** I put it in the chapter dir so authors see it next to the thing it asserts. The test parses it but doesn't ship it to the frontend (the reader has no use for it during iteration). `Chapter.Invariants` has `json:"-"` so the per-chapter HTTP endpoint doesn't leak assertion data.

### What warrants a second pair of eyes

1. The chapter directory names double as slugs. If anyone renames `4-2-persistent-reactor` → `4-2-reactor-counter`, bookmarks + the ToC break. A `slug` field in `meta.json` is already supported as an override; consider flagging rename PRs.
2. The three chapters stay in lock-step with the runner's behavior (size bounds, exports list). If Go 1.26 changes either, the failure messages are clear enough, but consider whether every invariant should be `>=` / `<=` or exact. Currently mixed — exports are exact, sizes are ranges.
3. `starter.go` files are source. If a chapter needs helper packages (multi-file compilation), the compile service currently only accepts a single source file. Works for every chapter we've authored; revisit for case studies.

### What should be done in the future

1. Author the remaining ~19 chapters by following the same pattern. Ch. 3.1 (runtime weight) needs no new infra — it just sets stronger size bounds. Ch. 3.2 (js-vs-wasip1) needs a chapter with `target: "js"` and different expected imports. Ch. 3.4 (goroutines under reentry) is the only one that needs new runtime capability.
2. GitHub Actions "content CI" job running the invariants test against `go@latest` nightly.
3. Multi-file starter support for case-study chapters (calculator, markdown parser). Probably: `starter.go` + optional `starter_helpers.go` / etc.

### Code review instructions

1. `internal/content/content.go` — ~160 lines; public surface is `Load`, `BuildIndex`, `BySlug`.
2. `internal/content/chapters/*/` — five files per chapter. The invariants file is the most important one.
3. `internal/content/content_test.go` — `TestChapters_InvariantsHold` is the regression gate.
4. `internal/server/api_chapters.go` — thin HTTP wrapper.
5. `web/src/pages/TableOfContents.tsx` — loads the index; groups by Part.
6. `web/src/pages/Chapter.tsx` — adds the `/api/chapters/{slug}` load effect and the intro-markdown section.
7. Reproduce:
   ```bash
   go test -timeout 180s -count=1 ./internal/content/ -v
   make build-server && ./bin/textbook-server -addr :8080
   curl -s localhost:8080/api/chapters | jq .
   curl -s localhost:8080/api/chapters/4-2-persistent-reactor | jq .meta
   ```

### Technical details

Invariants file format (from `4-2-persistent-reactor/invariants.json`):

```json
{
  "expectCompileSuccess": true,
  "expectImportNamespaces": ["wasi_snapshot_preview1"],
  "reactorExpectExports": ["inc", "get"],
  "reactorInvokeReturns": [
    {"name": "inc", "expect": [1]},
    {"name": "inc", "expect": [2]},
    {"name": "inc", "expect": [3]},
    {"name": "get", "expect": [3]}
  ]
}
```

Test transcript:

```
=== RUN   TestChapters_InvariantsHold
=== RUN   TestChapters_InvariantsHold/1-1-smallest-module
=== RUN   TestChapters_InvariantsHold/2-1-ambient-authority
=== RUN   TestChapters_InvariantsHold/4-2-persistent-reactor
--- PASS: TestChapters_InvariantsHold (4.14s)
    --- PASS: TestChapters_InvariantsHold/1-1-smallest-module (1.52s)
    --- PASS: TestChapters_InvariantsHold/2-1-ambient-authority (1.58s)
    --- PASS: TestChapters_InvariantsHold/4-2-persistent-reactor (1.04s)
PASS
```
