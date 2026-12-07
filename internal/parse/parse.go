// Package parse runs tree-sitter grammars inside the process and answers queries on a file's content: every capture
// of every match whose predicates hold, and the file's top-level nodes. Each grammar is tree-sitter's C library and
// the grammar's parser compiled to one WebAssembly module, embedded in the binary and run by wazero. A module is given
// nothing it could reach outside its memory, and its memory is capped.
//
// The package knows no language, path or rule: callers name a grammar and give a query.
package parse

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
)

// MemoryCapPages is the memory, in 64 KiB WebAssembly pages, one grammar may use to read one file. Without it one
// generated bundle takes hundreds of MiB (truss's 3 MB vendored yarn-4.9.2.cjs peaks at 4,241 pages, 265 MiB), and the
// memory bound of G-12 goes. measured: the most a file of source a person writes needs in the field repositories at
// the pins of grammars/pins.txt (Python, 678 KB, 46.8 MiB), each grammar's worst file in grammars/memory.txt, which
// make grammars-check measures again. A file's need is the smallest cap at which it reads: with more room the grammar's
// allocator takes more than it needs. A file that needs more, in practice a generated or minified bundle, is not read:
// the call returns an error and the grammar starts afresh on its next file.
const MemoryCapPages = 749

// MemoryCapMiB is MemoryCapPages in MiB.
const MemoryCapMiB = MemoryCapPages * pageBytes / float64(1<<20)

// SyntaxErrorPattern is added to every query that reads a changed file: a node the grammar could not fit into the
// language, or a token it had to assume (a missing parenthesis), as an unfinished edit leaves. The grammar recovers
// after it, but a statement next to it may be lost, and nothing else says so.
const SyntaxErrorPattern = "\n(ERROR) @error\n(MISSING) @error\n"

const (
	pageBytes = 65536 // a WebAssembly page
	// recyclePages is the memory a grammar may keep between files. Memory of a WebAssembly module never shrinks, so a
	// grammar that grew past it for one large file is closed and made again on its next file. The size is the lowest
	// that keeps reading fast, fast meaning every run's wall time within the range of the runs at 600 pages. derived
	// (2026-12-07, Mac, every code file of the 19 field repositories, 4 at a time, cap 749, five rounds with the sizes
	// interleaved): wall seconds at 600 pages 9-12; 550: 10-12, all inside; 520: 11-14; 500: 13-16; 480: 29-31.
	// Every size from 480 to 600 reads the same files; at 650 and above a kept, grown instance leaves a file unread that
	// a fresh one reads (json's use_current.cpp). Peak memory shows no trend between sizes (352 to 481 MB). A change of
	// the cap or of this size measures it again, and grammars/memory.txt with it.
	recyclePages = 550
)

// Capture is one captured node of a match.
type Capture struct {
	Name       string
	Start, End int // byte offsets
	Line       int // the line it starts on, from 1
}

// Span is a stretch of the content, in byte offsets.
type Span struct{ Start, End int }

// Result is a query's answer on one file.
type Result struct {
	Matches [][]Capture // the captures of each match whose predicates hold, in match order
	Top     []Span      // the file's top-level named nodes
}

// Parser runs the embedded grammars. It belongs to whoever created it; Close frees every module's memory and leaves any
// other parser working. Read may be called from any number of goroutines.
//
// One parse runs at a time for the whole parser: that keeps memory bounded (docs/guarantees.md), at the cost of one
// core for cold reading (6 to 10 MB of source a second). Each further lane would cost a cap of memory, MemoryCapPages pages.
type Parser struct {
	mu        sync.Mutex
	ctx       context.Context
	runtime   wazero.Runtime
	compiled  map[string]wazero.CompiledModule
	instances map[string]*instance
	kinds     map[string]kindTable // per grammar: its kind names, read once
	closed    bool
	capBytes  int // the memory one grammar may use for one file
	// unmapped is set when the system refused an instance's memory (see start).
	unmapped bool
}

// ErrUnavailable marks a failure of the moment, not of the file: the parser is closed, or the system refused a
// grammar's memory. The same content may read on a later call.
var ErrUnavailable = errors.New("the parser is not available")

var errClosed = fmt.Errorf("closed: %w", ErrUnavailable)

// New returns a parser. It compiles nothing yet: a grammar is compiled on its first use. The end of ctx interrupts
// nothing (the runtime is not configured to close on it): a parse runs to its end and Close frees the grammars.
func New(ctx context.Context) (*Parser, error) {
	return newParser(ctx, MemoryCapPages)
}

// newParser returns a parser whose grammars may each use capPages of memory for one file.
func newParser(ctx context.Context, capPages uint32) (*Parser, error) {
	p := &Parser{compiled: map[string]wazero.CompiledModule{}, instances: map[string]*instance{}, kinds: map[string]kindTable{},
		capBytes: int(capPages) * pageBytes}
	p.ctx = experimental.WithMemoryAllocator(ctx, experimental.MemoryAllocatorFunc(p.mapMemory))
	p.runtime = wazero.NewRuntimeWithConfig(p.ctx, wazero.NewRuntimeConfig().WithMemoryLimitPages(capPages))
	if err := failingHost(p.ctx, p.runtime); err != nil {
		_ = p.runtime.Close(p.ctx)
		return nil, fmt.Errorf("starting the parser: %w", err)
	}
	return p, nil
}

// Close ends the parser and frees the memory of all its grammars. A Read after Close returns an error.
func (p *Parser) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	p.closed = true
	_ = p.runtime.Close(p.ctx)
}

// Read parses content with the named grammar and runs the query on it. Any failure (an unknown grammar, a query that
// does not compile, a file the grammar cannot read within its memory cap) is an error; the parser stays usable.
func (p *Parser) Read(grammar, query string, content []byte) (Result, error) {
	return use(p, grammar, func(in *instance) (Result, error) { return in.read(query, content) })
}

// use runs one call on the grammar's instance under the parser's lock. After an error, or when the call left the
// instance's memory above recyclePages, the instance is closed and the grammar starts afresh on its next file.
func use[T any](p *Parser, grammar string, run func(*instance) (T, error)) (T, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var none T
	if p.closed {
		return none, errClosed
	}
	in, err := p.instance(grammar)
	if err != nil {
		return none, err
	}
	result, err := run(in)
	if err != nil || in.mod.Memory().Size() > recyclePages*pageBytes {
		in.close()
		delete(p.instances, grammar)
	}
	return result, err
}

// instance returns the grammar's running module, compiling and starting it when it has none.
func (p *Parser) instance(grammar string) (*instance, error) {
	if in, found := p.instances[grammar]; found {
		return in, nil
	}
	compiled, found := p.compiled[grammar]
	if !found {
		bytes, err := moduleBytes(grammar)
		if err != nil {
			return nil, err
		}
		if compiled, err = p.runtime.CompileModule(p.ctx, bytes); err != nil {
			return nil, fmt.Errorf("compiling the %s grammar: %w", grammar, err)
		}
		p.compiled[grammar] = compiled
	}
	mod, err := p.start(compiled)
	if err != nil {
		return nil, fmt.Errorf("starting the %s grammar: %w", grammar, err)
	}
	in := newInstance(p.ctx, mod)
	p.instances[grammar] = in
	return in, nil
}

// start instantiates a compiled grammar. When the system refuses its memory mapping, wazero's allocator hook has no
// way to say so and wazero panics inside the instantiation; that panic, and only that one, becomes the error of this
// one grammar, and the process goes on (the file is unread, never fatal).
func (p *Parser) start(compiled wazero.CompiledModule) (mod api.Module, err error) {
	p.unmapped = false
	defer func() {
		if r := recover(); r != nil {
			if !p.unmapped {
				panic(r)
			}
			mod, err = nil, fmt.Errorf("the system refused the grammar's memory (%v): %w", r, ErrUnavailable)
		}
	}()
	return p.runtime.InstantiateModule(p.ctx, compiled, wazero.NewModuleConfig().WithName("").WithStartFunctions("_initialize"))
}
