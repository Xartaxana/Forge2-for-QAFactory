// card: L-120

package install

import (
	"errors"
	"factory/tools/local"
	"fmt"
	"os"
)

// Unchanged says whether the installed package pkg still has approved, the sum the install recorded. A package that
// cannot be read whole is refused too: an unknown is never a pass.
func Unchanged(pkg, approved string) (err error) {
	root, err := os.OpenRoot(pkg)
	if err != nil {
		// the system's text of a folder that does not open holds an absolute path, so only its cause is printed
		return unread("the folder itself: " + local.Cause(err))
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	digest, err := tree(root, nil) // with no stage nothing is written
	if err != nil {
		return unread(err.Error())
	}
	if digest != approved {
		return notStarted("are not the ones the install checked: a file was changed, added or removed since")
	}
	return nil
}

func unread(cause string) error {
	return notStarted("could not all be read (" + cause + "), so nobody can say whether they were changed")
}

// notStarted is the one text of the refusal, so its door stands once.
func notStarted(what string) error {
	return fmt.Errorf("no request was started: the installed factory files in %s/%s %s. "+
		"Tell the person, and ask them for a release copy they trust, outside this project, and for its digest. "+
		"Install it with the program of that copy, never with the installed one: "+
		"<release copy>/bin/<os>-<arch>/factory install --project <folder> --trust-sha256 <digest>; "+
		"the project's requests and answers are kept. Then start the request again. "+
		"If they prefer, do the work without the factory. "+
		"Do not repair these files or %s/%s yourself, and never take the digest from them.",
		marker, current, what, marker, receipt)
}
