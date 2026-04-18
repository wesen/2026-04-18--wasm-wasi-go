// Package sizemap attributes the byte size of a compiled .wasm to Go
// packages by walking the code section (function body sizes) and the
// `name` custom section (function index -> symbol name). `go tool nm`
// does not recognize Go-produced wasm as an object file, so we parse
// the binary directly — which is also more honest: the book teaches
// that these size numbers come from the wasm module itself, not from
// a proprietary introspection tool.
package sizemap

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"
)

type Bucket struct {
	Package string `json:"package"`
	Bytes   int64  `json:"bytes"`
	Count   int    `json:"count"`
}

type Report struct {
	TotalBytes      int64    `json:"totalBytes"`
	CodeBytes       int64    `json:"codeBytes"`
	AttributedBytes int64    `json:"attributedBytes"`
	Buckets         []Bucket `json:"buckets"`
	UserBytes       int64    `json:"userBytes"`
	RuntimeBytes    int64    `json:"runtimeBytes"`
	UnnamedBytes    int64    `json:"unnamedBytes"`
}

// Attribute parses `wasm` and returns a per-package size report.
func Attribute(_ context.Context, wasm []byte) (*Report, error) {
	p, err := parseWasm(wasm)
	if err != nil {
		return nil, err
	}

	byPkg := make(map[string]*Bucket)
	var attributed, unnamed int64
	for i, size := range p.funcBodySizes {
		// Function index = importedFuncCount + i (imports come first).
		fnIndex := uint32(p.importedFuncCount) + uint32(i)
		name := p.funcNames[fnIndex]
		if name == "" {
			unnamed += size
			continue
		}
		pkg := packageOf(name)
		if pkg == "" {
			unnamed += size
			continue
		}
		attributed += size
		b, ok := byPkg[pkg]
		if !ok {
			b = &Bucket{Package: pkg}
			byPkg[pkg] = b
		}
		b.Bytes += size
		b.Count++
	}

	buckets := make([]Bucket, 0, len(byPkg))
	var userBytes, runtimeBytes int64
	for _, b := range byPkg {
		buckets = append(buckets, *b)
		if isRuntimeLike(b.Package) {
			runtimeBytes += b.Bytes
		} else {
			userBytes += b.Bytes
		}
	}
	sort.Slice(buckets, func(i, j int) bool { return buckets[i].Bytes > buckets[j].Bytes })

	return &Report{
		TotalBytes:      int64(len(wasm)),
		CodeBytes:       p.codeSectionPayloadSize,
		AttributedBytes: attributed,
		Buckets:         buckets,
		UserBytes:       userBytes,
		RuntimeBytes:    runtimeBytes,
		UnnamedBytes:    unnamed,
	}, nil
}

type parsed struct {
	importedFuncCount      int
	funcBodySizes          []int64
	funcNames              map[uint32]string
	codeSectionPayloadSize int64
}

func parseWasm(wasm []byte) (*parsed, error) {
	if len(wasm) < 8 || string(wasm[:4]) != "\x00asm" {
		return nil, errors.New("not a wasm binary")
	}
	_ = binary.LittleEndian.Uint32(wasm[4:8])

	out := &parsed{funcNames: map[uint32]string{}}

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
			return nil, fmt.Errorf("section %d overruns", secID)
		}
		body := wasm[bodyStart:bodyEnd]

		switch secID {
		case 2: // import
			if err := parseImportSection(body, out); err != nil {
				return nil, fmt.Errorf("import section: %w", err)
			}
		case 10: // code
			out.codeSectionPayloadSize = int64(bodyEnd - bodyStart)
			if err := parseCodeSection(body, out); err != nil {
				return nil, fmt.Errorf("code section: %w", err)
			}
		case 0: // custom (name is one)
			if err := parseCustomSection(body, out); err != nil {
				return nil, fmt.Errorf("custom section: %w", err)
			}
		}
		cursor = bodyEnd
	}
	return out, nil
}

func parseImportSection(body []byte, out *parsed) error {
	count, n, err := uvarint(body)
	if err != nil {
		return err
	}
	p := n
	for i := uint64(0); i < count; i++ {
		// module name
		mLen, nn, err := uvarint(body[p:])
		if err != nil {
			return err
		}
		p += nn + int(mLen)
		// import name
		iLen, nn, err := uvarint(body[p:])
		if err != nil {
			return err
		}
		p += nn + int(iLen)
		if p >= len(body) {
			return errors.New("truncated import")
		}
		kind := body[p]
		p++
		switch kind {
		case 0x00: // func: typeidx uvarint
			_, nn, err = uvarint(body[p:])
			if err != nil {
				return err
			}
			p += nn
			out.importedFuncCount++
		case 0x01: // table: reftype + limits
			if p >= len(body) {
				return errors.New("truncated table import")
			}
			p++ // reftype
			if p >= len(body) {
				return errors.New("truncated table limits flag")
			}
			flag := body[p]
			p++
			_, nn, err = uvarint(body[p:])
			if err != nil {
				return err
			}
			p += nn
			if flag == 0x01 {
				_, nn, err = uvarint(body[p:])
				if err != nil {
					return err
				}
				p += nn
			}
		case 0x02: // memory: limits
			if p >= len(body) {
				return errors.New("truncated memory limits flag")
			}
			flag := body[p]
			p++
			_, nn, err = uvarint(body[p:])
			if err != nil {
				return err
			}
			p += nn
			if flag&0x01 != 0 {
				_, nn, err = uvarint(body[p:])
				if err != nil {
					return err
				}
				p += nn
			}
		case 0x03: // global: valtype + mut
			if p+2 > len(body) {
				return errors.New("truncated global import")
			}
			p += 2
		default:
			return fmt.Errorf("unknown import kind 0x%x", kind)
		}
	}
	return nil
}

func parseCodeSection(body []byte, out *parsed) error {
	count, n, err := uvarint(body)
	if err != nil {
		return err
	}
	p := n
	for i := uint64(0); i < count; i++ {
		bodySize, nn, err := uvarint(body[p:])
		if err != nil {
			return err
		}
		// The body size uvarint plus the body itself make up the function's
		// on-disk footprint in the code section. Use bodySize for attribution
		// — the body bytes are what actually encode the function's logic.
		out.funcBodySizes = append(out.funcBodySizes, int64(bodySize))
		p += nn + int(bodySize)
	}
	return nil
}

func parseCustomSection(body []byte, out *parsed) error {
	nameLen, n, err := uvarint(body)
	if err != nil {
		return err
	}
	if int(nameLen) > len(body)-n {
		return errors.New("custom section name truncated")
	}
	customName := string(body[n : n+int(nameLen)])
	payload := body[n+int(nameLen):]
	if customName != "name" {
		return nil
	}
	return parseNameCustom(payload, out)
}

// parseNameCustom walks the WebAssembly "name" custom section, looking for
// subsection 1 (function names).
func parseNameCustom(payload []byte, out *parsed) error {
	p := 0
	for p < len(payload) {
		if p+1 > len(payload) {
			return errors.New("truncated name subsection id")
		}
		subID := payload[p]
		p++
		subSize, n, err := uvarint(payload[p:])
		if err != nil {
			return err
		}
		p += n
		subEnd := p + int(subSize)
		if subEnd > len(payload) {
			return errors.New("name subsection truncated")
		}
		if subID == 1 { // function names
			if err := parseFunctionNameMap(payload[p:subEnd], out); err != nil {
				return err
			}
		}
		p = subEnd
	}
	return nil
}

func parseFunctionNameMap(body []byte, out *parsed) error {
	count, n, err := uvarint(body)
	if err != nil {
		return err
	}
	p := n
	for i := uint64(0); i < count; i++ {
		idx, nn, err := uvarint(body[p:])
		if err != nil {
			return err
		}
		p += nn
		nameLen, nn, err := uvarint(body[p:])
		if err != nil {
			return err
		}
		p += nn
		if p+int(nameLen) > len(body) {
			return errors.New("truncated function name")
		}
		out.funcNames[uint32(idx)] = string(body[p : p+int(nameLen)])
		p += int(nameLen)
	}
	return nil
}

// packageOf extracts a Go package path from a linker symbol name.
//
//	"runtime.mallocgc"              -> "runtime"
//	"fmt.Println"                   -> "fmt"
//	"github.com/x/y.Func"           -> "github.com/x/y"
//	"github.com/x/y.(*T).M"         -> "github.com/x/y"
//	"type:.eq.runtime._type"        -> ""  (skipped)
func packageOf(sym string) string {
	if strings.HasPrefix(sym, "go:") || strings.HasPrefix(sym, "type:") ||
		strings.HasPrefix(sym, "gofile:") || strings.HasPrefix(sym, "$") {
		return ""
	}
	// Strip decorative prefixes.
	for _, prefix := range []string{"type.", "gc."} {
		if strings.HasPrefix(sym, prefix) {
			sym = sym[len(prefix):]
			break
		}
	}
	slash := strings.LastIndex(sym, "/")
	rest := sym[slash+1:]
	dot := strings.Index(rest, ".")
	if dot < 0 {
		return ""
	}
	return normalizePackage(sym[:slash+1+dot])
}

// normalizePackage undoes the Go linker's wasm-name mangling so
// "internal_runtime_maps" renders as "internal/runtime/maps".
// Only applies to recognized standard-library prefixes — user packages
// with underscores in their names stay untouched.
func normalizePackage(pkg string) string {
	for _, prefix := range []string{"internal_", "runtime_"} {
		if strings.HasPrefix(pkg, prefix) && !strings.Contains(pkg, "/") {
			head := strings.TrimSuffix(prefix, "_")
			return head + "/" + strings.ReplaceAll(pkg[len(prefix):], "_", "/")
		}
	}
	return pkg
}

func isRuntimeLike(pkg string) bool {
	switch pkg {
	case "runtime", "reflect":
		return true
	}
	if strings.HasPrefix(pkg, "runtime/") {
		return true
	}
	if strings.HasPrefix(pkg, "internal/") {
		return true
	}
	return false
}

// uvarint decodes a WebAssembly LEB128 unsigned integer.
func uvarint(buf []byte) (uint64, int, error) {
	var x uint64
	var s uint
	for i, b := range buf {
		if i >= 10 {
			return 0, 0, errors.New("uvarint too long")
		}
		if b < 0x80 {
			return x | uint64(b)<<s, i + 1, nil
		}
		x |= uint64(b&0x7f) << s
		s += 7
	}
	return 0, 0, errors.New("uvarint truncated")
}
