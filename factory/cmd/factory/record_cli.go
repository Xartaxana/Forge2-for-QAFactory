// card: C3-1, C4-1

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"factory/tools/free"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/record"
)

const recordSyntax = "record add|revise|stale|load --task <id>, add and revise with --file <file>, revise and stale with --id <row>, stale with --reason <words>, load with [--section <s>]"

// checkRecordArgs is the arguments' own parser, run before any project opens.
func checkRecordArgs(args []string) error {
	_, _, err := parseAction("record", recordSyntax, args)
	return err
}

// verbFlags is the one table of the flags of each action of the two sibling verbs, record and exit: those it needs, those it
// may take. `stale` needs the row and the reason, and no file.
var verbFlags = map[string]map[string]struct{ need, may []string }{
	"record": {
		"add":    {need: []string{"task", "file"}},
		"revise": {need: []string{"task", "file", "id"}},
		"stale":  {need: []string{"task", "id", "reason"}},
		"load":   {need: []string{"task"}, may: []string{"section"}},
	},
	"exit": {"check": {need: []string{"task"}}},
}

// parseAction reads `<action> --flag value ...`; each flag is taken once: a second --task would silently act on another request.
// A needed flag that is absent or empty is refused.
func parseAction(verb, syntax string, args []string) (action string, got map[string]string, err error) {
	if len(args) == 0 || verbFlags[verb][args[0]].need == nil { // every action needs a flag, so none is an unknown one
		return "", nil, local.Usage("expected an action and its flags", syntax)
	}
	flags := verbFlags[verb][args[0]]
	takes := map[string]bool{}
	for _, name := range slices.Concat(flags.need, flags.may) {
		takes[name] = true
	}
	got, rest := local.Options(args[1:], takes, true)
	if rest != nil {
		return "", nil, local.Usage(fmt.Sprintf("bad or missing value near %q", rest[0]), syntax)
	}
	for _, name := range flags.need {
		if got[name] == "" {
			return "", nil, local.Usage("a required flag is missing: --"+name, syntax)
		}
	}
	return args[0], got, nil
}

func recordCommand(s local.Store, args []string, out io.Writer) error {
	action, got, err := parseAction("record", recordSyntax, args)
	if err != nil {
		return err
	}
	// a text kept while the person's own secret patterns cannot be read makes a record no command opens once they can be.
	if _, err := knowledge.SecretPatterns(s); err != nil && action != "load" {
		return err
	}
	return runRecord(s, action, got, out)
}

// runRecord: the three verbs that write need a step in flight; add and revise file their rows under its stage and group, never
// under the caller's (R4), and stale files none.
func runRecord(s local.Store, action string, got map[string]string, out io.Writer) error {
	if action == "load" {
		return inspectRecord(s, got, out)
	}
	stage, group, critic, err := free.StepOf(s, got["task"])
	if err != nil {
		return err
	}
	if action == "stale" {
		if err := record.MayWrite(s, got["task"], got["id"], nil, critic); err != nil {
			return err
		}
		return record.Stale(s, got["task"], []string{got["id"]}, got["reason"])
	}
	return writeRecord(s, action, got, stage, group, critic, out)
}

func inspectRecord(s local.Store, got map[string]string, out io.Writer) error {
	d, err := record.Load(s, got["task"])
	if err != nil {
		return err
	}
	if section := got["section"]; section != "" {
		if !d.Knows(section) {
			return errors.New("unknown record section; see the installed story schema")
		}
		return json.NewEncoder(out).Encode(d.Live(section))
	}
	return json.NewEncoder(out).Encode(d)
}

// readDrafts reads a row packet: {"rows": [...]}. Secrets are record's to refuse, with the field named.
func readDrafts(packet string) ([]record.Draft, error) {
	var input struct {
		Rows []record.Draft `json:"rows"`
	}
	if local.DecodeJSON([]byte(packet), &input) != nil || input.Rows == nil {
		return nil, errors.New("record input needs an explicit rows list")
	}
	return input.Rows, nil
}

func writeRecord(s local.Store, action string, got map[string]string, stage, group string, critic bool, out io.Writer) error {
	const capBytes = 1 << 20
	packet, err := local.ReadText(got["file"], capBytes, "rows", "split the rows into two files")
	if err != nil {
		return err
	}
	drafts, err := readDrafts(packet)
	if err != nil {
		return err
	}
	if len(drafts) == 0 {
		return errors.New("record input needs a nonempty rows list")
	}
	if err := record.MayWrite(s, got["task"], got["id"], drafts, critic); err != nil {
		return err
	}
	switch action {
	case "revise":
		if len(drafts) != 1 {
			return errors.New("revise needs exactly one replacement row")
		}
		id, err := record.Revise(s, got["task"], stage, group, got["id"], drafts[0])
		return showRecordWrite(out, []string{id}, err)
	default:
		ids, err := record.Add(s, got["task"], stage, group, drafts)
		return showRecordWrite(out, ids, err)
	}
}

func showRecordWrite(out io.Writer, ids []string, err error) error {
	if err != nil {
		return err
	}
	if err := json.NewEncoder(out).Encode(ids); err != nil {
		return errors.New("record saved; use factory record load before retrying")
	}
	return nil
}
