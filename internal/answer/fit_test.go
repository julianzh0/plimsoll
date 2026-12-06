package answer

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// A repository with thousands of standing items, as one with a planning record per story has, still gets an answer
// whose JSON an agent's client shows whole, with every mark kept and every item left out counted.
func TestAnAnswerOfThousandsOfItemsStaysWithinWhatAClientShows(t *testing.T) {
	var f Findings
	for i := range 12 {
		f.Marks = append(f.Marks, fileMark(fmt.Sprintf("src/new%02d.ts", i), New))
	}
	for i := range 3000 {
		f.Marks = append(f.Marks, fileMark(fmt.Sprintf("docs/plans/2026/story-%04d/record.md", i), Standing))
	}
	for _, q := range []Question{Status, Report} {
		a := fit(Assemble(q, "0.1.0", sample(), []Result{{"shape", f}}))
		encoded, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		if len(encoded) > answerBytes || len(a.Marks)+a.More != 12 || len(a.Standing)+a.Left.Standing != 3000 {
			t.Errorf("fit(%s) = %d bytes, %d+%d marks, %d+%d standing; want at most %d bytes, 12 marks and 3000 standing counted",
				q, len(encoded), len(a.Marks), a.More, len(a.Standing), a.Left.Standing, answerBytes)
		}
		if text := Render(a, wording()); !strings.Contains(text, fmt.Sprintf("%d more left out", a.Left.Standing)) {
			t.Errorf("Render(%s) does not count the %d standing items left out", q, a.Left.Standing)
		}
	}
}
