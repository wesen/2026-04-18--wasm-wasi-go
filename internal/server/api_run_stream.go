package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/wesen/wasm-wasi-go-textbook/internal/runwasm"
)

// handleRunStream streams events as chunked NDJSON: one JSON object per
// line. Events are forwarded as they happen; a final `{"kind":"done", ...}`
// frame carries the aggregated result (stdout/stderr/exit code/trap).
func (s *srv) handleRunStream(w http.ResponseWriter, r *http.Request) {
	if r.Body == nil {
		writeErr(w, http.StatusBadRequest, "missing body")
		return
	}
	defer r.Body.Close()

	var req runRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.WasmID == "" {
		writeErr(w, http.StatusBadRequest, "wasmId is required")
		return
	}

	build, ok := s.compiler.Get(req.WasmID)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown wasmId")
		return
	}
	if len(build.Wasm) == 0 {
		writeErr(w, http.StatusUnprocessableEntity, "no wasm for this id")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no") // disable proxy buffering if present
	w.WriteHeader(http.StatusOK)

	enc := json.NewEncoder(w)
	var writeMu sync.Mutex
	writeFrame := func(v any) {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = enc.Encode(v) // Encode adds a newline; perfect for NDJSON
		flusher.Flush()
	}

	timeout := time.Duration(req.TimeoutMS) * time.Millisecond
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	runCtx, cancel := context.WithTimeout(r.Context(), timeout+5*time.Second)
	defer cancel()

	// Emit a prelude frame with metadata that's useful before any runtime
	// events fire. Lets the client render the "ready, waiting for
	// instantiate_start" state immediately.
	writeFrame(map[string]any{"kind": "prelude", "wasmId": req.WasmID})

	runResult, err := s.runner.Run(runCtx, build.Wasm, runwasm.RunConfig{
		IsReactor:   req.IsReactor,
		Args:        req.Args,
		Env:         req.Env,
		Preopens:    req.Preopens,
		AllowStdout: req.AllowStdout,
		AllowStderr: req.AllowStderr,
		AllowClock:  req.AllowClock,
		AllowRandom: req.AllowRandom,
		Exports:     req.Exports,
		CallTimeout: timeout,
		OnEvent:     func(ev runwasm.Event) { writeFrame(ev) },
	})
	if err != nil {
		writeFrame(map[string]any{"kind": "error", "error": err.Error()})
		return
	}

	writeFrame(map[string]any{
		"kind":     "done",
		"stdout":   runResult.Stdout,
		"stderr":   runResult.Stderr,
		"exitCode": runResult.ExitCode,
		"trapped":  runResult.Trapped,
	})
}
