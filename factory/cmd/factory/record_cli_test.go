// card: L-698CWD

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// edit puts text in place of mark in a table of the installed package.
func edit(t *testing.T, pkg, table, mark, text string) {
	t.Helper()
	path := filepath.Join(pkg, "data", table+".yaml")
	old := string(testpkg.Ok(os.ReadFile(path))(t))
	testpkg.Must(t, os.WriteFile(path, []byte(strings.Replace(old, mark, text, 1)), 0o600))
}

// Expected from: part B section 6, the table of calls and the lines under it; sections 8 and 9 (unknown names, a changed record).
func TestRecordVerb(t *testing.T) {
	pkg, _ := fixture(t)
	file := func(name, text string) string {
		path := testpkg.Ok(filepath.Abs(name))(t)
		testpkg.Must(t, os.WriteFile(path, []byte(text), 0o600))
		return path
	}
	onboarded(t)
	started := invoke(t, pkg, 0, "free", "start", "--request-file", file("request.txt", "check the cart"), "--flow", "story")
	id := regexp.MustCompile(`request (r-\S+) started`).FindStringSubmatch(started)[1]
	call := func(want int, out, verb string, args ...string) {
		t.Helper()
		got := invoke(t, pkg, want, append([]string{"record", verb, "--task", id}, args...)...)
		// a success is the whole print, a refusal holds its words
		if want == 0 && got != out || !strings.Contains(got, out) {
			t.Errorf("%s %v: %q, want %q", verb, args, got, out)
		}
	}
	good := file("good.json", `{"rows":[{"section":"sources","fields":{"what":"label Password:`+string(rune(0x202E))+`","where":"ZETA-1","read":"api"}},
		{"section":"requirements","fields":{"text":"a total","sources":"SRC-1"}},{"section":"sources","fields":{"what":"page","where":"P","read":"api"}}]}`)

	call(0, "", "load")
	call(1, "factory free next --task "+id, "add", "--file", good)
	invoke(t, pkg, 0, "free", "next", "--task", id)
	// the gate's own lines stand above the ask's
	if got := invoke(t, pkg, 0, "record", "load", "--task", id, "--open"); !strings.HasSuffix(got, "\nnothing is recorded in requirements; add rows, or one row with none and why (factory record add)\n") {
		t.Errorf("open: %q", got)
	}
	call(1, "row 2: colour", "add", "--file", file("bad.json", `{"rows":[{"section":"sources","none":"."},{"section":"sources","fields":{"colour":"red"}}]}`))
	call(1, "no rows in it", "revise", "--file", file("none.json", `{"rows":[]}`))
	call(1, "file is empty", "add", "--file", file("empty.json", ""))
	call(1, "must hold", "add", "--file", file("text.json", "rows"))
	call(0, "", "load")
	call(0, "SRC-1 REQ-1 SRC-2\n", "add", "--file", good)
	call(0, "requirements 1 (REQ-1..REQ-1)\nsources 2 (SRC-1..SRC-2)\n", "load")
	call(0, "SRC-3 replaces SRC-1; named by REQ-1\n", "revise", "--file", file("change.json", `{"rows":[{"id":"SRC-1","fields":{"read":"page"}}]}`))
	call(0, "ended SRC-3; still named by REQ-1\n", "stale", "--id", "SRC-3", "--reason", "not needed")
	call(0, `{"id":"REQ-1","sources":["SRC-1"],"text":"a total"}`+"\n"+`{"id":"SRC-2","read":"api","what":"page","where":"P"}`+"\n", "load", "--section", "requirements,sources,cases")
	call(0, "requirements 1 (REQ-1..REQ-1)\nsources 1 (SRC-1..SRC-3)\n", "load") // the last number given, an ended row's too
	old := `{"id":"SRC-1","read":"api","replaced_by":"SRC-3","what":"label Password:","where":"ZETA-1"}` + "\n"
	now := `{"id":"SRC-3","read":"page","row_ended":"not needed","what":"label Password:","where":"ZETA-1"}` + "\n"
	call(0, old+now, "load", "--id", "SRC-1") // the control character is gone, the words beside "Password:" stand
	edit(t, pkg, "secret-patterns", `"rows": [`, `"rows": [{"id":"zeta","kind":"token_regex","pattern":"ZETA[^ ]+","what":"newer than the row"},`)
	call(0, strings.Replace(now, "ZETA-1", "<secret>", 1), "load", "--id", "SRC-3") // the value alone, never the JSON beside it
	call(0, "FND-1\n", "add", "--file", file("found.json", `{"rows":[{"section":"findings","fields":{"text":"seen"}}]}`))
	call(0, `{"checker":0,"id":"FND-1","step":"story_sources","text":"seen"}`+"\n", "load", "--section", "findings")
	hidden := file("hidden.json", `{"rows":[{"section":"findings","fields":{"text":"seen`+string(rune(0x200E))+`OMEGA-1"}},{"section":"requirements","fields":{"text":"seen`+string(rune(0x200E))+`OMEGA-1","sources":"SRC-2"}}]}`)
	call(0, "FND-2 REQ-2\n", "add", "--file", hidden)
	edit(t, pkg, "secret-patterns", `"rows": [`, `"rows": [{"id":"omega","kind":"token_regex","pattern":"\\bOMEGA[^ ]+","what":"a word's edge that a dropped character made"},`)
	call(0, `{"checker":0,"id":"FND-2","step":"story_sources","text":"seen<secret>"}`+"\n", "load", "--id", "FND-2")
	call(0, "", "load", "--trace")
	call(0, "2 requirements: 0 hold (0 of them on an assumption), 0 broken, 0 blocked, 0 not proven, 2 not checked; 0 are assumptions\n- a total | - | not checked, 0 of 0 expected results hold\n- seen<secret> | from: P | not checked, 0 of 0 expected results hold\n", "load", "--chain")
	value := "Zq7" + "pLw93Xtr" // on the line after its word, whose colon a dropped character follows
	if got := masked(testpkg.Ok(openStore(pkg))(t), "X-Api-Key:"+string(rune(0x200E))+"\n"+value); strings.Contains(got, value) {
		t.Errorf("the value under its word is printed: %q", got)
	}
	call(1, `section "nosuch" is unknown; known: added_pages, `, "load", "--section", "nosuch")
	call(1, "SRC-9: no such row", "load", "--id", "SRC-2,SRC-9")
	call(2, "name one selection; use factory record add", "load", "--trace", "--open")
	call(2, "a required flag is missing: --reason", "stale", "--id", "SRC-2")
	invoke(t, pkg, 0, "stop")
	call(1, "factory stop --lift", "add", "--file", good)
	call(0, "", "load", "--section", "cases")
	stored := filepath.Join(filepath.Dir(pkg), "free", id, "record.yaml")
	testpkg.Must(t, os.WriteFile(stored, append(testpkg.Ok(os.ReadFile(stored))(t), ' '), 0o600))
	call(1, "restore it", "load", "--chain")
	call(1, "restore it", "load")
}
