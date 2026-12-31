package snapshot

import (
	"bytes"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// Folder is one folder that holds code now or held some at the base, itself or in a folder below it.
type Folder struct {
	Name     string // as an answer names it (FolderOf)
	Parent   int    // the index of the folder it lies in, always smaller than its own; -1 for the top folder
	Now      FolderSize
	Together int        // the code lines now of its own files and of every folder below it
	Base     FolderSize // at the base, of the folder it is compared with: itself, or the folder it was moved from
	Earlier  FolderSize // at the commit growth is measured from (Snapshot.GrowthStart), chosen as Base is
	// Composition: it has code now, and all of it is of files whose code says they are a program (Go's `package main`).
	Composition bool
}

// FolderSize is the code lines of the counted files directly in one folder on one side.
type FolderSize struct {
	Name    string // the folder measured; "" when there was none
	Lines   int
	Unknown bool // the content of a file directly in it could not be read on this side
}

// GrowthStart is the commit the growth of folders is measured from.
type GrowthStart struct {
	Day       string // the day of its committer date in UTC; "" when there is no such commit
	HoldsBase bool   // the base is this commit or an ancestor of it
	Unread    bool   // git could not read it
}

// FolderOf is the folder a path lies in, as an answer names it: with a trailing slash, "./" for the top folder.
func FolderOf(filePath string) string { return path.Dir(filePath) + "/" }

// folderSide is one side as its folders are measured: its files with their code lines, and for an older side the old
// names of the files renamed since.
type folderSide struct {
	rules       conventions.Rules
	files       []File
	entries     []Entry
	renamedFrom map[string]string
}

// foldersOf are the folders of now and the base, the top folder first, then by name.
func foldersOf(now, before, earlier folderSide) []Folder {
	nowSizes := folderSizes(now.rules, now.files, now.entries)
	base, then := olderSizes(now.files, nowSizes, before), olderSizes(now.files, nowSizes, earlier)
	otherCode := map[string]bool{} // the folders with code that is no program's
	for _, file := range now.files {
		if file.CodeLines > 0 && !file.Program {
			otherCode[FolderOf(file.Path)] = true
		}
	}
	names := map[string]bool{}
	for _, sizes := range []map[string]FolderSize{nowSizes, base} {
		for folder := range sizes {
			for ; !names[folder]; folder = FolderOf(strings.TrimSuffix(folder, "/")) {
				names[folder] = true
			}
		}
	}
	folders := make([]Folder, 0, len(names))
	for folder := range names {
		size := nowSizes[folder]
		folders = append(folders, Folder{Name: folder, Now: size, Base: base[folder], Earlier: then[folder],
			Composition: size.Lines > 0 && !size.Unknown && !otherCode[folder]})
	}
	order := func(f Folder) string { return strings.TrimPrefix(f.Name, "./") } // the top folder's is empty, so first
	slices.SortFunc(folders, func(a, b Folder) int { return strings.Compare(order(a), order(b)) })
	at := map[string]int{}
	for i, f := range folders {
		at[f.Name] = i
		folders[i].Parent = at[FolderOf(strings.TrimSuffix(f.Name, "/"))]
	}
	if len(folders) > 0 {
		folders[0].Parent = -1
	}
	for i := len(folders) - 1; i >= 0; i-- { // from the deepest up: a folder's parent stands before it
		folders[i].Together += folders[i].Now.Lines
		if parent := folders[i].Parent; parent >= 0 {
			folders[parent].Together += folders[i].Together
		}
	}
	return folders
}

// earlierSide is the side growth is measured from: what no change names is as it is now, and only a language whose
// product files can hold test code is parsed.
func earlierSide(rules conventions.Rules, earlier Earlier, now Tree, nowEntries []Entry, readings *Readings, question uint64) folderSide {
	changed := changedPaths(earlier.Changes)
	entries := unchangedFromNow(withoutByteOrderMark(earlier.Files), nowEntries, changed)
	rules = withScripts(rules, entries)
	files, content := tree(rules, entries, unchangedFiles(now.Files, changed)).Files, contentOf(entries)
	parsed := slices.DeleteFunc(slices.Clone(files), func(file File) bool {
		language, _ := rules.LanguageOf(file.Path)
		return !changed[file.Path] || !language.HoldsTestCode()
	})
	withCodeLines(rules, files, content, readings.side(rules, content, parsed, question, nil, nil), readings, question)
	return folderSide{rules, files, entries, renames(earlier.Changes)}
}

// growthStart says which commit growth is measured from.
func growthStart(earlier Earlier) GrowthStart {
	start := GrowthStart{HoldsBase: earlier.HoldsBase, Unread: earlier.Unread}
	if earlier.Time > 0 {
		start.Day = time.Unix(earlier.Time, 0).UTC().Format(time.DateOnly)
	}
	return start
}

// folderSizes are the sizes of the folders that directly hold counted code on one side, or a file that may be counted
// code and whose content could not be read.
func folderSizes(rules conventions.Rules, files []File, entries []Entry) map[string]FolderSize {
	sizes := map[string]FolderSize{}
	for _, file := range files {
		if file.CodeLines > 0 {
			folder := FolderOf(file.Path)
			sizes[folder] = FolderSize{Name: folder, Lines: sizes[folder].Lines + file.CodeLines}
		}
	}
	for _, entry := range entries {
		if entry.Content == nil && !entry.Binary && mayCount(rules, entry.Path) {
			folder := FolderOf(entry.Path)
			sizes[folder] = FolderSize{Name: folder, Lines: sizes[folder].Lines, Unknown: true}
		}
	}
	return sizes
}

// olderSizes are, by a folder's name now, the sizes on an older side that the folders are compared with. A folder
// with code there is compared with itself. One without is compared with the folder it was moved from: the one most of
// its renamed lines came from, when those are more than half of its lines now, more than half of the old folder's
// lines went into it, and the old folder has no code left; that folder then has no size under its old name.
func olderSizes(now []File, nowSizes map[string]FolderSize, older folderSide) map[string]FolderSize {
	sizes := folderSizes(older.rules, older.files, older.entries)
	type move struct{ to, from string }
	arrived, left := map[move]int{}, map[move]int{} // the moved files' lines now, and on the older side
	olderFiles := filesByPath(older.files)
	for _, file := range now {
		if old := olderFiles[older.renamedFrom[file.Path]]; file.CodeLines > 0 && old.CodeLines > 0 {
			m := move{FolderOf(file.Path), FolderOf(old.Path)}
			arrived[m] += file.CodeLines
			left[m] += old.CodeLines
		}
	}
	compared := make(map[string]FolderSize, len(sizes))
	for folder, size := range sizes {
		compared[folder] = size
	}
	for m, lines := range arrived { // two folders cannot both hold more than half of one, nor one more than half of two
		if _, itself := sizes[m.to]; itself || 2*lines <= nowSizes[m.to].Lines || 2*left[m] <= sizes[m.from].Lines {
			continue
		}
		if _, remains := nowSizes[m.from]; !remains {
			compared[m.to] = sizes[m.from]
			delete(compared, m.from)
		}
	}
	return compared
}

// mayCount says, from a path alone, whether the file's code lines count toward its folder; its content may still make
// it a generated file.
func mayCount(rules conventions.Rules, filePath string) bool {
	language, found := rules.LanguageOf(filePath)
	return found && !excluded(rules, filePath) && !onPaths(rules, filePath, rules.GeneratedNames) && countsToFolder(language, filePath, role(rules, filePath, nil))
}

// countsToFolder says whether a file's code lines count toward its folder: product code that is no declaration file.
func countsToFolder(language conventions.Language, filePath string, role Role) bool {
	return role == Product && !slices.ContainsFunc(language.DeclarationFiles, func(pattern string) bool { return nameMatches(pattern, filePath) })
}

// withCodeLines gives each file that counts toward its folder its code lines, by one goroutine per processor: every
// token of every such file is read (swc, 67 MB: 4.4 s by one, 1.3 s by twelve). A file that has them keeps them.
func withCodeLines(rules conventions.Rules, files []File, content map[string][]byte, side map[string]reading, readings *Readings, question uint64) {
	workers := runtime.GOMAXPROCS(0)
	var group sync.WaitGroup
	for worker := range workers {
		group.Go(func() {
			for i := worker; i < len(files); i += workers {
				file := &files[i]
				language, found := rules.LanguageOf(file.Path)
				if found && file.CodeLines == 0 && countsToFolder(language, file.Path, file.Role) {
					file.Program = side[file.Path].program
					file.CodeLines = readings.codeLinesOf(language, language.GrammarOf(file.Path), content[file.Path], side[file.Path], question)
				}
			}
		})
	}
	group.Wait()
}

// codeLinesOf gives the code lines of a content outside the test code its grammar read, counted once per content,
// entry and grammar. A count from a reading the parser could not finish lacks its test code and is not kept.
func (rs *Readings) codeLinesOf(language conventions.Language, grammar string, content []byte, r reading, question uint64) int {
	return keptOrMade(rs, &rs.codeLines, contentKey("code lines\x00"+language.Name+"\x00"+grammar, content), question, func() (int, bool) {
		return codeLines(language.Tokens, content, r.testSpans), !r.unread
	})
}

// codeLines counts the lines that hold a byte that is no white space and lies in no comment and no test code.
func codeLines(tokens conventions.Tokens, content []byte, tests []span) int {
	count, counted := 0, false // counted: the line being read is in the count
	read := func(start, end int) {
		for i := start; i < end; i++ {
			switch c := content[i]; {
			case c == '\n':
				counted = false
			case !counted && bytes.IndexByte([]byte(" \t\r\f\v"), c) < 0 && !inSpans(tests, i):
				count++
				counted = true
			}
		}
	}
	at := 0
	for part := range eachPart(tokens, content, 1, true) {
		if !part.comment {
			continue
		}
		read(at, part.start)
		at = part.end
		counted = counted && bytes.IndexByte(content[part.start:part.end], '\n') < 0
	}
	read(at, len(content))
	return count
}
