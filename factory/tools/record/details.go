// card: C3-2, C4-1, A27, L-467LOQ (node NE)

package record

import (
	"strings"
	"unicode"

	"factory/tools/local"
)

type goal struct {
	Status string `json:"status"`
	ID     string `json:"id,omitempty"`
	Text   string `json:"text,omitempty"`
}

// Large or non-printable values stay available by reference, never cut
// mid-sentence. The preview limit does not constrain the story itself.
func briefText(s local.Store, text string) string {
	text = s.Redact(text)
	if len(text) > 256 || strings.IndexFunc(text, func(r rune) bool { return r == '`' || !unicode.IsPrint(r) }) >= 0 {
		return ""
	}
	return text
}

// TicketDetails reads the validated goal without treating local progress as
// an exit verdict. The ticket list uses the same safe preview as a stage.
// It moved here from the `context` package when that command went (NE): the journal's ticket list is its reader.
func TicketDetails(s local.Store, id string) (goal string, err error) {
	d, err := Load(s, id)
	if err != nil {
		return "", err
	}
	return liveGoal(s, d).Text, nil
}

// K15: the goal anchors even a stage that does not read understanding.
// With competing live goals there is no basis to pick the most recent.
func liveGoal(s local.Store, d Story) goal {
	g := goal{Status: "unknown"}
	for _, row := range d.Live("understanding") {
		if text := row.Text("goal"); text != "" {
			if g.ID != "" {
				return goal{Status: "unknown"}
			}
			g = goal{Status: "recorded", ID: row.ID, Text: briefText(s, text)}
		}
	}
	return g
}
