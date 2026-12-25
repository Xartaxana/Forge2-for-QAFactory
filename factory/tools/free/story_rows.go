// card: C4-1

package free

import (
	"io"

	"factory/tools/local"
)

// The three functions below stand empty until the story flow's step 3 fills them (the seams file, Q7), so that the leader
// calls them now and its files are not opened again.

// mirror adds to the record what the request's files hold and it lacks, one printed line to out.
func mirror(s local.Store, rec Record, out io.Writer) error { return nil }

// bugDoor names the open bug-or-not questions after a door.
func bugDoor(s local.Store, rec Record) (string, error) { return "", nil }

// bugReplies is the text of the brief's `open_bug` slot; it keeps the delivered numbers in r.bugs.
func (r *runner) bugReplies(st leadStage) (string, error) { return "", nil }
