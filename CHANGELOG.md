# Changelog

What changed for those who call plimsoll's tools. Versions follow the tags.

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
