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
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	ratesFile = folder + "/rates.yaml" // her correction file, in her work root: never the project repo, never factory/data/rates.yaml (W-559AMX, W-561AMX)
	rateLock  = "dashboard-rates"      // in the work root, not in the folder: a lock inside would make the folder before place looks at it
)

// rateFlags maps a flag to its row key; the order is the written order (price.py add-rate).
var rateFlags = [][2]string{
	{"model", "model"}, {"in", "in"}, {"out", "out"}, {"cache-read", "cache_read"}, {"cache-write", "cache_write"}, {"cache-write-1h", "cache_write_1h"},
	{"currency", "currency"}, {"tariff-date", "tariff_date"}, {"source", "source"}, {"speed", "speed"}, {"prompt-over", "prompt_over"},
}

// rateForm is the rate add row of the verb table.
const rateForm = "rate add --model M --in N --out N --cache-read N --cache-write N [--cache-write-1h N] --currency C --tariff-date YYYY-MM-DD --source TEXT [--speed standard|fast] [--prompt-over N]"

// RateUsage is the whole form, for the refusals of the row.
const RateUsage = "dashboard " + rateForm

// needed are the flags a row cannot go without, all that price.py add-rate requires (a row with no rates would wipe the list prices of its
// model, review t-10633LOQ F2; a row with no model, currency or date is refused later with no form, review t-10684LOQ R3) and the source.
var needed = []string{"model", "in", "out", "cache-read", "cache-write", "currency", "tariff-date", "source"}

// rateOpts reads `--flag value` pairs; an unknown flag, a flag given twice, an empty value and a missing needed flag are refused naming the flag.
func rateOpts(args []string) (map[string]string, error) {
	opts := map[string]string{}
	for i := 0; i < len(args); i += 2 {
		name := strings.TrimPrefix(args[i], "--")
		if name == args[i] || !slices.ContainsFunc(rateFlags, func(f [2]string) bool { return f[0] == name }) {
			return nil, local.Usage(fmt.Sprintf("unknown option %q", args[i]), RateUsage)
		}
		if i+1 == len(args) || args[i+1] == "" {
			return nil, local.Usage(fmt.Sprintf("--%s needs a value", name), RateUsage)
		}
		if _, dup := opts[name]; dup {
			return nil, local.Usage(fmt.Sprintf("--%s is given twice", name), RateUsage)
		}
		opts[name] = args[i+1]
	}
	for _, k := range needed {
		if _, ok := opts[k]; !ok {
			return nil, local.Usage(fmt.Sprintf("--%s is needed: no row is written without it", k), RateUsage)
		}
	}
	return opts, nil
}

// rateLine is one correction row in measure/rates.yaml form plus `basis: project`; every rate stays the text she typed, so it is exact.
func rateLine(s local.Store, opts map[string]string) (string, error) {
	var parts []string
	for _, f := range rateFlags {
		v, ok := opts[f[0]]
		if !ok {
			continue
		}
		if err := s.Check(v); err != nil {
			return "", local.Usage(fmt.Sprintf("--%s: %s", f[0], local.Cause(err)), RateUsage)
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
			return "", local.Usage(fmt.Sprintf("--%s %q is not digits with optional .digits, at most 12 each side", f[0], v), RateUsage)
		}
		return v, nil
	case "prompt_over":
		if n, err := strconv.ParseInt(v, 10, 64); err != nil || n <= 0 || strconv.FormatInt(n, 10) != v {
			return "", local.Usage(fmt.Sprintf("--prompt-over %q is not a positive integer", v), RateUsage)
		}
		return v, nil
	case "speed":
		if v != "standard" && v != "fast" {
			return "", local.Usage(fmt.Sprintf("--speed %q is standard or fast", v), RateUsage)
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
	return s.Locked(rateLock, func() error {
		if err := addRow(s, row, line); err != nil {
			return err
		}
		_, err := fmt.Fprintf(out, "rate row added for %s (%s, tariff %s) in %s\n", row.key(), row.Currency, row.TariffDate, ratesFile)
		return err
	})
}

// addRow appends one checked row under the lock: her file must read and the row must be new; then place makes the folder with its own
// .gitignore if it is absent (the one writer, AR-14), so a project repo's status stays empty.
func addRow(s local.Store, row Rate, line string) error {
	if _, err := folderState(s); err != nil { // a file or link where the folder belongs is named as page names it, not as a rates line
		return err
	}
	prior, err := s.Read(ratesFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("her rates file cannot be read, nothing written: %s (%s)", local.Cause(err), filepath.Join(s.Work, ratesFile)) // no line to fix: the parse door below does not fit
	}
	old, err := ParseRates(prior)
	if err != nil {
		return unreadable(s, err)
	}
	for _, r := range old {
		if r.key() == row.key() && r.TariffDate == row.TariffDate {
			return fmt.Errorf("a row for %s with tariff_date %s exists; rows are never edited", row.key(), row.TariffDate)
		}
	}
	if err := place(s); err != nil {
		return err
	}
	return s.Append(ratesFile, []byte(line))
}

// unreadable names the file and the door: the parse error already names the line.
func unreadable(s local.Store, err error) error {
	return fmt.Errorf("her rates file is unreadable, nothing written: %s; fix or remove that line of %s", local.Cause(err), filepath.Join(s.Work, ratesFile))
}
