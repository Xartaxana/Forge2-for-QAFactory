// card: C3-6, A49
package knowledge

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"factory/tools/local"
)

// shape is one subcommand's argument form: its form in Usage, the problem when
// its one positional is missing ("" for none), its allowed options and a lone
// flag it takes instead of them. The one table behind parseArgs and Usage.
type shape struct {
	form    string
	missing string
	options map[string]bool
	only    string
}

var shapes = map[string]shape{
	"add":   {"add", "", map[string]bool{"text": true, "source": true, "scope": true, "supersedes": true}, ""},
	"stale": {"stale <id>", "stale requires an id", map[string]bool{"why": true, "source": true, "scope": true}, ""},
	"set":   {"set <key>", "set requires a key", map[string]bool{"value": true, "source": true, "scope": true}, ""},
	"list":  {"list [--all]", "", nil, "--all"},
}

// Usage is the command's form, read by cmd's table and every shape refusal; built
// from the table in sorted order so a new subcommand cannot be left out (F6 of t-10299PGG).
var Usage = usageOf(shapes)

func usageOf(shapes map[string]shape) string {
	var forms []string
	for _, name := range slices.Sorted(maps.Keys(shapes)) {
		forms = append(forms, shapes[name].form)
	}
	return "knowledge " + strings.Join(forms, " | ") + ", each with its --option value pairs"
}

// parseArgs is the one parser of the arguments, read by CheckArgs and Run. It
// reads no stdin: `--text -` passes here and only Run reads the stream.
func parseArgs(args []string) (sub, positional string, m map[string]string, err error) {
	bad := func(problem string) error { return local.Usage(problem, Usage) }
	if len(args) == 0 {
		return "", "", nil, bad("expected set, add, stale or list")
	}
	sub = args[0]
	sh, known := shapes[sub]
	if !known {
		return "", "", nil, bad("unknown knowledge command")
	}
	rest := args[1:]
	if sh.only != "" && len(rest) == 1 && rest[0] == sh.only {
		return sub, "", map[string]string{sh.only: ""}, nil
	}
	if sh.missing == "" && len(rest) != 0 && len(sh.options) == 0 {
		return "", "", nil, bad("free request listing takes no options")
	}
	if sh.missing != "" {
		if len(rest) == 0 {
			return "", "", nil, bad(sh.missing)
		}
		positional, rest = rest[0], rest[1:]
	}
	m, err = pairs(rest, sh.options)
	if err != nil {
		return "", "", nil, err
	}
	return sub, positional, m, nil
}

// pairs reads unique --option value pairs, each option from the allowed list.
func pairs(args []string, allowed map[string]bool) (map[string]string, error) {
	m, rest := local.Options(args, allowed, false)
	if rest == nil {
		return m, nil
	}
	name, dashed := strings.CutPrefix(rest[0], "--")
	_, seen := m[name]
	switch {
	case len(rest) < 2 || !dashed || seen:
		return nil, local.Usage("expected unique --option value pairs", Usage)
	case !allowed[name]:
		return nil, local.Usage("unknown option "+rest[0], Usage)
	}
	return nil, local.Usage(nothing(rest[0]), Usage)
}

// CheckArgs refuses a mistyped argument list with no store, stdin or file.
func CheckArgs(args []string) error {
	_, _, _, err := parseArgs(args)
	return err
}

// Run executes knowledge commands for a free request.
func Run(s local.Store, args []string, out io.Writer) error {
	sub, key, m, err := parseArgs(args)
	if err != nil {
		return err
	}
	switch sub {
	case "add":
		return runAdd(s, m, out)
	case "stale":
		return runStale(s, key, m, out)
	case "set":
		return runSet(s, key, m, out)
	}
	if _, all := m["--all"]; all {
		return listAll(s, out)
	}
	v, err := Context(s)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, v)
	return err
}

func listAll(s local.Store, out io.Writer) error {
	d, err := read(s)
	if err != nil {
		return err
	}
	events := make([]event, len(d.Events))
	for i, v := range d.Events {
		events[i] = v.viewed(s)
	}
	b, err := json.Marshal(events) // the agent reads it: each field viewed before JSON escapes it, one line (S1)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(b))
	return err
}

func runAdd(s local.Store, m map[string]string, out io.Writer) error {
	if m["text"] == "-" {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		m["text"] = string(b)
	}
	scope := cmp.Or(m["scope"], ScopeProject)
	row, err := add(s, Entry{Text: m["text"], Source: m["source"], Scope: scope, Supersedes: m["supersedes"]})
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintln(out, "ok", row.ID); err != nil {
		return err
	}
	return tellPlace(s, out, row, scope)
}

// tellPlace says that a row asked for at scope was kept at project: its place is not known (filed).
func tellPlace(s local.Store, out io.Writer, row Entry, scope string) error {
	if row.Scope == Tidy(scope) {
		return nil
	}
	_, err := fmt.Fprintf(out, "kept at project: %s is not known\n", Quoted(s, scope))
	return err
}

func runStale(s local.Store, id string, m map[string]string, out io.Writer) error {
	if err := Stale(s, id, m["why"], m["source"], m["scope"]); err != nil {
		return err
	}
	_, err := fmt.Fprintln(out, "ok", id)
	return err
}

func runSet(s local.Store, key string, m map[string]string, out io.Writer) error {
	if err := valid(s, "<key>", key, "--value", m["value"], "--source", m["source"]); err != nil {
		return err
	}
	scope := cmp.Or(m["scope"], ScopeProject)
	row, err := set(s, key, m["value"], m["source"], scope)
	if err != nil {
		return err
	}
	if row.Key != "" || row.Scope != Tidy(scope) {
		_, err = fmt.Fprintln(out, "ok", row.ID)
	} else {
		_, err = fmt.Fprintf(out, "stored as entry %s: no factory tool reads %s\n", row.ID, Quoted(s, key))
	}
	if err != nil {
		return err
	}
	return tellPlace(s, out, row, scope)
}
