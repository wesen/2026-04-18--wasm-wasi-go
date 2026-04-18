package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/wesen/wasm-wasi-go-textbook/internal/runwasm"
)

type instanceCreateRequest struct {
	WasmID      string            `json:"wasmId"`
	Args        []string          `json:"args,omitempty"`
	Env         map[string]string `json:"env,omitempty"`
	AllowStdout bool              `json:"allowStdout"`
	AllowStderr bool              `json:"allowStderr"`
	AllowClock  bool              `json:"allowClock"`
	AllowRandom bool              `json:"allowRandom"`
	Preopens    []runwasm.Preopen `json:"preopens,omitempty"`
}

type instanceCreateResponse struct {
	InstanceID string               `json:"instanceId"`
	Events     []runwasm.Event      `json:"events"`
	Exports    []runwasm.ExportInfo `json:"exports"`
}

type instanceInvokeRequest struct {
	Name   string   `json:"name"`
	Params []uint64 `json:"params,omitempty"`
}

func (s *srv) handleInstanceCreate(w http.ResponseWriter, r *http.Request) {
	if r.Body == nil {
		writeErr(w, http.StatusBadRequest, "missing body")
		return
	}
	defer r.Body.Close()

	var req instanceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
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

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	inst, events, err := runwasm.NewInstance(ctx, build.Wasm, runwasm.RunConfig{
		IsReactor:   true,
		Args:        req.Args,
		Env:         req.Env,
		Preopens:    req.Preopens,
		AllowStdout: req.AllowStdout,
		AllowStderr: req.AllowStderr,
		AllowClock:  req.AllowClock,
		AllowRandom: req.AllowRandom,
	})
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  err.Error(),
			"events": events,
		})
		return
	}

	id := s.instances.Put(req.WasmID, inst)
	writeJSON(w, http.StatusOK, instanceCreateResponse{
		InstanceID: id,
		Events:     events,
		Exports:    inst.ExportedFunctions(),
	})
}

func (s *srv) handleInstanceInvoke(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	inst, ok := s.instances.Get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown instanceId")
		return
	}
	if r.Body == nil {
		writeErr(w, http.StatusBadRequest, "missing body")
		return
	}
	defer r.Body.Close()

	var req instanceInvokeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	res, err := inst.Invoke(ctx, req.Name, req.Params, nil)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (s *srv) handleInstanceDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.instances.Delete(id); err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
