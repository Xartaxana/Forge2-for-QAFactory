// card: C4-6

package dashboard

import (
	"bytes"
	"encoding/json"
	"errors"
	"factory/tools/local"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	ratesFile  = "dashboard/rates.yaml" // her correction file, in her work root: never the project repo, never factory/data/rates.yaml (W-559AMX, W-561AMX)
	ignoreFile = "dashboard/.gitignore"
)

// rateFlags maps a flag to its row key; the order is the written order (price.py add-rate).
var rateFlags = [][2]string{
	{"model", "model"}, {"in", "in"}, {"out", "out"}, {"cache-read", "cache_read"}, {"cache-write", "cache_write"}, {"cache-write-1h", "cache_write_1h"},
	{"currency", "currency"}, {"tariff-date", "tariff_date"}, {"source", "source"}, {"speed", "speed"}, {"prompt-over", "prompt_over"},
}

// rateOpts reads `--flag value` pairs; an unknown flag, a flag given twice and an empty value are refused naming the flag.
func rateOpts(args []string) (map[string]string, error) {
	opts := map[string]string{}
	for i := 0; i < len(args); i += 2 {
		name := strings.TrimPrefix(args[i], "--")
		if name == args[i] || !hasFlag(name) {
			return nil, fmt.Errorf("unknown option %q: dashboard rate add --model M [--in N --out N --cache-read N --cache-write N --cache-write-1h N] --currency C --tariff-date YYYY-MM-DD --source TEXT [--speed standard|fast] [--prompt-over N]", args[i])
		}
		if i+1 == len(args) || args[i+1] == "" {
			return nil, fmt.Errorf("--%s needs a value", name)
		}
		if _, dup := opts[name]; dup {
			return nil, fmt.Errorf("--%s is given twice", name)
		}
		opts[name] = args[i+1]
	}
	return opts, nil
}

func hasFlag(name string) bool {
	for _, f := range rateFlags {
		if f[0] == name {
			return true
		}
	}
	return false
}

// rateLine is one correction row in measure/rates.yaml form plus `basis: project`; every rate stays the text she typed, so it is exact.
func rateLine(s local.Store, opts map[string]string) (string, error) {
	if _, ok := opts["source"]; !ok {
		return "", errors.New("--source is needed: no row is written without a named source")
	}
	var parts []string
	for _, f := range rateFlags {
		v, ok := opts[f[0]]
		if !ok {
			continue
		}
		if err := s.Check(v); err != nil {
			return "", fmt.Errorf("--%s: %w", f[0], err)
		}
		val, err := rateValue(f, v)
		if err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("%q: %s", f[1], val))
		if f[0] == "source" { // basis follows the source, as price.py writes it
			parts = append(parts, `"basis": "project"`)
		}
	}
	return "- {" + strings.Join(parts, ", ") + "}\n", nil
}

// rateValue is one flag's value as JSON text: a rate or a count as typed once it passes its mask, anything else a string.
func rateValue(f [2]string, v string) (string, error) {
	switch f[1] {
	case "in", "out", "cache_read", "cache_write", "cache_write_1h":
		if !numberMask.MatchString(v) {
			return "", fmt.Errorf("--%s %q is not digits with optional .digits, at most 12 each side", f[0], v)
		}
		return v, nil
	case "prompt_over":
		if n, err := strconv.ParseInt(v, 10, 64); err != nil || n <= 0 || strconv.FormatInt(n, 10) != v {
			return "", fmt.Errorf("--prompt-over %q is not a positive integer", v)
		}
		return v, nil
	case "speed":
		if v != "standard" && v != "fast" {
			return "", fmt.Errorf("--speed %q is standard or fast", v)
		}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return string(bytes.TrimSpace(b.Bytes())), nil
}

// RateAdd appends her correction row to <work_root>/dashboard/rates.yaml. It is a person's command: a launch env is refused (read as LaunchField,
// not InLaunch, whose FACTORY_STORY reading would refuse a free ticket's own session, F-f) and nothing is written on any refusal.
func RateAdd(s local.Store, args []string, out io.Writer) error {
	if f := local.LaunchField(); f != "" {
		return fmt.Errorf("rate add is her money: refused under a launch (%s is set); run it in your terminal", f)
	}
	opts, err := rateOpts(args)
	if err != nil {
		return err
	}
	line, err := rateLine(s, opts)
	if err != nil {
		return err
	}
	rates, err := ParseRates([]byte(line))
	if err != nil {
		return fmt.Errorf("not a rate row: %w", err) // the message names the field (price.py row_why)
	}
	row := rates[0]
	_, absent := os.Lstat(filepath.Join(s.Work, "dashboard")) // read before the lock file makes the folder
	born := errors.Is(absent, fs.ErrNotExist)
	return s.Locked(ratesFile, func() error {
		if err := addRow(s, row, line, born); err != nil {
			return err
		}
		_, err := fmt.Fprintf(out, "rate row added for %s (%s, tariff %s) in %s\n", row.key(), row.Currency, row.TariffDate, ratesFile)
		return err
	})
}

// addRow appends one checked row under the lock: her file must read, the row must be new, and a born folder gets its own .gitignore first,
// so a project repo's status stays empty (an existing folder is left as it is, a deleted .gitignore is not re-created: as `place`, N4).
func addRow(s local.Store, row Rate, line string, born bool) error {
	prior, err := s.Read(ratesFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("her rates file is unreadable, nothing written: %w", err)
	}
	old, err := ParseRates(prior)
	if err != nil {
		return fmt.Errorf("her rates file is unreadable, nothing written: %w", err)
	}
	for _, r := range old {
		if r.key() == row.key() && r.TariffDate == row.TariffDate {
			return fmt.Errorf("a row for %s with tariff_date %s exists; rows are never edited", row.key(), row.TariffDate)
		}
	}
	if born {
		if err := s.Create(ignoreFile, []byte("*\n")); err != nil {
			return err
		}
	}
	return s.Append(ratesFile, []byte(line))
}
