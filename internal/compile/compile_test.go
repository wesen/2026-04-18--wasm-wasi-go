package compile_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/wesen/wasm-wasi-go-textbook/internal/compile"
)

const wasmMagic = "\x00asm"

func newService(t *testing.T) *compile.Service {
	t.Helper()
	svc, err := compile.New(compile.Options{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	return svc
}

func TestBuild_WASIP1_Hello(t *testing.T) {
	svc := newService(t)
	src := `package main

import "fmt"

func main() {
	fmt.Println("hi")
}
`
	r, err := svc.Build(context.Background(), compile.Request{
		Source: src,
		Target: compile.TargetWASIP1,
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%q", r.ExitCode, r.Stderr)
	}
	if len(r.Wasm) == 0 {
		t.Fatalf("wasm is empty; stderr=%q", r.Stderr)
	}
	if !strings.HasPrefix(string(r.Wasm[:4]), wasmMagic) {
		t.Fatalf("output is not wasm (missing magic); first bytes=%x", r.Wasm[:min(8, len(r.Wasm))])
	}
}

func TestBuild_WASIP1_CompileError(t *testing.T) {
	svc := newService(t)
	src := `package main

func main() {
	notAFunction()
}
`
	r, err := svc.Build(context.Background(), compile.Request{
		Source: src,
		Target: compile.TargetWASIP1,
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if r.ExitCode == 0 {
		t.Fatalf("expected non-zero exit for broken source; stderr=%q", r.Stderr)
	}
	if len(r.Wasm) != 0 {
		t.Fatalf("expected no wasm output for broken source")
	}
	if !strings.Contains(r.Stderr, "notAFunction") {
		t.Fatalf("expected stderr to mention the missing symbol; got %q", r.Stderr)
	}
}

func TestBuild_Cache(t *testing.T) {
	svc := newService(t)
	src := `package main

func main() {}
`
	req := compile.Request{Source: src, Target: compile.TargetWASIP1}
	r1, err := svc.Build(context.Background(), req)
	if err != nil {
		t.Fatalf("first build: %v", err)
	}
	r2, err := svc.Build(context.Background(), req)
	if err != nil {
		t.Fatalf("second build: %v", err)
	}
	if r1 != r2 {
		t.Fatalf("cache miss: pointers differ")
	}
	if r1.WasmID != r2.WasmID {
		t.Fatalf("cache key mismatch: %q vs %q", r1.WasmID, r2.WasmID)
	}
}

func TestBuild_Timeout(t *testing.T) {
	svc, err := compile.New(compile.Options{Timeout: 1 * time.Millisecond})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	src := `package main

func main() {}
`
	r, err := svc.Build(context.Background(), compile.Request{
		Source: src,
		Target: compile.TargetWASIP1,
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if r.ExitCode == 0 {
		t.Fatalf("expected timeout to produce non-zero exit; stderr=%q", r.Stderr)
	}
}

func TestBuild_Reactor_WithExport(t *testing.T) {
	svc := newService(t)
	src := `package main

var count int

//go:wasmexport inc
func inc() int32 {
	count++
	return int32(count)
}

func main() {}
`
	r, err := svc.Build(context.Background(), compile.Request{
		Source:    src,
		Target:    compile.TargetWASIP1,
		BuildMode: compile.BuildReactor,
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if r.ExitCode != 0 {
		t.Fatalf("reactor build failed: exit=%d stderr=%q", r.ExitCode, r.Stderr)
	}
	if len(r.Wasm) == 0 {
		t.Fatalf("reactor build produced no wasm")
	}
}

func TestBuild_MultiFile(t *testing.T) {
	svc := newService(t)
	req := compile.Request{
		Target: compile.TargetWASIP1,
		Files: map[string]string{
			"main.go": `package main

import "fmt"

func main() {
	fmt.Println(greet("world"))
}
`,
			"greet.go": `package main

func greet(name string) string { return "hello, " + name }
`,
		},
	}
	r, err := svc.Build(context.Background(), req)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if r.ExitCode != 0 {
		t.Fatalf("multi-file build failed: %s", r.Stderr)
	}
	if !strings.HasPrefix(string(r.Wasm[:4]), wasmMagic) {
		t.Fatalf("output is not wasm")
	}
}

func TestBuild_MultiFileCacheKey(t *testing.T) {
	svc := newService(t)
	req := compile.Request{
		Target: compile.TargetWASIP1,
		Files: map[string]string{
			"a.go": "package main\nfunc main(){}\n",
			"b.go": "package main\nfunc helper() int { return 1 }\n",
		},
	}
	r1, err := svc.Build(context.Background(), req)
	if err != nil {
		t.Fatalf("first build: %v", err)
	}
	// Reorder the map (not observable since Go maps don't have order)
	// but also prove identical content gives an identical cache entry.
	r2, err := svc.Build(context.Background(), req)
	if err != nil {
		t.Fatalf("second build: %v", err)
	}
	if r1 != r2 {
		t.Fatalf("cache miss: pointers differ")
	}

	// Changing one file gives a new key.
	req2 := compile.Request{
		Target: compile.TargetWASIP1,
		Files: map[string]string{
			"a.go": "package main\nfunc main(){}\n",
			"b.go": "package main\nfunc helper() int { return 2 }\n",
		},
	}
	r3, err := svc.Build(context.Background(), req2)
	if err != nil {
		t.Fatalf("third build: %v", err)
	}
	if r3 == r1 {
		t.Fatalf("cache hit despite differing contents")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
