// card: L-418PKP (node N2)

package free

import (
	"errors"
	"fmt"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
)

// AnswerOf is a question of a request with their replies in order. It never reads the knowledge store: the store calls it
// while it writes (answerCited), so reading it back would recurse.
func AnswerOf(s local.Store, task string, n int) (knowledge.AnsweredQuestion, error) {
	rec, err := lookup(s, task)
	if errors.Is(err, errNoRequest) { // F8: lookup's "start it with factory free start" is the wrong door inside knowledge's line
		return knowledge.AnsweredQuestion{}, fmt.Errorf("no request %s", task)
	} else if err != nil {
		return knowledge.AnsweredQuestion{}, err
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
	rs, err := readRows(s, rec) // rows that cannot be read never hinder storing a word; they only end nothing
	return knowledge.AnsweredQuestion{Replies: qs[n-1].Replies, Open: err == nil && !journal.StateClosed(lastState(rs))}, nil
}

// free imports knowledge, so knowledge cannot call free: every binary and test that links free checks a cited answer through it (S10).
func init() { knowledge.Answers = AnswerOf }
