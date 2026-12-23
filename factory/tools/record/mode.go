// card: L-467LOQ (node N4a)

package record

import (
	"strings"

	"factory/tools/rows"
)

// modeWords is the one split of the schema's header `mode` (storage.go's header check calls it too).
func modeWords(schema *rows.Schema) []string { return strings.Split(schema.Header["mode"], "|") }
