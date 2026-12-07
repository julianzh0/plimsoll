package parse_test

// Lines of goVars, measured on the Go grammar against the cap of 749 pages (2026-12-07): 3,000 lines need 349 pages,
// under the recycle size of 550; 20,000 peak at 658 pages to read and 662 to walk, between it and the cap; 25,000
// need 740; 26,000 exceed the cap.
const (
	wellUnderTheCap    = 3_000
	overTheRecycleSize = 20_000
	overTheCap         = 40_000
	// nearTheCap is a file Read still reads: a walk must read it too, and a walk before it must leave room for it.
	nearTheCap = 25_000
)
