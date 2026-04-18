package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/wesen/wasm-wasi-go-textbook/internal/runwasm"
)

type runRequest struct {
	WasmID      string                `json:"wasmId"`
	IsReactor   bool                  `json:"isReactor,omitempty"`
	Args        []string              `json:"args,omitempty"`
	Env         map[string]string     `json:"env,omitempty"`
	AllowStdout bool                  `json:"allowStdout"`
	AllowStderr bool                  `json:"allowStderr"`
	AllowClock  bool                  `json:"allowClock"`
	AllowRandom bool                  `json:"allowRandom"`
	Exports     []runwasm.InvokeSpec  `json:"exports,omitempty"`
	Preopens    []runwasm.Preopen     `json:"preopens,omitempty"`
	TimeoutMS   int                   `json:"timeoutMs,omitempty"`
}

func (s *srv) handleRun(w http.ResponseWriter, r *http.Request) {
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

	result, ok := s.compiler.Get(req.WasmID)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown wasmId (recompile?)")
		return
	}
	if len(result.Wasm) == 0 {
		writeErr(w, http.StatusUnprocessableEntity, "no wasm for this id (compile failed)")
		return
	}

	timeout := time.Duration(req.TimeoutMS) * time.Millisecond
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	runCtx, cancel := context.WithTimeout(r.Context(), timeout+5*time.Second)
	defer cancel()

	runResult, err := s.runner.Run(runCtx, result.Wasm, runwasm.RunConfig{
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
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, runResult)
}
