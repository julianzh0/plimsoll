package snapshot

import (
	"maps"
	"slices"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// loosenedValues are the values of a text key whose change can hide a mark: added test, ignored and acknowledged
// values (code leaves the checks), removed planning values and never rules, a changed default base, an only rule
// added to a folder that had one (it allows more) or a folder's last only rule removed (the folder is free).
func loosenedValues(holds conventions.OwnValue, now, before []string) []string {
	added, removed := missingFrom(before, now), missingFrom(now, before)
	switch holds {
	case conventions.TestFolderPaths, conventions.TestFileNames, conventions.IgnoredFolderPaths, conventions.IgnoredFileNames:
		return sorted(added)
	case conventions.PlanningFolderPaths, conventions.PlanningFileNames, conventions.NeverImportRules:
		return sorted(removed)
	case conventions.BaseName:
		return sorted(slices.Concat(added, removed))
	case conventions.OnlyImportRules:
		ruled := func(rules []string, folder string) bool {
			return slices.ContainsFunc(rules, func(rule string) bool { from, _ := conventions.ImportRuleEnds(rule); return from == folder })
		}
		widened := slices.DeleteFunc(added, func(rule string) bool { from, _ := conventions.ImportRuleEnds(rule); return !ruled(before, from) })
		freed := slices.DeleteFunc(removed, func(rule string) bool { from, _ := conventions.ImportRuleEnds(rule); return ruled(now, from) })
		return sorted(slices.Concat(widened, freed))
	}
	return nil
}

// loosenedBans are the names of the banned entries a change made reach less: removed, or changed in any key but its
// reason, unless the change only removed allowed paths or added files patterns to a list the entry had. A narrowed
// pattern cannot be told from a wider one by its text, so a changed pattern loosens. A name of more than one entry,
// none of which applies, loosens when its entries changed at all.
func loosenedBans(now, before bannedTable) []string {
	var loosened []string
	for name, old := range before.entries {
		current, kept := now.entries[name]
		switch {
		case !kept:
			loosened = append(loosened, name)
		case slices.Equal(slices.Sorted(slices.Values(now.declared[name])), slices.Sorted(slices.Values(before.declared[name]))):
		case len(current) != 1 || len(old) != 1 || entryLoosens(current[0], old[0]):
			loosened = append(loosened, name)
		}
	}
	return sorted(loosened)
}

// entryLoosens says whether an entry reaches less now than at the base, by its keys.
func entryLoosens(now, before map[string]any) bool {
	items := func(entry map[string]any, key string) []string {
		list, _ := entry[key].([]any)
		texts := make([]string, 0, len(list))
		for _, item := range list {
			texts = append(texts, canonicalValue(item))
		}
		return texts
	}
	keys := slices.Sorted(func(yield func(string) bool) {
		for _, entry := range []map[string]any{now, before} {
			for key := range entry {
				if !yield(key) {
					return
				}
			}
		}
	})
	for _, key := range slices.Compact(keys) {
		_, setNow := now[key]
		_, setBefore := before[key]
		switch key {
		case "reason":
		case "allowed":
			if len(missingFrom(items(before, key), items(now, key))) > 0 {
				return true
			}
		case "files": // no files reaches the code files: setting it or dropping it changes what the entry reaches
			if setNow != setBefore || len(missingFrom(items(now, key), items(before, key))) > 0 {
				return true
			}
		default:
			if setNow != setBefore || canonicalValue(now[key]) != canonicalValue(before[key]) {
				return true
			}
		}
	}
	return false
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

// sorted is the values sorted, nil when there are none.
func sorted(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	slices.Sort(values)
	return slices.Compact(values)
}
