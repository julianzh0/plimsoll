# Protocol

What plimsoll promises is in the README's [Guarantees](../README.md#guarantees); the tests that pin each promise are in
the [test map](../TESTS.md).

plimsoll speaks MCP through the official [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk): revision
2026-07-28, and the `initialize` handshake of earlier revisions for clients that still open that way. Answers may
arrive in any order, and each carries the id of its request. At most eight questions are answered at the same
time and the others wait their turn. Questions that need the same history share one read of it, and the grammars
parse one file at a time, so memory stays bounded however many questions a client sends at once (G-12 states exactly
what is bounded).
An analysed repository cannot make one question cost more than its size (G-13), and an answer's JSON stays within
what Claude Code shows the agent whole, its lists ending early with what they leave out counted; only what each list
keeps whole can pass it (G-14).
