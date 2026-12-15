// card: C4-5, C4-13

package local

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// InLaunch detects a caller carrying any of the launch fields. It is not
// authentication: a clean environment still needs the operator copy checks.
func InLaunch() bool {
	_, set := FreeTicket()
	return set || LaunchField() != ""
}

// FreeTicket is the one reader of FACTORY_STORY in factory/: the trimmed ticket and whether the
// variable is set at all (an empty one is a marker, F-f).
func FreeTicket() (ticket string, set bool) {
	raw, set := os.LookupEnv("FACTORY_STORY")
	return strings.TrimSpace(raw), set
}

// SessionTicket is the one ticket choice of a free command: the session's ticket against the one a
// call names. A blank variable refuses with the move; a differing pair refuses naming the session's ticket.
func SessionTicket(named string) (string, error) {
	ticket, set := FreeTicket()
	if set && ticket == "" {
		return "", errors.New("FACTORY_STORY is empty: name a ticket or unset the variable")
	}
	if ticket != "" && named != "" && !strings.EqualFold(ticket, named) {
		return "", fmt.Errorf("this session holds ticket %s; use --story %s", ticket, ticket)
	}
	if named != "" {
		return named, nil
	}
	return ticket, nil
}

// LaunchField excludes FACTORY_STORY, which can name a free request ticket.
// A present but empty launch field is still a launch marker.
func LaunchField() string {
	for _, key := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_AGENT", "FACTORY_ATTEMPT"} {
		if _, ok := os.LookupEnv(key); ok {
			return key
		}
	}
	return ""
}
