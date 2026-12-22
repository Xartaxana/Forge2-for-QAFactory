// card: C4-5, C4-13

package local

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// FreeTicket is the one reader of FACTORY_STORY in factory/: the trimmed ticket and whether the
// variable is set at all (SessionTicket refuses an empty one).
func FreeTicket() (ticket string, set bool) {
	raw, set := os.LookupEnv("FACTORY_STORY")
	return strings.TrimSpace(raw), set
}

// SessionTicket is the one ticket choice of a free command: the session's ticket against the one a
// call names. flag is the caller's own ticket option (`--ticket`, `--story`): the refusal names the door the caller can use.
// A blank variable refuses with the one move left (unset it); a differing pair refuses naming the session's ticket.
func SessionTicket(flag, named string) (string, error) {
	ticket, set := FreeTicket()
	if set && ticket == "" {
		return "", errors.New("FACTORY_STORY is empty: unset the variable")
	}
	if ticket != "" && named != "" && !strings.EqualFold(ticket, named) {
		return "", fmt.Errorf("this session holds ticket %s; use %s %s", ticket, flag, ticket)
	}
	if named != "" {
		return named, nil
	}
	return ticket, nil
}
