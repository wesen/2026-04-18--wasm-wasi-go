package content_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/wesen/wasm-wasi-go-textbook/internal/compile"
	"github.com/wesen/wasm-wasi-go-textbook/internal/content"
	"github.com/wesen/wasm-wasi-go-textbook/internal/runwasm"
	"github.com/wesen/wasm-wasi-go-textbook/internal/wasminspect"
)

// TestChapters_InvariantsHold runs every chapter's invariants. This is the
// "the book's claims are still true" gate — if Go toolchain changes flip an
// exports list or shift binary sizes, the failing chapter is named here.
func TestChapters_InvariantsHold(t *testing.T) {
	chapters, err := content.Load()
	if err != nil {
		t.Fatalf("content.Load: %v", err)
	}
	if len(chapters) == 0 {
		t.Fatalf("no chapters loaded — check embed pattern")
	}

	svc, err := compile.New(compile.Options{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("compile service: %v", err)
	}
	runner := runwasm.New()

	for _, ch := range chapters {
		ch := ch
		t.Run(ch.Meta.Slug, func(t *testing.T) {
			buildMode := compile.BuildCommand
			if ch.Host.BuildMode == "reactor" {
				buildMode = compile.BuildReactor
			}
			target := compile.TargetWASIP1
			if ch.Host.Target == "js" {
				target = compile.TargetJS
			}

			r, err := svc.Build(context.Background(), compile.Request{
				Source:    ch.StarterGo,
				Files:     ch.StarterFiles,
				Target:    target,
				BuildMode: buildMode,
			})
			if err != nil {
				t.Fatalf("build: %v", err)
			}

			inv := ch.Invariants
			if inv.ExpectCompileSuccess {
				if r.ExitCode != 0 {
					t.Fatalf("compile failed: %s", r.Stderr)
				}
			}
			if r.ExitCode == 0 && inv.MinBytes > 0 && len(r.Wasm) < inv.MinBytes {
				t.Fatalf("wasm size %d < minBytes %d", len(r.Wasm), inv.MinBytes)
			}
			if r.ExitCode == 0 && inv.MaxBytes > 0 && len(r.Wasm) > inv.MaxBytes {
				t.Fatalf("wasm size %d > maxBytes %d", len(r.Wasm), inv.MaxBytes)
			}

			if r.ExitCode == 0 && (len(inv.ExpectExports) > 0 || len(inv.ExpectImportNamespaces) > 0) {
				mod, err := wasminspect.Inspect(context.Background(), r.Wasm)
				if err != nil {
					t.Fatalf("inspect: %v", err)
				}
				for _, name := range inv.ExpectExports {
					if !hasExport(mod, name) {
						t.Fatalf("missing export %q; got %v", name, exportNames(mod))
					}
				}
				for _, ns := range inv.ExpectImportNamespaces {
					if mod.ImportNamespaces[ns] == 0 {
						t.Fatalf("missing import namespace %q; got %v",
							ns, mod.ImportNamespaces)
					}
				}
			}

			// Runtime assertions: either the command run path or the reactor
			// invoke sequence, exclusive of each other.
			switch {
			case len(inv.ReactorInvokeReturns) > 0:
				assertReactor(t, r.Wasm, ch, inv)
			case inv.RunExpectStdoutContains != "" || inv.RunExpectExitCode != nil || inv.RunExpectStdoutAbsent != "":
				assertCommand(t, runner, r.Wasm, ch, inv)
			}
		})
	}
}

func hasExport(mod *wasminspect.Module, name string) bool {
	for _, e := range mod.Exports {
		if e.Name == name {
			return true
		}
	}
	return false
}

func exportNames(mod *wasminspect.Module) []string {
	out := make([]string, 0, len(mod.Exports))
	for _, e := range mod.Exports {
		out = append(out, e.Name)
	}
	return out
}

func assertCommand(t *testing.T, runner *runwasm.Runner, wasm []byte, ch *content.Chapter, inv content.Invariants) {
	t.Helper()
	cfg := runwasm.RunConfig{
		AllowStdout: ch.Host.AllowStdout,
		AllowStderr: ch.Host.AllowStderr,
		AllowClock:  ch.Host.AllowClock,
		AllowRandom: ch.Host.AllowRandom,
		Args:        ch.Host.Args,
		Env:         ch.Host.Env,
		Preopens:    ch.Host.Preopens,
	}
	result, err := runner.Run(context.Background(), wasm, cfg)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if inv.RunExpectStdoutContains != "" && !strings.Contains(result.Stdout, inv.RunExpectStdoutContains) {
		t.Fatalf("stdout does not contain %q; got %q",
			inv.RunExpectStdoutContains, result.Stdout)
	}
	if inv.RunExpectStdoutAbsent != "" && strings.Contains(result.Stdout, inv.RunExpectStdoutAbsent) {
		t.Fatalf("stdout unexpectedly contains %q; got %q",
			inv.RunExpectStdoutAbsent, result.Stdout)
	}
	if inv.RunExpectExitCode != nil && result.ExitCode != *inv.RunExpectExitCode {
		t.Fatalf("exit code %d != expected %d", result.ExitCode, *inv.RunExpectExitCode)
	}
}

func assertReactor(t *testing.T, wasm []byte, ch *content.Chapter, inv content.Invariants) {
	t.Helper()
	inst, _, err := runwasm.NewInstance(context.Background(), wasm, runwasm.RunConfig{
		AllowStdout: ch.Host.AllowStdout,
		AllowStderr: ch.Host.AllowStderr,
		AllowClock:  ch.Host.AllowClock,
		AllowRandom: ch.Host.AllowRandom,
		Args:        ch.Host.Args,
		Env:         ch.Host.Env,
		Preopens:    ch.Host.Preopens,
	})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	t.Cleanup(func() { _ = inst.Close() })

	for _, name := range inv.ReactorExpectExports {
		found := false
		for _, exp := range inst.ExportedFunctions() {
			if exp.Name == name {
				found = true
			}
		}
		if !found {
			t.Fatalf("reactor missing export %q; got %v", name, inst.ExportedFunctions())
		}
	}

	for i, a := range inv.ReactorInvokeReturns {
		res, err := inst.Invoke(context.Background(), a.Name, a.Params, nil)
		if err != nil {
			t.Fatalf("invoke[%d] %s: %v", i, a.Name, err)
		}
		if res.Trapped != "" {
			t.Fatalf("invoke[%d] %s trapped: %s", i, a.Name, res.Trapped)
		}
		if len(res.Result) != len(a.Expect) {
			t.Fatalf("invoke[%d] %s: result len=%d want %d (%v)",
				i, a.Name, len(res.Result), len(a.Expect), res.Result)
		}
		for j, want := range a.Expect {
			// Wasm i32 values come back as uint64 with the low 32 bits set.
			// Sign-extend through int32 so invariants can assert negative
			// returns like a divide-by-zero sentinel of -1.
			got := int64(int32(res.Result[j]))
			if got != want {
				t.Fatalf("invoke[%d] %s result[%d]=%d want %d",
					i, a.Name, j, got, want)
			}
		}
	}
}
