// card: C2-1

package pagescheck

import (
	"regexp"
	"strings"
)

// Common holds the text shared by the craft index's consumers.
type Common struct {
	HowCheckedHead string      `json:"how_checked_head"`
	SelfCheckOpen  string      `json:"self_check_open"`
	SelfCheckClose string      `json:"self_check_close"`
	CriticCriteria []string    `json:"critic_criteria"`
	EntryLine      string      `json:"entry_line"`
	CommandName    string      `json:"command_name"`
	CommandAbout   string      `json:"command_about"`
	CommandText    []string    `json:"command_text"`
	CommandDefault CommandForm `json:"command_default"`
	MoreCommands   []Command   `json:"more_commands,omitempty"`
}

// Command is one command of the package: its name, its file's text and the entry line that points at it. Request
// says the call carries the person's request; absent, it does not.
type Command struct {
	Name    string   `json:"name"`
	About   string   `json:"about"`
	Entry   string   `json:"entry"`
	Text    []string `json:"text"`
	Request bool     `json:"request,omitempty"`
}

// Command is the one reader of "which command": "" or CommandName gives the first, built from its own keys; any
// other name is its row of more_commands.
func (c Common) Command(name string) (Command, bool) {
	if name == "" || name == c.CommandName {
		return Command{Name: c.CommandName, About: c.CommandAbout, Entry: c.EntryLine, Text: c.CommandText, Request: true}, true
	}
	for _, command := range c.MoreCommands {
		if command.Name == name {
			return command, true
		}
	}
	return Command{}, false
}

// CommandNames lists every command of the package, the first one first.
func (c Common) CommandNames() []string {
	names := []string{c.CommandName}
	for _, command := range c.MoreCommands {
		names = append(names, command.Name)
	}
	return names
}

// CommandForm is how a host shows the factory's command: the file's place, its head lines, the call the person
// types. A host row and `command_default` share it, so one shape has one reader (entry command spec N1, N2).
type CommandForm struct {
	Place  string   `json:"place"`
	Head   []string `json:"head"`
	Call   string   `json:"call"`
	Status string   `json:"status,omitempty"`
}

var pageHeading = regexp.MustCompile(`(?m)^## [^\r\n]+\r?$`)
var nextHeading = regexp.MustCompile(`(?m)^#{1,6} [^\r\n]+\r?$`)

// headingName is the title of the `## ` heading found at pos (a pageHeading match).
func headingName(src string, pos []int) string {
	return strings.TrimSpace(strings.TrimPrefix(src[pos[0]:pos[1]], "## "))
}

func sectionEnd(src string, start int) int {
	pos := nextHeading.FindStringIndex(src[start:])
	if pos == nil {
		return len(src)
	}
	return start + pos[0]
}

// OutcomeParagraph is the first paragraph of a page's `## Outcome` section on
// one line ("" when the page has none): the craft index shows what a page gives
// (NB; the mock's index.md took the whole section, the plan wants the first paragraph).
func OutcomeParagraph(src string) string {
	for _, pos := range pageHeading.FindAllStringIndex(src, -1) {
		if headingName(src, pos) != "Outcome" {
			continue
		}
		body := strings.TrimSpace(src[pos[1]:sectionEnd(src, pos[1])])
		first, _, _ := strings.Cut(strings.ReplaceAll(body, "\r\n", "\n"), "\n\n")
		return strings.Join(strings.Fields(first), " ")
	}
	return ""
}
