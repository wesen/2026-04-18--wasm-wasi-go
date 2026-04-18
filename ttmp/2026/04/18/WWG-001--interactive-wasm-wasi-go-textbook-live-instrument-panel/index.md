---
Title: Interactive WASM/WASI/Go Textbook — Live Instrument Panel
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
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: ""
LastUpdated: 2026-04-18T12:58:23.20281872-04:00
WhatFor: ""
WhenToUse: ""
---

# Interactive WASM/WASI/Go Textbook — Live Instrument Panel

## Overview

Interactive, Bret-Victor-style textbook on WebAssembly, WASI, and Go that executes **real Go, real WASM, and real WASI** — no simulation. Each chapter is a four-pane sandbox (Go source, compiled module structure, host/runtime view, observable behavior) driven by a Go+wazero backend and a React/Vite SPA. Browser-native `WebAssembly` + Go's bundled `wasm_exec.js` is used for `GOOS=js` chapters; `wazero` is used for `GOOS=wasip1` chapters, including the command-vs-reactor centerpiece enabled by Go 1.24's `-buildmode=c-shared` + `//go:wasmexport`.

Primary documents:

- `design-doc/01-wasm-wasi-go-interactive-textbook-analysis-and-implementation-guide.md` — the full analysis, architecture, chapter plan, and phased roadmap.
- `reference/01-investigation-diary.md` — chronological notes on decisions, verified facts, and open questions.

## Key Links

- **Related Files**: See frontmatter RelatedFiles field
- **External Sources**: See frontmatter ExternalSources field

## Status

Current status: **active**

## Topics

- wasm
- wasi
- go
- interactive-docs
- education
- wazero
- frontend

## Tasks

See [tasks.md](./tasks.md) for the current task list.

## Changelog

See [changelog.md](./changelog.md) for recent changes and decisions.

## Structure

- design/ - Architecture and design documents
- reference/ - Prompt packs, API contracts, context summaries
- playbooks/ - Command sequences and test procedures
- scripts/ - Temporary code and tooling
- various/ - Working notes and research
- archive/ - Deprecated or reference-only artifacts
