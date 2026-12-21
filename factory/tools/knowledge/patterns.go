// card: L-450PGG
package knowledge

import (
	"fmt"
	"sort"
	"strings"

	"factory/tools/local"
	secretrows "factory/tools/secret_rows"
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

// JoinSecretPatterns adds the project's answered secret_patterns to the store's redactor (L-450PGG), the one join of every opener
// (cmd/factory's store and the hook's world repeated it, and the copy lost the door). The knowledge is read with the shipped
// redactor already set; one that cannot be read keeps the shipped table, a pattern that does not compile refuses with the door.
func JoinSecretPatterns(s *local.Store) error {
	patterns, err := SecretPatterns(*s)
	if err != nil || len(patterns) == 0 {
		return nil
	}
	redact, err := secretrows.LoadWithPatterns(s.Package, patterns)
	if err != nil {
		// openStore also opens the knowledge command, so the refusal blocks the very command that edits a row: the door is the file.
		return fmt.Errorf("%w (this blocks every command, knowledge included: move knowledge.yaml aside to start it empty, then record the corrected pattern with factory knowledge set secret_patterns --value <RE2 pattern> --source answer:<request>/<n>)", err)
	}
	s.Redact = redact
	return nil
}

// ProjectPlace is the project-scope value of a place key (docs_place, evidence_place): the folder the person answered, "" when the
// key has no live project row, none, or the knowledge cannot be read (a place absent or unreadable joins nothing and refuses nothing).
func ProjectPlace(s local.Store, key string) string {
	d, err := read(s)
	if err != nil {
		return ""
	}
	text := strings.TrimSpace(selectValues(d, key, ScopeProject)[key].Text)
	if text == "none" {
		return ""
	}
	return text
}
