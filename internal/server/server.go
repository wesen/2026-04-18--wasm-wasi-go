package server

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"

	"github.com/wesen/wasm-wasi-go-textbook/web"
)

func New() (http.Handler, error) {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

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
