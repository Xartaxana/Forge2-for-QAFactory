// card: C3-6, C4-5, C4-6, C4-9

package local

import (
	"strings"
	"testing"
)

// Local records have one spelling per field. Rejected aliases cannot replace a decision.
func TestDecodeJSON(t *testing.T) {
	var record struct {
		Parts []struct {
			Name string `json:"name"`
		} `json:"parts"`
	}
	good := `{"parts":[{"name":"one"},{"name":"two"}]}`
	if err := DecodeJSON([]byte(good), &record); err != nil || len(record.Parts) != 2 || record.Parts[1].Name != "two" {
		t.Fatal(record, err)
	}
	for _, bad := range []string{"", "null", "[]", "{", "{\xff}", good + good, `{"parts":[],"parts":null}`, `{"parts":[{"Name":"x"}]}`, `{"bad":1}`, `{"parts":[{"name":"a","\u006eame":"b"}]}`, `{"parts":[`, `{"parts":[{"name":`, `{"parts":` + strings.Repeat("[", 70) + strings.Repeat("]", 70) + "}"} {
		if err := DecodeJSON([]byte(bad), &record); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
