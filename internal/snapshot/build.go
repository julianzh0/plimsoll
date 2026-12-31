package snapshot

import (
	"fmt"
	"maps"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// Build classifies both sides of a source by the rules. It reads nothing and cannot fail. What each code file's content
// says comes from readings, which keep it between questions.
func Build(source Source, rules conventions.Rules, readings *Readings) Snapshot {
	source.Now, source.Before = withoutByteOrderMark(source.Now), withoutByteOrderMark(source.Before)
	changed := changedPaths(source.Changes)
	beforeEntries := unchangedFromNow(source.Before, source.Now, changed)
	nowContent, beforeContent := contentOf(source.Now), contentOf(beforeEntries)
	tracked := trackedPaths(nowContent, beforeContent)
	ownNow, ownBefore := readOwnFile(rules, nowContent, tracked, true), readOwnFile(rules, beforeContent, tracked, false)
	layout := ownLayout(declaredLayout(rules, nowContent, beforeContent, tracked), rules, ownNow, tracked)
	importRules, ruleRecords := importRules(rules, ownNow)
	layout.Rules = ruleRecords
	rules = withLayout(rules, layout)
	rules.TestKinds = ownNow.tests.used()
	rules = withSharedSuffixes(rules, source.Now)
	limits, declaredLimits := declaredLimits(rules, ownNow, ownBefore)
	rules.Limits = limits
	baseRules := withScripts(rules, beforeEntries) // a script may have had another interpreter, or none, at the base
	rules = withScripts(rules, source.Now)
	question := readings.begin()
	defer readings.end(question)
	now := tree(rules, source.Now, nil)
	nowMeasured := measuredFiles(rules, source.Changes, now, Tree{}, nowContent, nil)
	nowReadings := readings.side(rules, nowContent, now.Files, question, changed, nowMeasured.now)
	withWhatTheySay(now.Files, nowReadings)
	withCodeLines(rules, now.Files, nowContent, func(file File) reading { return nowReadings[file.Path] }, readings, question)
	before := tree(baseRules, beforeEntries, unchangedFiles(now.Files, changed))
	measured := measuredFiles(rules, source.Changes, now, before, nowContent, beforeContent)
	beforeReadings := readings.side(baseRules, beforeContent, before.Files, question, changed, measured.base)
	withWhatTheySay(before.Files, beforeReadings)
	withCodeLines(baseRules, before.Files, beforeContent, func(file File) reading { return beforeReadings[file.Path] }, readings, question)
	unreadable := slices.Clone(source.Unreadable)
	now.Settings, before.Settings = settings(source.Now), settings(beforeEntries)
	var unreadableNow []string
	now.Manifests, unreadableNow = manifests(rules, source.Now, nowContent)
	before.Manifests, before.Broken = manifests(rules, beforeEntries, beforeContent)
	if now.Settings == nil && tracks(source.Now, SettingsFile) {
		unreadableNow = append(unreadableNow, SettingsFile)
	}
	if before.Settings == nil && tracks(beforeEntries, SettingsFile) {
		before.Broken = append(before.Broken, SettingsFile)
	}
	now.Broken = unreadableNow
	now.Planning, before.Planning = planningFiles(rules, now.Paths), planningFiles(rules, before.Paths)
	renamedFrom := renames(source.Changes)
	notes := noteFiles(rules, now.Paths, baseNames(beforeEntries, source.BaseOther), renamedFrom)
	now.Planning = slices.Sorted(slices.Values(append(now.Planning, slices.Collect(maps.Keys(notes))...)))
	now.Compose, before.Compose = composeFiles(rules, source.Now), composeFiles(rules, beforeEntries)
	before.Links = links(baseRules, beforeContent, before, beforeReadings, nil)
	atBase := map[string]bool{}
	for _, p := range before.Paths {
		atBase[p] = true
	}
	now.Links = links(rules, nowContent, now, nowReadings, baseImportsOf(source.Changes, before, atBase, beforeReadings))
	unreadable = append(unreadable, unreadableNow...)
	slices.Sort(unreadable)
	applied, compileProblems := compiledBans(rules.Banned, ownNow.bans.applied)
	bans := bannedFiles(rules, applied, source.Changes, renamedFrom, now, before, source.Now, beforeEntries, source.Missing, readings,
		question, int64(rules.Banned.Budget)*(contentBytes(source.Now)+contentBytes(source.Before)))
	return Snapshot{
		AskedBase:           source.AskedBase,
		Base:                source.Base,
		Head:                source.Head,
		MergeBase:           source.MergeBase,
		Modified:            source.Modified,
		Limits:              rules.Limits,
		ReportOnly:          rules.ReportOnly,
		Areas:               rules.Areas,
		BaseDeclared:        source.BaseDeclared,
		OwnFile:             rules.OwnFile,
		DeclaredLimits:      declaredLimits,
		Declarations:        declaredValues(rules, ownNow, ownBefore),
		ImportRules:         importRules,
		OwnFileProblems:     slices.Concat(ownNow.problems, compileProblems),
		Bans:                applied,
		Banned:              bans.files,
		BansUnchecked:       bans.unchecked,
		BansReachingNothing: bans.nothing,
		BansNotCompared:     lacking(bans.notCompared, source.Missing),
		Acknowledged:        Acknowledged{Table: rules.AcknowledgedTable, IDs: ownNow.ack.applied, Widened: ownNow.ack.widened, Problems: ownNow.ack.problems()},
		TestKinds:           testKinds(rules, ownNow.tests, now, before, lackingAtBase(beforeEntries, source.Missing)),
		OwnFileUnreadAtBase: ownBefore.unreadable,
		OwnFileUnread:       ownNow.unreadable,
		Before:              before,
		Now:                 now,
		Changes:             source.Changes,
		Footprint:           footprint(rules, source.Changes, len(source.Since), now, before, nowContent, beforeContent, nowReadings, beforeReadings),
		History:             history(rules, source.Commits, source.Since, source.Names),
		Layout:              layout,
		TestRule:            rules.TestRule(),
		PlanningRule:        rules.PlanningRule(),
		NoteRule:            rules.NoteRule(),
		PlanningMatches:     planningMatches(rules, notes, now.Planning, before.Planning),
		renamedFrom:         renamedFrom,
		Unverified:          unverified(now.Files),
		Untracked:           source.Untracked,
		Submodules:          source.Submodules,
		Unreadable:          slices.Compact(unreadable),
		Missing:             source.Missing,
		Dropped:             source.Dropped,
		Unparsed:            unparsed(nowReadings, beforeReadings),
		SkippedChanges:      skippedChanges(rules, source.Changes),
		Folders: foldersOf(folderSide{rules, now.Files, source.Now, nil}, folderSide{baseRules, before.Files, beforeEntries, renamedFrom},
			earlierSide(rules, source.Earlier, now, source.Now, readings, question)),
		GrowthStart:  growthStart(source.Earlier),
		Additions:    additions(rules, source.Changes, now, atBase, source.Now, nowReadings, beforeReadings),
		SyntaxErrors: syntaxErrors(rules, changed, nowReadings, beforeReadings),
		CopiedTests:  copiedTests(rules, readings, question, source.Changes, source.Missing, nowContent, beforeContent, filesByPath(now.Files), nowReadings),
		Functions:    functionChanges(rules, source.Changes, measured, source.Missing, atBase, now, before, nowContent, beforeContent, nowReadings, beforeReadings),
		Radius: blastRadius(radiusInput{rules: rules, changes: source.Changes, nowContent: nowContent, baseContent: beforeContent,
			now: now, before: before, nowReadings: nowReadings, beforeReadings: beforeReadings, missing: source.Missing, unreadable: source.Unreadable,
			readings: readings, question: question}),
	}
}

// syntaxErrors are the changed code files whose reading on either side met a syntax error, sorted, each once, grouped
// by their language's syntax note, those without one first. A file the change did not touch loses the same statements
// on both sides, so its links compare alike and it is not named.
func syntaxErrors(rules conventions.Rules, changed map[string]bool, sides ...map[string]reading) []SyntaxErrors {
	var found []string
	for _, readings := range sides {
		for path, r := range readings {
			if r.syntaxError && changed[path] {
				found = append(found, path)
			}
		}
	}
	slices.Sort(found)
	byNote := map[string][]string{}
	for _, path := range slices.Compact(found) {
		language, _ := rules.LanguageOf(path)
		byNote[language.SyntaxNote] = append(byNote[language.SyntaxNote], path)
	}
	var groups []SyntaxErrors
	for _, note := range slices.Sorted(maps.Keys(byNote)) {
		groups = append(groups, SyntaxErrors{Note: note, Files: byNote[note]})
	}
	return groups
}

// unparsed are the code files, on either side, that the parser could not read, sorted, each once.
func unparsed(sides ...map[string]reading) []string {
	var found []string
	for _, readings := range sides {
		for path, r := range readings {
			if r.unread {
				found = append(found, path)
			}
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// planningMatches are the entries the planning files of both sides match; a working note added by name matches its
// word.
func planningMatches(rules conventions.Rules, notes map[string]string, sides ...[]string) map[string]PlanningMatch {
	matches := map[string]PlanningMatch{}
	for _, paths := range sides {
		for _, p := range paths {
			matches[p], _ = planningMatch(rules, p)
		}
	}
	for p, word := range notes {
		matches[p] = PlanningMatch{Word: word}
	}
	return matches
}

// noteFiles are the files the change added whose name makes them a working note, each with its word: tracked now,
// at no tracked path of the base and not the new name of a rename, outside the planning and measurement paths, skipped
// folders and [ignore]. A file tracked at the base is never one, so a name match is always new.
func noteFiles(rules conventions.Rules, nowPaths []string, atBase map[string]bool, renamedFrom map[string]string) map[string]string {
	notes := map[string]string{}
	for _, p := range nowPaths {
		if _, renamed := renamedFrom[p]; atBase[p] || renamed {
			continue
		}
		word, found := rules.NoteWord(p)
		if !found || recordPath(rules, p) || leftOut(rules, p) {
			continue
		}
		notes[p] = word
	}
	return notes
}

// baseNames are the tracked paths of the base, of every kind.
func baseNames(entries []Entry, other []string) map[string]bool {
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Path] = true
	}
	for _, p := range other {
		names[p] = true
	}
	return names
}

// renames are the old names of the renamed files, by their new names.
func renames(changes []Change) map[string]string {
	from := map[string]string{}
	for _, c := range changes {
		if c.From != "" {
			from[c.Path] = c.From
		}
	}
	return from
}

// planningFiles are the paths that lie under a planning or review path.
func planningFiles(rules conventions.Rules, paths []string) []string {
	var found []string
	for _, p := range paths {
		if planningPath(rules, p) {
			found = append(found, p)
		}
	}
	return found
}

// tracks says whether a side tracks a path, read or not.
func tracks(entries []Entry, path string) bool {
	return slices.ContainsFunc(entries, func(e Entry) bool { return e.Path == path })
}

// changedPaths are the paths the changes name, a renamed file by both names.
func changedPaths(changes []Change) map[string]bool {
	changed := map[string]bool{}
	for _, change := range changes {
		changed[change.Path] = true
		if change.From != "" {
			changed[change.From] = true
		}
	}
	return changed
}

// unchangedFiles are the files no change names, by path.
func unchangedFiles(files []File, changed map[string]bool) map[string]File {
	unchanged := map[string]File{}
	for _, file := range files {
		if !changed[file.Path] {
			unchanged[file.Path] = file
		}
	}
	return unchanged
}

// unchangedFromNow gives every base entry that no change names the content it has now: it is the same file.
func unchangedFromNow(before, now []Entry, changed map[string]bool) []Entry {
	current := entriesByPath(now)
	entries := make([]Entry, 0, len(before))
	for _, entry := range before {
		if same, found := current[entry.Path]; found && !changed[entry.Path] {
			entry = same
		}
		entries = append(entries, entry)
	}
	return entries
}

// tree classifies one side. A file in known is already classified, so it is taken as it is.
func tree(rules conventions.Rules, entries []Entry, known map[string]File) Tree {
	files := codeFiles(rules, entries, known)
	var side Tree
	for i, entry := range entries {
		side.Paths = append(side.Paths, entry.Path)
		if files[i].Path != "" {
			side.Files = append(side.Files, files[i])
		}
	}
	slices.Sort(side.Paths)
	slices.SortFunc(side.Files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return side
}

// codeFiles classifies the entries, one goroutine per processor, each taking every n-th entry: the role patterns run
// over every test file's content, which on a repository of tens of thousands of files takes seconds by one (swc: 3 s).
// An entry that is no code file gives an empty File; a file in known is taken as it is.
func codeFiles(rules conventions.Rules, entries []Entry, known map[string]File) []File {
	files := make([]File, len(entries))
	workers := runtime.GOMAXPROCS(0)
	var group sync.WaitGroup
	for worker := range workers {
		group.Go(func() {
			for i := worker; i < len(entries); i += workers {
				if file, found := known[entries[i].Path]; found {
					files[i] = file
				} else if file, isCode := codeFile(rules, entries[i]); isCode {
					files[i] = file
				}
			}
		})
	}
	group.Wait()
	return files
}

func codeFile(rules conventions.Rules, entry Entry) (File, bool) {
	if entry.Binary || entry.Content == nil || !mayBeCode(rules, entry.Path) || generatedOrBinary(rules, entry.Content) {
		return File{}, false
	}
	file := File{Path: entry.Path, Role: role(rules, entry.Path, entry.Content), Lines: countLines(entry.Content), Limit: rules.Limits.FileLines}
	if file.Role.IsTest() {
		file.Kind = conventions.KindOf(rules.TestKinds, entry.Path)
	}
	file.Record = recordPath(rules, entry.Path)
	if language, found := rules.LanguageOf(entry.Path); found {
		file.Language = language.Name
	}
	file.Script = rules.Scripts[entry.Path] != ""
	return file, true
}

// lackingAtBase are the base paths whose content a partial clone lacks: changed paths it could not read. An unchanged
// path is read now, so its base is known even when an older commit's content of it is missing.
func lackingAtBase(entries []Entry, missing []string) []string {
	var lacking []string
	for _, entry := range entries {
		if _, found := slices.BinarySearch(missing, entry.Path); found && entry.Content == nil && !entry.Binary {
			lacking = append(lacking, entry.Path)
		}
	}
	return lacking
}

// lacking is the paths a partial clone lacks content of, of those given; an unreadable file has its own line.
func lacking(paths, missing []string) []string {
	return slices.DeleteFunc(paths, func(path string) bool { _, found := slices.BinarySearch(missing, path); return !found })
}

// withWhatTheySay gives each product file what its reading says of it: its test lines, and whether it is a program.
func withWhatTheySay(files []File, readings map[string]reading) {
	for i, file := range files {
		if file.Role == Product {
			files[i].TestLines, files[i].Program = readings[file.Path].testLines, readings[file.Path].program
		}
	}
}

func unverified(files []File) []Extension {
	var extensions []Extension
	for _, file := range files {
		if file.Language != "" {
			continue
		}
		suffix := conventions.Suffix(file.Path)
		index := slices.IndexFunc(extensions, func(e Extension) bool { return e.Suffix == suffix })
		if index < 0 {
			extensions = append(extensions, Extension{Suffix: suffix})
			index = len(extensions) - 1
		}
		extensions[index].Files++
		extensions[index].Lines += file.Lines
	}
	slices.SortFunc(extensions, func(a, b Extension) int { return strings.Compare(a.Suffix, b.Suffix) })
	return extensions
}

// skippedChanges names the skipped folders that hold changed files, by the first skipped folder of each path, with
// how many changed files each holds.
func skippedChanges(rules conventions.Rules, changes []Change) []string {
	counts := map[string]int{}
	for _, change := range changes {
		if folder := skippedFolder(rules, path.Dir(change.Path)); folder != "" {
			counts[folder+"/"]++
		}
	}
	var found []string
	for _, folder := range slices.Sorted(maps.Keys(counts)) {
		noun := "files"
		if counts[folder] == 1 {
			noun = "file"
		}
		found = append(found, fmt.Sprintf("`%s` (%d %s)", folder, counts[folder], noun))
	}
	return found
}

// contentBytes are the bytes of the entries' contents: what a question reads of one side.
func contentBytes(entries []Entry) int64 {
	var n int64
	for _, e := range entries {
		n += int64(len(e.Content))
	}
	return n
}

// filesByPath indexes files by their path.
func filesByPath(files []File) map[string]File {
	byPath := make(map[string]File, len(files))
	for _, f := range files {
		byPath[f.Path] = f
	}
	return byPath
}
