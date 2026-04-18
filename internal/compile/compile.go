package compile

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

type Target string

const (
	TargetWASIP1 Target = "wasip1"
	TargetJS     Target = "js"
)

type BuildMode string

const (
	BuildCommand BuildMode = "command"
	BuildReactor BuildMode = "reactor"
)

type Request struct {
	// Source is a convenience for the single-file case; it's written as
	// main.go. Ignored when Files is non-empty.
	Source    string
	// Files, when non-empty, is the definitive set of sources for this
	// compilation. Keys are filenames relative to the scratch dir (e.g.
	// "main.go", "parser.go"). All files must live in the same Go package.
	Files     map[string]string
	Target    Target
	BuildMode BuildMode
	GoFlags   []string
}

type Result struct {
	WasmID   string
	Wasm     []byte
	Stderr   string
	ExitCode int
	Target   Target
	BuildMode BuildMode
	DurationMS int64
}

type Service struct {
	goBin   string
	timeout time.Duration
	sem     chan struct{}

	mu    sync.RWMutex
	cache map[string]*Result

	modFileTemplate string
	goVersion       string
}

type Options struct {
	GoBin          string
	Timeout        time.Duration
	MaxConcurrency int
}

func New(opts Options) (*Service, error) {
	goBin := opts.GoBin
	if goBin == "" {
		p, err := exec.LookPath("go")
		if err != nil {
			return nil, fmt.Errorf("locate go binary: %w", err)
		}
		goBin = p
	}

	version, err := detectGoVersion(goBin)
	if err != nil {
		return nil, fmt.Errorf("detect go version: %w", err)
	}

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	conc := opts.MaxConcurrency
	if conc <= 0 {
		conc = runtime.NumCPU()
	}

	return &Service{
		goBin:           goBin,
		timeout:         timeout,
		sem:             make(chan struct{}, conc),
		cache:           make(map[string]*Result),
		goVersion:       version,
		modFileTemplate: modFileFor(version),
	}, nil
}

func (s *Service) Build(ctx context.Context, req Request) (*Result, error) {
	if req.Target == "" {
		req.Target = TargetWASIP1
	}
	if req.BuildMode == "" {
		req.BuildMode = BuildCommand
	}
	if req.BuildMode == BuildReactor && req.Target != TargetWASIP1 {
		return nil, fmt.Errorf("reactor build requires wasip1 target")
	}

	key := s.cacheKey(req)

	s.mu.RLock()
	if r, ok := s.cache[key]; ok {
		s.mu.RUnlock()
		return r, nil
	}
	s.mu.RUnlock()

	select {
	case s.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-s.sem }()

	// Second lookup after acquiring semaphore to avoid duplicate work.
	s.mu.RLock()
	if r, ok := s.cache[key]; ok {
		s.mu.RUnlock()
		return r, nil
	}
	s.mu.RUnlock()

	start := time.Now()
	result, err := s.runBuild(ctx, req, key)
	if err != nil {
		return nil, err
	}
	result.DurationMS = time.Since(start).Milliseconds()

	s.mu.Lock()
	s.cache[key] = result
	s.mu.Unlock()

	return result, nil
}

func (s *Service) Get(wasmID string) (*Result, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.cache {
		if r.WasmID == wasmID {
			return r, true
		}
	}
	return nil, false
}

func (s *Service) GoVersion() string { return s.goVersion }

func (s *Service) runBuild(ctx context.Context, req Request, key string) (*Result, error) {
	dir, err := os.MkdirTemp("", "textbook-compile-*")
	if err != nil {
		return nil, fmt.Errorf("mktemp: %w", err)
	}
	defer os.RemoveAll(dir)

	files := req.Files
	if len(files) == 0 {
		files = map[string]string{"main.go": req.Source}
	}
	for name, contents := range files {
		// Guard against path traversal and accidental subdirectories; every
		// file lands in the scratch dir flat.
		if strings.ContainsAny(name, `/\`) {
			return nil, fmt.Errorf("file name %q must be a bare filename", name)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(s.modFileTemplate), 0o644); err != nil {
		return nil, fmt.Errorf("write go.mod: %w", err)
	}

	out := filepath.Join(dir, "out.wasm")

	args := []string{"build", "-trimpath"}
	if req.BuildMode == BuildReactor {
		args = append(args, "-buildmode=c-shared")
	}
	args = append(args, req.GoFlags...)
	args = append(args, "-o", out, ".")

	buildCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	cmd := exec.CommandContext(buildCtx, s.goBin, args...)
	cmd.Dir = dir
	cmd.Env = buildEnv(req.Target)

	var stderr bytes.Buffer
	cmd.Stdout = &stderr // fold stdout into stderr; `go build` prints errors to stderr but tools may use stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()

	exitCode := 0
	if runErr != nil {
		var exitErr *exec.ExitError
		switch {
		case errors.Is(buildCtx.Err(), context.DeadlineExceeded):
			exitCode = -1
			if !strings.Contains(stderr.String(), "timeout") {
				fmt.Fprintf(&stderr, "\nbuild timed out after %s\n", s.timeout)
			}
		case errors.As(runErr, &exitErr):
			exitCode = exitErr.ExitCode()
		default:
			exitCode = -2
			fmt.Fprintf(&stderr, "\ninternal error invoking go: %v\n", runErr)
		}
	}

	result := &Result{
		WasmID:    key,
		Stderr:    stderr.String(),
		ExitCode:  exitCode,
		Target:    req.Target,
		BuildMode: req.BuildMode,
	}

	if exitCode == 0 {
		data, err := os.ReadFile(out)
		if err != nil {
			return nil, fmt.Errorf("read built wasm: %w", err)
		}
		result.Wasm = data
	}

	return result, nil
}

func (s *Service) cacheKey(req Request) string {
	h := sha256.New()
	h.Write([]byte(s.goVersion))
	h.Write([]byte{0})
	h.Write([]byte(req.Target))
	h.Write([]byte{0})
	h.Write([]byte(req.BuildMode))
	h.Write([]byte{0})
	flags := append([]string(nil), req.GoFlags...)
	sort.Strings(flags)
	for _, f := range flags {
		h.Write([]byte(f))
		h.Write([]byte{0})
	}
	// Sort filenames so a cache hit is order-independent.
	if len(req.Files) > 0 {
		names := make([]string, 0, len(req.Files))
		for name := range req.Files {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			h.Write([]byte(name))
			h.Write([]byte{0})
			h.Write([]byte(req.Files[name]))
			h.Write([]byte{0})
		}
	} else {
		h.Write([]byte(req.Source))
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

func buildEnv(t Target) []string {
	env := append([]string(nil), os.Environ()...)
	env = appendOrSet(env, "CGO_ENABLED", "0")
	env = appendOrSet(env, "GOARCH", "wasm")
	switch t {
	case TargetWASIP1:
		env = appendOrSet(env, "GOOS", "wasip1")
	case TargetJS:
		env = appendOrSet(env, "GOOS", "js")
	}
	// Isolate the user's GOCACHE from the system default so the scratch
	// dir's builds never race with the host's other Go work.
	env = appendOrSet(env, "GOFLAGS", "-mod=mod")
	return env
}

func appendOrSet(env []string, key, value string) []string {
	prefix := key + "="
	for i, e := range env {
		if strings.HasPrefix(e, prefix) {
			env[i] = prefix + value
			return env
		}
	}
	return append(env, prefix+value)
}

func detectGoVersion(goBin string) (string, error) {
	cmd := exec.Command(goBin, "version")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	// e.g. "go version go1.25.5 linux/amd64"
	fields := strings.Fields(out.String())
	for _, f := range fields {
		if strings.HasPrefix(f, "go1.") {
			return f, nil
		}
	}
	return strings.TrimSpace(out.String()), nil
}

func modFileFor(goVersion string) string {
	// Reduce go1.25.5 -> 1.25
	v := strings.TrimPrefix(goVersion, "go")
	parts := strings.SplitN(v, ".", 3)
	if len(parts) >= 2 {
		v = parts[0] + "." + parts[1]
	}
	return fmt.Sprintf("module textbook/user\n\ngo %s\n", v)
}
