// card: C3-6, A49
package knowledge

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// Expected from KeyInfo's states as the Lead ruled them (re-review N1(b): an unreadable store is a StoreError with Person filled,
// never a Problem; N2: settable names only) and re-review 2 R1: work_root is refused with the errWorkRoot reason, never listed.
func TestKeyInfoStates(t *testing.T) {
	s, tf := store(t), []string{"true", "false"}
	fake(t, map[string]AnsweredQuestion{"T1/1": {Key: "raise_permission", Options: tf, Replies: []string{"true"}}})
	testpkg.Ok(SetAnswer(s, Answer{Key: "raise_permission", Task: "T1", N: 1, Options: tf, Reply: "true"}))(t)
	for _, c := range []struct{ key, scope, want string }{
		{"no_such_key", ScopeProject, "{Person:false Answered: Source: Value: Problem:} no_such_key is not a key the factory knows; the keys are: "},
		{"stand", ScopeProject, "{Person:false Answered: Source: Value: Problem:} stand is not a key the factory knows; the keys are: "},
		{"work_root", ScopeProject, "{Person:false Answered: Source: Value: Problem:} work_root cannot be set: the store lives in it"},
		{"raise_permission", "stand:nosuch", "{Person:true Answered: Source: Value: Problem:stand:nosuch is not known yet"},
		{"raise_permission", ScopeProject, "{Person:true Answered:KN-1 Source:answer:T1/1 Value:true Problem:} <nil>"},
		{"who_answers", ScopeProject, "{Person:true Answered: Source: Value: Problem:} <nil>"},
	} {
		st, err := KeyInfo(s, c.key, c.scope)
		got := fmt.Sprintf("%+v %v", st, err)
		_, list, listed := strings.Cut(got, "the keys are: ")
		if names := strings.Split(list, ", "); !strings.HasPrefix(got, c.want) || listed && (slices.Contains(names, "work_root") || !slices.Contains(names, "stand.name")) {
			t.Errorf("%s at %s: %s", c.key, c.scope, got)
		}
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, file), []byte("not: [a version 1 document"), 0o600))
	st, err := KeyInfo(s, "raise_permission", ScopeProject)
	if store := (StoreError{}); !errors.As(err, &store) || !st.Person || strings.Contains(store.Why, "; ") {
		t.Errorf("unreadable store: %+v %v", st, err)
	}
}
