package conventions

// Bans names the own file's table of banned text: each entry a pattern that may not occur in the files it reaches.
type Bans struct {
	Table, Name    string // the table, and what an answer calls its entries
	Product, Test  string // the words of an entry's kinds for the built-in roles, which no declared kind can take
	Code, Comments string // the values of an entry's matches
	// Memory and PathPatterns bound what a table holds: the bytes its patterns compiled and their search take, and its
	// distinct path patterns. A table past either is not applied, so which entries run never depends on their order.
	Memory, PathPatterns int
}

func bans() Bans {
	return Bans{Table: "banned", Name: "banned entries", Product: "product", Test: "test", Code: "code", Comments: "comments",
		Memory: BanMemory, PathPatterns: TestPatterns}
}

// BanMemory is the most bytes the patterns of one table take compiled, with the search for their texts, in one question
// (G-12), so at most eight times that while eight questions run. Not measured: it is Go's own ceiling for one
// pattern's compiled instructions, which one pattern alone may already ask of Go (go1.27.4,
// src/regexp/syntax/parse.go:96-104, maxSize = 128 << 20 / instSize: "128 MB is enough for a 3.3 million Inst
// structures").
const BanMemory = 128 << 20
