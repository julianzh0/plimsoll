# Changelog

What changed for those who call plimsoll's tools. Versions follow the tags.

## 0.16.0 (2026-12-31)

### Added

- `shape.folder-size:<folder>/`, in `report` only: the code lines of the files directly in a folder are over `folder_lines` (default
  1,500) now and were not at the base, or grew by 300 or more while over it. Code lines are neither blank nor only
  comment, outside test code and generated files; a folder split into subfolders on paper also shows with its
  subfolders together (`docs/rules.md`, "Folders").
- `shape.growth:<folder>/`, in `report` only: a folder over its limit that gained at least `growth_lines` (300) code
  lines and `growth_share` (30 %) of its size since the first commit `growth_days` (14) days before HEAD's date. No
  clock is read: the same commits give the same answer on any day, and the answer names the day it measured from.
- `report` has a `folder use` row for each folder with code in a language whose imports are followed: how many folders
  use it and how many it uses, the most used first. A folder that holds only a program's code, in Go the package
  `main`, is marked `composition`. Numbers only, no limit and no mark.
- Settings `folder_lines`, `growth_lines`, `growth_share` and `growth_days`.

## 0.15.0 (2026-12-18)

### Changed

- A change to `.plimsoll.toml` is a `process.declaration-change:<key>` mark only for the values that can hide a mark,
  and the mark names only those values and the key's way to hide one (`docs/rules.md`, "Loosening declarations"). A
  change that only adds rules or removes exceptions, such as a new `never` rule, is one `status` line naming its keys;
  `report`'s process notes say what changed. Any change to the test, planning and ignored values and to the default
  base still loosens, since it moves code between the product, the tests and outside the checks.

### Added

- A tracked file without a suffix whose shebang names a known interpreter (`python3`, `node`, `uv run`, `dotnet`,
  `cargo` and others, listed per language in `docs/rules.md`) is code of that language: read, counted, its uses of
  added names seen, and never reported as a file without an importer. Any other file without a suffix stays outside
  the code.
- `docs/rules.md` says that import roots added at run time (Python's `sys.path`, Node's `module.paths` or `NODE_PATH`,
  a Makefile's `PYTHONPATH`) are not followed: declare them, for Python as pytest's `pythonpath`.

### Fixed

- A script whose shebang changed its language is read at the base in its language there, so no false syntax-error
  caveat and no lost removed lines.

## 0.14.0 (2026-12-16)

### Added

- `programChanged`: once the program file a running server was started from has changed or is gone (an update while
  it runs), every answer and every refusal carries one note naming the version it runs, as the second line of the
  text and as `programChanged` in the JSON. Restart or reconnect the server before relying on the answers
  (`docs/agent-setup.md`).

### Changed

- A first `.plimsoll.toml`, or any change to it, no longer marks the process area worse: `process.declaration-change`
  is report-only. A changed limit still makes it worse.
- Wiring is analysed once the imports of a changed code file were read, also in a language whose import rings are not
  looked for.
- Test code is also recognized in folders ending in `Tests` or `.UnitTest` (Xcode's `AppTests` and `AppUITests`,
  `Acme.UnitTest`) and in `.cy` files (Cypress); their packages stay out of the runtime dependencies.

### Fixed

- An import rule naming a skipped folder (such as `migrations`) is no longer reported as matching no code; that entry
  is not checked, and the rule still checks its other folders.
- "git could not read the repository: argument list too long" on a blob-less clone with many missing contents: the
  pathspec is narrowed only when the system refuses it, and the files that leaves out are named under not analysed.
- The blast radius includes files that use a C or C++ header without importing it by its path (a header in
  `include/`).
- Licence files and other extensions without an entry are named; older wording of the standing heading and of import
  links corrected.

## 0.13.0 (2026-12-15)

### Added

- `shape.copied-test:<path>:<test>`, a mark in the functions area shown in `report` only: a test the change added, of
  at least 20 lines, nearly the same as at least two other tests of the test files the change touched, values aside;
  it could be one more case of one of them. `explain` names every test alike. The cases a parametrized test lists in
  its head are no part of it (`docs/languages.md`, "Copied tests"). At most 20 touched files with test code and
  100,000 comparisons are read for one question, and 20 copied tests listed per file; what lies past them is counted
  in what was not analysed.

### Changed

- The README lists only the guarantees of kind trust, durability, cleanup, idempotency and ordering; the headline's
  consistency moves to `docs/rules.md`, and parser memory, the work bound and the answer size to `docs/guarantees.md`.
- Built with Go 1.27.5 (standard-library advisories GO-2026-7038, -7049, -7051 and -7052).

## 0.12.0 (2026-12-09)

### Breaking

- `headline.areas[].marks` and `headline.areas[].resolved` are counts (integers), no longer lists of identifiers.
- `left` is a new required field: what an answer left out to stay within its size, counted per list and grouped by
  rule and folder.
- `more` is removed: `status` no longer stops at five marks; its marks, like every list, fill the answer up to its
  size, and what does not fit is counted in `left`.
- `report` no longer holds every item. An answer stays within what a client shows whole (about 10,000 tokens); a
  long one leaves the least important items out and counts them. Ask again with `paths` to reach them.

### Added

- `report` takes `paths`, folders or files relative to the top folder. The answer then keeps only the marks,
  blast-radius files and detector rows that lie there, and `narrowed` names them; a mark with fewer of its files
  elsewhere comes first, so a pair is reached by naming both its files; marks without a path stay; the
  headline and counts stay those of the whole change. A long list of `paths` is itself cut and counted in
  `left.narrowed`.
- `left.marksIn`, `radius.omittedIn` and `sections[].omittedIn` name the folders or files that what was left out
  lies in, like `left.*.folders`. A narrowed answer names places one level below the paths asked for, down to single
  files, and a folder of more files than an answer names by the starts of their names (`src/user_*`), which `paths`
  takes too; following the places each answer names reaches every item left out that has a path. Marks without a
  path (settings) lie in no place: a list says they are only counted, and a narrowed answer leaves them out.
- `counted`, `subject.pathsLeft`, `subject.namesLeft`, `sections[].omitted`, `radius.omitted` and
  `evidence.omitted` count what an answer left out of a list.

- `[[banned]]` in `.plimsoll.toml`: text the repository's own rules ban, each entry with a Go pattern, whether it is
  matched in code or in comments, the files and kinds it reaches, and its reason. A file that holds more matching
  lines than at the base gets `banned.occurrence:<entry>:<path>`, a candidate in the process area that never decides
  `status`; an entry too costly to check, or one that reaches no file, is named, never dropped silently
  (`docs/rules.md`, "Banned text").

### Changed

- The scanner that tells code from comments and strings reads nested block comments, Go raw strings, triple-quoted
  strings with escapes, Rust strings across lines, and a backslash at a line's end as each language's compiler does.

- Detector rows (largest files, pairs changed together, importers, functions over a limit) are no longer cut to five;
  the answer's size decides how many are shown.
