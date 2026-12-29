// card: L-450PGG
package knowledge

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"factory/tools/local"
	secretrows "factory/tools/secret_rows"
)

// SecretPatterns is the project's own secret patterns for the redactor (L-450PGG: answered rows never reached it): the live
// project-scope rows of secret_patterns and secret_patterns.<name>, in key order. That only their answer counts is read's gate
// (event.validate refuses the whole file on a session row), so no source test repeats it here; the value none
// is no pattern. An absent knowledge file is nil, nil.
func SecretPatterns(s local.Store) ([]string, error) {
	d, err := read(s)
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, e := range live(d) {
		if secretPatternKey(e.Key) && where(e) == ScopeProject {
			values[e.Key] = e.Text
		}
	}
	var patterns []string
	for _, k := range slices.Sorted(maps.Keys(values)) {
		if text := strings.TrimSpace(values[k]); text != "" && text != "none" {
			patterns = append(patterns, values[k])
		}
	}
	return patterns, nil
}

// JoinSecretPatterns adds the project's answered secret_patterns to the store's redactor (L-450PGG), the one join of every opener
// (cmd/factory's store and a second world repeated it, and the copy lost the door). The knowledge is read with the shipped
// redactor already set; one that cannot be read keeps the shipped table, a pattern that does not compile refuses with the door.
func JoinSecretPatterns(s *local.Store) error {
	patterns, err := SecretPatterns(*s)
	if err != nil || len(patterns) == 0 {
		return nil
	}
	redact, err := secretrows.LoadWithPatterns(s.Package, patterns)
	if err != nil {
		// openStore also opens the knowledge command, so the refusal blocks the very command that edits a row: the door is the file.
		return fmt.Errorf("%w (this blocks every command, knowledge included: move knowledge.yaml aside to start it empty (the onboarding mark goes with it: the next request asks for the onboarding again), then record the corrected pattern with factory knowledge set secret_patterns --value <RE2 pattern> --source answer:<request>/<n>)", err)
	}
	s.Redact = redact
	return nil
}
