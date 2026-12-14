// card: C4-8
package caseids

import (
	"regexp"
	"slices"
	"strings"
)

// Preserve all source bytes including indentation and line endings. There
// is no deletion or move operation. A new line is only an indented marker,
// and must use a line ending present in the supplied before text.
func additions(form *regexp.Regexp, before, after string) ([]string, int) {
	old := slices.Collect(strings.Lines(before))
	endings := map[string]bool{}
	for _, line := range old {
		if end := ending(line); end != "" {
			endings[end] = true
		}
	}
	var ids []string
	lines := slices.Collect(strings.Lines(after))
	pos, extra := 0, len(lines)-len(old)
	for i, line := range lines {
		if pos < len(old) && line == old[pos] {
			pos++
			continue
		}
		matches := form.FindAllStringSubmatchIndex(line, -1)
		if extra > 0 && inserted(line, matches, endings) {
			ids = append(ids, line[matches[0][2]:matches[0][3]])
			extra--
			continue
		}
		if pos == len(old) {
			return nil, i + 1
		}
		more := paired(form, matches, old[pos], line)
		if len(more) == 0 {
			return nil, i + 1
		}
		ids = append(ids, more...)
		pos++
	}
	if pos != len(old) {
		return nil, len(lines) + 1
	}
	return ids, 0
}

func ending(line string) string {
	if strings.HasSuffix(line, "\r\n") {
		return "\r\n"
	}
	if strings.HasSuffix(line, "\n") {
		return "\n"
	}
	return ""
}

func inserted(line string, matches [][]int, endings map[string]bool) bool {
	end := ending(line)
	return len(matches) == 1 && endings[end] && matches[0][1] == len(line)-len(end) && strings.Trim(line[:matches[0][0]], " \t") == ""
}

// Count old occurrences first: moving a preexisting annotation or changing
// an index cannot be excused as insertion of the same or another ID.
func paired(form *regexp.Regexp, matches [][]int, old, line string) []string {
	kept := map[string]int{}
	for _, m := range form.FindAllStringSubmatchIndex(old, -1) {
		kept[old[m[2]:m[3]]]++
	}
	var added [][]int
	var ids []string
	for _, m := range matches {
		id := line[m[2]:m[3]]
		if kept[id] > 0 {
			kept[id]--
			continue
		}
		added = append(added, m)
		ids = append(ids, id)
	}
	for _, side := range []int{0, -1, 1, 2} {
		if without(line, added, side) == old {
			return ids
		}
	}
	return nil
}

// One adjacent space or tab may have accompanied each annotation. Try
// conservative byte reconstructions, never normalize the enclosing line.
func without(line string, added [][]int, side int) string {
	var b strings.Builder
	start := 0
	for _, m := range added {
		left, right := m[0], m[1]
		if (side == -1 || side == 2) && left > start && space(line[left-1]) {
			left--
		} else if side > 0 && right < len(line) && space(line[right]) {
			right++
		}
		if left < start {
			return ""
		}
		b.WriteString(line[start:left])
		start = right
	}
	b.WriteString(line[start:])
	return b.String()
}

func space(b byte) bool { return b == ' ' || b == '\t' }
