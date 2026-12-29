// card: L-537LOQ

package local

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// Expected from: the edges of card L-537LOQ (the behaviour of the three loops it replaces).
func TestOptions(t *testing.T) {
	takes := map[string]bool{"text": true, "why": true, "new": false}
	for _, c := range []struct {
		args, got, rest string // words split at a space; got is name=value in name order
		emptyOK         bool
	}{
		{args: "--new --text --why", got: "new=true text=--why"}, // a bare flag; a value that starts with --
		{args: "--text -", got: "text=-"},
		{args: "--text ", rest: "--text "}, // an empty value
		{args: "--text ", got: "text=", emptyOK: true},
		{args: "--new --why", got: "new=true", rest: "--why", emptyOK: true},        // no value
		{args: "--text a --text b", got: "text=a", rest: "--text b", emptyOK: true}, // a repeated option
		{args: "--new --new", got: "new=true", rest: "--new"},                       // a repeated bare flag
		{args: "text a", rest: "text a"},                                            // an odd word
		{args: "--why w --bogus b", got: "why=w", rest: "--bogus b", emptyOK: true}, // an unknown option
	} {
		got, rest := Options(strings.Split(c.args, " "), takes, c.emptyOK)
		var pairs []string
		for _, name := range slices.Sorted(maps.Keys(got)) {
			pairs = append(pairs, name+"="+got[name])
		}
		if strings.Join(pairs, " ") != c.got || strings.Join(rest, " ") != c.rest {
			t.Errorf("%q (emptyOK %v): got %q, rest %q", c.args, c.emptyOK, pairs, rest)
		}
	}
}

// Expected from: the comment of Verb: each shape fault of a verb is refused with its name and the form.
func TestVerb(t *testing.T) {
	form := func(verb string) (map[string]bool, []string) {
		if verb != "add" {
			return nil, nil
		}
		return map[string]bool{"task": true, "file": true}, []string{"task"}
	}
	for args, want := range map[string]string{
		"":                    "name a subcommand",
		"put --task r":        `"put" is not a record subcommand`,
		"add --task r --id 1": `bad or missing value near "--id"`,
		"add --file f":        "a required flag is missing: --task",
		"add --task r":        "",
	} {
		got, err := Verb(strings.Fields(args), "record", "record add", form)
		if want == "" && (err != nil || got["task"] != "r") || want != "" && (err == nil || err.Error() != want+"; use factory record add") {
			t.Errorf("%q: %v, %v", args, got, err)
		}
	}
}
