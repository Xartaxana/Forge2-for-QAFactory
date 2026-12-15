// card: C3-6, A49
package knowledge

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"factory/tools/local"
)

func options(args []string) (map[string]string, error) {
	m := map[string]string{}
	for i := 0; i < len(args); i += 2 {
		_, seen := m[args[i]]
		if i+1 >= len(args) || !strings.HasPrefix(args[i], "--") || seen {
			return nil, errors.New("expected unique --option value pairs")
		}
		if args[i+1] == "" {
			return nil, errors.New("nothing to record")
		}
		m[args[i]] = args[i+1]
	}
	return m, nil
}

// Each of these flags has one legal value: it is the default, and another value is refused by its check.
func defaults(m map[string]string, pairs ...string) {
	for i := 0; i < len(pairs); i += 2 {
		if _, ok := m[pairs[i]]; !ok {
			m[pairs[i]] = pairs[i+1]
		}
	}
}

func only(m map[string]string, allowed ...string) error {
	valid := map[string]bool{}
	for _, a := range allowed {
		valid[a] = true
	}
	for k := range m {
		if !valid[k] {
			return fmt.Errorf("unknown option %s", k)
		}
	}
	return nil
}

// Run executes knowledge commands for a free request.
func Run(s local.Store, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("expected get, set, add, stale, list or applicable")
	}
	switch args[0] {
	case "add":
		return runAdd(s, args[1:], out)
	case "stale":
		return runStale(s, args[1:], out)
	case "get":
		return runGet(s, args[1:], out)
	case "set":
		return runSet(s, args[1:], out)
	case "list", "applicable":
		if args[0] == "list" && len(args) == 2 && args[1] == "--all" {
			return listAll(s, out)
		}
		if len(args) != 1 {
			return errors.New("free request listing takes no options")
		}
		v, err := Context(s)
		if err != nil {
			return err
		}
		_, err = io.WriteString(out, v)
		return err
	default:
		return errors.New("unknown knowledge command")
	}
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

func runAdd(s local.Store, args []string, out io.Writer) error {
	m, err := options(args)
	if err != nil {
		return err
	}
	if err = only(m, "--text", "--source", "--by", "--applies", "--scope", "--link", "--area", "--supersedes"); err != nil {
		return err
	}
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

func runStale(s local.Store, args []string, out io.Writer) error {
	if len(args) < 1 {
		return errors.New("stale requires an id")
	}
	m, err := options(args[1:])
	if err != nil {
		return err
	}
	if err = only(m, "--why", "--source", "--by", "--area"); err != nil {
		return err
	}
	defaults(m, "--by", "session")
	if m["--by"] != "session" {
		return errors.New("free request writer must be session")
	}
	if err = stale(s, args[0], m["--why"], m["--source"], m["--by"], m["--area"]); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "ok", args[0])
	return err
}

func runGet(s local.Store, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("get requires a key")
	}
	m, err := options(args[1:])
	if err != nil {
		return err
	}
	if err = only(m, "--area"); err != nil {
		return err
	}
	rs, err := loadRules(s)
	if err != nil {
		return err
	}
	row := rs.lookup(args[0])
	if row.Key == "" {
		return errors.New("unknown key")
	}
	d, err := read(s)
	if err != nil {
		return err
	}
	value := renderValue(s, d, row, args[0], m["--area"])
	if s.Redact != nil {
		value = s.Redact(value)
	}
	_, err = fmt.Fprintln(out, value)
	return err
}

func runSet(s local.Store, args []string, out io.Writer) error {
	if len(args) < 1 {
		return errors.New("set requires a key")
	}
	m, err := options(args[1:])
	if err != nil {
		return err
	}
	if err = only(m, "--value", "--source", "--by", "--area"); err != nil {
		return err
	}
	defaults(m, "--by", "session")
	if err = valid(s, args[0], m["--value"], m["--source"], m["--by"]); err != nil {
		return err
	}
	if m["--by"] != "session" {
		return errors.New("free request writer must be session")
	}
	rs, err := loadRules(s)
	if err != nil {
		return err
	}
	row := rs.lookup(args[0])
	e := Entry{Text: m["--value"], Source: m["--source"], By: m["--by"], Applies: "all", Scope: "project", Area: m["--area"]}
	if row.Key == "" {
		e.Text = args[0] + ": " + e.Text
	} else if row.permits(args[0], e.Text, func(place string) bool { return projectPlace(s, place) }) {
		e.Key = args[0]
	} else {
		return fmt.Errorf("%s requires authenticated policy; ask the person about knowledge:%s", row.Key, row.Key)
	}
	id, err := add(s, e)
	if err != nil {
		return err
	}
	if e.Key == "" {
		_, err = fmt.Fprintf(out, "stored as entry %s: no factory tool reads %s\n", id, inline(args[0]))
	} else {
		_, err = fmt.Fprintln(out, "ok", id)
	}
	return err
}
