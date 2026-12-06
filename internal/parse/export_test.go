package parse

import (
	"sync"

	"github.com/tetratelabs/wazero/experimental"
)

// MemoryRecorder keeps what a parser's grammar instances were granted: the most one instance held, and the most all
// of them held at one moment.
type MemoryRecorder struct {
	mu                     sync.Mutex
	live, single, together uint64
}

// RecordMemory makes every grammar instance the parser starts from now on report its memory to the returned recorder.
func RecordMemory(p *Parser) *MemoryRecorder {
	r := &MemoryRecorder{}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ctx = experimental.WithMemoryAllocator(p.ctx, experimental.MemoryAllocatorFunc(func(capacity, maximum uint64) experimental.LinearMemory {
		return &recorded{LinearMemory: p.mapMemory(capacity, maximum), recorder: r}
	}))
	return r
}

// Peaks returns the most memory one instance was granted and the most all instances held at one moment since the last
// call, and starts both again from what is held now.
func (r *MemoryRecorder) Peaks() (single, together uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	single, together = r.single, r.together
	r.single, r.together = 0, r.live
	return single, together
}

func (r *MemoryRecorder) resize(from, to uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.live += to - from
	r.single = max(r.single, to)
	r.together = max(r.together, r.live)
}

// recorded is one instance's memory, reporting each grant and its release.
type recorded struct {
	experimental.LinearMemory
	recorder *MemoryRecorder
	size     uint64
}

func (m *recorded) Reallocate(size uint64) []byte {
	bytes := m.LinearMemory.Reallocate(size)
	if bytes != nil {
		m.recorder.resize(m.size, size)
		m.size = size
	}
	return bytes
}

func (m *recorded) Free() {
	m.recorder.resize(m.size, 0)
	m.size = 0
	m.LinearMemory.Free()
}
