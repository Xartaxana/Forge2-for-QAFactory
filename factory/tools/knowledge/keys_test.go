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

	"factory/tools/local"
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

// Expected from spec r4 (the invariant and item 5): a question asked with a key is recorded only when every offered option is
// stored, so AnswerProblem is nil exactly when SetAnswer with each option stores a row; stores is the outcome r4's causes rule
// (stand and work_root: re-reviews N2 and 2 R1; a masked or non-UTF-8 name: re-review 3 F1; scope and options: N2 item 1).
func TestAskMeansStored(t *testing.T) {
	fake(t, map[string]AnsweredQuestion{"T0/1": {Key: "areas", Options: []string{"web", "none"}, Replies: []string{"web"}}})
	world := func() local.Store {
		s := store(t)
		s.Redact = func(x string) string { return strings.ReplaceAll(x, "sk-live", "***") }
		testpkg.Ok(add(s, Entry{Key: "stand.name", Text: "x", Source: "found:x", By: "session", Applies: "all", Scope: ScopeProject}))(t)
		testpkg.Ok(SetAnswer(s, Answer{Key: "areas", Task: "T0", N: 1, Options: []string{"web", "none"}, Reply: "web"}))(t)
		return s
	}
	tf, ab, ten := []string{"true", "false"}, []string{"a", "b"}, []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}
	for _, c := range []struct {
		key, scope string
		options    []string
		stores     bool
	}{
		{"raise_permission", ScopeProject, tf, true}, {"stand", ScopeProject, ab, false}, {"stand.name", ScopeProject, ab, true},
		{"stand.variants.ci.address", ScopeProject, ab, true}, {"work_root", ScopeProject, ab, false}, {"no_such_key", ScopeProject, ab, false},
		{"closed_points.sk-live", ScopeProject, ab, false}, {"closed_points.\xff", ScopeProject, ab, false},
		{"raise_permission", "stand:nosuch", tf, false}, {"raise_permission", "stand:x", tf, true},
		{"raise_permission", "area:nosuch", tf, false}, {"raise_permission", "area:web", tf, true}, {"raise_permission", "request", tf, false},
		{"raise_permission", ScopeProject, nil, false}, {"raise_permission", ScopeProject, []string{"true"}, true},
		{"raise_permission", ScopeProject, ten, true}, {"raise_permission", ScopeProject, append(ten, "11"), false},
		{"raise_permission", ScopeProject, []string{"a", "a"}, false}, {"raise_permission", ScopeProject, []string{strings.Repeat("a", 200)}, true},
		{"raise_permission", ScopeProject, []string{strings.Repeat("a", 201)}, false}, {"raise_permission", ScopeProject, []string{"sk-live-1"}, false},
	} {
		for i, o := range append(slices.Clone(c.options), "")[:max(len(c.options), 1)] { // no option offered: her reply "" sets nothing
			s := world()
			problem := AnswerProblem(s, c.key, c.scope, c.options)
			_, err := SetAnswer(s, Answer{Key: c.key, Scope: c.scope, Task: "T1", N: 1, Options: c.options, Reply: o})
			if (problem == nil) != (err == nil) || (err == nil) != c.stores || i == 0 && err != nil && problem.Error() != err.Error() {
				t.Errorf("%q at %s, option %q: AnswerProblem %v, SetAnswer %v", c.key, c.scope, o, problem, err)
			}
		}
	}
}
