package links

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// siblingImport is one import that counts between two folders directly under one parent.
type siblingImport struct {
	parent, from, to string // the parent ("." is the repository's top folder) and two of its child folders, as paths
	link             snapshot.Link
}

// siblingImports are the imports between product files that count for folder cycles, by importing file and line:
// the lowest folder that holds both ends is the parent, and an import whose file or target lies directly in the
// parent, or whose two files are in one of the rings, gives none.
func (g graph) siblingImports(rings [][]string) []siblingImport {
	ringOf := map[string]int{}
	for i, ring := range rings {
		for _, member := range ring {
			ringOf[member] = i + 1
		}
	}
	var found []siblingImport
	for _, from := range g.files {
		if g.roles[from] != snapshot.Product {
			continue
		}
		for _, link := range g.from[from] {
			if ring := ringOf[from]; link.Folder || ring == 0 || ringOf[link.To] != ring {
				found = append(found, g.siblingsAlong(link)...)
			}
		}
	}
	return found
}

// siblingsAlong are the pairs of sibling folders one import joins, each once: several folders it reaches may lie under
// one sibling.
func (g graph) siblingsAlong(link snapshot.Link) []siblingImport {
	var found []siblingImport
	for _, target := range g.productFolders(link) {
		parent, from, to, siblings := siblingsOf(path.Dir(link.From), path.Clean(target))
		if siblings && !slices.ContainsFunc(found, func(i siblingImport) bool { return i.parent == parent && i.to == to }) {
			found = append(found, siblingImport{parent: parent, from: from, to: to, link: link})
		}
	}
	return found
}

// productFolders are the folders of the product files an import reaches, each once and sorted.
func (g graph) productFolders(link snapshot.Link) []string {
	var folders []string
	for _, file := range link.Files {
		folder := snapshot.FolderOf(file)
		if g.roles[file] == snapshot.Product && (len(folders) == 0 || folders[len(folders)-1] != folder) { // a Go package is hundreds of files
			folders = append(folders, folder)
		}
	}
	slices.Sort(folders)
	return slices.Compact(folders)
}

// siblingsOf finds the lowest folder that holds two folders and the two children of it that hold them; siblings is
// false when one folder holds the other.
func siblingsOf(a, b string) (parent, aChild, bChild string, siblings bool) {
	as, bs := segments(a), segments(b)
	shared := 0
	for shared < len(as) && shared < len(bs) && as[shared] == bs[shared] {
		shared++
	}
	if shared == len(as) || shared == len(bs) {
		return "", "", "", false
	}
	parent = "."
	if shared > 0 {
		parent = strings.Join(as[:shared], "/")
	}
	return parent, strings.Join(as[:shared+1], "/"), strings.Join(bs[:shared+1], "/"), true
}

// segments are a folder path's folder names; the top folder "." has none.
func segments(folder string) []string {
	if folder == "." {
		return nil
	}
	return strings.Split(folder, "/")
}

// folderCycles are, per parent, the groups of child folders that reach each other, sorted by their first folder.
func folderCycles(imports []siblingImport) [][]string {
	nodes, edges := map[string]map[string]bool{}, map[string]map[string][]string{}
	for _, imp := range imports {
		if edges[imp.parent] == nil {
			nodes[imp.parent], edges[imp.parent] = map[string]bool{}, map[string][]string{}
		}
		nodes[imp.parent][imp.from], nodes[imp.parent][imp.to] = true, true
		edges[imp.parent][imp.from] = append(edges[imp.parent][imp.from], imp.to)
	}
	var groups [][]string
	for parent, children := range nodes {
		groups = append(groups, components(slices.Sorted(maps.Keys(children)), edges[parent])...)
	}
	slices.SortFunc(groups, func(a, b []string) int { return strings.Compare(a[0], b[0]) })
	return groups
}

// folderAtBase gives the names a folder had at the base: its own path and, when the folder did not exist at the base,
// the folders its renamed files came from, cut to its depth. A folder that existed keeps its own name alone, so one
// file moved into it does not make a new cycle an old one.
func folderAtBase(s snapshot.Snapshot) func(folder string) []string {
	return func(folder string) []string {
		names := []string{folder}
		if slices.ContainsFunc(s.Before.Paths, func(p string) bool { return lies(p, folder) }) {
			return names
		}
		depth := len(segments(folder))
		for _, change := range s.Changes {
			if change.From == "" || !lies(change.Path, folder) {
				continue
			}
			from := segments(path.Dir(change.From))
			if len(from) >= depth {
				if name := strings.Join(from[:depth], "/"); !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
		}
		return names
	}
}
