// card: L-664CWD
package knowledge

import (
	"cmp"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"factory/tools/local"
)

// lateFrom heads the source of the person's answer that came after its request had ended. `free said` on an ended request alone
// writes it, through AddLate; SourceForm takes no such form, so `knowledge add` and a stage's record file cannot.
const lateFrom = "late-answer:"

// Theirs: the row is the person's own words, an answer in a request or one that came after its end.
func Theirs(source string) bool { return fromAnswer(source) || strings.HasPrefix(source, lateFrom) }

// AddLate keeps a question of an ended request with the person's answer, as one row at project scope. The question stands
// first: the index shows only the start of a row.
func AddLate(s local.Store, request, question, answer string) (string, error) {
	question, answer = strings.TrimRight(question, "\r\n"), strings.TrimRight(answer, "\r\n")
	err := cmp.Or(
		lateText("the question", question, "write only the words that were answered to a file and give it with --asked <file> in place of --question <n>"),
		lateText("the answer", answer, "keep it whole in parts: the same command once for each part"))
	if err != nil {
		return "", err
	}
	// masked joined, never the two apart: a secret can stand across the join
	text := Redacted(s, "asked: "+question+"\nanswered by the person after request "+request+" had ended: "+answer)
	return Add(s, Entry{Text: text, Source: lateFrom + request, Scope: ScopeProject, late: true})
}

// lateText refuses one of the two texts of a late row; door is what keeps an over-long one.
func lateText(name, text, door string) error {
	switch {
	case strings.TrimSpace(text) == "":
		return errors.New(nothing(name))
	case !utf8.ValidString(text) || strings.ContainsRune(text, 0):
		return fmt.Errorf("%s is not UTF-8 text without NUL; write its file again as UTF-8", name)
	case len(text) > MaxText:
		return fmt.Errorf("%s is over %d bytes, the most one row holds; %s", name, MaxText, door)
	}
	return nil
}
