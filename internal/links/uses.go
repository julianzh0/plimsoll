package links

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/julianzh0/plimsoll/internal/answer"
	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// folderUseNote says what the folder-use rows count.
const folderUseNote = "folder use: a folder uses another when product code directly in it imports a product file directly in the " +
	"other; type-only imports count; composition: all its code is of a program, which puts other folders together"

// folderUses are, for each folder with code in an analysed language, the others of these folders it uses.
func (g graph) folderUses(files []snapshot.File) map[string]map[string]bool {
	uses := map[string]map[string]bool{}
	var counted []string
	for _, file := range files {
		if file.CodeLines > 0 && g.known[file.Path] {
			uses[snapshot.FolderOf(file.Path)] = map[string]bool{}
			counted = append(counted, file.Path)
		}
	}
	for _, file := range counted {
		from := snapshot.FolderOf(file)
		for _, link := range g.from[file] {
			if !link.Uses() || link.Tests {
				continue
			}
			for _, folder := range g.productFolders(link) {
				if to := folder + "/"; to != from && uses[to] != nil {
					uses[from][to] = true
				}
			}
		}
	}
	return uses
}

// useRowsOf give each of these folders how many of them use it and how many it uses, now: the most used first, then
// the one that uses most, then by name.
func useRowsOf(s snapshot.Snapshot, now graph) []answer.Statistic {
	uses, usedBy := now.folderUses(s.Now.Files), map[string]int{}
	for _, used := range uses {
		for folder := range used {
			usedBy[folder]++
		}
	}
	var folders []snapshot.Folder // by name
	for _, f := range s.Folders {
		if uses[f.Name] != nil {
			folders = append(folders, f)
		}
	}
	slices.SortStableFunc(folders, func(a, b snapshot.Folder) int {
		return cmp.Or(cmp.Compare(usedBy[b.Name], usedBy[a.Name]), cmp.Compare(len(uses[b.Name]), len(uses[a.Name])))
	})
	rows := make([]answer.Statistic, 0, len(folders))
	for _, f := range folders {
		note := fmt.Sprintf("used by %s, uses %s; %s", answer.Plural(usedBy[f.Name], "folder"), count(len(uses[f.Name])), answer.Plural(f.Now.Lines, "code line"))
		if f.Composition {
			note += "; composition"
		}
		rows = append(rows, answer.Statistic{Name: "folder use", Subject: f.Name, Note: note})
	}
	return rows
}
