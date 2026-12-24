// card: L-589NRG

// Package stop is the person's emergency stop of the factory in one project: a flag file in the work folder. The texts
// live here and not in the package data: they must print when that data cannot be read.
package stop

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"factory/tools/local"
	"factory/tools/paths"
)

// Usage is the command's form, read by cmd's table and the shape refusal.
const Usage = "stop [--lift]"

const (
	name    = "stopped.json"
	shown   = paths.Marker + "/" + name
	maxFlag = 4096

	stoppedText  = "The factory is stopped in this project. A stage already at work is not interrupted, but its next factory command is refused and tells it to end its turn; stop it in your harness. To let the factory work again: factory stop --lift"
	notStopped   = "the factory is not stopped: %s cannot be written (%s); make a file or a folder of that name there by hand, and the factory is stopped"
	noneText     = "No stop stands in this project."
	liftedText   = "The factory works again in this project. To go on: factory free status lists the unfinished requests with their ids, and factory free status --task <id> names the next command of one."
	folderText   = "the stop still stands: %s is a folder with files in it; look at them and move the folder away by hand, and the stop is lifted"
	cannotText   = "the stop still stands: %s cannot be removed (%s); free it and run factory stop --lift again, or remove it by hand"
	standingText = "The factory is stopped in this project (%s). Its commands are refused until the person lifts the stop: factory stop --lift (factory is the program under .light-factory/factory/bin/). Still answering: factory free status lists the unfinished requests with their ids, factory free status --task <id> shows one, factory journal tickets lists the tickets. If you are an agent: show the person this line, end your turn, and never lift the stop yourself."
)

// remove is a variable so that a test can make a removal fail: a read-only folder does not stop a test run as root.
var remove = (*os.Root).Remove

type flagFile struct {
	At string `json:"at"`
	By string `json:"by"`
}

func parse(args []string) (lifting bool, err error) {
	got, rest := local.Options(args, map[string]bool{"lift": false}, false)
	if rest != nil {
		return false, local.Usage("stop takes nothing, or --lift", Usage)
	}
	return got["lift"] != "", nil
}

// CheckArgs refuses a mistyped argument list before anything is looked at.
func CheckArgs(args []string) error {
	_, err := parse(args)
	return err
}

// Run sets the stop of the project around the current folder, or lifts it. It opens neither the package, nor the
// install receipt, nor the knowledge file: an emergency command depends on nothing.
func Run(args []string, out io.Writer) error {
	lifting, err := parse(args)
	if err != nil {
		return err
	}
	root, err := paths.Find(".")
	if err != nil {
		return err
	}
	if lifting {
		return lift(root.Work, out)
	}
	return set(root, out)
}

func say(out io.Writer, line string) error {
	_, err := fmt.Fprintln(out, line)
	return err
}

// set writes the flag; while one stands it changes nothing, so the first stop keeps its time.
func set(root paths.Root, out io.Writer) error {
	data, err := json.Marshal(flagFile{At: time.Now().UTC().Format(time.RFC3339), By: accountName(user.Current())})
	if err != nil {
		return err
	}
	err = local.Store{Project: root.Project, Work: root.Work}.Create(name, data)
	if err == nil {
		return say(out, stoppedText)
	}
	// judged by what stands there now, not by the kind of the error: another stop may have been first.
	// Only a look that succeeds counts: a look that fails would tell the person of a stop that was never set.
	if _, look := os.Lstat(filepath.Join(root.Work, name)); look == nil {
		line, _ := Standing(root.Work)
		return say(out, line)
	}
	return fmt.Errorf(notStopped, shown, local.Cause(err))
}

func lift(work string, out io.Writer) error {
	if _, stands := Standing(work); !stands {
		return say(out, noneText)
	}
	if err := unflag(work); err != nil {
		return err
	}
	return say(out, liftedText)
}

// unflag removes what stands under the name: a file, a link itself, an empty folder. Nothing inside a folder is deleted.
func unflag(work string) (err error) {
	r, err := os.OpenRoot(work)
	if err != nil {
		return cannot(err)
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	err = remove(r, name)
	if err == nil || errors.Is(err, fs.ErrNotExist) { // gone already: another lift was first
		if _, stands := Standing(work); stands {
			return cannot(errors.New("it is still there"))
		}
		return nil
	}
	if fullFolder(r) {
		return fmt.Errorf(folderText, shown)
	}
	return cannot(err)
}

func cannot(err error) error { return fmt.Errorf(cannotText, shown, local.Cause(err)) }

func fullFolder(r *os.Root) bool {
	info, err := r.Lstat(name)
	if err != nil || !info.IsDir() {
		return false
	}
	entries, err := fs.ReadDir(r.FS(), name)
	return err == nil && len(entries) > 0
}

// Standing is the one reader of the flag. Only "there is no such name" means no stop: anything else under the name, and
// any other error of the look, stands (an unknown is never a pass). The line is one line, without a line end.
func Standing(work string) (line string, stands bool) {
	if _, err := os.Lstat(filepath.Join(work, name)); errors.Is(err, fs.ErrNotExist) {
		return "", false
	}
	return fmt.Sprintf(standingText, whoAndWhen(work)), true
}

// whoAndWhen reads the file as data, not orders: anyone can write it, so the time is formatted again and the name quoted.
func whoAndWhen(work string) string {
	const unread = "who and when: not readable"
	var f flagFile
	data, err := local.Store{Work: work}.ReadBounded(name, maxFlag)
	if err != nil || local.DecodeJSON(data, &f) != nil {
		return unread
	}
	at, err := time.Parse(time.RFC3339, f.At)
	if err != nil || !goodName(f.By) {
		return unread
	}
	return "by " + strconv.Quote(f.By) + ", " + at.UTC().Format(time.RFC3339)
}

// goodName is shared by the writer and the reader, so a stop never writes a name that reads as not readable.
func goodName(by string) bool {
	n := utf8.RuneCountInString(by)
	return n >= 1 && n <= 64 && !strings.Contains(by, "\n") && local.ModelView(by) == by
}

// accountName is the person's account without the machine name.
func accountName(u *user.User, err error) string {
	if err != nil || u == nil {
		return "unknown"
	}
	account := u.Username[strings.LastIndex(u.Username, `\`)+1:]
	if !goodName(account) {
		return "unknown"
	}
	return account
}
