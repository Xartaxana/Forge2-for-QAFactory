// card: C4-11

package secretrows

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type word struct {
	raw, decoded span
	changed      bool
}

func appendEncoded(hits []span, offset int, line string, rules []rule, limits decodeLimits) []span {
	if !strings.ContainsAny(line, `%\`) {
		return hits
	}
	previous := line
	for round := 1; round <= max(limits.Percent, limits.Escapes); round++ {
		step := decodeLimits{Percent: min(round, limits.Percent), Escapes: min(round, limits.Escapes)}
		text, words := decodedLine(line, step)
		if text == previous {
			break
		}
		hits = appendWordHits(hits, offset, matches(text, rules), words)
		previous = text
	}
	return hits
}

func appendWordHits(hits []span, offset int, decoded []span, words []word) []span {
	for _, hit := range decoded {
		first := sort.Search(len(words), func(i int) bool { return words[i].decoded.end > hit.start })
		after := sort.Search(len(words), func(i int) bool { return words[i].decoded.start >= hit.end })
		if overlapsEncoding(words[first:after]) {
			hits = append(hits, span{offset + words[first].raw.start, offset + words[after-1].raw.end})
		}
	}
	return hits
}

func overlapsEncoding(words []word) bool {
	for _, w := range words {
		if w.changed {
			return true
		}
	}
	return false
}

func decodedLine(line string, limits decodeLimits) (string, []word) {
	var out strings.Builder
	var words []word
	offset := 0
	for raw := range strings.FieldsFuncSeq(line, unicode.IsSpace) {
		start := offset + strings.Index(line[offset:], raw)
		end := start + len(raw)
		out.WriteString(line[offset:start])
		decoded := decodeWord(raw, limits)
		words = append(words, word{span{start, end}, span{out.Len(), out.Len() + len(decoded)}, decoded != raw})
		out.WriteString(decoded)
		offset = end
	}
	out.WriteString(line[offset:])
	return out.String(), words
}

func decodeWord(text string, limits decodeLimits) string {
	for i := 0; i < max(limits.Percent, limits.Escapes); i++ {
		before := text
		if i < limits.Percent {
			text = decode(text, '%', percentEscape)
		}
		if i < limits.Escapes {
			text = decode(text, '\\', jsonEscape)
		}
		if text == before {
			break
		}
	}
	return text
}

// Copy invalid and incomplete escapes literally while decoding adjacent valid ones.
func decode(text string, delimiter byte, next func(string) (string, int)) string {
	if strings.IndexByte(text, delimiter) < 0 {
		return text
	}
	var out strings.Builder
	for start := strings.IndexByte(text, delimiter); start >= 0; start = strings.IndexByte(text, delimiter) {
		out.WriteString(text[:start])
		value, consumed := next(text[start:])
		out.WriteString(value)
		text = text[start+consumed:]
	}
	out.WriteString(text)
	return out.String()
}

// %NAME% is a variable reference (F7), not an escape: a percent sign, a name of three or more word
// characters starting with a letter or underscore, then a percent sign. A reference wins over an escape.
// An ASCII escape (%00-%7F) never matches: its first character is a digit (0-7) and a name must start
// with a letter or underscore (TestRedact, first digit 7). A non-ASCII escape (%80-%FF) followed by a word character and a later percent sign reads as a
// reference and stays encoded (%A9s%40): the gap is known and pinned in TestRedact (t-10295PGG F4, e1).
var percentRef = regexp.MustCompile(`^%[A-Za-z_][A-Za-z0-9_]{2,}%`)

func percentEscape(text string) (string, int) {
	if ref := percentRef.FindString(text); ref != "" {
		return ref, len(ref)
	}
	if len(text) >= 3 {
		value, err := strconv.ParseUint(text[1:3], 16, 8)
		if err == nil {
			return string([]byte{byte(value)}), 3
		}
	}
	return text[:1], 1
}

func jsonEscape(text string) (string, int) {
	if len(text) < 2 {
		return text[:1], 1
	}
	size := 2
	if text[1] == 'u' {
		size = 6
		if len(text) >= 12 && strings.HasPrefix(text[6:], `\u`) {
			first, err := strconv.ParseUint(text[2:6], 16, 16)
			if err == nil && first >= 0xd800 && first <= 0xdbff {
				size = 12
			}
		}
	}
	if len(text) >= size {
		var value string
		if err := json.Unmarshal([]byte(`"`+text[:size]+`"`), &value); err == nil {
			return value, size
		}
	}
	return text[:1], 1
}
