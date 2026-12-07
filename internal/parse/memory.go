package parse

import (
	"github.com/tetratelabs/wazero/experimental"
)

// mapped is the memory of one grammar instance: the whole cap mapped once outside the Go heap. A page is resident only
// once it is touched, and Free returns everything to the system when the instance closes. Memory reserved in the Go
// heap instead stayed resident and doubled the collector's target for every kept instance (measured: four kept Kotlin
// instances, 518 MB of live heap against 6 MB here).
//
// workaround: experimental.MemoryAllocator, an API wazero may change in a minor release (a wazero bump's pull request
// runs TestAFileOverTheCapIsAnErrorAndTheNextCallWorks through make qa); remove when a wazero release keeps a
// module's memory outside the Go heap by itself, then let wazero grow memory by copying.
type mapped struct{ bytes []byte }

// mapMemory maps one instance's memory; a refused mapping is recorded for start, which runs under the parser's lock.
func (p *Parser) mapMemory(_, _ uint64) experimental.LinearMemory {
	bytes, err := reserve(memoryCapPages * pageBytes)
	if err != nil {
		p.unmapped = true
		return &mapped{}
	}
	return &mapped{bytes: bytes}
}

// Reallocate gives the first size bytes of the mapping, or nil past the cap, which wazero reports as a failed growth.
func (m *mapped) Reallocate(size uint64) []byte {
	if size > uint64(len(m.bytes)) {
		return nil
	}
	return m.bytes[:size]
}

func (m *mapped) Free() {
	if m.bytes != nil {
		release(m.bytes)
		m.bytes = nil
	}
}
