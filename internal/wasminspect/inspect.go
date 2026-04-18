// Package wasminspect derives a structural view of a .wasm binary suitable
// for the book's "compiled module" pane: sections with their offsets and
// sizes, imports grouped by module namespace, exports, memories, and the
// optional start index. It mixes two data sources: a minimal binary parser
// that walks the section headers (so section sizes are byte-accurate), and
// wazero's CompiledModule introspection (so import/export signatures are
// type-accurate without re-implementing the validator).
package wasminspect

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

type Section struct {
	ID      byte   `json:"id"`
	Name    string `json:"name"`
	Offset  int    `json:"offset"`
	Size    int    `json:"size"`
	PctSize float64 `json:"pctSize"`
}

type Import struct {
	Module string `json:"module"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`   // "func" | "memory" | "table" | "global"
	Signature string `json:"signature,omitempty"`
}

type Export struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Signature string `json:"signature,omitempty"`
}

type Memory struct {
	Min uint32 `json:"min"`
	Max uint32 `json:"max"`
	HasMax bool `json:"hasMax"`
}

type Module struct {
	TotalBytes int       `json:"totalBytes"`
	Sections   []Section `json:"sections"`
	Imports    []Import  `json:"imports"`
	Exports    []Export  `json:"exports"`
	Memories   []Memory  `json:"memories"`
	// Grouped import/export counts by module namespace, useful for the pane.
	ImportNamespaces map[string]int `json:"importNamespaces"`
}

// Inspect parses a .wasm binary and returns a Module view.
func Inspect(ctx context.Context, wasm []byte) (*Module, error) {
	sections, err := parseSections(wasm)
	if err != nil {
		return nil, err
	}
	total := len(wasm)
	for i := range sections {
		if total > 0 {
			sections[i].PctSize = float64(sections[i].Size) / float64(total) * 100
		}
	}

	rt := wazero.NewRuntime(ctx)
	defer rt.Close(context.Background())
	compiled, err := rt.CompileModule(ctx, wasm)
	if err != nil {
		return nil, fmt.Errorf("compile for inspect: %w", err)
	}

	imports := make([]Import, 0)
	namespaces := make(map[string]int)
	for _, f := range compiled.ImportedFunctions() {
		mod, name, _ := f.Import()
		imports = append(imports, Import{
			Module:    mod,
			Name:      name,
			Kind:      "func",
			Signature: signatureOf(f),
		})
		namespaces[mod]++
	}
	for _, m := range compiled.ImportedMemories() {
		mod, name, _ := m.Import()
		imports = append(imports, Import{Module: mod, Name: name, Kind: "memory"})
		namespaces[mod]++
	}
	sort.Slice(imports, func(i, j int) bool {
		if imports[i].Module != imports[j].Module {
			return imports[i].Module < imports[j].Module
		}
		return imports[i].Name < imports[j].Name
	})

	exports := make([]Export, 0)
	for name, f := range compiled.ExportedFunctions() {
		exports = append(exports, Export{
			Name:      name,
			Kind:      "func",
			Signature: signatureOf(f),
		})
	}
	for name := range compiled.ExportedMemories() {
		exports = append(exports, Export{Name: name, Kind: "memory"})
	}
	sort.Slice(exports, func(i, j int) bool { return exports[i].Name < exports[j].Name })

	memories := make([]Memory, 0, len(compiled.ImportedMemories())+len(compiled.ExportedMemories()))
	for _, m := range compiled.ExportedMemories() {
		memories = append(memories, memoryOf(m))
	}
	for _, m := range compiled.ImportedMemories() {
		memories = append(memories, memoryOf(m))
	}

	return &Module{
		TotalBytes:       total,
		Sections:         sections,
		Imports:          imports,
		Exports:          exports,
		Memories:         memories,
		ImportNamespaces: namespaces,
	}, nil
}

func signatureOf(f api.FunctionDefinition) string {
	params := f.ParamTypes()
	results := f.ResultTypes()
	return fmt.Sprintf("(%s) -> (%s)", valueTypes(params), valueTypes(results))
}

func valueTypes(vs []api.ValueType) string {
	if len(vs) == 0 {
		return ""
	}
	out := ""
	for i, v := range vs {
		if i > 0 {
			out += ","
		}
		out += api.ValueTypeName(v)
	}
	return out
}

func memoryOf(m api.MemoryDefinition) Memory {
	min := m.Min()
	maxVal, hasMax := m.Max()
	return Memory{Min: min, Max: maxVal, HasMax: hasMax}
}

// --- binary section parser ---

var wasmMagic = []byte{0x00, 0x61, 0x73, 0x6d}

var sectionNames = map[byte]string{
	0:  "custom",
	1:  "type",
	2:  "import",
	3:  "function",
	4:  "table",
	5:  "memory",
	6:  "global",
	7:  "export",
	8:  "start",
	9:  "element",
	10: "code",
	11: "data",
	12: "data count",
}

func parseSections(wasm []byte) ([]Section, error) {
	if len(wasm) < 8 {
		return nil, errors.New("wasm: too short")
	}
	if string(wasm[:4]) != string(wasmMagic) {
		return nil, errors.New("wasm: bad magic")
	}
	// Version is at wasm[4:8].
	_ = binary.LittleEndian.Uint32(wasm[4:8])

	var out []Section
	cursor := 8
	for cursor < len(wasm) {
		secID := wasm[cursor]
		cursor++
		size, n, err := uvarint(wasm[cursor:])
		if err != nil {
			return nil, fmt.Errorf("section size at %d: %w", cursor, err)
		}
		bodyStart := cursor + n
		bodyEnd := bodyStart + int(size)
		if bodyEnd > len(wasm) {
			return nil, fmt.Errorf("section %d body overruns (start=%d size=%d len=%d)", secID, bodyStart, size, len(wasm))
		}

		name := sectionNames[secID]
		if name == "" {
			name = fmt.Sprintf("section-%d", secID)
		}
		// Custom section name is a uvarint-length prefixed string at the body start.
		if secID == 0 {
			nameLen, nn, err := uvarint(wasm[bodyStart:bodyEnd])
			if err == nil && int(nameLen) <= bodyEnd-bodyStart-nn {
				customName := string(wasm[bodyStart+nn : bodyStart+nn+int(nameLen)])
				name = "custom:" + customName
			}
		}

		out = append(out, Section{
			ID:     secID,
			Name:   name,
			Offset: cursor - 1, // include the ID byte
			Size:   n + int(size) + 1,
		})
		cursor = bodyEnd
	}
	return out, nil
}

// uvarint decodes a LEB128 unsigned integer (wasm encoding).
func uvarint(buf []byte) (uint64, int, error) {
	var x uint64
	var s uint
	for i, b := range buf {
		if i >= 10 {
			return 0, 0, errors.New("uvarint: too long")
		}
		if b < 0x80 {
			return x | uint64(b)<<s, i + 1, nil
		}
		x |= uint64(b&0x7f) << s
		s += 7
	}
	return 0, 0, errors.New("uvarint: truncated")
}
