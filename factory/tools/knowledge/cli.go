// card: C3-6, A49
package knowledge

import (
	"encoding/json"
	"errors"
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
	options []string
	only    string
}

var shapes = map[string]shape{
	"add":        {"add", "", []string{"--text", "--source", "--by", "--applies", "--scope", "--link", "--area", "--supersedes"}, ""},
	"stale":      {"stale <id>", "stale requires an id", []string{"--why", "--source", "--by", "--area"}, ""},
	"get":        {"get <key>", "get requires a key", []string{"--area"}, ""},
	"set":        {"set <key>", "set requires a key", []string{"--value", "--source", "--by", "--area"}, ""},
	"list":       {"list [--all]", "", nil, "--all"},
	"applicable": {"applicable", "", nil, ""},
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
		return "", "", nil, bad("expected get, set, add, stale, list or applicable")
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
func pairs(args, allowed []string) (map[string]string, error) {
	m := map[string]string{}
	for i := 0; i < len(args); i += 2 {
		_, seen := m[args[i]]
		switch {
		case i+1 >= len(args) || !strings.HasPrefix(args[i], "--") || seen:
			return nil, local.Usage("expected unique --option value pairs", Usage)
		case !slices.Contains(allowed, args[i]):
			return nil, local.Usage("unknown option "+args[i], Usage)
		case args[i+1] == "":
			return nil, local.Usage(nothing(args[i]), Usage)
		}
		m[args[i]] = args[i+1]
	}
	return m, nil
}

// CheckArgs refuses a mistyped argument list with no store, stdin or file.
func CheckArgs(args []string) error {
	_, _, _, err := parseArgs(args)
	return err
}

// Each of these flags has one legal value: it is the default, and another value is refused by its check.
func defaults(m map[string]string, pairs ...string) {
	for i := 0; i < len(pairs); i += 2 {
		if _, ok := m[pairs[i]]; !ok {
			m[pairs[i]] = pairs[i+1]
		}
	}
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
	case "get":
		return runGet(s, key, m, out)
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
	b, err := json.Marshal(d.Events)
	if err != nil {
		return err
	}
	value := string(b)
	if s.Redact != nil {
		value = s.Redact(value)
	}
	_, err = fmt.Fprintln(out, value)
	return err
}

func runAdd(s local.Store, m map[string]string, out io.Writer) error {
	defaults(m, "--by", "session", "--applies", "all", "--scope", "project")
	if m["--text"] == "-" {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		m["--text"] = string(b)
	}
	e := Entry{Text: m["--text"], Source: m["--source"], By: m["--by"], Applies: m["--applies"], Scope: m["--scope"], Link: m["--link"], Area: m["--area"], Supersedes: m["--supersedes"]}
	if e.By != "session" {
		return errors.New("free request writer must be session")
	}
	id, err := add(s, e)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "ok", id)
	return err
}

func runStale(s local.Store, id string, m map[string]string, out io.Writer) error {
	defaults(m, "--by", "session")
	if m["--by"] != "session" {
		return errors.New("free request writer must be session")
	}
	if err := stale(s, id, m["--why"], m["--source"], m["--by"], m["--area"]); err != nil {
		return err
	}
	_, err := fmt.Fprintln(out, "ok", id)
	return err
}

func runGet(s local.Store, key string, m map[string]string, out io.Writer) error {
	rs, err := loadRules(s)
	if err != nil {
		return err
	}
	row := rs.lookup(key)
	if row.Key == "" {
		return errors.New("unknown key")
	}
	d, err := read(s)
	if err != nil {
		return err
	}
	value := renderValue(s, d, row, key, m["--area"])
	if s.Redact != nil {
		value = s.Redact(value)
	}
	_, err = fmt.Fprintln(out, value)
	return err
}

// placeRule is why a local name is not a folder inside the project: localPlace's
// and projectPlace's refusals, said once for both place texts (Q2 of t-10302PGG).
const placeRule = ` (no file or link on the way, no \ or :, no name ending in a dot or space, no device name)`

func fieldList(row keyRule) string {
	if len(row.Fields) == 0 {
		return "none"
	}
	// Q3 of t-10302PGG: `*` copied literally would store a variant named `*`.
	return strings.ReplaceAll(strings.Join(row.Fields, ", "), "*", "<name>")
}

// notTaken names the move that works for a key the session may set (G2 of t-10300PGG:
// a key with no fields or a refused place got a door to fields that do not exist).
// The value is not echoed: it may be a secret, and get redacts it too.
func notTaken(row keyRule, key, value string) error {
	switch {
	case row.Source == "person_outside_roots":
		// H1, Q1 of t-10302PGG: every refused set of such a key gets the in-project move and the person's road.
		return fmt.Errorf("%s must be a folder inside the project: set %s --value <folder>%s; %s; work goes on with the default: %s", row.Key, row.Key, placeRule, personOnly("a place outside the project"), row.Absent)
	case key != row.Key && len(row.Fields) == 0:
		return fmt.Errorf("%s takes no field: set %s --value <value>", row.Key, row.Key)
	case row.PlacePrefix != "" && strings.HasPrefix(value, row.PlacePrefix):
		return fmt.Errorf("the place after %s must be a folder inside the project: set %s --value %s<folder>%s", row.PlacePrefix, row.Key, row.PlacePrefix, placeRule)
	}
	return fmt.Errorf("%s is not a field or value that %s takes (fields: %s); set one of them, or knowledge add it as a note", inline(key), row.Key, fieldList(row))
}

func runSet(s local.Store, key string, m map[string]string, out io.Writer) error {
	defaults(m, "--by", "session")
	if err := valid(s, "<key>", key, "--value", m["--value"], "--source", m["--source"], "--by", m["--by"]); err != nil {
		return err
	}
	if m["--by"] != "session" {
		return errors.New("free request writer must be session")
	}
	rs, err := loadRules(s)
	if err != nil {
		return err
	}
	row := rs.lookup(key)
	e := Entry{Text: m["--value"], Source: m["--source"], By: m["--by"], Applies: "all", Scope: "project", Area: m["--area"]}
	if row.Key == "" {
		e.Text = key + ": " + e.Text
	} else if row.permits(key, e.Text, func(place string) bool { return projectPlace(s, place) }) {
		e.Key = key
	} else if row.Source == "person" {
		return fmt.Errorf("%s; work goes on with the default: %s", personOnly(row.Key), row.Absent)
	} else {
		// F1 of t-10299PGG: a key the session may set must not be called person-only.
		return notTaken(row, key, e.Text)
	}
	id, err := add(s, e)
	if err != nil {
		return err
	}
	if e.Key == "" {
		_, err = fmt.Fprintf(out, "stored as entry %s: no factory tool reads %s\n", id, inline(key))
	} else {
		_, err = fmt.Fprintln(out, "ok", id)
	}
	return err
}
