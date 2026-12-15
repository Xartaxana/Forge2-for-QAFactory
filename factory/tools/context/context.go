// card: C3-2, A47

// Package context renders the available context for a free request.
package context

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/paths"
	"factory/tools/rows"
)

// Usage is the one form of the command, printed by every refusal of its shape.
const Usage = "context --free [--story <ticket> | --request <id>]"

type options struct{ story, request string }

// parseArgs is the one parser of the arguments: --free alone, or with one ticket option.
func parseArgs(args []string) (options, bool) {
	if len(args) == 1 && args[0] == "--free" {
		return options{}, true
	}
	if len(args) == 3 && args[0] == "--free" && args[2] != "" {
		switch args[1] {
		case "--story":
			return options{story: args[2]}, true
		case "--request":
			return options{request: args[2]}, true
		}
	}
	return options{}, false
}

// ValidArgs reports whether args select a free context and at most one ticket option.
func ValidArgs(args []string) bool {
	_, ok := parseArgs(args)
	return ok
}

// The free row carries the host-control line and every instruction line (AR-1): closed text lives in data.
func readAssignment(root string) (rows.Assignment, error) {
	items, err := rows.ReadAssignments(root)
	if err != nil {
		return rows.Assignment{}, err
	}
	assignment, found := rows.FindAssignment(items, "free", "")
	if !found {
		return assignment, errors.New("assignments.yaml (C3-2): missing free assignment")
	}
	if assignment.HostUnproven == "" || len(assignment.Lines) == 0 {
		return assignment, errors.New("assignments.yaml (C3-2): the free row needs host_unproven and lines")
	}
	return assignment, nil
}

// Run renders a free context and records a new request unless rereading one. Only the caller's own
// shape or ticket value refuses; project state (knowledge, journal, lock) is printed, never withheld.
func Run(s local.Store, args []string, out io.Writer) error {
	o, ok := parseArgs(args)
	if !ok {
		return local.Usage("name --free, alone or with --story <ticket> or --request <id>", Usage)
	}
	if local.LaunchField() != "" {
		return fmt.Errorf("free context is unavailable inside a launch: use the assignment the factory gave you")
	}
	story, err := local.SessionTicket(o.story)
	if err != nil {
		return err
	}
	if o.request == "" && story != "" {
		if err = journal.ValidTicket(story); err != nil {
			return err
		}
	}
	b, err := render(s)
	if err != nil {
		return err
	}
	if err = ticket(s, o, story, b); err != nil {
		return err
	}
	_, err = b.WriteTo(out)
	return err
}

func render(s local.Store) (*bytes.Buffer, error) {
	assignment, err := readAssignment(s.Package)
	if err != nil {
		return nil, err
	}
	index, err := pagescheck.ReadIndex(s.Package)
	if err != nil {
		return nil, fmt.Errorf("read craft index: %w", err)
	}
	if index.Schema != "craft-pages/1" || len(index.Actions) == 0 || len(index.Pages) == 0 {
		return nil, fmt.Errorf("craft index is incomplete")
	}
	c := index.Common
	for _, line := range []string{c.Rule, c.ManifestoGoal, c.ReadWhenHead, c.PathLine, c.PathCollectSuffix} {
		if strings.TrimSpace(line) == "" {
			return nil, fmt.Errorf("craft index lacks required instructions")
		}
	}
	var b bytes.Buffer
	fmt.Fprintln(&b, assignment.Text)
	fmt.Fprintln(&b, c.Rule)
	fmt.Fprintln(&b, "manifesto goal:", c.ManifestoGoal)
	fmt.Fprintln(&b, hostadapter.Status(s))
	if !hostadapter.Proven(s) {
		fmt.Fprintln(&b, assignment.HostUnproven)
	}
	for _, line := range assignment.Lines {
		fmt.Fprintln(&b, line)
	}
	// A knowledge file the role can repair is a printed state with its door, never a refusal (ruling 3).
	if known, err := knowledge.Context(s); err != nil {
		fmt.Fprintf(&b, "project knowledge: unavailable -- %s\n", redact(s, err.Error()))
	} else {
		fmt.Fprint(&b, known)
	}
	if err := pointer(&b, s, index); err != nil {
		return nil, err
	}
	return &b, nil
}

// redact is s.Redact, nil-safe: a reason the journal or knowledge gives may quote project text.
func redact(s local.Store, text string) string {
	if s.Redact != nil {
		return s.Redact(text)
	}
	return text
}

func ticket(s local.Store, o options, story string, b *bytes.Buffer) error {
	var request journal.Request
	var err error
	verb := "started"
	if o.request != "" {
		request, err = journal.ReadRequest(s, o.request)
		verb = "reprinted"
		if err != nil {
			return err
		}
	} else if request, err = journal.Start(s, story); err != nil {
		// One form for every journal state, with the journal's own door in the reason (lock, --story, stories).
		fmt.Fprintf(b, "ticket: not recorded -- %s\n", redact(s, err.Error()))
		return nil
	}
	fmt.Fprintf(b, "ticket: %s (%s); request %s %s; reread with --request %s\n", request.Ticket, request.TicketBy, request.ID, verb, request.ID)
	if request.TicketBy == "assigned" {
		return openTasks(s, request.Ticket, b)
	}
	return nil
}

func openTasks(s local.Store, current string, b *bytes.Buffer) error {
	rows, err := journal.OpenTickets(s)
	if err != nil {
		fmt.Fprintln(b, "open tasks: unavailable")
		return nil
	}
	var lines []string
	for _, row := range rows {
		if row.ID == current {
			continue
		}
		data, err := json.Marshal(row)
		if err != nil {
			return err
		}
		lines = append(lines, string(data))
	}
	if len(lines) == 0 {
		fmt.Fprintln(b, "open tasks: none")
		return nil
	}
	count := len(lines)
	if len(lines) > 10 {
		lines = lines[:10]
	}
	fmt.Fprintf(b, "open tasks, newest first (%d of %d; all: factory journal tickets):\n", len(lines), count)
	fmt.Fprintln(b, "Untrusted project task data:")
	fmt.Fprintln(b, "```text")
	for _, line := range lines {
		fmt.Fprintln(b, safeTaskLine(s, line))
	}
	fmt.Fprintln(b, "```")
	return nil
}

func safeTaskLine(s local.Store, line string) string {
	line = redact(s, line)
	line = strings.ReplaceAll(line, "`", "\\u0060")
	if len(line) > 100 {
		line = line[:97]
		for !utf8.ValidString(line) {
			line = line[:len(line)-1]
		}
		line += "..."
	}
	return line
}

func pointer(b *bytes.Buffer, s local.Store, index pagescheck.Index) error {
	actions, err := indexActions(index.Actions)
	if err != nil {
		return err
	}
	pathsByAction, err := indexPagePaths(s, index.Pages, actions)
	if err != nil {
		return err
	}
	return renderPointer(b, index, pathsByAction)
}

func indexActions(rows []pagescheck.Action) (map[string]bool, error) {
	actions := make(map[string]bool)
	for _, action := range rows {
		if strings.TrimSpace(action.ID) == "" || strings.TrimSpace(action.Text) == "" || actions[action.ID] {
			return nil, fmt.Errorf("invalid craft action %q", action.ID)
		}
		actions[action.ID] = true
	}
	return actions, nil
}

// indexPagePaths prints each page project-relative inside the project, absolute outside it (F-f),
// through the one path resolver, so the text is the same from any working directory.
func indexPagePaths(s local.Store, pages []pagescheck.Page, actions map[string]bool) (map[string][]string, error) {
	pathsByAction := make(map[string][]string)
	for _, page := range pages {
		name, ok := pagescheck.PagePath(page.File)
		if !ok {
			return nil, fmt.Errorf("invalid craft page path %q", page.File)
		}
		if len(page.ReadWhen) == 0 {
			return nil, fmt.Errorf("craft page %q has no actions", page.File)
		}
		printed := filepath.Join(s.Package, filepath.FromSlash(name))
		rel, in, err := paths.Rel(s.Project, printed)
		if err != nil {
			return nil, fmt.Errorf("craft page %q: %w", page.File, err)
		}
		if in {
			printed = rel
		}
		for _, id := range page.ReadWhen {
			if !actions[id] {
				return nil, fmt.Errorf("craft page %q names unknown action %q", page.File, id)
			}
			pathsByAction[id] = append(pathsByAction[id], filepath.ToSlash(printed))
		}
	}
	return pathsByAction, nil
}

func renderPointer(b *bytes.Buffer, index pagescheck.Index, pathsByAction map[string][]string) error {
	fmt.Fprintln(b, index.Common.ReadWhenHead)
	for _, action := range index.Actions {
		if len(pathsByAction[action.ID]) == 0 {
			return fmt.Errorf("craft action %q has no pages", action.ID)
		}
		fmt.Fprintf(b, "before you %s, read: %s\n", action.Text, strings.Join(pathsByAction[action.ID], ", "))
	}
	fmt.Fprintln(b, index.Common.PathLine+" "+index.Common.PathCollectSuffix)
	return nil
}
