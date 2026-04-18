package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/wesen/wasm-wasi-go-textbook/internal/compile"
)

type compileRequest struct {
	Source    string            `json:"source,omitempty"`
	Files     map[string]string `json:"files,omitempty"`
	Target    string            `json:"target,omitempty"`
	BuildMode string            `json:"buildMode,omitempty"`
	GoFlags   []string          `json:"goFlags,omitempty"`
}

type compileResponse struct {
	WasmID     string `json:"wasmId"`
	Size       int    `json:"size"`
	Stderr     string `json:"stderr"`
	ExitCode   int    `json:"exitCode"`
	Target     string `json:"target"`
	BuildMode  string `json:"buildMode"`
	DurationMS int64  `json:"durationMs"`
	GoVersion  string `json:"goVersion"`
}

func (s *srv) handleCompile(w http.ResponseWriter, r *http.Request) {
	if r.Body == nil {
		writeErr(w, http.StatusBadRequest, "missing body")
		return
	}
	defer r.Body.Close()

	var req compileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("decode: %v", err))
		return
	}
	if req.Source == "" && len(req.Files) == 0 {
		writeErr(w, http.StatusBadRequest, "either source or files is required")
		return
	}
	total := len(req.Source)
	for _, v := range req.Files {
		total += len(v)
	}
	if total > maxSourceBytes {
		writeErr(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("sources exceed %d bytes", maxSourceBytes))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	target := compile.Target(req.Target)
	if target == "" {
		target = compile.TargetWASIP1
	}
	mode := compile.BuildMode(req.BuildMode)
	if mode == "" {
		mode = compile.BuildCommand
	}

	result, err := s.compiler.Build(ctx, compile.Request{
		Source:    req.Source,
		Files:     req.Files,
		Target:    target,
		BuildMode: mode,
		GoFlags:   req.GoFlags,
	})
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			writeErr(w, http.StatusGatewayTimeout, "build timed out")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, compileResponse{
		WasmID:     result.WasmID,
		Size:       len(result.Wasm),
		Stderr:     result.Stderr,
		ExitCode:   result.ExitCode,
		Target:     string(result.Target),
		BuildMode:  string(result.BuildMode),
		DurationMS: result.DurationMS,
		GoVersion:  s.compiler.GoVersion(),
	})
}

func (s *srv) handleWasmDownload(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeErr(w, http.StatusBadRequest, "missing id")
		return
	}
	result, ok := s.compiler.Get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown wasm id")
		return
	}
	if len(result.Wasm) == 0 {
		writeErr(w, http.StatusUnprocessableEntity, "no wasm (compile failed)")
		return
	}
	w.Header().Set("Content-Type", "application/wasm")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(result.Wasm)
}

const maxSourceBytes = 64 * 1024

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
