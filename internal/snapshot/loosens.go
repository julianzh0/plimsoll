package snapshot

import (
	"cmp"
	"maps"
	"slices"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// loosening is the direction in which a change to a list of values can hide a mark.
type loosening int

const (
	addedLoosens   loosening = iota + 1 // the values leave code out of a check: one added loosens
	removedLoosens                      // the values are rules: one removed loosens
	eitherLoosens                       // any value added or removed loosens
)

// loosened are the values of a change that loosen in that direction, sorted.
func loosened(how loosening, now, before []string) []string {
	var values []string
	if how != removedLoosens {
		values = missingFrom(before, now)
	}
	if how != addedLoosens {
		values = append(values, missingFrom(now, before)...)
	}
	return sortedNames(values)
}

// loosenedValues are the values of a text key whose change can hide a mark: added test, ignored and acknowledged
// values (code leaves the checks), removed planning values and never rules, a changed default base, an only rule
// added to a folder that had one (it allows more) or a folder's last only rule removed (the folder is free).
func loosenedValues(holds conventions.OwnValue, now, before []string) []string {
	switch holds {
	case conventions.TestFolderPaths, conventions.TestFileNames, conventions.IgnoredFolderPaths, conventions.IgnoredFileNames:
		return loosened(addedLoosens, now, before)
	case conventions.PlanningFolderPaths, conventions.PlanningFileNames, conventions.NeverImportRules:
		return loosened(removedLoosens, now, before)
	case conventions.BaseName:
		return loosened(eitherLoosens, now, before)
	case conventions.OnlyImportRules:
		ruled := func(rules []string, folder string) bool {
			return slices.ContainsFunc(rules, func(rule string) bool { from, _ := conventions.ImportRuleEnds(rule); return from == folder })
		}
		widened := slices.DeleteFunc(missingFrom(before, now), func(rule string) bool { from, _ := conventions.ImportRuleEnds(rule); return !ruled(before, from) })
		freed := slices.DeleteFunc(missingFrom(now, before), func(rule string) bool { from, _ := conventions.ImportRuleEnds(rule); return ruled(now, from) })
		return sortedNames(slices.Concat(widened, freed))
	}
	return nil
}

// loosenedBans are the names of the banned entries a change made reach less: removed, or, among the changed names,
// changed in any key but its reason, unless the change only removed allowed paths or added files patterns to a list
// the entry had. A narrowed pattern cannot be told from a wider one by its text, so a changed pattern loosens. A name
// of more than one entry loosens when its entries changed at all.
func loosenedBans(now, before bannedTable, changed []string) []string {
	names := missingFrom(slices.Collect(maps.Keys(now.entries)), slices.Collect(maps.Keys(before.entries)))
	for _, name := range changed {
		if current, old := now.entries[name], before.entries[name]; len(current) != 1 || len(old) != 1 || entryLoosens(current[0], old[0]) {
			names = append(names, name)
		}
	}
	return sortedNames(names)
}

// entryLoosens says whether an entry reaches less now than at the base, by its keys: an allowed path added, a files
// pattern removed, or any other key but the reason changed.
func entryLoosens(now, before map[string]any) bool {
	keys := maps.Clone(before)
	maps.Copy(keys, now)
	for key := range keys {
		how := cmp.Or(map[string]loosening{"allowed": addedLoosens, "files": removedLoosens}[key], eitherLoosens)
		if key != "reason" && len(loosened(how, entryValues(now, key), entryValues(before, key))) > 0 {
			return true
		}
	}
	return false
}

// entryValues are an entry's values of a key as texts: a list's items, another value whole, none when unset. An unset
// files list stands for every code file, as "", so setting or dropping it changes what the entry reaches.
func entryValues(entry map[string]any, key string) []string {
	value, set := entry[key]
	list, isList := value.([]any)
	switch {
	case !set && key == "files":
		return []string{""}
	case !set:
		return nil
	case !isList:
		return []string{canonicalValue(value)}
	}
	texts := make([]string, 0, len(list))
	for _, item := range list {
		texts = append(texts, canonicalValue(item))
	}
	return texts
}

// selectsByKind says whether a banned entry on either side reaches files by a declared test kind.
func selectsByKind(b conventions.Bans, now, before bannedTable) bool {
	byKind := func(entry map[string]any) bool {
		kinds, _ := tomlTexts(entry["kinds"])
		return slices.ContainsFunc(kinds, func(kind string) bool { return kind != b.Product && kind != b.Test })
	}
	for _, entries := range slices.Concat(slices.Collect(maps.Values(now.entries)), slices.Collect(maps.Values(before.entries))) {
		if slices.ContainsFunc(entries, byKind) {
			return true
		}
	}
	return false
}

// missingFrom are the values of these that are not in those, in their order.
func missingFrom(those, these []string) []string {
	return slices.DeleteFunc(slices.Clone(these), func(v string) bool { return slices.Contains(those, v) })
}
