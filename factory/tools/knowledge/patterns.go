// card: L-450PGG
package knowledge

import (
	"sort"
	"strings"

	"factory/tools/local"
)

// SecretPatterns is the project's own secret patterns for the redactor (L-450PGG: answered rows never reached it): the live
// project-scope rows of secret_patterns and secret_patterns.<name>, in key order. That only their answer counts is read's gate
// (event.validate refuses the whole file on a session row), so no source test repeats it here; the value none (the key's default)
// is no pattern. An absent knowledge file is nil, nil.
func SecretPatterns(s local.Store) ([]string, error) {
	d, err := read(s)
	if err != nil {
		return nil, err
	}
	values := selectValues(d, "secret_patterns", ScopeProject)
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var patterns []string
	for _, k := range keys {
		e := values[k]
		if text := strings.TrimSpace(e.Text); text != "" && text != "none" {
			patterns = append(patterns, e.Text)
		}
	}
	return patterns, nil
}
