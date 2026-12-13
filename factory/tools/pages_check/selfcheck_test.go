// card: C2-1

package pagescheck

import (
	"strings"
	"testing"
)

// Expected from: C2-1 K4, regeneration leaves the self-check unchanged.
func TestRegenerateSelfCheck(t *testing.T) {
	common := Common{SelfCheckOpen: "Opening", SelfCheckClose: "Closing", HowCheckedHead: "New heading", CriticCriteria: []string{"Common criterion"}}
	page := `# Page

## Outcome

Outcome.

## Craft

Craft.

## How checked

Opening

- Handwritten question?

Closing

Old heading

- Old criterion

### Handwritten section

Keep this.

## Examples

Example.
`
	for _, eol := range []string{"\n", "\r\n"} {
		src := strings.ReplaceAll(page, "\n", eol)
		got, warnings, err := renderPage(src, common, []string{"Page criterion"})
		if err != nil || len(warnings) != 0 {
			t.Fatalf("render: %v, %v", warnings, err)
		}
		want := strings.Replace(src, "Old heading"+eol+eol+"- Old criterion", "New heading"+eol+eol+"- Common criterion"+eol+"- Page criterion", 1)
		if got != want {
			t.Fatalf("regeneration changed other bytes: got %q; want %q", got, want)
		}
		again, _, err := renderPage(got, common, []string{"Page criterion"})
		if err != nil || again != got {
			t.Fatalf("regeneration is not idempotent: %v", err)
		}
	}
	unknown := strings.Replace(page, "- Old criterion", "Handwritten prose", 1)
	if _, _, err := renderPage(unknown, common, nil); err == nil {
		t.Fatal("unexpected prose in generated block was accepted")
	}
}
