package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/julianzh0/plimsoll/internal/answer"
)

const (
	repositoryProperty = `"repository":{"type":"string","description":"Absolute path of the repository: its top folder or any folder inside its working tree."}`
	baseProperty       = `"base":{"type":"string","description":"The revision to compare with: a commit, a tag or a branch. When it is not an ancestor of the head, their merge base is used and the answer says so. Without it, the default base the repository declares in .plimsoll.toml is used."}`
	markProperty       = `"mark":{"type":"string","description":"The identifier of one mark, as status or report printed it, for example shape.file-size:src/store.ts."}`
	filesProperty      = `"files":{"type":"array","items":{"type":"string"},"description":"Paths of tracked files, relative to the repository's top folder. The report then also gives the files that import each of them."}`
	pathsProperty      = `"paths":{"type":"array","items":{"type":"string"},"description":"Folders, files or starts of names ending in * (src/user_*), relative to the repository's top folder (\"\" or \".\" is the top folder itself), as an answer names them. The report then keeps, of the marks, blast-radius files and file rows, only those that lie in them, to reach what a longer answer left out (name both files of a pair); what a list leaves out is counted there, while the headline, the new, grown and resolved counts, the footprint, the history and the rows that name no file stay those of the whole change, but for a count that says \"in the places asked\"."}`
)

// outputSchema is the schema of every answer, the same for all three tools.
const outputSchema = `{"type":"object","required":["question","version","base","head","counts","marks","reportOnly","resolved","touched","summaries","standing","history","detectors","notAnalysed","left"],"properties":{"question":{"enum":["status","report","explain"]},"version":{"type":"string"},"programChanged":{"type":"string"},"base":{"type":"object","required":["asked","commit","mergeBase"],"properties":{"asked":{"type":"string"},"commit":{"type":"string"},"mergeBase":{"type":"boolean"},"declaredIn":{"type":"string"}}},"head":{"type":"object","required":["commit","modified"],"properties":{"commit":{"type":"string"},"modified":{"type":"boolean"}}},"footprint":{"type":"object","required":["commits","files","product","test","docs"],"properties":{"commits":{"type":"integer"},"files":{"type":"integer"},"product":{"$ref":"#/$defs/lines"},"test":{"$ref":"#/$defs/lines"},"docs":{"$ref":"#/$defs/lines"},"testPerProduct":{"type":"number"}}},"counts":{"type":"object","required":["new","grown","resolved"],"properties":{"new":{"type":"integer"},"grown":{"type":"integer"},"resolved":{"type":"integer"}}},"marks":{"type":"array","items":{"$ref":"#/$defs/mark"}},"resolved":{"type":"array","items":{"$ref":"#/$defs/mark"}},"reportOnly":{"type":"array","items":{"$ref":"#/$defs/mark"}},"touched":{"type":"array","items":{"$ref":"#/$defs/mark"}},"summaries":{"type":"array","items":{"type":"string"}},"standing":{"type":"array","items":{"$ref":"#/$defs/mark"}},"acknowledged":{"type":"array","items":{"$ref":"#/$defs/mark"}},"acknowledgedIn":{"type":"string"},"history":{"type":"object","required":["read","usable"],"properties":{"read":{"type":"integer"},"usable":{"type":"integer"}}},"detectors":{"type":"array","items":{"type":"string"}},"notAnalysed":{"type":"array","items":{"type":"object","required":["detector","what"],"properties":{"detector":{"type":"string"},"what":{"type":"string"}}}},"headline":{"type":"object","required":["worse","better","areas"],"properties":{"worse":{"type":"integer"},"better":{"type":"integer"},"areas":{"type":"array","items":{"type":"object","required":["name","state","marks","resolved"],"properties":{"name":{"type":"string"},"state":{"enum":["pass","fail","not analysed"]},"marks":{"type":"integer"},"resolved":{"type":"integer"}}}}}},"radius":{"type":"object","required":["state","files","byName","asWhole","product","tests","other","inChange","paths","omitted","changed","direct","total","folders","otherFolders","productCodeFiles","importersInChange"],"properties":{"state":{"enum":["counted","at least","not analysed"]},"files":{"type":"integer"},"byName":{"type":"integer"},"asWhole":{"type":"integer"},"product":{"type":"integer"},"tests":{"type":"integer"},"other":{"type":"integer"},"inChange":{"type":"integer"},"paths":{"type":"array","items":{"type":"string"}},"omitted":{"type":"integer"},"omittedIn":{"type":"array","items":{"type":"object","required":["folder","files"],"properties":{"folder":{"type":"string"},"files":{"type":"integer"}}}},"changed":{"type":"object","required":["all","byName","asWhole","deleted","nothingAltered","notCounted"],"properties":{"all":{"type":"integer"},"byName":{"type":"integer"},"asWhole":{"type":"integer"},"deleted":{"type":"integer"},"nothingAltered":{"type":"integer"},"notCounted":{"type":"integer"}}},"direct":{"$ref":"#/$defs/importers"},"total":{"$ref":"#/$defs/importers"},"folders":{"type":"array","items":{"type":"object","required":["folder","files"],"properties":{"folder":{"type":"string"},"files":{"type":"integer"}}}},"otherFolders":{"type":"integer"},"productCodeFiles":{"type":"integer"},"importersInChange":{"type":"integer"}}},"sections":{"type":"array","items":{"type":"object","required":["detector","statistics","notes"],"properties":{"detector":{"type":"string"},"statistics":{"type":"array","items":{"$ref":"#/$defs/statistic"}},"notes":{"type":"array","items":{"type":"string"}},"omitted":{"type":"integer"},"omittedIn":{"type":"array","items":{"type":"object","required":["folder","files"],"properties":{"folder":{"type":"string"},"files":{"type":"integer"}}}}}}},"evidence":{"type":"object","required":["mark","lines","omitted"],"properties":{"mark":{"type":"string"},"lines":{"type":"array","items":{"type":"string"}},"omitted":{"type":"integer"}}},"left":{"type":"object","properties":{"marks":{"type":"integer"},"marksIn":{"type":"array","items":{"type":"object","required":["folder","files"],"properties":{"folder":{"type":"string"},"files":{"type":"integer"}}}},"resolved":{"type":"array","items":{"$ref":"#/$defs/group"}},"reportOnly":{"type":"array","items":{"$ref":"#/$defs/group"}},"touched":{"type":"array","items":{"$ref":"#/$defs/group"}},"standing":{"type":"array","items":{"$ref":"#/$defs/group"}},"acknowledged":{"type":"array","items":{"$ref":"#/$defs/group"}},"notAnalysed":{"type":"integer"},"narrowed":{"type":"integer"}}},"counted":{"type":"object","required":["reportOnly","touched","standing"],"properties":{"reportOnly":{"type":"string"},"touched":{"type":"string"},"standing":{"type":"string"}}},"narrowed":{"type":"array","items":{"type":"string"}}},"$defs":{"group":{"type":"object","required":["rule","items","folders"],"properties":{"rule":{"type":"string"},"items":{"type":"integer"},"folders":{"type":"array","items":{"type":"object","required":["folder","files"],"properties":{"folder":{"type":"string"},"files":{"type":"integer"}}}}}},"importers":{"type":"object","required":["files","product","tests","other"],"properties":{"files":{"type":"integer"},"product":{"type":"integer"},"tests":{"type":"integer"},"other":{"type":"integer"}}},"lines":{"type":"object","required":["added","removed"],"properties":{"added":{"type":"integer"},"removed":{"type":"integer"}}},"mark":{"type":"object","required":["id","change","subject","measured","confidence","hint"],"properties":{"id":{"type":"string"},"change":{"enum":["new","grown","resolved","standing","touched"]},"subject":{"type":"object","required":["kind"],"properties":{"kind":{"type":"string"},"paths":{"type":"array","items":{"type":"string"}},"names":{"type":"array","items":{"type":"string"}},"unnamed":{"type":"integer"},"pathsLeft":{"type":"integer"},"namesLeft":{"type":"integer"}}},"measured":{"type":"object","required":["value","limitSource","unit"],"properties":{"value":{"type":"number"},"before":{"type":"number"},"limit":{"type":"number"},"limitSource":{"type":"string"},"total":{"type":"number"},"unit":{"type":"string"}}},"confidence":{"enum":["exact","candidate"]},"hint":{"type":"string"}}},"statistic":{"type":"object","required":["name"],"properties":{"name":{"type":"string"},"subject":{"type":"string"},"value":{"type":"number"},"before":{"type":"number"},"unit":{"type":"string"},"note":{"type":"string"}}}}}`

func inputSchema(properties, required string) json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{` + properties + `},"required":[` + required + `],"additionalProperties":false}`)
}

// optional says whether a call may leave a text argument out; a missing one is "". Without a base, the
// repository's declared default base is used.
func optional(name string) bool { return name == "base" }

// question is one tool: its description, the text arguments it takes, in order, the names of its optional arguments
// that are lists of text, and how it is asked.
type question struct {
	name, description string
	arguments         []string
	lists             []string
	ask               func(ctx context.Context, q answer.Questions, values []string, lists [][]string) (answer.Answer, error)
}

// questions are the three tools, always in this order.
func questions() []question {
	// The descriptions say what each tool returns and which of the three to use for which need, in plain words, never at
	// what moment of a task to ask; the output schema already lists the answer's parts, so they are not repeated here.
	statusDescription := "The short answer about what a change did to a git repository since `base`: the areas it made worse, " +
		"better or could not analyse and the files outside the change that use what it altered (its blast radius), the new or grown " +
		"marks, each with its limit and a way to check it, then one line each counting the marks shown only in " +
		"`report`, the items the change touched but did not create, added code without a use, and the standing " +
		"marks. A mark is one measured finding; a standing mark was already over its limit at `base`. Use this " +
		"for the short answer; use `report` for the marks and numbers in full, and `explain` for the evidence behind one " +
		"mark."
	reportDescription := "The full answer about what a change did to a git repository since `base`: the same areas and blast radius, the marks, the measured " +
		"numbers with their values at `base`, the standing marks, those the repository acknowledges in its" +
		" .plimsoll.toml (acknowledging is done in that file, not through a tool), the footprint of the change, " +
		"and what was not analysed. Use this when `status` is not enough or you need the " +
		"numbers; use `explain` for the evidence behind one mark. For each repository file named in `files`, the " +
		"answer also lists the files that import it. An answer stays within what a client shows whole, so a long one " +
		"leaves items out and counts them, the least important first. `paths` (folders or " +
		"files) narrows the answer to the marks, blast-radius files and detector rows that lie there, and an answer that leaves " +
		"marks, files or rows out names the folders, files or starts of names they lie in; asking again with those, and " +
		"then with what that answer names (a pair with both its files), reaches each of them. Marks without a path (settings), notes and what was not analysed lie in no place and are only counted."
	explainDescription := "The evidence behind one mark, computed again from the repository: the files, lines and patterns it rests" +
		" on, the counts, and what was left out. `mark` is the identifier exactly as `status` or `report` printed" +
		" it, with the same `base`. Use this to check one mark; use `status` or `report` to find the marks."
	return []question{
		{"status", statusDescription, []string{"repository", "base"}, nil, func(ctx context.Context, q answer.Questions, v []string, _ [][]string) (answer.Answer, error) {
			return q.Status(ctx, v[0], v[1])
		}},
		{"report", reportDescription, []string{"repository", "base"}, []string{"files", "paths"}, func(ctx context.Context, q answer.Questions, v []string, lists [][]string) (answer.Answer, error) {
			return q.Report(ctx, v[0], v[1], lists[0], lists[1])
		}},
		{"explain", explainDescription, []string{"repository", "base", "mark"}, nil, func(ctx context.Context, q answer.Questions, v []string, _ [][]string) (answer.Answer, error) {
			return q.Explain(ctx, v[0], v[1], v[2])
		}},
	}
}

// toolOf is the tool of one question.
func toolOf(q question) *mcp.Tool {
	properties := map[string]string{"repository": repositoryProperty, "base": baseProperty, "mark": markProperty, "files": filesProperty, "paths": pathsProperty}
	var members, required []string
	for _, name := range q.arguments {
		members = append(members, properties[name])
		if !optional(name) {
			required = append(required, `"`+name+`"`)
		}
	}
	for _, list := range q.lists {
		members = append(members, properties[list])
	}
	closed := false
	return &mcp.Tool{
		Name: q.name, Description: q.description,
		InputSchema:  inputSchema(strings.Join(members, ","), strings.Join(required, ",")),
		OutputSchema: json.RawMessage(outputSchema),
		Annotations:  &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &closed},
	}
}

// arguments checks a call's arguments against the names it takes, in this order: unknown ones (the first in
// byte order), missing ones (in the order of names), values that are not text, then the optional lists, in order. An
// optional text argument that is left out is "", a list that is left out nil.
func arguments(given map[string]json.RawMessage, names, listNames []string) (values []string, lists [][]string, err error) {
	unknown := slices.Sorted(maps.Keys(given))
	unknown = slices.DeleteFunc(unknown, func(name string) bool { return slices.Contains(names, name) || slices.Contains(listNames, name) })
	if len(unknown) > 0 {
		return nil, nil, answer.UnknownArgument(unknown[0])
	}
	for _, name := range names {
		if _, found := given[name]; !found && !optional(name) {
			return nil, nil, answer.MissingArgument(name)
		}
	}
	values = make([]string, 0, len(names))
	for _, name := range names {
		raw, found := given[name]
		if !found {
			values = append(values, "")
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, nil, answer.NotText(name)
		}
		values = append(values, value)
	}
	lists = make([][]string, len(listNames))
	for i, list := range listNames {
		raw, found := given[list]
		if !found {
			continue
		}
		var items []*string // null, as a list or an item, is no text
		if err := json.Unmarshal(raw, &items); err != nil || items == nil || slices.Contains(items, nil) {
			return nil, nil, answer.NotTextList(list)
		}
		lists[i] = make([]string, 0, len(items))
		for _, item := range items {
			lists[i] = append(lists[i], *item)
		}
	}
	return values, lists, nil
}

// refusal is a tool result that carries one sentence and no answer, then the note that the program changed, if any.
func refusal(err error, note string) *mcp.CallToolResult {
	sentence := fmt.Sprintf("git could not read the repository: `%s`.", err)
	if refused, ok := errors.AsType[*answer.Refusal](err); ok {
		sentence = refused.Sentence
	}
	if note != "" {
		sentence += "\n" + note
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sentence}}, IsError: true}
}
