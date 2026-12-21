// card: L-343JGZ (node N1b-2)

package hook

import (
	"strings"

	"factory/tools/journal"
	"factory/tools/local"
)

// binding says which factory work a call belongs to: `env` (a launch field in the hook's env: a launched stage, every call is
// the stage's), `session` (the payload's session is an open request's: her chat, children judged by the same id), or none.
type binding struct{ kind, request string }

// bind decides in this order: a launch field first, then the open request of the payload session. A request journaled under a
// printed session never matches a payload id, so it stays unbound (F10: the start refuses such a request on a real project).
// An unreadable journal is an error; a broken line is skipped quietly, as every journal command skips it. Unbound is the
// zero binding and the call is let through silent (P25).
func bind(s local.Store, session string) (binding, error) {
	if local.LaunchField() != "" {
		return binding{kind: "env"}, nil
	}
	id, err := journal.OpenRequest(s, session, func(int) {})
	if err != nil || id == "none" || strings.HasPrefix(id, "unknown") {
		return binding{}, err
	}
	return binding{kind: "session", request: id}, nil
}
