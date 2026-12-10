package parse

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
)

func TestEmbeddedModulesMatchThePins(t *testing.T) {
	pins, err := os.ReadFile("grammars/pins.txt")
	if err != nil {
		t.Fatal(err)
	}
	pinned := map[string]string{}
	for line := range strings.SplitSeq(string(pins), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 8 && !strings.HasPrefix(line, "#") && fields[6] != "-" {
			pinned[fields[0]] = fields[7]
		}
	}
	var names []string
	for name := range pinned {
		names = append(names, name)
	}
	sort.Strings(names)
	if got := Grammars(); !slices.Equal(got, names) {
		t.Errorf("Grammars() = %v, want the grammar rows of pins.txt %v", got, names)
	}
	for _, name := range Grammars() {
		bytes, err := moduleBytes(name)
		if err != nil {
			t.Fatalf("moduleBytes(%s) error = %v", name, err)
		}
		sum := sha256.Sum256(bytes)
		if got := hex.EncodeToString(sum[:]); got != pinned[name] {
			t.Errorf("SHA-256 of the embedded %s module = %s, want %s from pins.txt", name, got, pinned[name])
		}
	}
}
