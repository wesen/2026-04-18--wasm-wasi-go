# WASM/WASI/Go Textbook

Interactive, Bret-Victor-style textbook on WebAssembly, WASI, and Go that executes **real Go, real WASM, and real WASI** — no simulation. Every example the reader sees is compiled by the real `go` toolchain and instantiated in a real runtime (`wazero` on the backend for WASI, the browser's native `WebAssembly` + `wasm_exec.js` for `GOOS=js`).

See `ttmp/2026/04/18/WWG-001--interactive-wasm-wasi-go-textbook-live-instrument-panel/` for the full analysis, investigation diary, and phased task list.

## Quickstart

Prerequisites: Go ≥ 1.24, Node ≥ 20, pnpm.

```bash
make build       # builds the embedded SPA (when present) and the server binary
./bin/textbook-server -addr :8080
```

Currently Phase 0 (skeleton). The server serves:

- `GET /` — the embedded SPA (placeholder until the Vite scaffold lands).
- `GET /api/health` — liveness probe.
- `GET /assets/wasm_exec.js` — served verbatim from `$(go env GOROOT)/lib/wasm/wasm_exec.js`; used by the `GOOS=js` chapter at runtime.

## Development

```bash
# Terminal 1 — Vite dev server (hot reload)
pnpm --dir web dev

# Terminal 2 — Go API server
go run ./cmd/textbook-server
```

Production builds embed the SPA via `go:embed`; see `web/embed.go`.

## Layout

```
cmd/textbook-server/   # entrypoint
internal/server/       # http handlers + wasm_exec.js probe
web/                   # Vite + React + TS + Tailwind SPA
web/dist/              # built SPA (embedded via go:embed)
ttmp/                  # documentation workspace (docmgr)
```
