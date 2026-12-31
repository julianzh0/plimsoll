# What plimsoll checks

Seven detectors look at a change from different sides:

- **Size** (`shape`): how much product and test code there is, the largest files, new dependencies and new settings,
  and the functions a change made complex or nested deeper.
- **Working habits** (`process`): planning or review notes committed into the repository, and more churn in
  documentation than in code.
- **Settings** (`settings`): names defined twice, and variables only the container setup knows.
- **Hotspots** (`hotspots`): the files changed most often, weighed by their size.
- **Hidden coupling** (`co-change`): files that keep changing together in the same commits.
- **Wiring** (`links`): who imports whom, import rings, folders that depend on each other in a circle, product code
  that imports test code, imports that break a rule the repository declares, the blast radius of a change, and the code a
  change added that nothing uses.
- **Banned text** (`banned`): new lines holding text that an entry of the repository's own `[[banned]]` table
  bans.

Each detector compares now with a base you choose, such as `main`, so old debt stays quiet and new growth stands out.

## What it measures in detail

Every number is measured at the base and now, from the tracked files only:

- product, test and other code lines, and the test ratio (test lines per product line). Test code inside a product file counts as test lines where a language marks it
- when the ratio is over its limit, test code split into files that define tests and test infrastructure that
  defines none, with the largest infrastructure files
- the three largest code files
- the code lines of the files directly in each folder, and each folder over the limit with its subfolders together
  ([folders](#folders))
- the code lines of each folder at the first commit back from HEAD that is 14 days older, to see which folder still
  grows
- for each folder with code, how many other folders use it and how many it uses, as numbers of now with no limit and no
  mark ([folders](#folders))
- for the product files a change touched, each function's cognitive complexity and deepest nesting, at the base and now; code the change moved, split out or copied, files from another project, benchmarks and generated or minified files are left out, and nothing is said about functions the change did not touch
- the settings in `.env.example` and the runtime dependencies of every `package.json`, `go.mod`, `pyproject.toml` (`[project] dependencies`, `[tool.poetry.dependencies]`), `pubspec.yaml`, `pom.xml`, `build.gradle` or `build.gradle.kts`, `Cargo.toml`, `Package.swift` and `Package@swift-<version>.swift`, `vcpkg.json`, `*.csproj` and `Directory.Build.props` or `.targets` outside test code
- the footprint of the change since the base
- churn by area (product, tests, docs, other) over the last 150 non-merge commits
- tracked planning and review files, and documentation churn against product and test churn since the base
- the settings audit: names defined twice in `.env.example`, and compose variables that are not settings
- hotspots: the three code files (or as many as `hotspot_files` sets) with the most changes in usable commits times their lines now, as report rows, with no rule of its own; hotspots and pairs count a file's changes under the name it has now, also those from before a rename git detects (renames on another branch excepted)
- changed together: pairs of code files that share usable commits, at least one product code, neither a file that defines tests, and not two files that the language treats as one unit
- with a `[tests]` table in `.plimsoll.toml`, the test lines of each declared kind of test code that owns test code on
  either side, in the table's order, and the test lines of no declared kind, so the rows add up to the test lines
  (below, "Test kinds")
- test folders and package roots that a project declares in its own configuration or in `.plimsoll.toml`, added to the defaults and named with their source
- the blast radius: the files the change did not touch that use, as a code identifier, a name a changed file altered or removed, through files that pass imports on or use the name, in the same package or Swift target and through the header of a C or C++ source, beside it or included by it under its name; and the importers of a changed file counted as a whole: its changed code has no name plimsoll reads, its code outside declarations or a container's head changed, or a changed declaration holds a syntax error. A changed comment, an added declaration and a re-indented line outside Python alter nothing; a docstring and a Python import are code. Only files of languages whose imports are read count, reached from a changed file of such a language. A changed file in a skipped or ignored folder, generated, or with content missing is not counted and named under "not analysed"; then the number is a lower bound (with none found, "an incomplete count", never a bare 0), and where none is counted it is not analysed. Product files are listed first. A name used through an alias is not seen.
- import links, read from the code: the files that import the changed files and that the change did not touch, directly and at any distance (left out when every changed code file altered nothing), with their folders and the share of product code they hold, the files that import the most others, most first, import rings, cycles between sibling folders, and each new product file that no file imports. With `files`, also the files that import each named file.
- added code without a use: the functions, types and values a change added at the top level of a product file whose name no code or configuration file holds outside its own declaration. A name that only test code holds, or only documentation names, says so. A list in `report` and one count in `status`, never a mark.

What it could not see is always named under "not analysed".

## Rules

| Identifier | Fires when | Limit and source |
|---|---|---|
| `shape.test-ratio:repository` | the test ratio is over its limit now and was not at the base (new), or rose by 0.1 or more while over it (grown) | 2.0, plimsoll's rule: test code at most twice the product code |
| `shape.file-size:<path>` | a code file in a language plimsoll reads is over its line limit now and was not at the base (new), or grew while over it (grown); a file in another one (listed as not verified) is not measured | 1,000 lines, plimsoll's default, the same limit as Pylint's and SonarQube's |
| `shape.folder-size:<folder>/` | the files directly in a folder hold more code lines than its limit now and did not at the base (new), or 300 more than at the base while over it (grown); each subfolder has its own limit ([folders](#folders)). In `report` only | 1,500 code lines, plimsoll's default |
| `shape.growth:<folder>/` | a folder over its folder limit gained at least 300 code lines and at least 30 % of its size in the last 14 days or more, and had not at the base (new) ([folders](#folders)). In `report` only | 300 code lines, 30 % and 14 days, plimsoll's defaults |
| `shape.dependencies:<manifest>` | a runtime dependency was added since the base. Its verify line names the new ones that no tracked lockfile holds (never installed, or not a real package) | any addition |
| `shape.settings:.env.example` | a setting was added since the base | any addition |
| `shape.function-complexity:<path>:<function>` | a function of a product file the change touched has a cognitive complexity over its limit now and is new, or was at or under it at the base and rose by 8 or more; and it nests control flow 4 levels deep, or holds a block of at least 4 statements and 40 tokens that the change wrote twice inside it. Left out: code the change moved or split out of another function, code found in a file at the base, files from another project (by their header or a vendor folder with a licence), benchmarks, generated and minified files. At most ten per measure are compared with the base, the largest rise first; the others are named as not analysed (candidate) | 25, plimsoll's rule, read blind on agent pull requests; measured with SonarSource's cognitive complexity metric |
| `shape.function-nesting:<path>:<function>` | a function of a product file the change touched nests control flow 4 or more levels deep now and deeper than at the base (new), or was that deep and got deeper (grown). The same code is left out; at most ten per measure are compared (candidate). In `report` only | 4 levels, CodeScene's threshold for deep nesting |
| `shape.copied-test:<path>:<test>` | a test the change added, of at least 20 lines, whose body is nearly the same as the bodies of at least two other tests of the test files the change touched, values aside: windows of 5 tokens, strings, numbers and words such as `true` or `null` as one value, at least 4 in 5 of the windows either holds in both. A test that only gains a case in its head (`@ValueSource`, `[InlineData]`, `test.each`, `parametrize`, ...) is not added. The other test named is the earliest alike that the change did not add, or the earliest alike when the change added each; `explain` names them all. At most 20 touched files with test code are read, in path order, and at most 100,000 comparisons made; the rest are said as not compared. At most 20 copied tests of one file are listed, so `report` asked for that file reaches each; the rest are counted. No repository file sets these (candidate). In `report` only | two other tests alike, read blind on agent pull requests (26 of 40 worth acting on) |
| `process.planning-file:<path>` | a file under a planning or review path (below, and those `.plimsoll.toml` declares) is tracked now and was not at the base; or a Markdown file the change added has a working-note name (below; candidate) | repositories hold no planning records; for a name, notes about one change do not belong in the merged repository |
| `process.doc-churn:repository` | over the commits since the base, documentation churn is above product plus test churn | documentation above code |
| `process.limit-change:<key>` | `.plimsoll.toml` sets a limit to another value now than at the base, so a change that raised a limit to clear a mark says so | any change |
| `process.declaration-change:<key>` | `.plimsoll.toml` changed a key of `[layout]`, `[ignore]`, `[imports]` or `[defaults]`, the `[acknowledged]` table (the key is then `acknowledged`), the `[tests]` table (`tests`) or the `[[banned]]` entries (`banned`) since the base so that it can hide a mark ([loosening declarations](#loosening-declarations)); the mark names only the values that loosen. A change that loosens nothing is one `status` line naming its keys, and `report`'s process notes say what changed; editing only a reason, or the order of one kind's patterns, is no change | the key's way to hide a mark |
| `banned.occurrence:<entry>:<path>` | a line of a file a `[[banned]]` entry of `.plimsoll.toml` reaches matches the entry's pattern, in the code or the comments as the entry says (below); new when the base had no such line in the file, grown when the head has more lines of one text than the base, standing when none is new, resolved when none is left (candidate) | the `[[banned]]` table of `.plimsoll.toml` |
| `settings.defined-twice:<NAME>` | a name on two or more lines of `.env.example` that are not commented out (candidate) | plimsoll's rule: one name, one setting |
| `settings.compose-only:<NAME>` | a compose `environment` key that takes its value from the host (no value, or `$`) and that `.env.example` does not name (candidate) | the three lists agree |
| `co-change.pair:<a>+<b>` | two code files changed together in at least 5 usable commits and did not at the base (new), or their share of the commits that touched either rose by at least 0.1 (grown). The mark shows that share and comes after every other mark | 5 shared commits, plimsoll's rule |
| `links.test-import:<path>` | a product file has an import of test code now and had none at the base (new), or has more (grown), and the change added one of these imports (candidate) | product code imports no test code |
| `links.cycle:<path>` | two or more files import each other in a ring, by imports that are not type-only, and did not at the base (new), or the ring has more files (grown), and the change added one of its imports. The path is the ring's smallest (candidate) | files do not import each other in a ring |
| `links.never:<folder>-><folder>` | product code under the first folder imports code under the second, against a `never` rule of `.plimsoll.toml`, and the change wrote one of these imports: new when there were none at the base, grown otherwise, also when the count did not rise. More than at the base without one the change wrote is touched (candidate) | the repository's own rule in `.plimsoll.toml` |
| `links.only:<folder>` | product code under the folder imports code outside it and outside the folders its `only` rule names, and the change wrote one of these imports; new, grown and touched as for `never` (candidate) | the repository's own rule in `.plimsoll.toml` |
| `links.folder-cycle:<folder>` | two or more folders directly under one folder depend on each other in a cycle, through imports between product files below them, and none of them did at the base (new), or the cycle has more folders (grown), and the change added one of the imports between them. The folder is the cycle's smallest (candidate) | the Acyclic Dependencies Principle (Robert C. Martin) |

### The headline

`status` and `report` start, after their first line (and the note that the program file changed, when it did), with
the change per area and its blast radius. An area is
worse when a change made a new or grown mark of a kind that decides it; not analysed when none of its deciding rules
ran (nothing to check, or what they read could not be read); better when it passes and a mark of a deciding kind was
resolved. Wiring is analysed once the imports of a changed code file were read, also in a language whose import rings
are not looked for. Report-only kinds never move an area, and neither does `process.declaration-change`: a repository
that declares its rules sees the change listed, not its process marked worse; a changed limit still makes it worse.

Every area the structured headline shows as worse counts the marks it rests on, and the `report` of the same question
lists or counts each of them; `status` and `report` carry the same headline, built before an answer leaves any mark out
to stay within its size ([answer size](guarantees.md#answer-size)).

| Area | Deciding kinds | Other kinds of the area |
|---|---|---|
| size | `shape.test-ratio` | `shape.file-size`, `shape.folder-size`, `shape.growth` |
| dependencies | `shape.dependencies` | |
| wiring | `links.cycle`, `links.never`, `links.only` | `links.test-import`, `links.folder-cycle`, `co-change.pair` |
| functions | `shape.function-complexity` | `shape.function-nesting`, `shape.copied-test` |
| settings | `settings.defined-twice` | `settings.compose-only`, `shape.settings` |
| process | `process.planning-file`, `process.limit-change` | `process.declaration-change`, `process.doc-churn`, `banned.occurrence` |

### Folders

A folder is any directory, in every language, and is written with a trailing slash; the top folder is `./`. Its size is
the code lines of the files directly in it: lines that are neither blank nor only comment, of product files in a language
plimsoll reads. Test code, also inside a product file, generated files and `*.d.ts` files do not count; the file-size
rule goes on counting every line of a file. A generated file without a marker belongs in `[ignore]`. A JavaScript or
TypeScript regex literal that holds `/*` or a backtick makes the rest of its file be misread.

`report` also shows a folder with its subfolders together when its lines, without the subfolders that have a row
themselves, are over the limit, so a folder split into subfolders on paper stays visible.

A folder without code at the base is compared with the folder it was moved from: the one that more than half of its
lines came from, when more than half of that folder's lines went into it and that folder has no code left. This holds as
far as git sees the renames: a file changed by more than half reads as removed and added. A folder with a file whose
content could not be read on one side is not compared.

Growth is measured from the first commit back from HEAD, along first parents, whose committer date is at least
`growth_days` days before HEAD's; the answer names its day (UTC). On a line with few commits that day lies further back,
and with dates out of order it need not be the newest such commit. No clock is read, so the same commits give the same
answer on any day. A folder without code then has no size to grow from and gets no item; a moved folder is compared
with its old self, as above, and lines moved into a folder that had code count as growth. A base no newer than that
commit counts as no growth, so growth that holds now is new.

`report` has a `folder use` row for each folder with code in a language whose imports are followed: how many other
folders use it, how many it uses, and its code lines; the most used comes first. One folder uses another when product
code directly in it imports a product file directly in the other. A folder and its own subfolder count like any two, and
type-only imports count; imports in or of test code and Rust's `mod x;` do not. A folder whose code is all of a
program, in Go the package `main`, is marked `composition`: it puts the others together, so using many is its job. What
the rows cannot see is in [How each language is read](languages.md#uses-between-folders).

### Loosening declarations

A change to `.plimsoll.toml` is a `process.declaration-change` mark only for the values that can hide a mark:

| Key | Loosens |
|---|---|
| `[layout]` `test_folders`, `test_files` | any change: its code moves between the product and the test checks |
| `[layout]` `planning_folders`, `planning_files` | any change: its files become planning records or stop being them |
| `[defaults]` `base` | any change: a question that names no base compares with another commit |
| `[ignore]` `folders`, `files` | any change: its files leave every check or come back into them |
| `[imports]` `never` | a rule removed |
| `[imports]` `only` | an entry added to a folder that had an `only` rule at the base, or a folder's last entry removed; a first rule for a folder, or one of several entries removed, tightens |
| `[acknowledged]` | an identifier added, the widened form included |
| `[[banned]]` | an entry removed; or changed in any key but `reason`, except removing `allowed` paths and adding `files` patterns to an entry that had `files`. A changed `pattern` loosens whatever its text, since a narrowed regular expression cannot be told from a wider one by its text; setting or dropping `files` changes what the entry reaches, so it loosens too. A name shared by several entries, none of which applies, loosens when its entries change at all |
| `[tests]` | any change, only while a `[[banned]]` entry on either side selects files by a declared test kind |

### Scripts without a suffix

A tracked file without a suffix (and not a dotfile) whose first line is a shebang naming an interpreter below is code
of that language entry: read, parsed, counted in the footprint, its imports and uses seen, and run without an import of
it, so it is never a file without an importer. The shebang names the interpreter by its path or through `env` (its
options and variables are skipped); an entry's interpreter is the program's name, a pattern, then the words it must be
given first. Any other file without a suffix stays outside the code, as before.

| Entry | Interpreters | Source, or why none |
|---|---|---|
| `typescript` | `node`, `nodejs`, `deno`, `bun`, `tsx`, `ts-node` | each tool's own documentation of a `#!` line (Node.js CLI, Deno "hashbang", Bun, tsx, ts-node README) |
| `go` |  | none: `go run` takes `.go` files only (`go help run`) |
| `python` | `python`, `python[0-9]*`, `pypy`, `pypy[0-9]*`, `uv run` | Python's tutorial, "Executable Python Scripts"; PyPy; uv, "Running scripts" (`#!/usr/bin/env -S uv run --script`) |
| `dart` | `dart` | Dart's language tour, a script's `#!` line |
| `java` | `java --source` | JEP 330: a source file run by a shebang must not end in `.java` |
| `kotlin` |  | none: `kotlin` runs a script by its `.main.kts` suffix |
| `rust` | `cargo`, `rust-script` | RFC 3502 (cargo script): a file that lacks an extension is a single-file package, `#!/usr/bin/env cargo`; rust-script's documentation: scripts need not end in `.rs` |
| `csharp` | `dotnet` | Microsoft Learn, file-based apps: `#!/usr/bin/env dotnet`, and the extension may be dropped |
| `swift` | `swift` | the Swift interpreter, `#!/usr/bin/swift` |
| `c` |  | none: no common interpreter runs a C file by a shebang |
| `cpp` |  | none: no common interpreter runs a C++ file by a shebang |

A script's imports are resolved like any file's of its language, under the roots its language reads and those the
repository declares. A folder a file adds to its import path at run time (Python's `sys.path`, Node's `module.paths`
or `NODE_PATH`, a Makefile's `PYTHONPATH`) is not followed: declare it, for Python as pytest's `pythonpath`.

### Planning and review paths

A file is a planning or review record when it lies under one of these paths or bears one of these names. A folder
of one name is matched at the root only, a chain of folders at any depth; the names are matched wherever the file
lies. A repository adds its own with `planning_folders` and `planning_files` (below).

| Path | Where it comes from |
|---|---|
| `docs/superpowers/` | the superpowers skills' specs and plans |
| `docs/stories/`, `docs/plans/`, `docs/specs/` | per-change stories, plans and specs |
| `.claude/plans/` | Claude Code's plan folder when it is pointed into the project (`plansDirectory`) |
| `.cursor/plans/` | Cursor's Plan Mode, a plan saved to the workspace ([Plan Mode](https://cursor.com/docs/agent/plan-mode); the folder is named in [Best practices for coding with agents](https://cursor.com/blog/agent-best-practices)) |
| `.planning/phases/`, `.planning/quick/`, `.planning/research/`, `.planning/threads/`, `.planning/todos/`, `.planning/debug/`, `.planning/seeds/`, `.planning/codebase/`, `.planning/ui-reviews/` | GSD: the folders its pull-request filter leaves out of review; its project files (`STATE.md`, `ROADMAP.md`, `PROJECT.md`) stay ([PR branch filtering](https://github.com/open-gsd/gsd-core/blob/main/docs/features/pr-branch-filtering.md)) |
| `REQUIREMENTS.md`, `SPEC.md`, `PLAN.md`, `*_PLAN.md` | requirement, spec and plan files written for one change |

#### Working-note names

A Markdown file (`.md`, `.mdx`) that a change adds outside these paths, the measurement paths, skipped folders and
`[ignore]`, is also a planning or review record when its name holds a working-note word. That mark is a candidate (a
name is an inference), shows once, in the change that adds the file, and never stands; it counts in "tracked planning
and review files" of that answer but changes no churn row and no record flag. A file tracked at the base, or the new name of a rename git detects, is not added. The name is split into words
at `_`, `-`, `.`, spaces and a change from a lower-case letter or digit to an upper-case one; words compare in any case
(ASCII letters only), and the answer names the first matching word from the left.

| Words | When |
|---|---|
| `handoff`, `handover`, `worklog`, `scratch`, `complete`, `completion`, `final` | on its own (`HANDOFF.md`, `FinalStatus.md`) |
| `phase`, `task` | with a number in the same word (`PHASE3_COMPLETE.md`, `task6-notes.md`) |
| `next steps`, `work log` | as a pair (`NEXT_STEPS.md`) |
| `summary`, `status`, `report`, `plan`, `analysis`, `findings`, `investigation`, `verification`, `results`, `progress`, `checklist` | only beside another word with a letter `a` to `z`: alone they also name lasting files, such as a book's `SUMMARY.md` (`IMPLEMENTATION_SUMMARY.md`, `fix-status.md`) |

Files in folders named `.changeset`, `.github`, `.claude`, `.cursor`, `templates`, `template`, `fixtures`,
`__fixtures__`, `examples`, `example` or `snippets` are never working notes by name.

The list was set from the names agents leave most often (GitHub-wide counts, agent tools' own rules and user reports)
and measured blind before it was set: on 80 agent pull requests from 80 repositories, 72 of its marks were working
notes; on 2,200 commits of human projects it fired on none. A word joins only after the same check: its marks read
blind on agent pull requests no earlier check has read, and its rate on human commits. A repository adds its own names
with `planning_files`; a rename that git cannot detect (beyond 1,000 changed paths, or a source a partial clone lacks)
reads as an addition.

Something over its limit at the base and no longer over it is reported as resolved. Something over it on both
sides that did not grow is standing. The function rules look only at the files a change touched, so they have no
standing and no resolved items. A function is named by its path and name, and a second function of the same name in
one file by `#2`.

Some kinds are shown in `report` only: a file over its line limit (new or grown), settings added,
documentation churn, compose-only settings, pairs of files that changed together, imports of test
code, folder cycles, functions nested deeper and text a `[[banned]]` entry bans. Seven outside models judged real answers of each kind and found them useful as background
but too noisy to show on every change. A file crossing its line limit was read blind in 150 agent pull requests: worth
acting on in 45, most others a file long by nature, a small addition that tipped it over, or moved, vendored or
generated code. Banned text was read blind in 150 agent pull requests: worth acting on in 104, but they came from
only seven repositories, too few to tell how it holds elsewhere. `status` counts them in one line; `report` lists them; `explain` gives their
evidence.

A link item that is new or larger since the base although the change added none of its imports (a file moved, or a
new file made existing imports readable) is touched: `status` counts it in one line, `report` lists it, and `explain`
gives its imports. An import is added when the change wrote its statement: the file is new, or the file at the base
neither wrote the same import nor reached the same target.

### Your own limits and layout

A repository may set its own limits and declare its layout and import rules in `.plimsoll.toml` at its root. The
example file, every key and the import rules are in the [README](../README.md#your-own-rules); this section holds how
plimsoll reads the file.

The function limits cannot be set in the file: they are the ones the measurement was read against.

A declaration adds to the defaults and takes none away, and now's file applies to both sides of a question. Every
mark names its limit's source, for example "1,500 lines, set by `.plimsoll.toml`", every report names what the file
declares, and a limit or a declaration that changed since the base is itself a mark. The file switches no rule off:
an acknowledged item is still measured and counted, only listed apart, and `[ignore]` is the one way to leave files out of the count: test code declared here counts as test code. A folder is a plain path, and a
bare name is a folder at the root. A file pattern matches a file's name in any folder, never a path across folders. A test folder that is the root or a package root, a planning folder that is the
root, and a file name that is only `*`, are not applied. A file under a declared planning path is a planning record
like one under a default path: it keeps its role and its lines, and is left out of hotspots, pairs, the churn rows and
the footprint's documentation lines; so a planning folder that holds code takes that code out of them too. A folder,
an end of an import rule or an acknowledged identifier may hold a space or a letter outside ASCII (no quote, no
backtick, no control or invisible character): it is then used only when it names a tracked path, or, for an
identifier, an item of the answer, written exactly as git and the answer write it (no other Unicode normalisation and
no other case). One that names nothing is not used and never printed: the answer names its key and its position, or,
for the acknowledged table, counts it. A name, a value, a pattern and each folder of an import rule hold at most 200
bytes, an acknowledged identifier at most 600; a longer one is not applied and never printed.

The file is read as TOML, in any of its spellings (tables, dotted keys, inline tables, multi-line strings). A file that
is no valid TOML, a key set twice among them, applies nothing: the answer names the file and the line, first under "not
analysed", says that plimsoll's defaults apply and that its import rules were not checked, and never shows the file's
text. In a valid file, a key plimsoll does not know, a table it does not read, a value that is no number above 0 (a
whole number up to 2^53 for a limit that counts), a list that is no list of text and a key outside a table are named
under "not analysed", and what they name keep their default. Acknowledged entries are listed by identifier. A key or table name that is no
plain name (letters, digits, `_`, `-`, parts joined by `.`) is counted there, not printed. A declared value that matches no
tracked file, or that is no plain path or file-name pattern, is named there too and not used. A question without a
base whose repository declares no usable default base is refused with one sentence that says why.

#### Import rules

A rule is one text `"<folder> -> <folder>"`: two folders from the root, in the form of `test_folders`, joined by one
`->`. Product code under the first folder is the importing side; test code and other code never are.
A broken rule is information, never a gate or an exit code, and a rule checks only the import-direction part of an
architecture test: outside packages and everything that is not an import stay in the team's own test.

- `never = ["a -> b"]`: code under `a` imports no code under `b`. An import breaks the rule when every code file it
  reaches lies under `b`. The two folders differ and neither lies inside the other.
- `only = ["a -> b", "a -> c"]`: code under `a` imports code only under `a` itself and under the folders its entries
  name; every entry with the same first folder belongs to one rule. An import breaks the rule when none of the code
  files it reaches lies there, so a folder created later is outside until an entry names it.
- Rules are checked each on its own, and each has one mark. `only = ["a -> s"]` with `never = ["a -> s/internal"]`
  allows `s` except `s/internal`. A `never` whose target the same folder's `only` rule already leaves out repeats it,
  and one import then gives two marks.
- An import counts once per importing file and target, type-only imports included. The mark names up to five imports
  the change added, by file and line.
- A break already at the base is standing, also when the rule was declared in this change. A break made only by
  moving a file into the folder, or by an import that only became readable, is touched. A file renamed inside the
  folder keeps its imports and stays standing.
- A rule whose folder holds no product code, whose `never` target holds no code, or whose folder holds only files
  whose imports are not read, checks nothing and says so first under "not analysed". A value that is not in this
  form is counted there, never printed.

A rule sees the links plimsoll reads, nothing else: an import of an outside package, a use through a third file
(one that only passes imports on), and an import that is ambiguous, not found or built at run time are not seen. Per
language, besides:

| Language | A rule does not see |
|---|---|
| Go | a module no tracked `go.mod` declares, or one that neither a `go.work` using both nor a local `replace` brings to the importer (it counts as outside) |
| Java, Kotlin | a class written with its full name and no import |
| C# | use of the same or a parent namespace, which needs no `using`; what a `global using` serves |
| Swift | use between two folders of one target; a rule whose folder lies inside a target that also holds code outside it |
| TypeScript, JavaScript | a base configuration from an installed package; a package entry that only untracked build output holds; `import()` and `require()` with a computed name |
| Python | `import_module()` with a computed name |
| Dart | nothing beyond the common list |
| Rust | a path written in code without `use`; a module or name a macro creates |
| C, C++ | an include folder only the build knows; an include a macro names; C++ modules |

#### Test kinds

`[tests]` names the kinds of test code a repository runs or names apart, by its own words, each with its path
patterns: `integration = ["**/*_integration_test.go", "tests/integration/**"]`. `report` then counts, at the base and
now, the test lines of each kind that owns a test-code file (an empty one included) and the test lines of no declared
kind; the rows add up to the test lines (the row of no declared kind shows whenever a kind has a usable pattern). A
note names the kinds in order with their patterns in use: each kind's patterns that match a file it owns. `status` shows no row, and no kind is a mark.

- A name is 1 to 200 ASCII letters, digits, `_` and `-`, written bare or quoted. Any other name is counted under
  "not analysed", never printed, and its patterns are not used. A name set twice is no valid TOML, so the file applies
  nothing. Kinds count in the order the file writes them, under `[tests]`, as `tests.<name>` keys or in an inline table.
- A pattern is a path from the root, segments joined by `/`, matched against a tracked file's whole path. A
  segment holds ASCII letters, digits, `.`, `_`, `+`, `-` and the wildcards `*` (any run of characters within the
  segment) and `?` (one character); a segment that is exactly `**` stands for any number of folders, none included,
  and as the last segment for every file below. So `e2e/**` is a folder, `**/*IT.java` a file name at any depth,
  `**/src/androidTest/**` a folder chain at any depth. A pattern without `/` matches at the root only, unlike
  `test_files`. A pattern with a leading or trailing `/`, an empty, `.` or `..` segment, `**` inside a longer segment,
  any other character (`[`, `{`, `!`, `\`, a space), or over 200 characters is unusable: counted per kind, never
  matched. A runner's glob is translated, not copied: one pattern per brace alternative. The first 100 usable
  patterns of the table, in file order, are matched; any beyond are declared (a change to them is marked) but not
  matched, and named per kind under "not analysed". So at that boundary the order of a kind's patterns decides which
  are matched, and reordering them is still no change to the table. An unusable value is no declared pattern: adding
  or removing one is counted under "not analysed", not marked.
- A test-code file belongs to the first kind, in the table's order, with a pattern that matches its path; the order of
  one kind's patterns means nothing. A kind labels test code only: whether a file is test code is decided as before,
  by the shared rules, the project's own files and `[layout]`.
- Now's table applies to both sides. When a partial clone lacks the base content of a changed test file, the row of
  the kind that owns it (or the row of no declared kind, also for a product file of a language whose product files hold
  test code, such as Rust) gives the lines now and leaves the base uncounted; the other rows stay exact.
- Under "not analysed": an unusable pattern; a pattern that matches no tracked file (with `<folder>/**` named when it
  is a folder that holds files); a pattern that matches product code, with how many files; a pattern of a kind that
  owns test code but matches none of it; and a kind with usable patterns that owns no test code, with why: its files
  belong to earlier kinds (each named), or its patterns match no test code.
- What no path expresses cannot be declared: pytest markers, JUnit tags, xUnit traits, Go build tags that file names
  do not follow, CTest labels, test code inside product files (Rust's `#[cfg(test)]` lines count as no declared
  kind). Benchmarks are not a kind of test code.

#### Banned text

`[[banned]]` lists text the repository's own rules already ban, each entry with its reason, so that a change adding
it is told at once: `banned.occurrence:<entry>:<path>`, a candidate in the process area that never decides `status`.

```toml
[[banned]]
name = "no-print"                 # what marks call the entry
pattern = '\bprint\('             # a Go regular expression, put to one line at a time
matches = "code"                  # or "comments"; "code" when left out
files = ["**/*.sh", "tools/**"]   # path patterns as in [tests]; the code files when left out
kinds = ["product"]               # product, test, or a kind [tests] declares; any role when left out
allowed = ["src/log/**"]          # path patterns it does not reach
reason = "logging goes through src/log"
```

- `name` and `pattern` are required. A name is 1 to 200 ASCII letters, digits, `_` and `-`. A pattern is what Go's
  `regexp` compiles and must not match empty text anywhere in a line (`x*` and `\b` cannot), nor need
  a line feed or carriage return, as each line is matched without its end; it is never printed. `reason` is for the file's readers and is
  never printed either. Any other key, a value of the wrong type, an empty list or one bad value in a list refuses that
  entry alone, named under "not analysed" by its position; entries sharing a name are all refused. `product` and
  `test` always mean the built-in roles, so a `[tests]` kind of either name cannot be named in `kinds`.
- Without `files` an entry reaches the code files of the 12 languages (not binary, not generated, not under a skipped
  folder or `[ignore]`). With `files` it reaches every tracked file a pattern selects that is not binary and not
  under a skipped folder or `[ignore]`; a file in none of the languages, such as a script, is matched as its plain
  lines, and an entry with `kinds` or on comments reads nothing there. `allowed` subtracts last. `.plimsoll.toml` is
  never matched.
- The code view blanks every comment and every string literal; what stands in a string's interpolation hole is code.
  The comments view keeps the comments alone. A match counts only where it covers a byte its view kept, and a line with
  two matches is one occurrence.
- A mark is new when the base had no such line in the file, grown when the head has more lines of one text (spaces
  brought to one) than the base, standing when none is new, resolved when none is left. A moved or re-indented line is
  not new. The head's entries apply on both sides, so an entry added now finds its old occurrences standing. The
  hint names the first new lines; `explain` lists them, or the lines of a standing mark, the first 1,941 of each (as
  many as one answer can hold).
- A table whose patterns, compiled and with the search for their texts, take more memory than Go accepts for one
  pattern's instructions (128 MiB), or that names more than 100 distinct path patterns, applies none of its entries;
  which entries run never depends on their order.
- An entry is matched only on the lines that hold a text every match of it holds (`time.Sleep(` for `time\.Sleep\(`),
  found for all entries in one pass over each file; an entry without such a text tries every line. Before any entry is
  matched, each is charged its work: every line it would be tried on, at the line's bytes and one, times its compiled
  size, on every file it reaches by its `files`, `kinds` and `allowed`. An entry that can match spaces alone is charged
  twice, and searches a line on past a match over blanked text alone while that charge lasts in the file. Entries are
  admitted in table order while the work stays within 37 instructions per byte the question reads, which adds at most
  about the question's own cost; finding the lines, each step of it charged as three instructions, stops once it passes
  that, however many files are searched at once. An entry past it, or past its charge in a file it reaches, is reported
  as "banned entry `<name>` of `.plimsoll.toml` not checked: too costly here", never dropped silently, and gives no
  mark; the entries after it are still admitted while they fit. An entry that reaches no file, at the head or the base,
  is reported as "banned entry `<name>` of `.plimsoll.toml` checks nothing: it reaches no tracked file", so a typo in
  `files` does not read as a clean repository; the files an entry reaches whose content a partial clone lacks are named
  as not compared, and give no mark. The memory an entry's marks would hold is charged the same way: each file it would
  be tried on as one mark, with the lines there that hold its texts, at most 1,941; entries are admitted only while that
  fits in the 128 MiB their patterns left.
- Not seen: a TypeScript or JavaScript regex literal that holds a backtick makes the rest of the file read as a
  string, so neither view sees anything after it; regex literal bodies, JSX text and preprocessor lines read as code;
  string contents, Python docstrings included, are in neither view.
- A change that makes an entry reach less ([loosening declarations](#loosening-declarations)) is a `process.declaration-change:banned` mark.
