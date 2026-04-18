package wasminspect_test

import (
	"context"
	"testing"
	"time"

	"github.com/wesen/wasm-wasi-go-textbook/internal/compile"
	"github.com/wesen/wasm-wasi-go-textbook/internal/wasminspect"
)

func compileHello(t *testing.T) []byte {
	t.Helper()
	svc, err := compile.New(compile.Options{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("new compile: %v", err)
	}
	r, err := svc.Build(context.Background(), compile.Request{
		Source: `package main
import "fmt"
func main() { fmt.Println("hi") }
`,
		Target: compile.TargetWASIP1,
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if r.ExitCode != 0 {
		t.Fatalf("compile failed: %s", r.Stderr)
	}
	return r.Wasm
}

func TestInspect_HelloHasExpectedShape(t *testing.T) {
	wasm := compileHello(t)

	mod, err := wasminspect.Inspect(context.Background(), wasm)
	if err != nil {
		t.Fatalf("inspect: %v", err)
	}

	if mod.TotalBytes != len(wasm) {
		t.Fatalf("total=%d want=%d", mod.TotalBytes, len(wasm))
	}
	if len(mod.Sections) == 0 {
		t.Fatalf("no sections parsed")
	}

	// Section sizes must sum to the binary size modulo the 8-byte preamble.
	var summed int
	for _, s := range mod.Sections {
		summed += s.Size
	}
	if summed+8 != mod.TotalBytes {
		t.Fatalf("section sizes sum=%d + 8 != total=%d", summed, mod.TotalBytes)
	}

	// _start must be exported.
	var sawStart bool
	for _, e := range mod.Exports {
		if e.Name == "_start" {
			sawStart = true
		}
	}
	if !sawStart {
		t.Fatalf("expected _start export, got %+v", mod.Exports)
	}

	// wasi_snapshot_preview1 must appear as an import namespace with at least one entry.
	if mod.ImportNamespaces["wasi_snapshot_preview1"] == 0 {
		t.Fatalf("expected wasi_snapshot_preview1 imports; got %+v", mod.ImportNamespaces)
	}

	// At least one memory.
	if len(mod.Memories) == 0 {
		t.Fatalf("expected at least one memory")
	}
}

// TestInspect_JSTarget_HasGojsImports documents the key Ch. 3.2 contrast:
// GOOS=js produces a binary whose imports come from the gojs namespace
// (for Go 1.21+), not wasi_snapshot_preview1. Same Go source, radically
// different module interface.
func TestInspect_JSTarget_HasGojsImports(t *testing.T) {
	svc, err := compile.New(compile.Options{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("compile service: %v", err)
	}
	src := `package main
func main() {}
`
	r, err := svc.Build(context.Background(), compile.Request{
		Source: src,
		Target: compile.TargetJS,
	})
	if err != nil {
		t.Fatalf("build js: %v", err)
	}
	if r.ExitCode != 0 {
		t.Fatalf("js compile failed: %s", r.Stderr)
	}
	if len(r.Wasm) == 0 {
		t.Fatalf("js compile produced no wasm")
	}

	mod, err := wasminspect.Inspect(context.Background(), r.Wasm)
	if err != nil {
		t.Fatalf("inspect: %v", err)
	}

	if mod.ImportNamespaces["wasi_snapshot_preview1"] != 0 {
		t.Fatalf("GOOS=js should not import wasi_snapshot_preview1; got %+v",
			mod.ImportNamespaces)
	}
	if mod.ImportNamespaces["gojs"] == 0 {
		t.Fatalf("GOOS=js should import from gojs namespace; got %+v",
			mod.ImportNamespaces)
	}
	var sawRun bool
	for _, e := range mod.Exports {
		if e.Name == "run" {
			sawRun = true
		}
	}
	if !sawRun {
		t.Fatalf("GOOS=js module should export 'run'; got %+v", mod.Exports)
	}
}
