package sizemap_test

import (
	"context"
	"testing"
	"time"

	"github.com/wesen/wasm-wasi-go-textbook/internal/compile"
	"github.com/wesen/wasm-wasi-go-textbook/internal/sizemap"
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

func TestAttribute_RuntimeDominatesHelloBinary(t *testing.T) {
	wasm := compileHello(t)

	report, err := sizemap.Attribute(context.Background(), wasm)
	if err != nil {
		t.Fatalf("attribute: %v", err)
	}

	if report.TotalBytes != int64(len(wasm)) {
		t.Fatalf("totalBytes=%d want=%d", report.TotalBytes, len(wasm))
	}
	if len(report.Buckets) < 3 {
		t.Fatalf("expected at least 3 package buckets, got %d", len(report.Buckets))
	}
	if report.RuntimeBytes == 0 {
		t.Fatalf("expected runtime bytes > 0 (inspect manually if this fails)")
	}
	// The Phase 3 pedagogical claim: the runtime outweighs the user's code.
	// Accept runtime > user by at least 2x as the real signal.
	if report.RuntimeBytes < 2*report.UserBytes {
		t.Fatalf("runtime=%d not >= 2x user=%d; buckets=%v",
			report.RuntimeBytes, report.UserBytes, report.Buckets)
	}
}
