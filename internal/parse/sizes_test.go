package parse_test

// Lines of goVars, measured on the Go grammar against the cap of 749 pages (2026-12-07): 3,000 lines need 349 pages,
// under the recycle size of 374; 15,000 need 548, between it and the cap; 25,000 need 740; 26,000 exceed the cap.
const (
	wellUnderTheCap    = 3_000
	overTheRecycleSize = 15_000
	overTheCap         = 40_000
	// nearTheCap is a file Read still reads: a walk must read it too, and a walk before it must leave room for it.
	nearTheCap = 25_000
	// aLargeWalk is a file whose walk once left its node buffer pinned, under the recycle size.
	aLargeWalk = 3_000
)
