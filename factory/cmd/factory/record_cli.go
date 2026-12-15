// card: C3-1, C4-1

package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"factory/tools/local"
	"factory/tools/record"
	"factory/tools/rows"
)

const recordSyntax = "record start|add|revise|stale|empty|load|check|pause|resume --story <id>"
const recordUsage = "factory " + recordSyntax

// checkRecordArgs is the arguments' own parser, run before any project opens.
func checkRecordArgs(args []string) error {
	if _, err := parseRecord(args); err != nil {
		return local.Usage("expected an action and its flags", recordSyntax)
	}
	return nil
}

type recordArgs struct {
	action, story, stage, id, reason, section, kind, mode, route string
}

func parseRecord(args []string) (recordArgs, error) {
	var a recordArgs
	if len(args) == 0 {
		return a, errors.New("usage: " + recordUsage)
	}
	a.action = args[0]
	flags := flag.NewFlagSet(a.action, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&a.story, "story", "", "")
	if err := recordFlags(flags, &a); err != nil {
		return a, err
	}
	if err := flags.Parse(args[1:]); err != nil {
		return a, err
	}
	if flags.NArg() != 0 || a.story == "" {
		return a, errors.New("usage: " + recordUsage)
	}
	return a, nil
}

func recordFlags(f *flag.FlagSet, a *recordArgs) error {
	switch a.action {
	case "add", "revise":
		f.StringVar(&a.stage, "stage", "", "")
		if a.action == "revise" {
			f.StringVar(&a.id, "id", "", "")
		}
	case "empty":
		f.StringVar(&a.stage, "stage", "", "")
		f.StringVar(&a.section, "section", "", "")
		f.StringVar(&a.kind, "kind", "", "")
	case "stale", "pause":
		f.StringVar(&a.reason, "reason", "", "")
		if a.action == "stale" {
			f.StringVar(&a.id, "id", "", "")
		} else {
			f.StringVar(&a.stage, "stage", "", "")
		}
	case "start":
		f.StringVar(&a.mode, "mode", "", "")
		f.StringVar(&a.route, "route", "", "")
	case "resume":
		f.StringVar(&a.stage, "stage", "", "")
	case "load", "check":
		if a.action == "load" {
			f.StringVar(&a.section, "section", "", "")
		}
	default:
		return errors.New("usage: " + recordUsage)
	}
	return nil
}

func recordCommand(s local.Store, args []string, out io.Writer) error {
	a, err := parseRecord(args)
	if err != nil {
		return err
	}
	// F-f: a session holding a free ticket keeps the record of that ticket only.
	if ticket := os.Getenv("FACTORY_STORY"); ticket != "" && !strings.EqualFold(ticket, a.story) {
		return fmt.Errorf("this session holds ticket %s; use --story %s", ticket, ticket)
	}
	return runRecord(s, a, os.Stdin, out)
}

func runRecord(s local.Store, a recordArgs, in io.Reader, out io.Writer) error {
	switch a.action {
	case "start":
		return startRecord(s, a)
	case "add", "revise":
		return writeRecord(s, a, in, out)
	case "empty":
		if a.section == "" || a.kind == "" {
			return errors.New("empty needs --section and --kind")
		}
		ids, err := record.Add(s, a.story, a.stage, []record.Draft{{Section: a.section, Empty: a.kind}})
		return showRecordWrite(out, ids, err)
	case "stale":
		return record.Stale(s, a.story, []string{a.id}, a.reason)
	case "pause":
		return record.Pause(s, a.story, a.stage, a.reason)
	case "resume":
		return record.Resume(s, a.story, a.stage)
	default:
		return inspectRecord(s, a, out)
	}
}

// startRecord opens the stage-free record of a free request (W-564PGG); a
// routed record has no command in this tree yet.
func startRecord(s local.Store, a recordArgs) error {
	schema, err := rows.ReadSchema(s.Package)
	if err != nil {
		return err
	}
	if a.route != "" && a.route != schema.FreeRoute {
		return errors.New("a routed record opens in a later build; for a free record run factory record start --story <id> --mode <m>")
	}
	return record.Init(s, a.story, schema.FreeRoute, "", a.mode)
}

func inspectRecord(s local.Store, a recordArgs, out io.Writer) error {
	d, err := record.Load(s, a.story)
	if err != nil {
		return err
	}
	if a.action == "check" {
		_, err = fmt.Fprintln(out, "record: valid")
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

// readDrafts is the shared bounded row packet reader. An explicitly empty
// list is meaningful for a local checkpoint, not an operator batch edit.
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

func writeRecord(s local.Store, a recordArgs, in io.Reader, out io.Writer) error {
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
		id, err := record.Revise(s, a.story, a.stage, a.id, drafts[0])
		return showRecordWrite(out, []string{id}, err)
	default:
		ids, err := record.Add(s, a.story, a.stage, drafts)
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
