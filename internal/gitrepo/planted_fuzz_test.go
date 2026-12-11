//go:build fuzzplant

package gitrepo

import "testing"

// FuzzPlanted is the weekly fuzz run's seeded finding (make fuzz runs it first and requires it to fail): its defect
// lies behind four branches that only coverage-guided fuzzing passes one byte at a time, so a run that does not fuzz
// shows up as this target passing. Its own build tag keeps it, and the input it finds, out of every other test run.
func FuzzPlanted(f *testing.F) {
	f.Add([]byte("x"))
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 && input[0] == 'p' {
			if input[1] == 'l' {
				if input[2] == 'n' {
					if input[3] == 't' {
						t.Fatalf("planted defect found: %q", input)
					}
				}
			}
		}
	})
}
