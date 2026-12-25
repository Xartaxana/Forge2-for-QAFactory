// card: C3-1, C4-1

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/record"
)

const recordSyntax = "record add|revise|stale|load --task <id>, add and revise with --file <file> --stage <stage> [--group <name>], revise and stale with --id <row>, stale with --reason <words>, load with [--section <s>]"

// checkRecordArgs is the arguments' own parser, run before any project opens.
func checkRecordArgs(args []string) error {
	_, err := parseRecord(args)
	return err
}

type recordArgs struct {
	action, task, stage, group, id, reason, section, file string
}

// recordFlags is the one table of each action's flags.
var recordFlags = map[string][]string{
	"add":    {"task", "stage", "group", "file"},
	"revise": {"task", "stage", "group", "file", "id"},
	"stale":  {"task", "id", "reason"},
	"load":   {"task", "section"},
}

// parseRecord takes each flag once: a second --task would silently write to another request.
func parseRecord(args []string) (recordArgs, error) {
	var a recordArgs
	if len(args) == 0 || recordFlags[args[0]] == nil {
		return a, local.Usage("expected an action and its flags", recordSyntax)
	}
	a.action = args[0]
	takes := map[string]bool{}
	for _, name := range recordFlags[a.action] {
		takes[name] = true
	}
	got, rest := local.Options(args[1:], takes, true)
	a.task, a.stage, a.group, a.id = got["task"], got["stage"], got["group"], got["id"]
	a.reason, a.section, a.file = got["reason"], got["section"], got["file"]
	if rest != nil {
		return a, local.Usage(fmt.Sprintf("bad or missing value near %q", rest[0]), recordSyntax)
	}
	need := []string{"task"}
	if a.action == "add" || a.action == "revise" {
		need = append(need, "file")
	}
	for _, name := range need {
		if got[name] == "" {
			return a, local.Usage("a required flag is missing: --"+name, recordSyntax)
		}
	}
	return a, nil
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

func runRecord(s local.Store, a recordArgs, out io.Writer) error {
	switch a.action {
	case "add", "revise":
		return writeRecord(s, a, out)
	case "stale":
		return record.Stale(s, a.task, []string{a.id}, a.reason)
	default:
		return inspectRecord(s, a, out)
	}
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

// readDrafts is the bounded reader of a row packet: {"rows": [...]}.
func readDrafts(s local.Store, in io.Reader) ([]record.Draft, error) {
	const capBytes = 1 << 20
	packet, err := io.ReadAll(io.LimitReader(in, capBytes+1))
	if err != nil || len(packet) > capBytes {
		return nil, errors.New("record input needs one JSON object within 1 MiB")
	}
	if err := s.Check(string(packet)); err != nil {
		return nil, err
	}
	var input struct {
		Rows []record.Draft `json:"rows"`
	}
	if local.DecodeJSON(packet, &input) != nil || input.Rows == nil {
		return nil, errors.New("record input needs an explicit rows list")
	}
	return input.Rows, nil
}

func writeRecord(s local.Store, a recordArgs, out io.Writer) (err error) {
	in, err := os.Open(a.file)
	if err != nil {
		return fmt.Errorf("cannot read --file: %w", err)
	}
	defer func() { err = errors.Join(err, in.Close()) }()
	drafts, err := readDrafts(s, in)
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
		id, err := record.Revise(s, a.task, a.stage, a.group, a.id, drafts[0])
		return showRecordWrite(out, []string{id}, err)
	default:
		ids, err := record.Add(s, a.task, a.stage, a.group, drafts)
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
