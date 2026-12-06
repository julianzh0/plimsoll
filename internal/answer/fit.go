package answer

import (
	"encoding/json"

	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// answerBytes is the most bytes an answer's JSON may take: Claude Code warns when one tool's output passes 10,000
// tokens (code.claude.com/docs/en/mcp, "MCP output limits and warnings"), and shows the agent the JSON. derived: the
// densest answers measured with Claude's tokenizer, status and report on this repository, took 2.33 to 2.38 bytes per
// token, so 10,000 tokens hold at least 23,300 bytes; 22,000 leaves about 5% for an answer denser than those.
const answerBytes = 22_000

// Left counts the items of each list an answer leaves out to stay within answerBytes; radius paths and evidence lines
// count theirs in Radius.Omitted and Evidence.Omitted.
type Left struct {
	Marks        int `json:"marks,omitempty"`
	Resolved     int `json:"resolved,omitempty"`
	ReportOnly   int `json:"reportOnly,omitempty"`
	Touched      int `json:"touched,omitempty"`
	Standing     int `json:"standing,omitempty"`
	Acknowledged int `json:"acknowledged,omitempty"`
	NotAnalysed  int `json:"notAnalysed,omitempty"`
}

// Fit shortens the answer's lists until its JSON takes at most answerBytes, the least important first: what the
// repository acknowledges, then what stood at the base, what the change touched, what only report counts, the radius
// paths, the evidence, what was resolved, what was not analysed, the paths and names of each mark left (a cycle of
// hundreds of files is one mark), and the marks last. Each list keeps its order and its first item, so a list with
// items left out never reads as empty, and loses its last items; a mark keeps the paths and names a sentence names
// (a pair's two files, the first of a cycle).
// Status counts its report-only, touched and standing items in lines written first, in the detectors' words w.
func Fit(a Answer, w Wording) Answer {
	if a.Question == Status {
		c := counted(a, w)
		a.Counted = &c
	}
	for over := size(a) - answerBytes; over > 0; {
		over = cut(&a.Acknowledged, &a.Left.Acknowledged, over, 1)
		over = cut(&a.Standing, &a.Left.Standing, over, 1)
		over = cut(&a.Touched, &a.Left.Touched, over, 1)
		over = cut(&a.ReportOnly, &a.Left.ReportOnly, over, 1)
		if a.Radius != nil {
			over = cut(&a.Radius.Paths, &a.Radius.Omitted, over, 1)
		}
		if a.Evidence != nil {
			over = cut(&a.Evidence.Lines, &a.Evidence.Omitted, over, 1)
		}
		over = cut(&a.Resolved, &a.Left.Resolved, over, 1)
		over = cut(&a.NotAnalysed, &a.Left.NotAnalysed, over, 1)
		for _, marks := range [][]Mark{a.Acknowledged, a.Standing, a.Touched, a.ReportOnly, a.Resolved, a.Marks} {
			for i := len(marks) - 1; i >= 0; i-- {
				s := &marks[i].Subject
				over = cut(&s.Paths, &s.Left, over, snapshot.NamesShown)
				over = cut(&s.Names, &s.Left, over, snapshot.NamesShown)
			}
		}
		over = cut(&a.Marks, &a.Left.Marks, over, 1)
		if over > 0 {
			return a // every list is down to what it keeps: nothing more to shorten
		}
		over = size(a) - answerBytes // the counts just set take a few bytes of their own
	}
	return a
}

// cut drops the last items of a list, all but its first keep, until about over bytes are gone, counting them in left,
// and says how many bytes are still over.
func cut[T any](items *[]T, left *int, over, keep int) int {
	for over > 0 && len(*items) > keep {
		last := len(*items) - 1
		over -= size((*items)[last]) + len(",")
		*items = (*items)[:last]
		*left++
	}
	return over
}

func size(v any) int {
	encoded, err := json.Marshal(v)
	if err != nil {
		return 0 // nothing to shorten: the server meets the same error when it encodes the answer, and returns it
	}
	return len(encoded)
}
