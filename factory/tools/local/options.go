// card: L-537LOQ

package local

import "strings"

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
