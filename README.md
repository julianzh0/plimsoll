<p align="center">
  <img src=".github/logo.svg" alt="plimsoll" width="240">
</p>

<h1 align="center">plimsoll</h1>

<p align="center"><strong>Catch what your coding agent's changes do to your code: new dependencies, tangled imports, functions grown too complex.</strong></p>

<p align="center">

[![Release](https://img.shields.io/github/v/release/julianzh0/plimsoll)](https://github.com/julianzh0/plimsoll/releases/latest)
[![CI](https://github.com/julianzh0/plimsoll/actions/workflows/ci.yml/badge.svg)](https://github.com/julianzh0/plimsoll/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/julianzh0/plimsoll)](go.mod)
[![MCP server](https://img.shields.io/badge/MCP-server-blue)](https://modelcontextprotocol.io)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![julianzh0/plimsoll MCP server](https://glama.ai/mcp/servers/julianzh0/plimsoll/badges/score.svg)](https://glama.ai/mcp/servers/julianzh0/plimsoll)

</p>

<p align="center"><img src=".github/how-it-works.svg" alt="Your agent changes code, asks plimsoll, and gets a few measured findings back, each with a way to check it" width="900"></p>

After a change, your agent asks plimsoll and gets back the areas the change made worse, the files outside it that use
what it altered, and a few findings, each measured, each with its limit and a way to check it. Here is a real answer for the last 30 commits of [Obtainium](https://github.com/ImranR98/Obtainium):

```text
plimsoll 0.12.0 status: base `HEAD~30` e9087ce099, head 35c3e7fea4
Areas: 3 worse (dependencies 1, wiring 1, functions 2); not analysed: settings
Blast radius: 50 files outside the change use or import what it altered or removed (25 product, 25 test)
3 new, 1 grown, 0 resolved; 14 more in `report` only

1. [new, exact] `pubspec.yaml` names 1 runtime dependency that was not there at the base: `cronet_http` (47 now, 46 at the base).
2. [new, candidate] `lib/pages/add_app.dart` `runSearch` crossed the limit of 25 in this change: cognitive complexity 22 → 46 (+24).
   verify: read lines 388–627 (172 of them added by this change): it nests 7 levels deep at line 576; …
3. [grown, candidate] The ring of `lib/app_sources/apk4free.dart` has 77 files, 74 at the base.
   verify: grown through `lib/components/app_list_tile.dart` line 9 importing `lib/app_sources/github.dart` and 20 more, added by this change; …
…
```

## Let your agent set it up

Paste this into your coding agent (Claude Code, Codex, OpenCode, Cursor or any other with a shell). It installs
plimsoll, connects it, reads your repository and proposes a `.plimsoll.toml`, writing nothing without your yes:

```text
Fetch https://raw.githubusercontent.com/julianzh0/plimsoll/main/docs/agent-setup.md with `curl -fsSL` and follow it.
```

In Windows PowerShell the command is `curl.exe -fsSL`; an agent without a shell needs
[the setup page](docs/agent-setup.md) pasted in. Then ask it, for example: *"Use plimsoll to check what this branch
did to the repository since `main`."* To install and connect by hand instead, see [Install](#install).

## What it catches

- **Which areas got worse:** one line per answer counts the areas the change made worse or better (size,
  dependencies, wiring, functions, process), each backed by the marks it counts. No score is invented.
- **Blast radius:** how many files outside the change use or import what it altered or removed, product files first.
- **New dependencies** a change slipped in, and whether a lockfile holds them.
- **Functions the change made hard to read:** deep nesting or pasted blocks, in 12 languages.
- **Size:** code files past their line limit, test code growing past twice the product code, and the test lines of
  each kind of test your repository declares.
- **Wiring:** an import ring the change closed or grew, folders depending on each other in a circle, product code
  importing test code, and imports that break the rules your repository declares.
- **Hidden coupling:** files that keep changing together in the same commits.
- **Process leftovers:** a plan or review file committed, a setting defined twice or never read, and added code that
  nothing uses.
- **Banned text:** new lines holding text your repository's own rules ban, in code or in comments, as you declare it.

## Your own rules

An optional `.plimsoll.toml` at the repository's root, committed and reviewed like any other file, sets your own
limits, tells plimsoll how your repository is laid out, and declares your architecture. Every key is optional:

```toml
[limits]
file_lines = 1500                           # a code file's line limit (default 1,000)
test_ratio = 3.0                            # test lines per product line (default 2.0)
shared_commits = 8                          # commits two files share before they are a pair (default 5)
hotspot_files = 5                           # files the report lists as hotspots (default 3)

[layout]
test_folders = ["checks", "tools/harness"]  # folders whose code is test code
test_files = ["*_spec.rb", "*IT.java"]      # names of test files
planning_folders = ["backlog"]              # folders of planning or review notes
planning_files = ["*.plan.md"]              # names of planning or review notes

[ignore]
folders = ["src/test/resources/fixtures"]   # folders whose files plimsoll leaves out
files = ["SPEC.md", "*.generated.go"]       # names of files plimsoll leaves out

[defaults]
base = "main"                               # the base of a question that names none

[imports]
never = ["src/domain -> src/adapters"]      # code under the first folder imports none under the second
only = ["src/domain -> src/shared"]         # code under the first folder imports only there and in itself

[acknowledged]                              # standing items reviewed and kept on purpose, each with a reason
"process.planning-file:SPEC.md" = "a lasting specification, not a plan"

[tests]                                     # your kinds of tests, by your own names; the first that matches wins
integration = ["**/*_integration_test.go", "tests/integration/**"]
e2e = ["e2e/**"]
unit = ["**/*_test.go", "tests/**"]

[[banned]]                                  # text your own rules ban, each entry with its reason
name = "no-print"
pattern = '\bprint\('
allowed = ["src/log/**"]
reason = "logging goes through src/log"
```

| Key | What it declares |
|---|---|
| `file_lines`, `test_ratio`, `shared_commits` | The limits of the file-size, test-ratio and co-change rules |
| `hotspot_files` | How many files the report lists as hotspots |
| `test_folders` | Folders, as paths from the root, whose code files count as test code, beside the defaults |
| `test_files` | File names of code files that count as test code wherever they lie: `*` is any run of characters, `?` one |
| `planning_folders` | Folders, as paths from the root, whose files are planning or review records, beside the default paths |
| `planning_files` | File names, with the same patterns as `test_files` but without regard to case, of planning or review records wherever they lie |
| `folders` under `[ignore]` | Folders, as paths from the root, whose files plimsoll leaves out: no code, no planning record, no documentation it reads |
| `files` under `[ignore]` | File names, with the same patterns as `test_files`, of files plimsoll leaves out wherever they lie |
| an entry of `[acknowledged]` | A mark identifier exactly as an answer printed it, and a reason: a standing item with that identifier is listed under "Acknowledged" in `report` instead of "Standing", and `status` counts such items in one line. The item is still measured and counted; when it grows, or a new item gets its identifier, it shows as usual. Function marks never stand, so they are not acknowledged. The reason is required and never printed |
| `never`, `only` under `[imports]` | Import rules, each `"<folder> -> <folder>"` (below) |
| an entry of `[tests]` | A kind of test code by the repository's own name (letters, digits, `_`, `-`) and its path patterns from the root: `*` and `?` within one folder level, `**` for any depth (`e2e/**`, `**/*IT.java`). A test-code file belongs to the first kind listed that matches it; `report` counts each kind's test lines and the rest. A kind never makes a file test code: declare that in `[layout]` |
| `base` | The branch, remote branch or tag a question without a base compares with. A remote branch is named with its remote (`origin/main`): `main` alone finds no remote branch. A branch of the name comes before a remote branch, and a remote branch before a tag |
| `[[banned]]` | Text the repository's rules already ban: each entry's new occurrences are marked (`docs/rules.md`, "Banned text") |

A declaration adds to the defaults and takes none away. The file switches no rule off: an acknowledged item is still
measured and counted, only listed apart, and `[ignore]` is the one way to leave files out. Every mark names its
limit's source, for example "1,500 lines, set by `.plimsoll.toml`", and a limit or declaration changed since the base
is itself a mark, so raising a limit to silence a finding shows in the answer.

**Import rules** turn your architecture into marks. Each is one text `"<folder> -> <folder>"`, two folders from the
root:

- `never = ["a -> b"]`: product code under `a` imports no code under `b`.
- `only = ["a -> b", "a -> c"]`: product code under `a` imports code only under `a` itself and the folders named; a
  folder created later is outside until an entry names it.

A change that writes an import breaking a rule gets a mark naming up to five such imports by file and line; a break
already at the base is standing. A broken rule is information, never a gate or an exit code. What a rule cannot see
in each language, and how invalid values are handled: [rules](docs/rules.md#your-own-limits-and-layout).

## Why you can trust it

Every finding is measured, names its limit and where that limit comes from, and says how to check it yourself. plimsoll
only reads: no network, no telemetry, nothing written into your repository, nothing stored. Each mark was read blind
on real agent pull requests before it was allowed into the short answer, and marks that failed that test show only
in the full report. MIT licensed. It works next to your linters and CI, not instead of them. [Guarantees](#guarantees) and [their tests](TESTS.md).

## Guarantees

Each promise below is pinned by the tests that [TESTS.md](TESTS.md) lists for its id.

- **trust**: G-1. plimsoll never changes a repository it reads. It runs only read-only git commands, takes no lock,
  starts no file monitor, runs no filter and fetches nothing from a remote.
- **trust**: G-2. no answer shows the content of a file or the value of a setting: only names, paths, line numbers and
  counts, and, from the repository's own `.plimsoll.toml`, its limits, the declared values that are plain paths,
  file-name patterns or branch names, import rules rebuilt from their two plain paths, key and table names and
  `[[banned]]` entry names that are plain names, test-kind names that are plain names and their path patterns in their strict form, and acknowledged mark
  identifiers in their strict form (letters, digits and the punctuation of paths, functions, pairs and import rules;
  never a space or a quote); a folder or identifier with other characters only when it equals a tracked path or an item
  the answer holds, and otherwise only its key and position or a count; never a name, a value, a pattern or an
  identifier of that file over its length bound (for an import rule, either of its two folders): of such a one, at most
  its key and position, a note that does not repeat it, or a count; never a TOML decoder's message; never the reason
  of an acknowledged entry; never a `[[banned]]` entry's pattern, reason or compile error, nor a line it matches; and
  function names. Documentation and configuration files are read for their words alone, to
  see whether they name code a change added, and root licence files for the names of their copyright holders. Code files
  are read for their identifier tokens to see whether they hold a name a change altered or removed, and the blast radius
  adds no such name, declaration or import text to any answer. The files a `[[banned]]` entry selects are read and
  matched line by line. Content plimsoll does not need is never read.
- **trust**: G-3. every area the structured headline shows as worse counts the marks it rests on, and the `report` of
  the same question lists or counts each of them; `status` and `report` carry the same headline, built before an answer
  leaves any mark out to stay within its size (G-14).
- **idempotency**: G-4. the same question about the same repository state gives the same answer, in the same process or
  a new one, whatever the user's git configuration. The history and the file readings kept between questions answer as a
  fresh read does, also for questions answered at the same time.
- **ordering**: G-5. new and grown marks come in one order (new before grown, exact before candidate, the farthest past
  its limit first, then by identifier, at most two of one detector before the others). `status` shows them in that
  order as far as its size allows (G-14), and the report's sections follow the detector list.
- **cleanup**: G-6. a SIGTERM or the end of its input ends the server with exit status 0.
- **trust**: G-7. plimsoll sends no telemetry and opens no network connection. It talks MCP over standard input and
  output, runs only `git` and imports no network package. The MCP SDK it uses carries HTTP code for its other
  transports, which plimsoll never calls.
- **trust**: G-8. the grammars plimsoll runs are given no file, network, clock or environment, and the only functions
  they can call answer with a failure.
- **ownership**: G-9. a parser belongs to whoever created it. Closing it frees its grammars and their memory, and any
  other parser keeps working.
- **error mapping**: G-10. a file the parser cannot read, or a changed file in which it meets a syntax error, is named
  under "not analysed" and never fails the question; so is a function the parser cannot measure.
- **error mapping**: G-11. git's own refusal (exit status 1 or 128) keeps its kind, such as an unknown base or no
  repository. Any other git failure is "git failed". A question without a base whose repository declares no usable
  default base is refused, and its sentence names `.plimsoll.toml`. Every refusal is one plain sentence without
  structured content. A malformed request, an unknown method or an unknown tool is a JSON-RPC error with its standard
  code.
- **ownership**: G-12. the memory plimsoll answers with stays bounded however many questions a client sends at once: at
  most eight questions are answered at the same time and the others wait, holding only their request; the grammars
  parse one file at a time, each file within its own memory cap; a question that ends with more file readings kept than
  a bound drops those last used by a question that began before it; comparing two versions of a file takes memory
  that grows with their length, never with its square; and a `[[banned]]` table whose patterns, compiled and searched for,
  take more memory than Go accepts for one pattern's instructions applies none of its entries and compiles no pattern
  past that point, while the lines of a file that hold its entries' texts are kept once for each text and its entries
  are matched one at a time, each mark keeping its counts and at most the lines an answer can list; an entry is
  admitted only while its marks and their lines, charged before any match, fit in what that memory leaves, so the
  marks of all entries never take more; a file being matched holds, for that time, its text with comments and strings
  blanked and the place of each line's end, which grow with the file's length, not with the table. It promises nothing about the size of a repository, whose tree
  and history are held whole, or the number of repositories one server is asked about, each of which keeps its two
  latest histories.
- **trust**: G-13. what an analysed repository declares or holds cannot multiply the work of one question: its tests
  table puts at most a fixed number of patterns to use and counts the rest as declared, not matched; a function is
  compared with at most a fixed number of the nearest base files that hold its name, and at most a fixed number of the
  functions of one measure are compared with the code at the base, the others counted as not compared; a `[[banned]]`
  table that names more than a fixed number of path patterns applies none of its entries, and its entries' matching
  spends at most a fixed work per byte the question reads, an entry past it named as not checked; a file of functions
  declared inside each other, or a long run of macro names, costs what its size costs.
- **trust**: G-14. an answer's JSON stays within 23,300 bytes (the densest answer measured took 2.33 bytes per token,
  so it stays within the 10,000 tokens past which Claude Code warns about one tool's output), unless what its lists
  always keep is longer (below): a list too long ends
  early and counts what it leaves out, the least important lists first (radius paths, acknowledged, standing, touched,
  report-only items, resolved, evidence, the detectors' rows, the longest run of rows of one name first, and notes,
  then what was not analysed, the paths and names of each mark past the five a sentence names, the numbered marks
  last, the least weighty first); a list of standing, touched, report-only, resolved or acknowledged marks keeps the
  first item of each rule and counts the items of a rule it leaves out by folder; a list of names in one line names
  five and counts the rest; status counts every report-only, touched and standing item before any is left out; the
  headline counts each area's marks rather than listing them. What each list keeps (its first item, each rule's
  first mark and the count of the others, the first row of each name and the first note of each detector) is sent
  whole, even past 23,300 bytes. `report` with `paths` keeps, of the marks, blast-radius files and file rows, only
  those that lie there, and counts there what a list leaves out (the headline, footprint, history and rows that name
  no file stay the whole change's, but for a count that says "in the places asked"), and each list that leaves items out names the places they lie in
  (`left.*.folders`, `left.marksIn`, `radius.omittedIn`, `sections[].omittedIn`): narrowed to a place, the answer names the places one level deeper,
  down to single files and a pair's other file, a folder of more files than it can name by the starts of their names
  (`src/user_*`, which `paths` takes too), so asking again with what each answer names reaches every mark, file and
  row that has a path. Marks without one (settings), notes and what was not analysed lie in no place and are only
  counted, and a narrowed answer leaves those marks out.

## What plimsoll does not read

plimsoll reads tracked files and runs nothing but `git`. What only running or configuring your build can tell, it does
not know:

- **CMake.** Include folders named through variables, a target's own sources, `*.cmake` modules, project functions and
  other build systems; a sub-project built on its own.
- **Gradle.** What build scripts and convention plugins add, a catalogue declared in a settings script, and test code
  shared between modules by script.
- **Maven.** Profiles, a parent outside the repository, and properties set outside the pom.
- **MSBuild.** Package references that come through `Choose` or an imported file.
- **Package.swift.** Anything beyond literal names, paths and dependency lists, and which packages only test targets
  use.
- **vcpkg.** Dependencies of features that are not default.
- **Macros.** What a C or C++ macro stands for, and a module or name a Rust macro creates.
- **Rust.** A module file named only under `cfg_attr`, which the build configuration chooses.
- **Preprocessor.** Which branch of an `#if` a build takes.
- **tsconfig.** A base configuration that comes from an installed package.
- **trigger.dev.** Task folders that `dirs` in `trigger.config` names; plimsoll takes the `trigger` folders.

## Speed

The first question on a repository takes a few seconds; every later one, also after an edit, is much faster
(about a quarter of a second on a few thousand files), because plimsoll keeps what it has read in memory while it runs. Measured with plimsoll 0.12.0 on an
Apple M6 (12 cores, 32 GB) against the last 30 commits, medians of three runs, while other work was running (load average 3.7 to 4.8):

| Repository | Files | First question | Later questions | Peak memory |
|---|--:|--:|--:|--:|
| [Obtainium](https://github.com/ImranR98/Obtainium) | 320 | 2.7 s | 0.26 s | 0.2 GB |
| [LocalSend](https://github.com/localsend/localsend) | 1,037 | 2.9 s | 0.22 s | 0.5 GB |
| [nlohmann/json](https://github.com/nlohmann/json) | 1,674 | 12 s | 0.27 s | 0.8 GB |
| [swc](https://github.com/swc-project/swc) | 83,143 | 39 s | 7.2 s | 2.6 GB |

## Install

macOS and Linux, amd64 and arm64:

```sh
curl -fsSL https://raw.githubusercontent.com/julianzh0/plimsoll/main/install.sh | sh
```

The script downloads the binary of the latest [release](https://github.com/julianzh0/plimsoll/releases), checks its
SHA-256 checksum and puts it in `~/.local/bin` (`PLIMSOLL_INSTALL_DIR` changes the folder, `PLIMSOLL_VERSION` picks
a release). You can also download a binary and `checksums.txt` from the release page yourself, or build from source
with Go (see [Development](docs/development.md)).

Windows, amd64 and arm64, in PowerShell:

```powershell
irm https://raw.githubusercontent.com/julianzh0/plimsoll/main/install.ps1 | iex
```

The script does the same and puts `plimsoll.exe` in `%LOCALAPPDATA%\plimsoll`, which it adds to your user PATH
(`$env:PLIMSOLL_INSTALL_DIR` and `$env:PLIMSOLL_VERSION` work as above). Every change runs the unit, integration and
end-to-end tests on Windows amd64 too (all but the signal test: Windows has no SIGTERM); Windows arm64 is built only.

plimsoll is listed in the [official MCP registry](https://registry.modelcontextprotocol.io) as
`io.github.julianzh0/plimsoll`: clients that install from there get an MCP bundle with the binaries above.

### Connect your agent

plimsoll is a local MCP server on standard input and output. It reads no setting; `plimsoll --version` and
`plimsoll --help` only print and exit.

**Claude Code**

```sh
claude mcp add plimsoll -- plimsoll
```

**Codex** (the CLI, the IDE extension and the ChatGPT desktop app share this setting)

```sh
codex mcp add plimsoll -- plimsoll
```

or in `~/.codex/config.toml`:

```toml
[mcp_servers.plimsoll]
command = "plimsoll"
```

**OpenCode**

```sh
opencode mcp add --global plimsoll -- plimsoll
```

**Any other MCP client** (Claude Desktop, Cursor, Antigravity and others), in its server configuration:

```json
{
  "mcpServers": {
    "plimsoll": { "command": "plimsoll" }
  }
}
```

Or let your agent do all of this: see [Let your agent set it up](#let-your-agent-set-it-up).

## Tools

| Tool | Returns |
|---|---|
| `status(repository, base?)` | the areas the change made worse, better or could not analyse and its blast radius, the new or grown marks, one line that counts the marks shown in `report` only, one that counts what the change touched but did not create, one that counts added code without a use, the standing line, one that counts the standing items the repository acknowledges, the footprint and what was not analysed |
| `report(repository, base?, files?, paths?)` | the same areas and blast radius, then what was measured, in a fixed layout, the touched items included, as far as its size allows (G-14). With `files`, also the files that import each named file; with `paths`, only what lies in those folders or files |
| `explain(repository, base?, mark)` | the evidence of one mark, computed again; a long one is cut to the answer's size and counts what it leaves out |

Without `base`, a question compares with the default base the repository declares in `.plimsoll.toml`, and the
answer's first line says so. Every result carries the text in `content` and the same answer as `structuredContent`. An answer may shorten, never
hide: what it leaves out it counts ("and 3 more"), and `structuredContent` holds and counts the same
items as the text.

## Learn more

- [What plimsoll checks](docs/rules.md): every rule, what it measures and its limit, and exactly how
  `.plimsoll.toml` is read.
- [How each language is read](docs/languages.md): the twelve languages, how their imports and test code are found.
- [Protocol](docs/guarantees.md): the MCP revision plimsoll speaks and how it answers questions sent at the same time.
- [Test map](TESTS.md): every test, its level and the guarantee or rule it proves.
- [Setting up with your agent](docs/agent-setup.md): the page your agent follows to install, connect and
  configure plimsoll.
- [Development](docs/development.md): building, testing and the project's structure.

## License

[MIT](LICENSE)
