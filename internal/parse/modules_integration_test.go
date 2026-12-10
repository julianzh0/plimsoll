//go:build integration

package parse

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/sys"
)

// TestIntegrationGrammarsReachOnlyTheFailingHost checks, on the runtime New builds, that the embedded grammars import
// only the host functions failingHost offers, and that each of them, called across wazero's guest-host boundary as a
// grammar calls it, answers with a failure.
func TestIntegrationGrammarsReachOnlyTheFailingHost(t *testing.T) {
	ctx := context.Background()
	p, err := New(ctx)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	t.Cleanup(p.Close)
	const host = "wasi_snapshot_preview1"
	defs := p.runtime.Module(host).ExportedFunctionDefinitions()
	offered := slices.Sorted(maps.Keys(defs))
	if want := []string{"fd_close", "fd_seek", "fd_write", "proc_exit"}; !slices.Equal(offered, want) {
		t.Fatalf("exports of the %s host = %v, want %v", host, offered, want)
	}
	for _, name := range Grammars() {
		bytes, err := moduleBytes(name)
		if err != nil {
			t.Fatalf("moduleBytes(%s) error = %v", name, err)
		}
		compiled, err := p.runtime.CompileModule(ctx, bytes)
		if err != nil {
			t.Fatalf("CompileModule(%s) error = %v", name, err)
		}
		for _, f := range compiled.ImportedFunctions() {
			if module, field, _ := f.Import(); module != host || !slices.Contains(offered, field) {
				t.Errorf("%s imports %s.%s, want only one of %s.%v", name, module, field, host, offered)
			}
		}
	}
	guest, err := p.runtime.Instantiate(ctx, reexporting(host, offered, defs))
	if err != nil {
		t.Fatalf("Instantiate(guest of %s) error = %v", host, err)
	}
	for _, field := range []string{"fd_close", "fd_seek", "fd_write"} {
		got, err := guest.ExportedFunction(field).Call(ctx, make([]uint64, len(defs[field].ParamTypes()))...)
		if err != nil || len(got) != 1 || got[0] != badFileDescriptor {
			t.Errorf("%s(...) = %v, %v, want [%d], nil", field, got, err, badFileDescriptor)
		}
	}
	_, err = guest.ExportedFunction("proc_exit").Call(ctx, 3)
	if exit := (*sys.ExitError)(nil); !errors.As(err, &exit) {
		t.Errorf("proc_exit(3) error = %v, want a *sys.ExitError", err)
	}
}

// reexporting is a WebAssembly module that imports the named functions of host and exports each under its own name.
func reexporting(host string, names []string, defs map[string]api.FunctionDefinition) []byte {
	text := func(s string) []byte { return append(leb128(len(s)), s...) }
	types, imports, exports := leb128(len(names)), leb128(len(names)), leb128(len(names))
	for i, name := range names {
		params, results := defs[name].ParamTypes(), defs[name].ResultTypes()
		types = append(append(append(append(append(types, 0x60), leb128(len(params))...), params...), leb128(len(results))...), results...)
		imports = append(append(append(append(imports, text(host)...), text(name)...), 0x00), leb128(i)...)
		exports = append(append(append(exports, text(name)...), 0x00), leb128(i)...)
	}
	module := []byte{0x00, 'a', 's', 'm', 0x01, 0x00, 0x00, 0x00}
	for _, section := range []struct {
		id   byte
		body []byte
	}{{1, types}, {2, imports}, {7, exports}} {
		module = append(append(append(module, section.id), leb128(len(section.body))...), section.body...)
	}
	return module
}

// leb128 is n in WebAssembly's unsigned variable-length encoding.
func leb128(n int) []byte {
	var out []byte
	for {
		b := byte(n & 0x7f)
		if n >>= 7; n == 0 {
			return append(out, b)
		}
		out = append(out, b|0x80)
	}
}
