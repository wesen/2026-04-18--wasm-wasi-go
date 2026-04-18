package server

import (
	"net/http"

	"github.com/wesen/wasm-wasi-go-textbook/internal/sizemap"
	"github.com/wesen/wasm-wasi-go-textbook/internal/wasminspect"
)

func (s *srv) handleInspect(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	result, ok := s.compiler.Get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown wasm id")
		return
	}
	if len(result.Wasm) == 0 {
		writeErr(w, http.StatusUnprocessableEntity, "no wasm for this id")
		return
	}
	mod, err := wasminspect.Inspect(r.Context(), result.Wasm)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, mod)
}

func (s *srv) handleSizemap(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	result, ok := s.compiler.Get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown wasm id")
		return
	}
	if len(result.Wasm) == 0 {
		writeErr(w, http.StatusUnprocessableEntity, "no wasm for this id")
		return
	}
	report, err := sizemap.Attribute(r.Context(), result.Wasm)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}
