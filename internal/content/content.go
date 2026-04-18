// Package content loads chapter bundles embedded into the server binary.
// Each chapter is a directory under chapters/ containing:
//
//	meta.json        — slug, title, part number, order, summary
//	intro.md         — short explainer the reader sees above the panes
//	starter.go       — the Go source the reader starts with
//	host.json        — default host config (target, buildMode, capability toggles,
//	                   args/env, preopens)
//	invariants.json  — post-compile/post-run assertions, exercised by CI so the
//	                   book's claims stay true as the Go toolchain evolves
package content

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/wesen/wasm-wasi-go-textbook/internal/runwasm"
)

//go:embed chapters
var chaptersFS embed.FS

// Meta is serialized to the frontend for both the table of contents and the
// chapter page header. "Part" / "Order" give the ToC a stable sort even if
// slugs stop being numeric.
type Meta struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Part    int    `json:"part"`
	Order   int    `json:"order"`
	Summary string `json:"summary"`
}

// HostDefaults mirrors the HostConfig the frontend sends on /api/run/stream,
// so a chapter's host.json can preload the reader's capability grants.
type HostDefaults struct {
	Target      string            `json:"target"`      // "wasip1" | "js"
	BuildMode   string            `json:"buildMode"`   // "command" | "reactor"
	AllowStdout bool              `json:"allowStdout"`
	AllowStderr bool              `json:"allowStderr"`
	AllowClock  bool              `json:"allowClock"`
	AllowRandom bool              `json:"allowRandom"`
	Args        []string          `json:"args,omitempty"`
	Env         map[string]string `json:"env,omitempty"`
	Preopens    []runwasm.Preopen `json:"preopens,omitempty"`
}

// Invariants is asserted by the test suite after compile+run. "Claims"
// (expectations) are listed so the pedagogical text stays honest if
// the Go toolchain's output changes.
type Invariants struct {
	ExpectCompileSuccess     bool     `json:"expectCompileSuccess"`
	ExpectExports            []string `json:"expectExports,omitempty"`
	ExpectImportNamespaces   []string `json:"expectImportNamespaces,omitempty"`
	MinBytes                 int      `json:"minBytes,omitempty"`
	MaxBytes                 int      `json:"maxBytes,omitempty"`
	RunExpectStdoutContains  string   `json:"runExpectStdoutContains,omitempty"`
	RunExpectStdoutAbsent    string   `json:"runExpectStdoutAbsent,omitempty"`
	RunExpectExitCode        *int     `json:"runExpectExitCode,omitempty"`
	ReactorExpectExports     []string `json:"reactorExpectExports,omitempty"`
	ReactorInvokeReturns     []ReactorInvokeAssertion `json:"reactorInvokeReturns,omitempty"`
}

type ReactorInvokeAssertion struct {
	Name   string   `json:"name"`
	Params []uint64 `json:"params,omitempty"`
	Expect []int64  `json:"expect"`
}

// Chapter bundles what the HTTP layer and the content-CI loop need at once.
// StarterGo is the single-file shorthand (chapters with exactly one
// starter.go file). StarterFiles is populated when the chapter ships a
// starter/ subdirectory with multiple .go files — e.g. case studies that
// split the example across files for readability.
type Chapter struct {
	Meta         Meta              `json:"meta"`
	IntroMD      string            `json:"introMd"`
	StarterGo    string            `json:"starterGo,omitempty"`
	StarterFiles map[string]string `json:"starterFiles,omitempty"`
	Host         HostDefaults      `json:"host"`
	Invariants   Invariants        `json:"-"`
}

// Load walks the embedded FS and returns all chapters sorted by (Part, Order).
func Load() ([]*Chapter, error) {
	entries, err := fs.ReadDir(chaptersFS, "chapters")
	if err != nil {
		return nil, fmt.Errorf("read chapters: %w", err)
	}
	var out []*Chapter
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		ch, err := loadOne(e.Name())
		if err != nil {
			return nil, fmt.Errorf("chapter %q: %w", e.Name(), err)
		}
		out = append(out, ch)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Meta.Part != out[j].Meta.Part {
			return out[i].Meta.Part < out[j].Meta.Part
		}
		return out[i].Meta.Order < out[j].Meta.Order
	})
	return out, nil
}

func loadOne(dir string) (*Chapter, error) {
	read := func(name string) ([]byte, error) {
		return fs.ReadFile(chaptersFS, path.Join("chapters", dir, name))
	}
	metaRaw, err := read("meta.json")
	if err != nil {
		return nil, fmt.Errorf("meta.json: %w", err)
	}
	var meta Meta
	if err := json.Unmarshal(metaRaw, &meta); err != nil {
		return nil, fmt.Errorf("meta.json decode: %w", err)
	}
	if meta.Slug == "" {
		meta.Slug = dir
	}
	intro, err := read("intro.md")
	if err != nil {
		intro = []byte{}
	}

	// Multi-file starter: presence of chapters/<slug>/starter/ directory.
	// Falls through to the single-file path if the dir isn't there.
	starterFiles := map[string]string{}
	subdir := path.Join("chapters", dir, "starter")
	if entries, err := fs.ReadDir(chaptersFS, subdir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
				continue
			}
			b, err := fs.ReadFile(chaptersFS, path.Join(subdir, e.Name()))
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", e.Name(), err)
			}
			starterFiles[e.Name()] = string(b)
		}
	}
	var starter []byte
	if len(starterFiles) == 0 {
		starter, err = read("starter.go")
		if err != nil {
			return nil, fmt.Errorf("starter.go: %w", err)
		}
	}
	hostRaw, err := read("host.json")
	if err != nil {
		return nil, fmt.Errorf("host.json: %w", err)
	}
	var host HostDefaults
	if err := json.Unmarshal(hostRaw, &host); err != nil {
		return nil, fmt.Errorf("host.json decode: %w", err)
	}
	invRaw, err := read("invariants.json")
	if err != nil {
		return nil, fmt.Errorf("invariants.json: %w", err)
	}
	var inv Invariants
	if err := json.Unmarshal(invRaw, &inv); err != nil {
		return nil, fmt.Errorf("invariants.json decode: %w", err)
	}
	ch := &Chapter{
		Meta:       meta,
		IntroMD:    string(intro),
		Host:       host,
		Invariants: inv,
	}
	if len(starterFiles) > 0 {
		ch.StarterFiles = starterFiles
	} else {
		ch.StarterGo = string(starter)
	}
	return ch, nil
}

// Index is the lightweight view sent on GET /api/chapters.
type Index struct {
	Chapters []Meta `json:"chapters"`
}

// BuildIndex returns the Meta list with a stable order. Omits IntroMD /
// StarterGo / Invariants; those arrive via the per-chapter endpoint.
func BuildIndex(chs []*Chapter) Index {
	out := Index{Chapters: make([]Meta, 0, len(chs))}
	for _, c := range chs {
		out.Chapters = append(out.Chapters, c.Meta)
	}
	return out
}

// BySlug looks up a chapter; returns nil if not found.
func BySlug(chs []*Chapter, slug string) *Chapter {
	// Allow callers to pass either the raw slug or a URL-safe variant.
	slug = strings.TrimSpace(slug)
	for _, c := range chs {
		if c.Meta.Slug == slug {
			return c
		}
	}
	return nil
}
