// card: L-698CWD

package rows

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// Expected from: B section 3, the sentences on the types and the reader, and "refused with the known names" (B section 9); needs and
// prefix: the Lead's ruling on Q3 of t-11183JHC.
func TestReadSchema(t *testing.T) {
	const good = `{"schema":"record-schema/1","sections":{"aa":{"prefix":"A","needs":[["f"]],"fields":{"f":{"type":"ref:aa"},"g":{"type":"refs:*"}}},"bb":{"prefix":"B","needs":[["h"]],"fields":{"h":{"type":"text"}}}}}`
	root := t.TempDir()
	testpkg.Must(t, os.Mkdir(filepath.Join(root, "data"), 0700))
	for _, tc := range []struct{ old, with, want string }{
		{"", "", ""},
		{`[["f"]]`, `[["f"],["h"]]`, `aa: needs names no field "h"; known: f, g`},
		{`"ref:aa"`, `"words"`, `aa.f: unknown type "words"; known: count, `},
		{`"ref:aa"`, `"text:aa"`, `aa.f: unknown type "text:aa"`},
		{`"ref:aa"`, `"ref"`, `aa.f: unknown type "ref"`},
		{`"ref:aa"`, `"ref:zz"`, "aa.f: ref:zz names no section; known: aa, bb"},
		{`"ref:aa"`, `"ref:*"`, "aa.f: ref:* names no section"},
		{`"prefix":"B"`, `"prefix":"A"`, `bb: repeated prefix "A"`},
		{`"type":"refs:*"`, `"type":"text","writer":"tol"`, `aa.g: unknown writer "tol"`},
		{`"prefix":"B"`, `"prefix":"b"`, `bb: prefix "b" is not capital letters`},
		{`"prefix":"B"`, `"prefix":""`, `bb: prefix "" is not capital letters`},
		{`"needs":[["f"]],`, ``, "aa: needs lists at least one"},
		{`[["f"]]`, `[["f"],[]]`, "aa: needs lists at least one"},
		{`record-schema/1`, `record-schema/2`, "wrong schema"},
	} {
		testpkg.Must(t, os.WriteFile(filepath.Join(root, "data", "record-schema.yaml"), []byte(strings.Replace(good, tc.old, tc.with, 1)), 0600))
		_, err := ReadSchema(root)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.HasPrefix(err.Error(), "record-schema.yaml (") || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s -> %s: %v", tc.old, tc.with, err)
		}
	}
}

// Expected from: B section 11 N1 (the two Form rows) and section 3 (the form of a section, the steps of the findings, open and closed words).
func TestSchemaForm(t *testing.T) {
	s, err := ReadSchema("../..")
	testpkg.Must(t, err)
	check, test := strings.Split(s.Form("story_check"), "\n"), strings.Split(s.Form("story_test"), "\n")
	heads := slices.DeleteFunc(slices.Clone(check), func(l string) bool { return strings.HasPrefix(l, "- ") })
	has := func(lines []string, start string) bool {
		return slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, start) })
	}
	if !slices.Equal(heads, []string{"findings (FND): text, or about+looks, or about+not_looked"}) || !has(check, "- send_back: text -- what the tester") || has(check, "- answers:") {
		t.Error(check)
	}
	for _, line := range []string{
		"links (LNK): expected+test+assert, or expected+why",
		"- result: text, one of: passed, failed, not run, unknown -- `unknown` takes every other case, with `why`",
		"- ended: text, finished, timed out, cut, or your own word -- how it ended",
		"- answers: refs:findings -- the returned findings this row settles; `text` says what was done",
	} {
		if !slices.Contains(test, line) {
			t.Error("absent:", line)
		}
	}
	if has(test, "- sha256:") || has(test, "- bytes:") || has(test, "- send_back:") {
		t.Error(test)
	}
}
