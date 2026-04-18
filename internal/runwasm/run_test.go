package runwasm_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wesen/wasm-wasi-go-textbook/internal/compile"
	"github.com/wesen/wasm-wasi-go-textbook/internal/runwasm"
)

func compileSource(t *testing.T, src string, mode compile.BuildMode) []byte {
	t.Helper()
	svc, err := compile.New(compile.Options{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("new compile service: %v", err)
	}
	r, err := svc.Build(context.Background(), compile.Request{
		Source:    src,
		Target:    compile.TargetWASIP1,
		BuildMode: mode,
	})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if r.ExitCode != 0 {
		t.Fatalf("compile failed: %s", r.Stderr)
	}
	return r.Wasm
}

func TestRun_Command_Hello(t *testing.T) {
	wasm := compileSource(t, `package main

import "fmt"

func main() {
	fmt.Println("hello")
}
`, compile.BuildCommand)

	runner := runwasm.New()
	result, err := runner.Run(context.Background(), wasm, runwasm.RunConfig{
		AllowStdout: true,
		AllowClock:  true,
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Trapped != "" {
		t.Fatalf("unexpected trap: %s", result.Trapped)
	}
	if !strings.Contains(result.Stdout, "hello") {
		t.Fatalf("stdout did not contain 'hello': %q", result.Stdout)
	}
	// Should have at least one stdout event.
	var sawStdout bool
	for _, ev := range result.Events {
		if ev.Kind == runwasm.EventStdout {
			sawStdout = true
		}
	}
	if !sawStdout {
		t.Fatalf("no stdout events emitted")
	}
}

func TestRun_Command_StdoutDenied(t *testing.T) {
	wasm := compileSource(t, `package main

import "fmt"

func main() {
	fmt.Println("quiet")
}
`, compile.BuildCommand)

	runner := runwasm.New()
	result, err := runner.Run(context.Background(), wasm, runwasm.RunConfig{
		AllowStdout: false,
		AllowClock:  true,
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Stdout != "" {
		t.Fatalf("expected empty stdout when denied; got %q", result.Stdout)
	}
	// Should still emit a "denied" event so the timeline shows the attempt.
	var sawDenied bool
	for _, ev := range result.Events {
		if ev.Kind == runwasm.EventStdout {
			if denied, _ := ev.Payload["denied"].(bool); denied {
				sawDenied = true
			}
		}
	}
	if !sawDenied {
		t.Fatalf("no denied-stdout event emitted; events=%v", result.Events)
	}
}

func TestRun_Reactor_Counter(t *testing.T) {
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

	runner := runwasm.New()
	result, err := runner.Run(context.Background(), wasm, runwasm.RunConfig{
		IsReactor:   true,
		AllowStdout: true,
		AllowClock:  true,
		Exports: []runwasm.InvokeSpec{
			{Name: "inc"},
			{Name: "inc"},
			{Name: "inc"},
			{Name: "get"},
		},
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Trapped != "" {
		t.Fatalf("unexpected trap: %s", result.Trapped)
	}

	var returns []int32
	for _, ev := range result.Events {
		if ev.Kind == runwasm.EventExportReturn {
			if raw, ok := ev.Payload["result"].([]uint64); ok && len(raw) > 0 {
				returns = append(returns, int32(raw[0]))
			}
		}
	}
	if len(returns) != 4 {
		t.Fatalf("expected 4 export returns, got %d (events=%v)", len(returns), result.Events)
	}
	if returns[0] != 1 || returns[1] != 2 || returns[2] != 3 || returns[3] != 3 {
		t.Fatalf("state did not persist across exports: got %v, want [1 2 3 3]", returns)
	}
}

func TestRun_WasiCallsObserved(t *testing.T) {
	wasm := compileSource(t, `package main

import "fmt"

func main() {
	fmt.Println("hi")
}
`, compile.BuildCommand)

	runner := runwasm.New()
	result, err := runner.Run(context.Background(), wasm, runwasm.RunConfig{
		AllowStdout: true,
		AllowClock:  true,
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	var sawFdWrite bool
	for _, ev := range result.Events {
		if ev.Kind != runwasm.EventWasiCall {
			continue
		}
		if name, _ := ev.Payload["name"].(string); name == "fd_write" {
			sawFdWrite = true
		}
	}
	if !sawFdWrite {
		t.Fatalf("expected at least one wasi_call{name:fd_write} from fmt.Println; events=%v", result.Events)
	}
}

func TestRun_StreamingOnEvent(t *testing.T) {
	wasm := compileSource(t, `package main

import "fmt"

func main() {
	fmt.Println("streaming")
}
`, compile.BuildCommand)

	runner := runwasm.New()
	var (
		mu       sync.Mutex
		streamed []runwasm.Event
	)
	result, err := runner.Run(context.Background(), wasm, runwasm.RunConfig{
		AllowStdout: true,
		AllowClock:  true,
		OnEvent: func(ev runwasm.Event) {
			mu.Lock()
			streamed = append(streamed, ev)
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(streamed) == 0 {
		t.Fatalf("OnEvent was never called")
	}
	if len(streamed) != len(result.Events) {
		t.Fatalf("streamed count (%d) != batch count (%d)",
			len(streamed), len(result.Events))
	}
	for i := range streamed {
		if streamed[i].Kind != result.Events[i].Kind {
			t.Fatalf("event %d kind mismatch: streamed=%s batch=%s",
				i, streamed[i].Kind, result.Events[i].Kind)
		}
	}
}

func TestRun_Preopen_FilesRead(t *testing.T) {
	// The classic Ch. 2.1 demonstration: the same source can't read the file
	// until the host grants the /data preopen.
	src := `package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("/data/hello.txt")
	if err != nil {
		fmt.Printf("READ FAILED: %v\n", err)
		return
	}
	fmt.Printf("READ OK: %s", data)
}
`
	wasm := compileSource(t, src, compile.BuildCommand)
	runner := runwasm.New()

	t.Run("without preopen", func(t *testing.T) {
		r, err := runner.Run(context.Background(), wasm, runwasm.RunConfig{
			AllowStdout: true,
			AllowClock:  true,
		})
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if !strings.Contains(r.Stdout, "READ FAILED") {
			t.Fatalf("expected READ FAILED when no preopen; stdout=%q", r.Stdout)
		}
	})

	t.Run("with /data preopen", func(t *testing.T) {
		r, err := runner.Run(context.Background(), wasm, runwasm.RunConfig{
			AllowStdout: true,
			AllowClock:  true,
			Preopens: []runwasm.Preopen{
				{
					Guest: "/data",
					Files: map[string]string{"hello.txt": "world\n"},
				},
			},
		})
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if !strings.Contains(r.Stdout, "READ OK: world") {
			t.Fatalf("expected READ OK: world...; stdout=%q stderr=%q",
				r.Stdout, r.Stderr)
		}
	})
}

func TestRun_Timeout(t *testing.T) {
	// A loop that calls fd_write forces wazero to re-check the context
	// between every WASI call. time.Sleep would route through wazero's
	// poll_oneoff which internally uses a non-preemptible time.Sleep.
	wasm := compileSource(t, `package main

import (
	"fmt"
	"os"
)

func main() {
	for i := 0; ; i++ {
		fmt.Fprintf(os.Stderr, "tick %d\n", i)
	}
}
`, compile.BuildCommand)

	runner := runwasm.New()
	result, err := runner.Run(context.Background(), wasm, runwasm.RunConfig{
		AllowStdout: true,
		AllowClock:  true,
		CallTimeout: 300 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Trapped == "" {
		t.Fatalf("expected trap on infinite sleep loop; events=%v", result.Events)
	}
}
