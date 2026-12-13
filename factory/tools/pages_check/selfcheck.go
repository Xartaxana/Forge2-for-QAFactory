// card: C2-1

package pagescheck

import (
	"fmt"
	"regexp"
	"strings"
)

// Common holds the text shared by the craft index's consumers.
type Common struct {
	HowCheckedHead    string   `json:"how_checked_head"`
	SelfCheckOpen     string   `json:"self_check_open"`
	SelfCheckClose    string   `json:"self_check_close"`
	CriticCriteria    []string `json:"critic_criteria"`
	ReadWhenHead      string   `json:"read_when_head"`
	CriticReadWhen    string   `json:"critic_read_when"`
	Rule              string   `json:"rule"`
	ManifestoGoal     string   `json:"manifesto_goal"`
	PathLine          string   `json:"path_line"`
	PilotPathSuffix   string   `json:"pilot_path_suffix"`
	PathCollectSuffix string   `json:"path_collect_suffix"`
	EntryLine         string   `json:"entry_line"`
}

var pageHeading = regexp.MustCompile(`(?m)^## [^\r\n]+\r?$`)
var nextHeading = regexp.MustCompile(`(?m)^#{1,6} [^\r\n]+\r?$`)
var internalReference = regexp.MustCompile(`(?i)\b(?:(?:refs|slices|amend):[AD][0-9]+|(?:W|D|L|FR|AR|FH)-[0-9]+[A-Z]*|C[0-9]+-[0-9]+|(?:AGENTS|CLAUDE|COORDINATOR|BOOT|PRINCIPLES)\.md)\b|(?i)\bforge/`)

// renderPage validates the handwritten self-check and replaces only the generated block.
func renderPage(src string, common Common, criteria []string) (string, []string, error) {
	if common.SelfCheckOpen == "" || common.SelfCheckClose == "" || common.HowCheckedHead == "" {
		return "", nil, fmt.Errorf("missing common self-check or generated heading")
	}
	if internalReference.MatchString(src) {
		return "", nil, fmt.Errorf("page contains an internal reference")
	}
	for _, line := range append(append([]string{common.HowCheckedHead, common.SelfCheckOpen, common.SelfCheckClose}, common.CriticCriteria...), criteria...) {
		if line == "" || strings.ContainsAny(line, "\r\n") || internalReference.MatchString(line) {
			return "", nil, fmt.Errorf("invalid criterion or heading: %q", line)
		}
	}
	sections := make(map[string][][2]int)
	for _, pos := range pageHeading.FindAllStringIndex(src, -1) {
		name := strings.TrimSpace(strings.TrimPrefix(src[pos[0]:pos[1]], "## "))
		sections[name] = append(sections[name], [2]int{pos[0], pos[1]})
	}
	var warnings []string
	for _, name := range []string{"Outcome", "Craft", "Examples"} {
		if len(sections[name]) == 0 {
			warnings = append(warnings, "missing section: "+name)
		}
	}
	if len(sections["How checked"]) != 1 {
		return "", warnings, fmt.Errorf("missing or duplicate How checked section")
	}
	start := sections["How checked"][0][1]
	end := len(src)
	for _, pos := range nextHeading.FindAllStringIndex(src[start:], -1) {
		end = start + pos[0]
		break
	}
	body := src[start:end]
	lines := strings.SplitAfter(body, "\n")
	open, close, offset := -1, -1, 0
	for _, line := range lines {
		text := strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if text == common.SelfCheckOpen {
			if open >= 0 {
				return "", warnings, fmt.Errorf("duplicate self-check opening")
			}
			open = offset
		}
		if text == common.SelfCheckClose {
			if close >= 0 {
				return "", warnings, fmt.Errorf("duplicate self-check closing")
			}
			close = offset
		}
		offset += len(line)
	}
	if open < 0 || close <= open {
		return "", warnings, fmt.Errorf("missing or out-of-order self-check lines")
	}
	between := body[open+len(common.SelfCheckOpen) : close]
	if !regexp.MustCompile(`(?m)^[-*] +[^ \r\n]`).MatchString(between) {
		return "", warnings, fmt.Errorf("self-check has no bullet")
	}
	block := close + len(common.SelfCheckClose)
	eol := "\n"
	if strings.HasPrefix(body[block:], "\r\n") {
		eol = "\r\n"
	}
	for block < len(body) && (body[block] == '\n' || body[block] == '\r') {
		block++
	}
	rest := body[block:]
	lines = strings.Split(strings.ReplaceAll(rest, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return "", warnings, fmt.Errorf("missing generated block after self-check")
	}
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "- ") {
			return "", warnings, fmt.Errorf("unexpected text in generated block after self-check")
		}
	}
	var generated strings.Builder
	generated.WriteString(common.HowCheckedHead + eol + eol)
	for _, criterion := range append(append([]string{}, common.CriticCriteria...), criteria...) {
		generated.WriteString("- " + criterion + eol)
	}
	generated.WriteString(eol)
	return src[:start+block] + generated.String() + src[end:], warnings, nil
}
