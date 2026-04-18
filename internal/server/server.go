package server

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"

	"github.com/wesen/wasm-wasi-go-textbook/internal/compile"
	"github.com/wesen/wasm-wasi-go-textbook/internal/content"
	"github.com/wesen/wasm-wasi-go-textbook/internal/instances"
	"github.com/wesen/wasm-wasi-go-textbook/internal/runwasm"
	"github.com/wesen/wasm-wasi-go-textbook/web"
)

type srv struct {
	compiler  *compile.Service
	runner    *runwasm.Runner
	instances *instances.Registry
	chapters  []*content.Chapter
}

func New() (http.Handler, error) {
	compiler, err := compile.New(compile.Options{})
	if err != nil {
		return nil, err
	}
	chapters, err := content.Load()
	if err != nil {
		return nil, err
	}
	s := &srv{
		compiler:  compiler,
		runner:    runwasm.New(),
		instances: instances.New(instances.Options{}),
		chapters:  chapters,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "goVersion": compiler.GoVersion()})
	})
	mux.HandleFunc("POST /api/compile", s.handleCompile)
	mux.HandleFunc("GET /api/wasm/{id}", s.handleWasmDownload)
	mux.HandleFunc("GET /api/wasm/{id}/inspect", s.handleInspect)
	mux.HandleFunc("GET /api/wasm/{id}/sizemap", s.handleSizemap)
	mux.HandleFunc("POST /api/run", s.handleRun)
	mux.HandleFunc("POST /api/run/stream", s.handleRunStream)
	mux.HandleFunc("POST /api/instance", s.handleInstanceCreate)
	mux.HandleFunc("POST /api/instance/{id}/invoke", s.handleInstanceInvoke)
	mux.HandleFunc("DELETE /api/instance/{id}", s.handleInstanceDelete)
	mux.HandleFunc("GET /api/instance/{id}/memory", s.handleInstanceMemory)
	mux.HandleFunc("GET /api/instance/{id}/preopen", s.handleInstancePreopen)
	mux.HandleFunc("GET /api/chapters", s.handleChaptersIndex)
	mux.HandleFunc("GET /api/chapters/{slug}", s.handleChapterGet)

	wasmExec := resolveWasmExecPath()
	if wasmExec != "" {
		mux.Handle("GET /assets/wasm_exec.js", serveFile(wasmExec))
	}

	sub, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return nil, err
	}
	mux.Handle("GET /", http.FileServerFS(sub))

	return mux, nil
}

func serveFile(path string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, path)
	})
}

func resolveWasmExecPath() string {
	goroot := os.Getenv("GOROOT")
	if goroot == "" {
		if out, err := runGoEnvGOROOT(); err == nil {
			goroot = out
		}
	}
	if goroot == "" {
		return ""
	}
	candidates := []string{
		filepath.Join(goroot, "lib", "wasm", "wasm_exec.js"),
		filepath.Join(goroot, "misc", "wasm", "wasm_exec.js"),
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}
