package conventions

import (
	"bytes"
	"path"
	"strings"
)

// ScriptLanguage names the entry whose interpreter the first line of a file names as a shebang, or "" when it names
// none: `#!` and the interpreter's path, or `env`, its options and variables, then the interpreter. An entry's
// interpreter is the program's name, a path.Match pattern, followed by the words it must be given first.
func (r Rules) ScriptLanguage(content []byte) string {
	line, _, _ := bytes.Cut(content[:min(len(content), shebangBytes)], []byte("\n"))
	rest, isShebang := bytes.CutPrefix(line, []byte("#!"))
	if !isShebang {
		return ""
	}
	words := strings.Fields(string(rest))
	if len(words) > 0 && path.Base(words[0]) == "env" {
		words = words[1:]
		for len(words) > 0 && (strings.HasPrefix(words[0], "-") || strings.Contains(words[0], "=")) {
			words = words[1:]
		}
	}
	if len(words) == 0 {
		return ""
	}
	words[0] = path.Base(words[0])
	for _, language := range r.Languages {
		for _, interpreter := range language.Interpreters {
			wanted := strings.Fields(interpreter)
			matched, _ := path.Match(wanted[0], words[0])
			if matched && len(words) >= len(wanted) && strings.Join(words[1:len(wanted)], " ") == strings.Join(wanted[1:], " ") {
				return language.Name
			}
		}
	}
	return ""
}

// shebangBytes is the most of a file's first line read as a shebang: Linux reads no more (BINPRM_BUF_SIZE).
const shebangBytes = 256
