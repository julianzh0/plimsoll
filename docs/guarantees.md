# Protocol

What plimsoll promises is in the README's [Guarantees](../README.md#guarantees); the tests that pin each promise are in
the [test map](../TESTS.md).

plimsoll speaks MCP through the official [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk): revision
2026-07-28, and the `initialize` handshake of earlier revisions for clients that still open that way. Answers may
arrive in any order, and each carries the id of its request. At most eight questions are answered at the same
time and the others wait their turn. Questions that need the same history share one read of it, and the grammars
parse one file at a time, so memory stays bounded however many questions a client sends at once.
An analysed repository cannot make one question cost more than its size (G-13), and an answer's JSON stays within
what Claude Code shows the agent whole, its lists ending early with what they leave out counted; only what each list
keeps whole can pass it (G-14).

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
latest histories.

## Errors and refusals

A file the parser cannot read, or a changed file in which it meets a syntax error, is named under "not analysed" and
never fails the question; so is a function the parser cannot measure.

git's own refusal (exit status 1 or 128) keeps its kind, such as an unknown base or no repository. Any other git
failure is "git failed". A question without a base whose repository declares no usable default base is refused, and
its sentence names `.plimsoll.toml`. Every refusal is one plain sentence without structured content. A malformed
request, an unknown method or an unknown tool is a JSON-RPC error with its standard code.
