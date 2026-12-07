package snapshot

import (
	"slices"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// kinds are the tokens of a text as "text" for code, "=text" for a literal and "@text" for an identifier.
func kinds(t *testing.T, language, text string) []string {
	t.Helper()
	entry, found := conventions.Default().LanguageOf(language)
	if !found {
		t.Fatalf("no language %q", language)
	}
	var out []string
	for tok := range eachToken(entry.Tokens, []byte(text), 1) {
		s := text[tok.start:tok.end]
		switch {
		case tok.identifier:
			s = "@" + s
		case tok.word:
			s = "=" + s
		}
		out = append(out, s)
	}
	return out
}

func TestStringsAreLiteralPiecesAndTheirHolesCode(t *testing.T) {
	for _, tc := range []struct {
		language, text string
		want           []string
	}{
		{"a.cpp", `R"sql(a "b" )sql" x`, []string{`=R"sql(a "b" )sql"`, "@x"}},
		{"a.cpp", `u8R"(a)" x`, []string{`=u8R"(a)"`, "@x"}},
		{"a.cpp", `R"this delimiter is far too long(x)this delimiter is far too long"`, []string{"@R", `="this delimiter is far too long(x)this delimiter is far too long"`}},
		{"a.rs", `r####"a "### b"#### x`, []string{`=r####"a "### b"####`, "@x"}},
		{"a.rs", `br#"a"# cr"b" r#match`, []string{`=br#"a"#`, `=cr"b"`, "@r", "#", "@match"}},
		{"a.rs", `b"bytes"`, []string{`=b"bytes"`}},
		{"a.swift", `#"Hello \#(user.name)"#`, []string{`=#"Hello \#(`, "@user", ".", "@name", `=)"#`}},
		{"a.swift", `"a \(f(x)) b"`, []string{`="a \(`, "@f", "(", "@x", ")", `=) b"`}},
		{"a.swift", `#"no \(hole)"#`, []string{`=#"no \(hole)"#`}},
		{"a.cs", `$"a {x} {{b}}"`, []string{`=$"a {`, "@x", `=} {{b}}"`}},
		{"a.cs", `$$"""{{{x}}}"""`, []string{`=$$"""{{{`, "@x", `=}}}"""`}},
		{"a.cs", `@"a\" x`, []string{`=@"a\"`, "@x"}},
		{"a.cs", `$@"a""{y}"`, []string{`=$@"a""{`, "@y", `=}"`}},
		{"a.py", `f"{left != right}"`, []string{`=f"{`, "@left", "!", "=", "@right", `=}"`}},
		{"a.py", `f"{x!r:>{width}}"`, []string{`=f"{`, "@x", `=!r:>{`, "@width", `=}}"`}},
		{"a.py", `rf'{a}' b'{c}'`, []string{`=rf'{`, "@a", `=}'`, `=b'{c}'`}},
		{"a.ts", "`a ${b + `c ${d}`} e`", []string{"=`a ${", "@b", "+", "=`c ${", "@d", "=}`", "=} e`"}},
		{"a.ts", "`${ {k: 1}.k }`", []string{"=`${", "{", "@k", ":", "1", "}", ".", "@k", "=}`"}},
		{"a.kt", `"a $name ${x.y}" """raw\n$z"""`, []string{`="a $`, "@name", `= ${`, "@x", ".", "@y", `=}"`, `="""raw\n$`, "@z", `="""`}},
		{"a.dart", `'a $b' r'$c' "${d}"`, []string{`='a $`, "@b", `='`, `=r'$c'`, `="${`, "@d", `=}"`}},
		{"a.py", `f"{x // 2}"`, []string{`=f"{`, "@x", "/", "/", "2", `=}"`}},
		{"a.ts", "`a ${ /* } */ b }`", []string{"=`a ${", "@b", "=}`"}},
		{"a.py", `rf"\{{{x}\}}" rf"^\{{(\w+)\}}$"`, []string{`=rf"\{{{`, "@x", `=}\}}"`, `=rf"^\{{(\w+)\}}$"`}},
		{"a.kt", `"a ñ$größe"`, []string{`="a ñ$`, "@größe", `="`}},
		{"a.swift", "###x", []string{"#", "#", "#", "@x"}},
		// an escaped quote does not close a triple-quoted string; an escaped backslash before the closer does
		{"a.java", `"""a \""" b""" x`, []string{`="""a \""" b"""`, "@x"}},
		{"a.java", `"""a \\""" x`, []string{`="""a \\"""`, "@x"}},
		{"a.py", `"""a \""" b""" x`, []string{`="""a \""" b"""`, "@x"}},
		{"a.py", `'''a \''' b''' x`, []string{`='''a \''' b'''`, "@x"}},
		// a Go raw string has no escape: a backslash before its closer is text
		{"a.go", "`a\\` x `b`", []string{"=`a\\`", "@x", "=`b`"}},
		// a backslash at a line's end goes on with the string on the next line; a Rust string holds line ends as written
		{"a.c", "s = \"a\\\nb\" x", []string{"@s", "=", "=\"a\\\nb\"", "@x"}},
		{"a.cpp", "s = \"a\\\r\nb\" x", []string{"@s", "=", "=\"a\\\r\nb\"", "@x"}},
		{"a.ts", "'a\\\nb' x", []string{"='a\\\nb'", "@x"}},
		{"a.py", "'a\\\nb' x", []string{"='a\\\nb'", "@x"}},
		{"a.py", "f\"a\\\r\nb\" x", []string{"=f\"a\\\r\nb\"", "@x"}},
		{"a.c", "\"a\\\\\nn\" x", []string{"=\"a\\\\\nn\"", "@x"}},                      // C joins the lines before it reads escapes
		{"a.c", "\"a\\\\\n\nb\" x", []string{"\"", "@a", "\\", "\\", "@b", "\"", "@x"}}, // the splice joins one line end only
		{"a.py", "f\"a\\\r\n", []string{"=f\"a\\\r\n"}},
		{"a.rs", "\"a\nb\" x", []string{"=\"a\nb\"", "@x"}},
		{"a.go", "\"a\\\nb\" x", []string{"\"", "@a", "\\", "@b", "\"", "@x"}}, // not in Go, Java or C#
		// still open at a line end or the end of the text: what was handed out stays, the rest is one literal piece
		{"a.py", `f"""a {b} c`, []string{`=f"""a {`, "@b", `=} c`}},
		{"a.ts", "`a ${b", []string{"=`a ${", "@b"}},
		{"a.swift", `#"a`, []string{`=#"a`}},
		{"a.py", "f'a\nb'", []string{`=f'a`, "@b", "'"}},
		{"a.kt", "\"a $name\nx", []string{`="a $`, "@name", "@x"}},
		{"a.py", "f'{x:\ny = 1", []string{`=f'{`, "@x", "=:", "@y", "=", "1"}},
		{"a.py", "f'{x:{y:\nz", []string{`=f'{`, "@x", "=:{", "@y", "=:", "@z"}}, // the line end closes both format texts
	} {
		if got := kinds(t, tc.language, tc.text); !slices.Equal(got, tc.want) {
			t.Errorf("%s tokens(%q) = %q, want %q", tc.language, tc.text, got, tc.want)
		}
	}
}

func TestCommentsEndWhereTheirLanguageEndsThem(t *testing.T) {
	for _, tc := range []struct {
		language, text string
		want           []string
	}{
		// block comments nest in these languages: the text after an inner closer is still comment
		{"a.rs", "/* a /* b */ c */ x", []string{"@x"}},
		{"a.swift", "/* a /* b */ c */ x", []string{"@x"}},
		{"a.kt", "/* a /* b */ c */ x", []string{"@x"}},
		{"a.dart", "/* a /* b */ c */ x", []string{"@x"}},
		{"a.rs", "/* a /* b */ c", nil},
		// and not in these: the first closer ends the comment
		{"a.go", "/* a /* b */ c */", []string{"@c", "*", "/"}},
		{"a.java", "/* a /* b */ c */", []string{"@c", "*", "/"}},
		// a line comment in C and C++ goes on past a backslash at its line's end, and only there
		{"a.c", "// a \\\nb\nc", []string{"@c"}},
		{"a.cpp", "// a \\\r\nb\r\nc", []string{"@c"}},
		{"a.cpp", "// a \\\\\nb", nil}, // the last backslash still joins the lines
		{"a.cpp", "// a \\ b\nc", []string{"@c"}},
		{"a.go", "// a \\\nb", []string{"@b"}},
	} {
		if got := kinds(t, tc.language, tc.text); !slices.Equal(got, tc.want) {
			t.Errorf("%s tokens(%q) = %q, want %q", tc.language, tc.text, got, tc.want)
		}
	}
}

// Nesting has no limit but the text: 100,000 templates inside each other are read in one pass.
func TestDeeplyNestedHolesAreRead(t *testing.T) {
	const depth = 100000
	text := strings.Repeat("`${", depth) + "x" + strings.Repeat("}`", depth)
	got := kinds(t, "a.ts", text)
	if len(got) != 2*depth+1 || got[depth] != "@x" {
		t.Errorf("tokens of %d nested templates: %d tokens, middle %q; want %d with x in the middle", depth, len(got), got[min(depth, len(got)-1)], 2*depth+1)
	}
}

func FuzzEachToken(f *testing.F) {
	for _, seed := range []string{"`${`${a}`}`", `f"{x!r:{y}}"`, "f'{x:{y:\nz", `#"\#(a)"#`, `$$"""{{b}}"""`, `R"d(x)d"`, `r#"x"#`} {
		f.Add(seed)
	}
	var entries []conventions.Language
	for _, name := range []string{"a.ts", "a.py", "a.swift", "a.cs", "a.cpp", "a.rs", "a.kt", "a.dart"} {
		entry, _ := conventions.Default().LanguageOf(name)
		entries = append(entries, entry)
	}
	f.Fuzz(func(t *testing.T, text string) {
		for _, entry := range entries {
			name := entry.Name
			last := 0
			for tok := range eachToken(entry.Tokens, []byte(text), 1) {
				if tok.start < last || tok.end <= tok.start || tok.end > len(text) {
					t.Fatalf("%s %q: token [%d,%d) after %d, want in order, without overlap, inside the text", name, text, tok.start, tok.end, last)
				}
				last = tok.end
			}
		}
	})
}

// Before includes are read line by line, comments and strings that span a line end are blanked and other strings kept,
// line ends kept; many R" that open no raw string are read in one pass.
func TestMaskedBlanksCommentsFillsMultilineStringsAndKeepsStrings(t *testing.T) {
	opener := strings.Repeat("x = R\"\n", 50000)
	cases := map[string]string{
		"a // b\nc": "a     \nc",
		"/*\n#include \"x.h\"\n*/\n#include \"y.h\"":      "  \n              \n  \n#include \"y.h\"",
		"#include <a.h> /* b */ // c":                     "#include <a.h>             ",
		"x = 1; /* a // b */ y = 2; // z":                 "x = 1;              y = 2;     ",
		"/**/ a /***/ b":                                  "     a       b",
		"s = \"/*\"; c = '\"'; x /* y */":                 "s = \"/*\"; c = '\"'; x        ",
		"// a \\\r\n#include \"x.h\"\r\n#include \"y.h\"": "      \r\n              \r\n#include \"y.h\"", // a line end keeps its carriage return
		opener + "int y = 1; // \"a\"\n":                  opener + "int y = 1;       \n",
	}
	for _, name := range []string{"a.c", "a.cpp"} {
		language, _ := conventions.Default().LanguageOf(name)
		for text, want := range cases {
			if got := string(masked(language, []byte(text))); got != want {
				t.Errorf("masked(%s, %.40q) = %.40q, want %.40q", name, text, got, want)
			}
		}
	}
	cpp, _ := conventions.Default().LanguageOf("a.cpp")
	for text, want := range map[string]string{
		"s = R\"(\n#include \"x.h\"\n)\";":   "s = \"\"\"\n" + strings.Repeat("\"", 14) + "\n\"\";",
		"s = \"a\\\n#include <x.h>\";":       "s = \"\"\"\n" + strings.Repeat("\"", 15) + ";",
		"#define S \"a\\\n\" #include <x.h>": "#define S \"\"\"\n\" #include <x.h>", // a line a string runs into is no directive
		"s = \"a\\\r\nb\";\r\n":              "s = \"\"\"\r\n\"\";\r\n",
	} {
		if got := string(masked(cpp, []byte(text))); got != want {
			t.Errorf("masked(%q) = %q, want the multi-line string filled", text, got)
		}
	}
}
