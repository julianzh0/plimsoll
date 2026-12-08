package conventions

// Bans names the own file's table of banned text: each entry a pattern that may not occur in the files it reaches.
type Bans struct {
	Table, Name    string // the table, and what an answer calls its entries
	Product, Test  string // the words of an entry's kinds for the built-in roles, which no declared kind can take
	Code, Comments string // the values of an entry's matches
	// Memory and PathPatterns bound what a table holds: the bytes its patterns compiled and their search take, and its
	// distinct path patterns. A table past either is not applied, so which entries run never depends on their order.
	// What Memory leaves bounds what the marks of the entries admitted hold.
	Memory, PathPatterns int
	// Lines is the most lines of one entry in one file a mark keeps, of those it holds now and of its new ones: no answer
	// lists more, as one takes at most AnswerBytes and each line it lists at least 12 bytes ("new: line 1" and a comma).
	Lines int
	// Budget is the matching work a question gives the entries, per byte it reads (see BanBudget).
	Budget int
}

func bans() Bans {
	return Bans{Table: "banned", Name: "banned entries", Product: "product", Test: "test", Code: "code", Comments: "comments",
		Memory: BanMemory, PathPatterns: TestPatterns, Budget: BanBudget, Lines: AnswerBytes / 12}
}

// BanMemory is the most bytes the patterns of one table take compiled, with the search for their texts and the marks of
// the entries admitted, in one question (G-12), so at most eight times that while eight questions run. Not measured: it
// is Go's own ceiling for one pattern's compiled instructions, which one pattern alone may already ask of Go (go1.27.4,
// src/regexp/syntax/parse.go:96-104, maxSize = 128 << 20 / instSize: "128 MB is enough for a 3.3 million Inst
// structures").
const BanMemory = 128 << 20

// BanBudget is the work, in compiled instructions per byte the question reads, that matching the entries may spend
// (G-13), held under the bar that it adds at most about the question's own cost. derived: on swc, cold (HEAD~20..HEAD,
// 422.7 MB read), go1.27.4, arm64, 12 processors, the fastest of five questions took 32.71 s, 77.4 ns per byte read;
// matching on every processor, the worst of five runs of seven shapes (swc's changed lines), took 1.737 ns per byte
// and instruction; 77.4 / (1.737 x 1.2) = 37.1, rounded down to 37. Derive it again when the question's read cost
// changes.
const BanBudget = 37
