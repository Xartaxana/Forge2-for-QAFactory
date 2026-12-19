// card: L-467LOQ (node N4a)

package record

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"factory/tools/local"
	"factory/tools/rows"
)

// modeWords is the one split of the schema's header `mode` (storage.go's header check calls it too).
func modeWords(schema *rows.Schema) []string { return strings.Split(schema.Header["mode"], "|") }

// ModeWord is the one reading of a run's mode (C-4, N7): the flag, else FACTORY_MODE (the one carrier
// both roads share, set by the arm), else live. The words are the record schema's header `mode`, split
// by modeWords, so a mode is never a second list in code.
func ModeWord(s local.Store, flag string) (string, error) {
	schema, err := rows.ReadSchema(s.Package)
	if err != nil {
		return "", err
	}
	words := modeWords(schema)
	word := flag
	if word == "" {
		word = os.Getenv("FACTORY_MODE")
	}
	if word == "" {
		word = "live"
	}
	if !slices.Contains(words, word) {
		return "", fmt.Errorf("mode %q is not one of %s; give --mode <word> (or set FACTORY_MODE) with one of them", word, strings.Join(words, ", "))
	}
	return word, nil
}
