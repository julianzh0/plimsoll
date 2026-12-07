# Changelog

What changed for those who call plimsoll's tools. Versions follow the tags.

## Unreleased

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

### Changed

- Detector rows (largest files, pairs changed together, importers, functions over a limit) are no longer cut to five;
  the answer's size decides how many are shown.
