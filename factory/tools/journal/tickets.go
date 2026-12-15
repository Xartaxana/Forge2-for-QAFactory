// card: C4-6

package journal

import (
	"errors"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"factory/tools/local"
)

// ValidTicket is the one rule for a ticket name: context, collect and the journal all call it.
func ValidTicket(id string) error {
	if id == "" {
		return invalid("refused: name a number")
	}
	if len(id) > 64 {
		return invalid("refused: number at most 64 bytes")
	}
	if id == "." || id == ".." {
		return invalid("refused: name the number with - in place of .")
	}
	if err := badRune(id); err != nil {
		return err
	}
	// The store's own component rule, so a ticket the journal records is one the
	// story folder can be made for (g2 finding 8).
	if err := local.Component(id); err != nil {
		return invalid("refused: the number: " + err.Error())
	}
	return nil
}

func badRune(id string) error {
	for i, r := range id {
		if r == utf8.RuneError {
			if _, size := utf8.DecodeRuneInString(id[i:]); size == 1 {
				return invalid(fmt.Sprintf("refused: name the number with - in place of 0x%02x", id[i]))
			}
		}
		if unicode.IsControl(r) || strings.ContainsRune(`/\:*?"<>|`, r) {
			return invalid(fmt.Sprintf("refused: name the number with - in place of %q", r))
		}
	}
	return nil
}

func held(s local.Store, events []event) ([]string, error) {
	seen := map[string]bool{}
	for _, e := range events {
		if e.Ticket != "" {
			seen[e.Ticket] = true
		}
		if e.Story != nil && safeTicket(s, *e.Story) {
			seen[*e.Story] = true
		}
	}
	entries, err := storyFolders(s)
	if err != nil {
		return nil, err
	}
	for _, name := range entries {
		if safeTicket(s, name) {
			seen[name] = true
		}
	}
	var list []string
	for name := range seen {
		list = append(list, name)
	}
	sort.Strings(list)
	return list, nil
}

func storyFolders(s local.Store) (names []string, resultErr error) {
	root, err := os.OpenRoot(s.Work)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, root.Close()) }()
	info, err := root.Lstat("stories")
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, invalid("refused: stories must be an ordinary directory; move the stories entry out of the work root")
	}
	f, err := root.Open("stories")
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, f.Close()) }()
	entries, err := f.ReadDir(-1)
	if err != nil {
		return nil, err
	}
	var result []string
	for _, entry := range entries {
		if entry.IsDir() {
			result = append(result, entry.Name())
		}
	}
	return result, nil
}

func fold(value string) string {
	b := []byte(value)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

func resolve(s local.Store, events []event, id string) (string, error) {
	if err := ValidTicket(id); err != nil {
		return "", err
	}
	names, err := held(s, events)
	if err != nil {
		return "", err
	}
	for _, name := range names {
		if name == id {
			return name, nil
		}
	}
	var matches []string
	for _, name := range names {
		if fold(name) == fold(id) {
			matches = append(matches, name)
		}
	}
	if len(matches) > 1 {
		return "", invalid("refused: ambiguous ticket: " + strings.Join(matches, ", ") + "; repeat with one of them, spelled exactly")
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	return id, nil
}

// ResolveTicket applies the common ticket spelling and safety rule.
func ResolveTicket(s local.Store, id string) (string, error) {
	events, err := read(s)
	if err != nil {
		return "", err
	}
	return resolve(s, events, id)
}

func nextTicket(s local.Store, events []event) (string, error) {
	prefix := s.Prefix
	if prefix == "" {
		return "", invalid("refused: no ticket prefix; name a ticket with --story")
	}
	if len(prefix) > 16 {
		return "", invalid("refused: ticket prefix at most 16 bytes")
	}
	if err := ValidTicket(prefix); err != nil {
		return "", err
	}
	names, err := held(s, events)
	if err != nil {
		return "", err
	}
	max, taken := highestFitting(fold(prefix)+"-", names)
	for {
		max.Add(max, big.NewInt(1))
		next := prefix + "-" + max.String()
		if len(next) > 64 {
			return "", invalid("refused: ticket number exhausted; name a ticket with --story")
		}
		if !taken[fold(next)] {
			return next, nil
		}
	}
}

// highestFitting is the largest held number under head whose successor still fits 64 bytes, and the
// folded held names. A name past that edge cannot seed the next number (g2-F2): skipped, not a lockout.
func highestFitting(head string, names []string) (*big.Int, map[string]bool) {
	max, taken := new(big.Int), map[string]bool{}
	for _, name := range names {
		n := fold(name)
		taken[n] = true
		suffix := strings.TrimPrefix(n, head)
		if suffix == n || suffix == "" || suffix[0] < '0' || suffix[0] > '9' {
			continue
		}
		v, ok := new(big.Int).SetString(suffix, 10)
		if ok && v.Cmp(max) > 0 && len(head)+len(new(big.Int).Add(v, big.NewInt(1)).String()) <= 64 {
			max = v
		}
	}
	return max, taken
}
