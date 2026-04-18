package runwasm

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing/fstest"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
)

// Instance is a long-lived reactor module kept alive across multiple Invoke
// calls. Contrast with Runner.Run, which sets up a runtime, runs the module
// once, and tears everything down. Instance is what makes Ch. 4.2 work:
// state persists between export calls because the same wazero.Module and
// api.Memory are reused.
type Instance struct {
	runtime   wazero.Runtime
	module    api.Module
	stdout    *eventCapturingWriter
	stderr    *eventCapturingWriter
	hostDirs  map[string]string // guest path → host scratch dir (writable preopens)
	cleanupFs func()            // removes any materialized host dirs on Close
	closeOnce sync.Once
	closed    bool

	// Serialize concurrent Invoke calls. Wazero's api.Module.ExportedFunction
	// is not documented as call-concurrent-safe, and sequential semantics
	// match what the book is teaching ("the host drives execution").
	invokeMu sync.Mutex
}

// NewInstance instantiates a reactor module and returns the initialization
// events. cfg.IsReactor is forced to true — cfg's Exports field is ignored
// (exports are invoked via Instance.Invoke instead).
func NewInstance(ctx context.Context, wasm []byte, cfg RunConfig) (*Instance, []Event, error) {
	start := time.Now()

	var (
		evMu   sync.Mutex
		events []Event
	)
	emit := func(kind EventKind, payload map[string]any) {
		ev := Event{
			Kind:     kind,
			OffsetMS: time.Since(start).Milliseconds(),
			Payload:  payload,
		}
		evMu.Lock()
		events = append(events, ev)
		evMu.Unlock()
		if cfg.OnEvent != nil {
			cfg.OnEvent(ev)
		}
	}

	emit(EventInstantiateStart, nil)

	listenerCtx := experimental.WithFunctionListenerFactory(ctx,
		experimental.FunctionListenerFactoryFunc(func(def api.FunctionDefinition) experimental.FunctionListener {
			if def.ModuleName() != "wasi_snapshot_preview1" {
				return nil
			}
			return &wasiCallListener{emit: emit, name: def.Name()}
		}))

	runtime := wazero.NewRuntime(listenerCtx)
	// If we fail after this point, close the runtime before returning.
	cleanup := func() { _ = runtime.Close(context.Background()) }

	if _, err := wasi_snapshot_preview1.Instantiate(listenerCtx, runtime); err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("instantiate wasi: %w", err)
	}

	stdout := &eventCapturingWriter{kind: EventStdout, emit: emit, enabled: cfg.AllowStdout}
	stderr := &eventCapturingWriter{kind: EventStderr, emit: emit, enabled: cfg.AllowStderr}

	modCfg, hostDirs, cleanupFs, err := buildModuleConfig(cfg, stdout, stderr)
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	modCfg = modCfg.WithStartFunctions()

	compiled, err := runtime.CompileModule(listenerCtx, wasm)
	if err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("compile module: %w", err)
	}

	emit(EventInitializeCall, nil)
	mod, err := runtime.InstantiateModule(listenerCtx, compiled, modCfg)
	if err != nil {
		cleanup()
		var exitErr *sys.ExitError
		if errors.As(err, &exitErr) {
			emit(EventExit, map[string]any{"code": int(exitErr.ExitCode())})
		} else {
			emit(EventTrap, map[string]any{"reason": err.Error()})
		}
		return nil, events, err
	}

	// WithStartFunctions() suppresses *both* _start and _initialize. For a
	// reactor we need _initialize to run so the Go runtime is usable before
	// the reader invokes any export.
	if initFn := mod.ExportedFunction("_initialize"); initFn != nil {
		if _, err := initFn.Call(listenerCtx); err != nil {
			cleanup()
			emit(EventTrap, map[string]any{"reason": err.Error()})
			return nil, events, err
		}
	}
	emit(EventInstantiateOK, nil)

	inst := &Instance{
		runtime:   runtime,
		module:    mod,
		stdout:    stdout,
		stderr:    stderr,
		hostDirs:  hostDirs,
		cleanupFs: cleanupFs,
	}
	return inst, events, nil
}

// InvokeResult bundles the return values and any events emitted during one
// export call. Stdout/Stderr are the *delta* since the previous Invoke —
// each Invoke starts with fresh capture buffers.
type InvokeResult struct {
	Result  []uint64
	Events  []Event
	Stdout  string
	Stderr  string
	Trapped string
	Exit    *int
}

// Invoke calls a reactor export by name. Emits export_call / export_return
// events framing the call plus any wasi_call / stdout / stderr / trap events
// produced during execution. The instance remains alive; state is preserved.
func (i *Instance) Invoke(ctx context.Context, name string, params []uint64, onEvent func(Event)) (*InvokeResult, error) {
	i.invokeMu.Lock()
	defer i.invokeMu.Unlock()
	if i.closed {
		return nil, errors.New("instance is closed")
	}

	start := time.Now()
	var (
		evMu   sync.Mutex
		events []Event
	)
	emit := func(kind EventKind, payload map[string]any) {
		ev := Event{
			Kind:     kind,
			OffsetMS: time.Since(start).Milliseconds(),
			Payload:  payload,
		}
		evMu.Lock()
		events = append(events, ev)
		evMu.Unlock()
		if onEvent != nil {
			onEvent(ev)
		}
	}

	// Install a fresh capturing pair for this invocation. The module's
	// stdout writer was bound at instantiate time; we can't swap it out
	// mid-flight, so we route stdio through an indirection point that the
	// earlier-bound writers read from.
	//
	// In wazero v1.11 the simplest workable approach is to reinstall the
	// listener factory's emit for this invocation by wrapping our ctx, and
	// read the previously-bound stdout/stderr buffers at the end.
	listenerCtx := experimental.WithFunctionListenerFactory(ctx,
		experimental.FunctionListenerFactoryFunc(func(def api.FunctionDefinition) experimental.FunctionListener {
			if def.ModuleName() != "wasi_snapshot_preview1" {
				return nil
			}
			return &wasiCallListener{emit: emit, name: def.Name()}
		}))

	fn := i.module.ExportedFunction(name)
	if fn == nil {
		emit(EventTrap, map[string]any{"reason": "no such export", "name": name})
		return &InvokeResult{Events: events, Trapped: "no such export: " + name}, nil
	}

	emit(EventExportCall, map[string]any{"name": name, "params": params})
	out := &InvokeResult{}
	result, err := fn.Call(listenerCtx, params...)
	if err != nil {
		var exitErr *sys.ExitError
		if errors.As(err, &exitErr) {
			code := int(exitErr.ExitCode())
			out.Exit = &code
			emit(EventExit, map[string]any{"code": code})
		} else {
			out.Trapped = err.Error()
			emit(EventTrap, map[string]any{"reason": err.Error()})
		}
	} else {
		emit(EventExportReturn, map[string]any{"name": name, "result": result})
		out.Result = result
	}
	out.Events = events
	out.Stdout, out.Stderr = i.readAndResetCapture()
	return out, nil
}

// readAndResetCapture returns the bytes written since the previous call and
// resets the buffer so the next invocation's stdout/stderr is scoped to that
// call only — matching what the reader expects from a "call this function
// again" button press.
func (i *Instance) readAndResetCapture() (string, string) {
	return i.stdout.TakeBuffered(), i.stderr.TakeBuffered()
}

// ReadMemory snapshots a byte range from the instance's default linear
// memory. Returns (nil, false) when the range is out of bounds.
func (i *Instance) ReadMemory(offset, length uint32) ([]byte, bool) {
	i.invokeMu.Lock()
	defer i.invokeMu.Unlock()
	mem := i.module.Memory()
	if mem == nil {
		return nil, false
	}
	buf, ok := mem.Read(offset, length)
	if !ok {
		return nil, false
	}
	// Copy out — the returned slice aliases the guest memory, and the caller
	// encodes it into an HTTP response after the mutex drops.
	out := make([]byte, len(buf))
	copy(out, buf)
	return out, true
}

// MemorySize returns the current size of the default linear memory in bytes.
func (i *Instance) MemorySize() uint32 {
	i.invokeMu.Lock()
	defer i.invokeMu.Unlock()
	mem := i.module.Memory()
	if mem == nil {
		return 0
	}
	return mem.Size()
}

// Close releases the underlying runtime and cleans up any host scratch
// dirs materialized for writable preopens. Safe to call multiple times.
func (i *Instance) Close() error {
	var err error
	i.closeOnce.Do(func() {
		i.closed = true
		if i.module != nil {
			_ = i.module.Close(context.Background())
		}
		if i.runtime != nil {
			err = i.runtime.Close(context.Background())
		}
		if i.cleanupFs != nil {
			i.cleanupFs()
		}
	})
	return err
}

// HostDirs returns the guest-path → host-path map for writable preopens.
// Handlers use this to read guest writes back out of the scratch dir.
func (i *Instance) HostDirs() map[string]string {
	out := make(map[string]string, len(i.hostDirs))
	for k, v := range i.hostDirs {
		out[k] = v
	}
	return out
}

// ExportInfo describes one exported function in enough detail for the UI to
// render parameter inputs. Types are the raw WebAssembly value-type names
// ("i32", "i64", "f32", "f64"); the frontend interprets them as numeric
// kinds when building input fields.
type ExportInfo struct {
	Name    string   `json:"name"`
	Params  []string `json:"params"`
	Results []string `json:"results"`
}

// ExportedFunctions returns the user-defined exports, filtered of the WASI
// lifecycle entrypoints, so the frontend can render one button per export
// with the right number of parameter inputs.
func (i *Instance) ExportedFunctions() []ExportInfo {
	out := make([]ExportInfo, 0)
	for name, def := range i.module.ExportedFunctionDefinitions() {
		if name == "_initialize" || name == "_start" {
			continue
		}
		out = append(out, ExportInfo{
			Name:    name,
			Params:  valueTypeNames(def.ParamTypes()),
			Results: valueTypeNames(def.ResultTypes()),
		})
	}
	return out
}

func valueTypeNames(vs []api.ValueType) []string {
	names := make([]string, 0, len(vs))
	for _, v := range vs {
		names = append(names, api.ValueTypeName(v))
	}
	return names
}

// buildModuleConfig is extracted from Run so Instance can share it.
// Returns the config, a map of guest→host scratch paths for writable
// preopens (so the caller can read them back later), and a cleanup
// closure that removes any materialized host dirs.
func buildModuleConfig(cfg RunConfig, stdout, stderr *eventCapturingWriter) (wazero.ModuleConfig, map[string]string, func(), error) {
	modCfg := wazero.NewModuleConfig().
		WithName("").
		WithStdout(stdout).
		WithStderr(stderr).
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
		modCfg = modCfg.WithRandSource(zeroReader{})
	}

	hostDirs := map[string]string{}
	var createdDirs []string
	cleanup := func() {
		for _, dir := range createdDirs {
			_ = os.RemoveAll(dir)
		}
	}

	if len(cfg.Preopens) > 0 {
		fsCfg := wazero.NewFSConfig()
		for _, p := range cfg.Preopens {
			switch {
			case len(p.Files) > 0 && p.Writable:
				// Materialize into a host temp dir so the guest's writes
				// survive the mount boundary. Tracked for cleanup and for
				// post-run inspection by the caller.
				dir, err := os.MkdirTemp("", "textbook-preopen-*")
				if err != nil {
					cleanup()
					return modCfg, nil, nil, fmt.Errorf("mktemp preopen: %w", err)
				}
				createdDirs = append(createdDirs, dir)
				for name, contents := range p.Files {
					if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o644); err != nil {
						cleanup()
						return modCfg, nil, nil, fmt.Errorf("seed preopen %s: %w", name, err)
					}
				}
				hostDirs[p.Guest] = dir
				fsCfg = fsCfg.WithDirMount(dir, p.Guest)
			case len(p.Files) > 0:
				mapfs := make(fstest.MapFS, len(p.Files))
				for name, contents := range p.Files {
					mapfs[name] = &fstest.MapFile{Data: []byte(contents)}
				}
				fsCfg = fsCfg.WithFSMount(mapfs, p.Guest)
			case p.Host != "" && p.ReadOnly:
				fsCfg = fsCfg.WithReadOnlyDirMount(p.Host, p.Guest)
			case p.Host != "":
				fsCfg = fsCfg.WithDirMount(p.Host, p.Guest)
			}
		}
		modCfg = modCfg.WithFSConfig(fsCfg)
	}
	return modCfg, hostDirs, cleanup, nil
}
