package snapshot

import (
	"bytes"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// Folder is one folder that holds code now or held some at the base, itself or in a folder below it.
type Folder struct {
	Name     string // as an answer names it (FolderOf)
	Parent   int    // the index of the folder it lies in, always smaller than its own; -1 for the top folder
	Now      FolderSize
	Together int        // the code lines now of its own files and of every folder below it
	Base     FolderSize // at the base, of the folder it is compared with: itself, or the folder it was moved from
}

// FolderSize is the code lines of the counted files directly in one folder on one side.
type FolderSize struct {
	Name    string // the folder measured; "" when there was none
	Lines   int
	Unknown bool // the content of a file directly in it could not be read on this side
}

// FolderOf is the folder a path lies in, as an answer names it: with a trailing slash, "./" for the top folder.
func FolderOf(filePath string) string { return path.Dir(filePath) + "/" }

// foldersOf are the folders of both sides, the top folder first, then by name.
func foldersOf(rules conventions.Rules, now, before Tree, nowEntries, beforeEntries []Entry, renamedFrom map[string]string) []Folder {
	nowSizes, baseSizes := folderSizes(rules, now.Files, nowEntries), folderSizes(rules, before.Files, beforeEntries)
	base := olderSizes(now.Files, before.Files, nowSizes, baseSizes, renamedFrom)
	names := map[string]bool{}
	for _, sizes := range []map[string]FolderSize{nowSizes, baseSizes} {
		for folder := range sizes {
			for ; !names[folder]; folder = FolderOf(strings.TrimSuffix(folder, "/")) {
				names[folder] = true
			}
		}
	}
	folders := make([]Folder, 0, len(names))
	for folder := range names {
		folders = append(folders, Folder{Name: folder, Now: nowSizes[folder], Base: base[folder]})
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
		if entry.Content != nil || entry.Binary || excluded(rules, entry.Path) || onPaths(rules, entry.Path, rules.GeneratedNames) {
			continue
		}
		if language, found := rules.LanguageOf(entry.Path); found && countsToFolder(language, entry.Path, role(rules, entry.Path, nil)) {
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
func olderSizes(now, older []File, nowSizes, sizes map[string]FolderSize, renamedFrom map[string]string) map[string]FolderSize {
	type move struct{ to, from string }
	arrived, left := map[move]int{}, map[move]int{} // the moved files' lines now, and on the older side
	olderFiles := filesByPath(older)
	for _, file := range now {
		if old := olderFiles[renamedFrom[file.Path]]; file.CodeLines > 0 && old.CodeLines > 0 {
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
