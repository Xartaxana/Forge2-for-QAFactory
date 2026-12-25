// card: L-664CWD

package free

import (
	"fmt"
	"io"
	"regexp"
	"strconv"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/paths"
)

// forAgent is a line of a stored question that the person was not shown: its command must not reach a later stage inside a
// row marked as their answer.
var forAgent = regexp.MustCompile("(?m)^For the agent only:.*\n?")

// lateDoor is the one text of the way in for an answer that comes after the end: the end print says it.
func lateDoor(id string) string {
	return fmt.Sprintf("an answer the person gives after the end to a question of this request is kept for later requests and reopens nothing: write it word for word to %[1]s, then: factory free said --task %[2]s --question <n> --file %[1]s; a question with no number: write the question's words to %[3]s and give --asked %[3]s in place of --question <n>", paths.ReplyFile, id, paths.AskedFile)
}

// saidLate is `said` on an ended request: the question and the answer go to project knowledge as one row; the request's folder
// is not written and nothing starts.
func saidLate(s local.Store, rec Record, rs []Row, a map[string]string, out io.Writer) error {
	if err := lateFlags(rec, rs, a); err != nil {
		return err
	}
	question, err := lateQuestion(s, rec, rs, a)
	if err != nil {
		return err
	}
	answer := "option: " + a["option"]
	if a["option"] == "" {
		if answer, err = readReply(a["file"]); err != nil {
			return err
		}
	}
	id, err := knowledge.AddLate(s, rec.ID, question, answer)
	if err != nil {
		return fmt.Errorf("free: nothing was kept, and the files you gave stay as they are: %w", err)
	}
	_, err = fmt.Fprintf(out, "kept as %s in %s/knowledge.yaml, any secret in it masked; request %s stays ended: its report and record are unchanged, no stage runs, and a chosen word opens or undoes nothing; later requests of this project find the row in what the project knows; when the person wants work done on it now: factory free start --request-file <file>\n", id, paths.Marker, rec.ID)
	return err
}

// lateFlags refuses a call the late road does not take.
func lateFlags(rec Record, rs []Row, a map[string]string) error {
	switch {
	case !journal.StateClosed(lastState(rs)):
		return fmt.Errorf("free: --asked names a question of a request that has ended, and this one goes on; factory free status --task %s shows its questions with their numbers; answer one with --question <n>", rec.ID)
	case a["asked"] != "" && (a["question"] != "" || a["checker"] != "" || a["page"] != ""):
		return local.Usage("--asked <file> stands in place of --question <n>, --checker and --page", Usage)
	case a["asked"] == "" && a["question"] == "":
		return local.Usage("this request has ended; name the question: --question <n>, or --asked <the file with its words>", Usage)
	}
	return nil
}

// lateQuestion is the question's words: from --asked, else those of question n.
func lateQuestion(s local.Store, rec Record, rs []Row, a map[string]string) (string, error) {
	if file := a["asked"]; file != "" {
		return readGivenFile(file, "question", "give only the words that were answered")
	}
	n, err := strconv.Atoi(a["question"])
	if err != nil {
		return "", local.Usage("--question <n> stands alone (with --option) and n is a number", Usage)
	}
	qs, err := questionsOf(s, rec, rs)
	if err == nil {
		err = questionNumber(rec, qs, n)
	}
	if err != nil {
		return "", fmt.Errorf("%w; or name the question by its own words: --asked %s", err, paths.AskedFile)
	}
	return forAgent.ReplaceAllString(qs[n-1].Text, ""), nil
}
