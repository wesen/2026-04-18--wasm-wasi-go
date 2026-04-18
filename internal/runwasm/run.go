package runwasm

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
)

type Preopen struct {
	Guest    string
	Host     string
	ReadOnly bool
}

type InvokeSpec struct {
	Name   string
	Params []uint64
}

type RunConfig struct {
	IsReactor   bool
	Args        []string
	Env         map[string]string
	Preopens    []Preopen
	Stdin       io.Reader
	AllowStdout bool
	AllowStderr bool
	AllowClock  bool
	AllowRandom bool
	Exports     []InvokeSpec
	CallTimeout time.Duration
}

type EventKind string

const (
	EventInstantiateStart EventKind = "instantiate_start"
	EventInstantiateOK    EventKind = "instantiate_ok"
	EventStartCall        EventKind = "start_call"
	EventInitializeCall   EventKind = "initialize_call"
	EventExportCall       EventKind = "export_call"
	EventExportReturn     EventKind = "export_return"
	EventStdout           EventKind = "stdout"
	EventStderr           EventKind = "stderr"
	EventTrap             EventKind = "trap"
	EventExit             EventKind = "exit"
)

type Event struct {
	Kind    EventKind      `json:"kind"`
	OffsetMS int64         `json:"offsetMs"`
	Payload map[string]any `json:"payload,omitempty"`
}

type Result struct {
	Events   []Event `json:"events"`
	Stdout   string  `json:"stdout"`
	Stderr   string  `json:"stderr"`
	ExitCode int     `json:"exitCode"`
	Trapped  string  `json:"trapped,omitempty"`
}

type Runner struct{}

func New() *Runner { return &Runner{} }

func (Runner) Run(ctx context.Context, wasm []byte, cfg RunConfig) (*Result, error) {
	start := time.Now()

	timeout := cfg.CallTimeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var (
		eventsMu sync.Mutex
		events   []Event
	)
	emit := func(kind EventKind, payload map[string]any) {
		eventsMu.Lock()
		defer eventsMu.Unlock()
		events = append(events, Event{
			Kind:     kind,
			OffsetMS: time.Since(start).Milliseconds(),
			Payload:  payload,
		})
	}

	emit(EventInstantiateStart, nil)

	runtime := wazero.NewRuntime(runCtx)
	defer runtime.Close(context.Background())

	if _, err := wasi_snapshot_preview1.Instantiate(runCtx, runtime); err != nil {
		return nil, fmt.Errorf("instantiate wasi: %w", err)
	}

	stdoutBuf := &eventCapturingWriter{kind: EventStdout, emit: emit, enabled: cfg.AllowStdout}
	stderrBuf := &eventCapturingWriter{kind: EventStderr, emit: emit, enabled: cfg.AllowStderr}

	modCfg := wazero.NewModuleConfig().
		WithName("").
		WithStdout(stdoutBuf).
		WithStderr(stderrBuf).
		WithArgs(append([]string{"module"}, cfg.Args...)...)

	if cfg.Stdin != nil {
		modCfg = modCfg.WithStdin(cfg.Stdin)
	}

	for k, v := range cfg.Env {
		modCfg = modCfg.WithEnv(k, v)
	}

	if cfg.AllowClock {
		modCfg = modCfg.WithSysWalltime().WithSysNanotime().WithSysNanosleep()
	}
	if cfg.AllowRandom {
		modCfg = modCfg.WithRandSource(rand.Reader)
	} else {
		// Deterministic zero source keeps denied-capability runs reproducible.
		modCfg = modCfg.WithRandSource(zeroReader{})
	}

	if len(cfg.Preopens) > 0 {
		fsCfg := wazero.NewFSConfig()
		for _, p := range cfg.Preopens {
			if p.ReadOnly {
				fsCfg = fsCfg.WithReadOnlyDirMount(p.Host, p.Guest)
			} else {
				fsCfg = fsCfg.WithDirMount(p.Host, p.Guest)
			}
		}
		modCfg = modCfg.WithFSConfig(fsCfg)
	}

	if cfg.IsReactor {
		// Suppress automatic _start invocation; we drive exports ourselves.
		modCfg = modCfg.WithStartFunctions()
	}

	compiled, err := runtime.CompileModule(runCtx, wasm)
	if err != nil {
		return nil, fmt.Errorf("compile module: %w", err)
	}

	// Force-trap modules that never make a host call by closing the runtime
	// when the deadline fires. Starting the watcher only after CompileModule
	// keeps it from racing with runtime internals during cache setup.
	watchDone := make(chan struct{})
	go func() {
		select {
		case <-runCtx.Done():
			_ = runtime.CloseWithExitCode(context.Background(), 137)
		case <-watchDone:
		}
	}()
	defer close(watchDone)

	result := &Result{}

	if cfg.IsReactor {
		emit(EventInitializeCall, nil)
		mod, err := runtime.InstantiateModule(runCtx, compiled, modCfg)
		if err != nil {
			return finalize(result, events, stdoutBuf, stderrBuf, err, emit)
		}
		defer mod.Close(context.Background())
		emit(EventInstantiateOK, nil)

		initFn := mod.ExportedFunction("_initialize")
		if initFn != nil {
			if _, err := initFn.Call(runCtx); err != nil {
				return finalize(result, events, stdoutBuf, stderrBuf, err, emit)
			}
		}

		for _, spec := range cfg.Exports {
			emit(EventExportCall, map[string]any{"name": spec.Name, "params": spec.Params})
			fn := mod.ExportedFunction(spec.Name)
			if fn == nil {
				emit(EventTrap, map[string]any{"reason": "no such export", "name": spec.Name})
				continue
			}
			ret, err := fn.Call(runCtx, spec.Params...)
			if err != nil {
				return finalize(result, events, stdoutBuf, stderrBuf, err, emit)
			}
			emit(EventExportReturn, map[string]any{"name": spec.Name, "result": ret})
		}

		result.Events = events
		result.Stdout = stdoutBuf.Buffered()
		result.Stderr = stderrBuf.Buffered()
		return result, nil
	}

	emit(EventStartCall, nil)
	mod, err := runtime.InstantiateModule(runCtx, compiled, modCfg)
	if mod != nil {
		defer mod.Close(context.Background())
	}
	emit(EventInstantiateOK, nil)
	if err != nil {
		return finalize(result, events, stdoutBuf, stderrBuf, err, emit)
	}
	emit(EventExit, map[string]any{"code": 0})
	result.Events = events
	result.Stdout = stdoutBuf.Buffered()
	result.Stderr = stderrBuf.Buffered()
	return result, nil
}

func finalize(result *Result, events []Event, stdout, stderr *eventCapturingWriter, err error, emit func(EventKind, map[string]any)) (*Result, error) {
	var exitErr *sys.ExitError
	if errors.As(err, &exitErr) {
		code := int(exitErr.ExitCode())
		result.ExitCode = code
		emit(EventExit, map[string]any{"code": code})
	} else if err != nil {
		result.Trapped = err.Error()
		emit(EventTrap, map[string]any{"reason": err.Error()})
	}
	result.Events = events
	result.Stdout = stdout.Buffered()
	result.Stderr = stderr.Buffered()
	return result, nil
}

type eventCapturingWriter struct {
	kind    EventKind
	emit    func(EventKind, map[string]any)
	enabled bool
	mu      sync.Mutex
	buf     bytes.Buffer
}

func (w *eventCapturingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.enabled {
		// Drop bytes but still emit a "denied" event so the reader can see
		// that the module *tried* to write — capability denial is observable.
		w.emit(w.kind, map[string]any{"denied": true, "bytes": len(p)})
		return len(p), nil
	}
	w.buf.Write(p)
	w.emit(w.kind, map[string]any{"chunk": string(p)})
	return len(p), nil
}

func (w *eventCapturingWriter) Buffered() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}
