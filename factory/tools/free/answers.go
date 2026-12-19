// card: L-418PKP (node N2)

package free

import (
	"fmt"

	"factory/tools/knowledge"
	"factory/tools/local"
)

// AnswerOf is a question of a request with its key, options and her replies in order. It never reads the knowledge store: the
// store calls it while it reads itself (checkKeys), so reading it back would recurse.
func AnswerOf(s local.Store, task string, n int) (knowledge.AnsweredQuestion, error) {
	rec, err := place(s, task)
	if err != nil {
		return knowledge.AnsweredQuestion{}, err
	}
	if _, found, err := rec.read(s, rowsFile); err == nil && !found { // F8: lookup's "start it with factory free start" is the wrong door inside knowledge's line
		return knowledge.AnsweredQuestion{}, fmt.Errorf("no request %s", task)
	} else if err != nil {
		return knowledge.AnsweredQuestion{}, named(rec, rowsFile, err)
	}
	qs, err := questionsOf(s, rec, nil)
	switch {
	case err != nil:
		return knowledge.AnsweredQuestion{}, err
	case n < 1 || n > len(qs):
		return knowledge.AnsweredQuestion{}, fmt.Errorf("no question %d in request %s", n, task)
	case len(qs[n-1].Replies) == 0:
		return knowledge.AnsweredQuestion{}, fmt.Errorf("question %d of %s is not answered yet", n, task)
	}
	q := qs[n-1]
	return knowledge.AnsweredQuestion{Key: q.Key, Scope: q.Scope, Options: q.Options, Replies: q.Replies}, nil
}

// free imports knowledge, so knowledge cannot call free: every binary and test that links free reads person rows through it (S10).
func init() { knowledge.Answers = AnswerOf }
