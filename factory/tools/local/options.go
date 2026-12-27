// card: L-537LOQ

package local

import (
	"fmt"
	"strings"
)

// Options reads `--name value` pairs and bare `--name` flags, each name of takes once (true: takes a value; bare reads "true").
// rest starts at the first word it cannot take, for the caller to name why; emptyOK hands an empty value on to the caller.
func Options(args []string, takes map[string]bool, emptyOK bool) (got map[string]string, rest []string) {
	got = map[string]string{}
	for i := 0; i < len(args); i++ {
		name, dashed := strings.CutPrefix(args[i], "--")
		valued, known := takes[name]
		_, seen := got[name]
		if !dashed || !known || seen || valued && (i+1 == len(args) || args[i+1] == "" && !emptyOK) {
			return got, args[i:]
		}
		got[name] = "true"
		if valued {
			i++
			got[name] = args[i]
		}
	}
	return got, nil
}

// Verb reads `<verb> --flag value ...` of one command by the verb's form: its flags (name -> takes a value; nil, no such verb)
// and the needed ones. Unknown verbs and flags, repeats and missing values are shape refusals.
func Verb(args []string, command, usage string, form func(verb string) (takes map[string]bool, need []string)) (map[string]string, error) {
	if len(args) == 0 {
		return nil, Usage("name a subcommand", usage)
	}
	takes, need := form(args[0])
	if takes == nil {
		return nil, Usage(fmt.Sprintf("%q is not a %s subcommand", args[0], command), usage)
	}
	got, rest := Options(args[1:], takes, false)
	if rest != nil {
		return nil, Usage(fmt.Sprintf("bad or missing value near %q", rest[0]), usage)
	}
	for _, name := range need {
		if got[name] == "" {
			return nil, Usage("a required flag is missing: --"+name, usage)
		}
	}
	return got, nil
}
