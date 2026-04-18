package runwasm_test

import (
	"context"
	"testing"

	"github.com/wesen/wasm-wasi-go-textbook/internal/compile"
	"github.com/wesen/wasm-wasi-go-textbook/internal/runwasm"
)

func TestInstance_ReactorStatePersistsAcrossInvokes(t *testing.T) {
	// This is Ch. 4.2 in code form, but now with *separate* Invoke calls —
	// each would be a separate HTTP request in production. The counter
	// should survive between them because the wazero.Module is kept alive
	// in the Instance, not torn down after each call.
	wasm := compileSource(t, `package main

var count int32

//go:wasmexport inc
func inc() int32 {
	count++
	return count
}

//go:wasmexport get
func get() int32 {
	return count
}

func main() {}
`, compile.BuildReactor)

	inst, _, err := runwasm.NewInstance(context.Background(), wasm, runwasm.RunConfig{
		AllowStdout: true,
		AllowClock:  true,
	})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	t.Cleanup(func() { _ = inst.Close() })

	// Four separate Invoke calls — the wazero.Module is reused.
	invokeN := func(name string) int32 {
		t.Helper()
		res, err := inst.Invoke(context.Background(), name, nil, nil)
		if err != nil {
			t.Fatalf("invoke %s: %v", name, err)
		}
		if res.Trapped != "" {
			t.Fatalf("%s trapped: %s", name, res.Trapped)
		}
		if len(res.Result) != 1 {
			t.Fatalf("%s expected 1 result, got %v", name, res.Result)
		}
		return int32(res.Result[0])
	}

	if got := invokeN("inc"); got != 1 {
		t.Fatalf("invoke#1 inc: want 1, got %d", got)
	}
	if got := invokeN("inc"); got != 2 {
		t.Fatalf("invoke#2 inc: want 2, got %d", got)
	}
	if got := invokeN("inc"); got != 3 {
		t.Fatalf("invoke#3 inc: want 3, got %d", got)
	}
	if got := invokeN("get"); got != 3 {
		t.Fatalf("invoke#4 get: want 3, got %d", got)
	}
}

func TestInstance_ExportedFunctions_FiltersLifecycleEntries(t *testing.T) {
	wasm := compileSource(t, `package main

//go:wasmexport inc
func inc() int32 { return 1 }

//go:wasmexport get
func get() int32 { return 2 }

func main() {}
`, compile.BuildReactor)

	inst, _, err := runwasm.NewInstance(context.Background(), wasm, runwasm.RunConfig{
		AllowStdout: true,
		AllowClock:  true,
	})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	t.Cleanup(func() { _ = inst.Close() })

	exports := inst.ExportedFunctions()
	want := map[string]bool{"inc": false, "get": false}
	for _, exp := range exports {
		if exp.Name == "_initialize" || exp.Name == "_start" {
			t.Fatalf("ExportedFunctions included lifecycle entry %q", exp.Name)
		}
		if _, ok := want[exp.Name]; ok {
			want[exp.Name] = true
		}
	}
	for name, seen := range want {
		if !seen {
			t.Fatalf("missing exported function %q; got %v", name, exports)
		}
	}
}
