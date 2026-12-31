# Protocol

What plimsoll guarantees is in the README's [Guarantees](../README.md#guarantees); the tests that pin each one are in
the [test map](../TESTS.md). This page holds the protocol and the bounds plimsoll keeps on memory, work and answer size.

plimsoll speaks MCP through the official [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk): revision
2026-07-28, and the `initialize` handshake of earlier revisions for clients that still open that way. Answers may
arrive in any order, and each carries the id of its request. At most eight questions are answered at the same
time and the others wait their turn. Questions that need the same history share one read of it, and the grammars
parse one file at a time, so memory stays bounded however many questions a client sends at once.
An analysed repository cannot make one question cost more than its size ([work](#work)), and an answer's JSON stays
within what Claude Code shows the agent whole, its lists ending early with what they leave out counted; only what each
list keeps whole can pass it ([answer size](#answer-size)).

## Memory

The memory plimsoll answers with stays bounded however many questions a client sends at once: at most eight questions
are answered at the same time and the others wait, holding only their request; the grammars parse one file at a time,
each file within its own memory cap; a question that ends with more file readings kept than a bound drops those last
used by a question that began before it; comparing two versions of a file takes memory that grows with their length,
never with its square; and a `[[banned]]` table whose patterns, compiled and searched for, take more memory than Go
accepts for one pattern's instructions applies none of its entries and compiles no pattern past that point, while the
lines of a file that hold its entries' texts are kept once for each text and its entries are matched one at a time,
each mark keeping its counts and at most the lines an answer can list; an entry is admitted only while its marks and
their lines, charged before any match, fit in what that memory leaves, so the marks of all entries never take more; a
file being matched holds, for that time, its text with comments and strings blanked and the place of each line's end,
which grow with the file's length, not with the table. Nothing is promised about the size of a repository, whose tree
and history are held whole, or the number of repositories one server is asked about, each of which keeps its two
latest histories. A question also holds, until it ends, the earlier contents of the code files that changed in the
`growth_days` before HEAD.

A parser belongs to whoever created it. Closing it frees its grammars and their memory, and any other parser keeps
working.

## Work

What an analysed repository declares or holds cannot multiply the work of one question: its tests table puts at most a
fixed number of patterns to use and counts the rest as declared, not matched; a function is compared with at most a
fixed number of the nearest base files that hold its name, and at most a fixed number of the functions of one measure
are compared with the code at the base, the others counted as not compared; a `[[banned]]` table that names more than a
fixed number of path patterns applies none of its entries, and its entries' matching spends at most a fixed work per
byte the question reads, an entry past it named as not checked; the copied-test mark reads at most a fixed number of
the touched files with test code, in path order, and compares the tests they add at most a fixed number of times, the
rest said as not compared; a file of functions declared inside each other, or a
long run of macro names, costs what its size costs. The growth of folders reads one more commit, chosen by
`growth_days`, and of it only the product code files that differ from now; a longer window reads more.

## Answer size

An answer's JSON stays within 23,300 bytes (so it stays within the 10,000 tokens past which Claude Code warns about one
tool's output), unless what its lists always keep is longer (below): a list too long ends early and counts what it
leaves out, the least important lists first (a run of more than 20 rows of one name down to 20, radius paths, acknowledged, standing, touched, report-only items, resolved,
evidence, the detectors' rows, the longest run of rows of one name first, and notes, then what was not analysed, the
paths and names of each mark past the five a sentence names, the numbered marks last, the least weighty first); a list
of standing, touched, report-only, resolved or acknowledged marks keeps the first item of each rule and counts the items
of a rule it leaves out by folder; a list of names in one line names five and counts the rest; status counts every
report-only, touched and standing item before any is left out; the headline counts each area's marks rather than listing
them. What each list keeps (its first item, each rule's first mark and the count of the others, the first row of each
name and the first note of each detector) is sent whole, even past 23,300 bytes. `report` with `paths` keeps, of the
marks, blast-radius files and file rows, only those that lie there, and counts there what a list leaves out (the
headline, footprint, history and rows that name no file stay the whole change's, but for a count that says "in the
places asked"), and each list that leaves items out names the places they lie in (`left.*.folders`, `left.marksIn`,
`radius.omittedIn`, `sections[].omittedIn`): narrowed to a place, the answer names the places one level deeper, down to
single files and a pair's other file, a folder of more files than it can name by the starts of their names
(`src/user_*`, which `paths` takes too), so asking again with what each answer names reaches every mark, file and row
that has a path. Marks without one (settings), notes and what was not analysed lie in no place and are only counted, and
a narrowed answer leaves those marks out. In a narrowed answer the mark and the row of an asked folder itself come first, and that row takes no other row's place.

## Errors and refusals

A file the parser cannot read, or a changed file in which it meets a syntax error, is named under "not analysed" and
never fails the question; so is a function the parser cannot measure. When git fails on the earlier commit that folder
growth is measured from, the answer says that growth was not measured and holds everything else.

git's own refusal (exit status 1 or 128) keeps its kind, such as an unknown base or no repository. Any other git
failure is "git failed". A question without a base whose repository declares no usable default base is refused, and
its sentence names `.plimsoll.toml`. Every refusal is one plain sentence without structured content, followed by the note that the program file changed
when it did (`docs/agent-setup.md`). A malformed
request, an unknown method or an unknown tool is a JSON-RPC error with its standard code.
