// card: C3-1, C4-1

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"factory/tools/free"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/record"
)

const recordSyntax = "record add|revise|stale|load --task <id>, add and revise with --file <file>, revise and stale with --id <row>, stale with --reason <words>, load with [--section <s>]"

// checkRecordArgs is the arguments' own parser, run before any project opens.
func checkRecordArgs(args []string) error {
	_, err := parseRecord(args)
	return err
}

type recordArgs struct {
	action, task, id, reason, section, file string
}

// verbFlags is the one table of the flags of each action of the two sibling verbs, record and exit.
var verbFlags = map[string]map[string][]string{
	"record": {
		"add":    {"task", "file"},
		"revise": {"task", "file", "id"},
		"stale":  {"task", "id", "reason"},
		"load":   {"task", "section"},
	},
	"exit": {"check": {"task"}},
}

// parseAction reads `<action> --flag value ...`; each flag is taken once: a second --task would silently act on another request.
func parseAction(verb, syntax string, args []string) (action string, got map[string]string, err error) {
	if len(args) == 0 || verbFlags[verb][args[0]] == nil {
		return "", nil, local.Usage("expected an action and its flags", syntax)
	}
	takes := map[string]bool{}
	for _, name := range verbFlags[verb][args[0]] {
		takes[name] = true
	}
	got, rest := local.Options(args[1:], takes, true)
	if rest != nil {
		return "", nil, local.Usage(fmt.Sprintf("bad or missing value near %q", rest[0]), syntax)
	}
	return args[0], got, nil
}

// needFlags refuses a flag that is absent or empty.
func needFlags(syntax string, got map[string]string, need ...string) error {
	for _, name := range need {
		if got[name] == "" {
			return local.Usage("a required flag is missing: --"+name, syntax)
		}
	}
	return nil
}

func parseRecord(args []string) (recordArgs, error) {
	var a recordArgs
	action, got, err := parseAction("record", recordSyntax, args)
	if err != nil {
		return a, err
	}
	a.action, a.task, a.id = action, got["task"], got["id"]
	a.reason, a.section, a.file = got["reason"], got["section"], got["file"]
	need := []string{"task"}
	if a.action == "add" || a.action == "revise" {
		need = append(need, "file")
	}
	return a, needFlags(recordSyntax, got, need...)
}

func recordCommand(s local.Store, args []string, out io.Writer) error {
	a, err := parseRecord(args)
	if err != nil {
		return err
	}
	// a text kept while the person's own secret patterns cannot be read makes a record no command opens once they can be.
	if _, err := knowledge.SecretPatterns(s); err != nil && a.action != "load" {
		return err
	}
	return runRecord(s, a, out)
}

// runRecord: the three verbs that write take the stage and the group from the step in flight, never from the caller (R4).
func runRecord(s local.Store, a recordArgs, out io.Writer) error {
	if a.action == "load" {
		return inspectRecord(s, a, out)
	}
	stage, group, err := free.StepOf(s, a.task)
	if err != nil {
		return err
	}
	if a.action == "stale" {
		return record.Stale(s, a.task, []string{a.id}, a.reason)
	}
	return writeRecord(s, a, stage, group, out)
}

func inspectRecord(s local.Store, a recordArgs, out io.Writer) error {
	d, err := record.Load(s, a.task)
	if err != nil {
		return err
	}
	if a.section != "" {
		if !d.Knows(a.section) {
			return errors.New("unknown record section; see the installed story schema")
		}
		return json.NewEncoder(out).Encode(d.Live(a.section))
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

func writeRecord(s local.Store, a recordArgs, stage, group string, out io.Writer) error {
	const capBytes = 1 << 20
	packet, err := local.ReadText(a.file, capBytes, "rows", "split the rows into two files")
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
	switch a.action {
	case "revise":
		if len(drafts) != 1 {
			return errors.New("revise needs exactly one replacement row")
		}
		id, err := record.Revise(s, a.task, stage, group, a.id, drafts[0])
		return showRecordWrite(out, []string{id}, err)
	default:
		ids, err := record.Add(s, a.task, stage, group, drafts)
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
