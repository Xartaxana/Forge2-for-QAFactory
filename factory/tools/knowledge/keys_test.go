// card: C3-6, A49
package knowledge

import (
	"encoding/json"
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
		{"no_such_key", ScopeProject, "{Person:false Answered: Source: Value:} no_such_key is not a key the factory knows; the keys are: "},
		{"stand", ScopeProject, "{Person:false Answered: Source: Value:} stand is not a key the factory knows; the keys are: "},
		{"work_root", ScopeProject, "{Person:false Answered: Source: Value:} work_root cannot be set: the store lives in it"},
		{"raise_permission", ScopeProject, "{Person:true Answered:KN-1 Source:answer:T1/1 Value:true} <nil>"},
		{"who_answers", ScopeProject, "{Person:true Answered: Source: Value:} <nil>"},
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

// fill pads the store with session rows until left bytes remain under its 1 MiB bound (spec r5 item 5, re-review 4 F1).
func fill(t *testing.T, s local.Store, left int) {
	testpkg.Must(t, save(s, func(d *document) error {
		for {
			e := Entry{Text: "z", Source: "found:x", By: "session", Applies: "all", Scope: ScopeProject, Seq: len(d.Events) + 1}
			e.ID = fmt.Sprintf("KN-%d", e.Seq)
			d.Events = append(d.Events, event{Kind: "entry", Entry: &e, Seq: e.Seq})
			b, err := json.MarshalIndent(*d, "", "  ")
			gap := maxStore - left - len(b)
			p := min(gap, MaxText-1)
			if gap > p && gap-p < 500 { // the next row's own bytes must still fit
				p = gap / 2
			}
			if e.Text += strings.Repeat("z", p); err != nil || p == gap {
				return err
			}
		}
	}))
}

// Expected from spec r4 (the invariant and item 5) and r5 item 5: a question asked with a key is recorded only when every offered
// option is stored, so AnswerProblem is nil exactly when SetAnswer stores a row for every option, and its error is the first one the
// write gives; stores is the outcome r4's causes rule (stand and work_root: re-reviews N2 and 2 R1; a masked or non-UTF-8 name:
// re-review 3 F1; scope and options: N2 item 1; the 1 MiB bound and the option form: re-review 4 F1-F3).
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
		left       int // > 0: the store is filled until this many bytes remain
	}{
		{"raise_permission", ScopeProject, []string{"true", "sk-live-1"}, false, 0}, {"raise_permission", ScopeProject, []string{strings.Repeat("a", 200)}, false, 250},
		{"raise_permission", ScopeProject, []string{"true", "a\nb"}, false, 0}, {"raise_permission", ScopeProject, []string{"true", " x"}, false, 0},
		{"raise_permission", ScopeProject, tf, true, 0}, {"stand", ScopeProject, ab, false, 0}, {"stand.name", ScopeProject, ab, true, 0},
		{"stand.variants.ci.address", ScopeProject, ab, true, 0}, {"work_root", ScopeProject, ab, false, 0}, {"no_such_key", ScopeProject, ab, false, 0},
		{"closed_points.sk-live", ScopeProject, ab, false, 0}, {"closed_points.\xff", ScopeProject, ab, false, 0},
		{"raise_permission", "stand:nosuch", tf, false, 0}, {"raise_permission", "stand:x", tf, true, 0},
		{"raise_permission", "area:nosuch", tf, false, 0}, {"raise_permission", "area:web", tf, true, 0}, {"raise_permission", "request", tf, false, 0},
		{"raise_permission", ScopeProject, nil, false, 0}, {"raise_permission", ScopeProject, []string{"true"}, true, 0},
		{"raise_permission", ScopeProject, ten, true, 0}, {"raise_permission", ScopeProject, append(ten, "11"), false, 0},
		{"raise_permission", ScopeProject, []string{"a", "a"}, false, 0}, {"raise_permission", ScopeProject, []string{strings.Repeat("a", 200)}, true, 0},
		{"raise_permission", ScopeProject, []string{strings.Repeat("a", 201)}, false, 0}, {"raise_permission", ScopeProject, []string{"sk-live-1"}, false, 0},
	} {
		at := func() local.Store {
			s := world()
			if c.left > 0 {
				fill(t, s, c.left)
			}
			return s
		}
		a := Answer{Key: c.key, Scope: c.scope, Task: "T1", N: 1, Options: c.options}
		problem, first := AnswerProblem(at(), a), error(nil)
		for _, a.Reply = range append(slices.Clone(c.options), "")[:max(len(c.options), 1)] { // no option offered: her reply "" sets nothing
			if _, err := SetAnswer(at(), a); first == nil {
				first = err
			}
		}
		if (problem == nil) != (first == nil) || (first == nil) != c.stores || first != nil && problem.Error() != first.Error() {
			t.Errorf("%q at %s, options %q: AnswerProblem %v, first refusal of SetAnswer %v", c.key, c.scope, c.options, problem, first)
		}
	}
}
