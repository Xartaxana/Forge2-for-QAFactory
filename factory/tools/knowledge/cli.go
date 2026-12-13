// card: C3-6, A49
package knowledge

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"factory/tools/local"
)

func options(args []string) (map[string]string, error) {
	m := map[string]string{}
	for i := 0; i < len(args); i += 2 {
		if i+1 >= len(args) || !strings.HasPrefix(args[i], "--") || m[args[i]] != "" {
			return nil, errors.New("expected unique --option value pairs")
		}
		m[args[i]] = args[i+1]
	}
	return m, nil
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
	if err = only(m, "--why", "--source", "--by"); err != nil {
		return err
	}
	if m["--by"] != "session" {
		return errors.New("free request writer must be session")
	}
	if err = stale(s, args[0], m["--why"], m["--source"], m["--by"]); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "ok", args[0])
	return err
}

func runGet(s local.Store, args []string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("get requires a key")
	}
	if args[0] != "ticket_prefix" {
		return errors.New("unknown key")
	}
	v, err := Prefix(s)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "default: %s (absent_means: LOCAL, printed assigned)\n", v)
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
	if err = only(m, "--value", "--source", "--by"); err != nil {
		return err
	}
	if err = valid(s, args[0], m["--value"], m["--source"], m["--by"]); err != nil {
		return err
	}
	if m["--by"] != "session" {
		return errors.New("free request writer must be session")
	}
	key := strings.SplitN(args[0], ".", 2)[0]
	if knownKey(key) {
		return errors.New("key writes require authenticated person or key policy; ask the person")
	}
	id, err := add(s, Entry{Text: args[0] + ": " + m["--value"], Source: m["--source"], By: m["--by"], Applies: "all", Scope: "project"})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "stored as entry %s: no factory tool reads %s\n", id, args[0])
	return err
}

func knownKey(key string) bool {
	keys := " access_scope access_denials verified_targets work_root commands linter repositories docs_place evidence_place parallel_max test_timeout_s stand raise_permission who_answers stops_waived accept_target doc_language marathon_minutes publish_commands case_id_form secret_patterns ticket_prefix caps mock_base change_ref "
	return strings.Contains(keys, " "+key+" ")
}
