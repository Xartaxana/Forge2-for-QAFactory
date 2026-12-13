// card: C4-6

package journal

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"factory/tools/local"
)

func validTicket(id string) error {
	if id == "" {
		return invalid("refused: name a number")
	}
	if !utf8.ValidString(id) {
		return invalid("refused: non-UTF-8 byte; name the number with - in its place")
	}
	if len(id) > 64 {
		return invalid("refused: number at most 64 bytes")
	}
	if id == "." || id == ".." {
		return invalid("refused: name the number with - in place of .")
	}
	for _, r := range id {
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
		return nil, invalid("refused: stories must be an ordinary directory")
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
	if err := validTicket(id); err != nil {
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
		return "", invalid("refused: ambiguous ticket: " + strings.Join(matches, ", "))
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
		prefix = "LOCAL"
	}
	if len(prefix) > 16 {
		return "", invalid("refused: ticket prefix at most 16 bytes")
	}
	if err := validTicket(prefix); err != nil {
		return "", err
	}
	names, err := held(s, events)
	if err != nil {
		return "", err
	}
	max := uint64(0)
	head := fold(prefix) + "-"
	for _, name := range names {
		n := fold(name)
		if !strings.HasPrefix(n, head) {
			continue
		}
		suffix := strings.TrimPrefix(n, head)
		if suffix == "" {
			continue
		}
		v, e := strconv.ParseUint(suffix, 10, 64)
		if e == nil && v > max {
			max = v
		}
	}
	if max == ^uint64(0) {
		return "", invalid("refused: ticket number exhausted")
	}
	return fmt.Sprintf("%s-%d", prefix, max+1), nil
}
