package snapshot

import "runtime"

// HeapUsedBy gives what build's result holds of the heap and what building it allocated. test-policy: the
// process-wide heap is read because what a question holds is the harm and Go has no per-test counter. It collects
// twice on each side: what a sync.Pool caches (regexp's matching machines) survives one collection, so freed during
// build it would hide what build holds, and put there during build it would count as held. Memory from before that
// build frees can still make the heap shrink; held is then 0.
func HeapUsedBy(build func() any) (held, allocated uint64) {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&before)
	kept := build()
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(kept)
	return after.HeapAlloc - min(before.HeapAlloc, after.HeapAlloc), after.TotalAlloc - before.TotalAlloc
}
