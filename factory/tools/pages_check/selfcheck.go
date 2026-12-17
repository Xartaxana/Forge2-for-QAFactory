// card: C2-1

package pagescheck

import (
	"fmt"
	"regexp"
	"strings"
)

// Common holds the text shared by the craft index's consumers.
type Common struct {
	HowCheckedHead    string      `json:"how_checked_head"`
	SelfCheckOpen     string      `json:"self_check_open"`
	SelfCheckClose    string      `json:"self_check_close"`
	CriticCriteria    []string    `json:"critic_criteria"`
	ReadWhenHead      string      `json:"read_when_head"`
	CriticReadWhen    string      `json:"critic_read_when"`
	Rule              string      `json:"rule"`
	ManifestoGoal     string      `json:"manifesto_goal"`
	PathLine          string      `json:"path_line"`
	PathCollectSuffix string      `json:"path_collect_suffix"`
	EntryLine         string      `json:"entry_line"`
	CommandName       string      `json:"command_name"`
	CommandAbout      string      `json:"command_about"`
	CommandText       []string    `json:"command_text"`
	CommandDefault    CommandForm `json:"command_default"`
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
var internalReference = regexp.MustCompile(`(?i)\b(?:(?:refs|slices|amend):[AD][0-9]+|(?:W|D|L|FR|AR|FH)-[0-9]+[A-Z]*|C[0-9]+-[0-9]+|(?:AGENTS|CLAUDE|COORDINATOR|BOOT|PRINCIPLES)\.md)\b|(?i)\bforge/|\b(?-i:X[1-7]|G[1-6]\.(?:[0-9]+|C|P)|D[1-4]|W1|OB\.1)\b|\b[A-Z][A-Z0-9._-]* \((?:exit|after the critic reads); [^\r\n]+\): [^\r\n]+ -- doors:`)

// renderPage validates the handwritten self-check and replaces only the generated block.
func renderPage(src string, common Common, criteria []string) (string, []string, error) {
	if err := validateRenderInput(src, common, criteria); err != nil {
		return "", nil, err
	}
	start, end, warnings, err := renderSection(src)
	if err != nil {
		return "", warnings, err
	}
	body := src[start:end]
	block, err := selfCheckEnd(body, common)
	if err != nil {
		return "", warnings, err
	}
	block, eol, err := generatedBlock(body, block)
	if err != nil {
		return "", warnings, err
	}
	return src[:start+block] + renderCriteria(common, criteria, eol) + src[end:], warnings, nil
}

func validateRenderInput(src string, common Common, criteria []string) error {
	if len(common.CriticCriteria) == 0 {
		return fmt.Errorf("missing common critic criteria")
	}
	if internalReference.MatchString(src) {
		return fmt.Errorf("page contains an internal reference")
	}
	for _, line := range append(append([]string{common.HowCheckedHead, common.SelfCheckOpen, common.SelfCheckClose}, common.CriticCriteria...), criteria...) {
		if strings.TrimSpace(line) == "" || strings.ContainsAny(line, "\r\n") || internalReference.MatchString(line) {
			return fmt.Errorf("invalid criterion or heading: %q", line)
		}
	}
	return nil
}

func renderSection(src string) (int, int, []string, error) {
	sections := make(map[string][][2]int)
	for _, pos := range pageHeading.FindAllStringIndex(src, -1) {
		name := headingName(src, pos)
		sections[name] = append(sections[name], [2]int{pos[0], pos[1]})
	}
	var warnings []string
	for _, name := range []string{"Outcome", "Craft", "Examples"} {
		if len(sections[name]) == 0 {
			warnings = append(warnings, "missing section: "+name)
		}
	}
	if len(sections["How checked"]) != 1 {
		return 0, 0, warnings, fmt.Errorf("missing or duplicate How checked section")
	}
	return sections["How checked"][0][1], sectionEnd(src, sections["How checked"][0][1]), warnings, nil
}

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

func selfCheckEnd(body string, common Common) (int, error) {
	lines := strings.SplitAfter(body, "\n")
	open, close, offset := -1, -1, 0
	for _, line := range lines {
		text := strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if text == common.SelfCheckOpen {
			if open >= 0 {
				return 0, fmt.Errorf("duplicate self-check opening")
			}
			open = offset
		}
		if text == common.SelfCheckClose {
			if close >= 0 {
				return 0, fmt.Errorf("duplicate self-check closing")
			}
			close = offset
		}
		offset += len(line)
	}
	if open < 0 || close <= open {
		return 0, fmt.Errorf("missing or out-of-order self-check lines")
	}
	between := body[open+len(common.SelfCheckOpen) : close]
	if !regexp.MustCompile(`(?m)^[-*] +[^ \r\n]`).MatchString(between) {
		return 0, fmt.Errorf("self-check has no bullet")
	}
	return close + len(common.SelfCheckClose), nil
}

func generatedBlock(body string, block int) (int, string, error) {
	eol := "\n"
	if strings.HasPrefix(body[block:], "\r\n") {
		eol = "\r\n"
	}
	for block < len(body) && (body[block] == '\n' || body[block] == '\r') {
		block++
	}
	rest := body[block:]
	lines := strings.Split(strings.ReplaceAll(rest, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return 0, "", fmt.Errorf("missing generated block after self-check")
	}
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "- ") {
			return 0, "", fmt.Errorf("unexpected text in generated block after self-check")
		}
	}
	return block, eol, nil
}

func renderCriteria(common Common, criteria []string, eol string) string {
	var generated strings.Builder
	generated.WriteString(common.HowCheckedHead + eol + eol)
	for _, criterion := range append(append([]string{}, common.CriticCriteria...), criteria...) {
		generated.WriteString("- " + criterion + eol)
	}
	generated.WriteString(eol)
	return generated.String()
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
