# Re-review: `collect pack`, fix round (t-11127ALQ)

Reviewed: `git diff cfc0792f..b676fb0d` only. Every verdict proposes; acceptance is the Lead's.

## Verdict lines

- t-11127ALQ: blocker -- F1 to F5 are fixed as prescribed, but the edge "stores no half of a project path" still fails for one kind of folder name: one with white space other than single plain spaces (F6). A 5-line fix and its test row are at the end. `failure_class: spec` (3.3, Path form, does not name white space; the first review missed it too)

| fix | state |
|---|---|
| F1 | fixed: `collect.go::word`, for every folder name but F6's; row in `TestPackHidesPeopleAndPlaces` |
| F2 | fixed: `changes.go::Tracked`, `slices.Compact` |
| F3 | fixed: three rows in `TestPackLeavesOut`, one condition in `TestPack`; both surviving mutants are now killed |
| F4 | fixed: `plain`, `records`, `take`, `clean`, `projectNumber` in pack.go and collect.go |
| F5 | fixed: message of 3a56d78b, `Touches AR-4, AR-15, AR-27, W-848CWD.` |

- the diff against the patch: fit -- the patch applied to cfc0792f gives the same git tree as 3a56d78b (`1f58f894`); b676fb0d adds the excludes line and its comment, nothing else
- excludes file: fit -- the test still proves its claim. With a global ignore file hiding `*.json`, `*.txt` and `collect/`, it passes; with the `-c` flag taken out it fails. No other `os.DevNull` in the package's Go code
- Q1 fit to the spec: blocker -- F6; the other edges of this round hold
- Q2 silent points: fit -- a word that cannot be cleaned is stored as the secret label, not refused or stored raw
- Q3 seams: fit -- no exported signature changed
- Q4 class completeness: blocker -- F6 is the neighbour of F1: a text changed before it is cleaned
- Q5 tests: fit_with_fixes -- the rows of F1 and F3 hold; F6 needs the row below
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: the UTF-8 and NUL check now stands once (`plain`); clone 0 findings
- Q7 CODE QUALITY: fit -- cognitive and staticcheck 0 findings, `go vet` and `gofmt -l` clean
- Q8 hygiene: fit -- 0 carriage returns in the diff
- Q9 ratchets: fit -- the diff touches no ratchet row; CI result not seen (`gh` could not name the repository)
- Q10 architecture: fit -- the four invariants are named and kept; the reader `collect_rank.py` is fed the same bytes
- VARIETY: fit -- no new refusal or default
- Q11 role's judgment in code: fit -- presence and shape only
- Q12 one road: fit -- no language, project or harness branch
- factory node: fit -- the answers of spec 3.6 are untouched by this diff
- otherwise: fit_with_fixes -- tried: a free word of 40 and 41 characters, a known word in odd case, another person's home, a folder name with other white space. Only the last fails (F6)
- class completeness: axes walked: separator, percent form, letter case, length at the limit, secret, mail, white space; both writers on each

## The two questions of the dispatch

**Can a field pass the walk uncleaned?** Not today. Listed by `reflect` over the five row types: every field is a string, a list of strings, a list of `Step`, or the embedded `doubtRow` and `returnRow`. The one other kind is `returnRow.Group`, an `int`. There is no pointer, map or interface. Every string filled with a home path came back cleaned, the embedded structs included. A later pointer, map or interface field would pass uncleaned without a word; the `*string` fields of `pathLine` are not in `packPath`.

**Can the name be attacker-shaped?** No. It is the folder entry's name, checked against the whole-name pattern before the read. A record holding its own `"name"` with a home path came out with the file's name. A file name ending in a newline was left out as `not a record name`.

## Findings

**F6. Blocks. A project folder with other white space leaks through a kind and a gap** (`hide.go::spell`, reached from `collect.go::word`). `word` first joins every run of white space into one plain space. The hiding rule then looks for the folder's exact white space and finds nothing. This is so for two spaces, a tab, a no-break space and U+3000, the wide space of Japanese and Chinese input.

Input through the real writers, folder `Wumble<U+3000>Shop`, same result in kind and gap:

| input | in the pack |
|---|---|
| `slow <project path>/a.go` (over 40) | `slow /tmp/TestZSpace.../013/Wumbl` |
| 18 letters, ` in the <folder name> and more` (over 40) | `... in the Wumble Shop an` |
| `slow in the <folder name>` (under 40) | `slow in the Wumble Shop` |

The same name in the finding's `text` becomes `<project>`, because no one joins its spaces. The leak was there before this round. It is rarer than F1: the folder needs such a name and the agent must write it in a kind or a gap.

Fix: in a hiding rule any white space matches a space or a mark, and the second and later ones of a run may be absent. It works in the pack too, so short words already stored are covered.

Spec text for 3.3, end of "Path form": `Any white space in a path or a name also matches one plain space, and a run of it matches one: the writer of a kind and a gap joins white space.`

## Spot-checks

- F1's table: 17 inputs through `finding` and `Path`, then packed. On cfc0792f at least three leak in the pack (path plain, path with `%20`, the folder name cut; my leak marker did not cover the backslash row there); on b676fb0d none does for `Wumble Shop`. Kind and gap were equal in every row.
- Bytes kept: `  No_Page ` -> `no_page`; `Odd Word`; 40 letters unchanged; 41 letters cut to 40. A 40-character word holding the folder name is stored as written and hidden in the pack, as spec 3.1 item 7 says.
- A label can be cut (`<projec`, `[mask`): it shows nothing of what it hid.
- E13 in the merged tree: `TestPackHidesPeopleAndPlaces` green; it checks pack and print for the planted values.
- Fixture: `testdata/pack.json` has the same sha256 before and after, `TestPackShape` green; `test_collect_rank.py`: 22 passed.
- Cost: a free word of 1 MiB is cleaned in 0.65 s.

probe: `mutate_once.py --root <scratch clone>`, clean tree, control green:
1. `len(r.Steps) > 0` -> `true`, `TestPackLeavesOut`: killed
2. `if len(f.Words) > 0` -> `if true`, `TestPack`: killed

Three earlier calls ended `invalid`: I gave a wrong `--package` path and nothing was mutated. With them the count is five, over the limit of three; I ran the two because the dispatch orders them. No mutant was run on `word`: the run on cfc0792f shows its effect.

replacement texts: F6 patch and spec text re-read; the patch was run on five kinds of white space in five inputs (path, name over and under 40, `Wumbleshop` kept, `wumble.shop` hidden) through both writers: 0 leaks, and the plain-space results are unchanged. Its test row is red on b676fb0d. not re-read: none

Not checked: Windows at run time; CI; the installed binary (the probes call the package's own writers).

## Trail

Read: the fix diff whole, hide.go and hide_test.go whole, pack.go and collect.go in the main, the first verdict, spec part A by search and section 3.3. Not read: factory/RULES.md, forge/FACTORY.md, spec part B.

In the worktree, b676fb0d:

```
ok  	factory/tools/collect	1.242s
ok  	factory/tools/changes	0.694s
ok  	factory/tools/local	0.015s
ok  	factory/cmd/factory	0.616s
```

With the F6 patch, in a scratch copy: collect, changes, local, free, dashboard and cmd/factory all `ok`; cognitive and clone 0 findings. The worktree: `git status --porcelain` empty.

## The patch (F6)

`git apply --check` passes on b676fb0d.

```diff
diff --git a/factory/tools/collect/hide.go b/factory/tools/collect/hide.go
index ed6d2a15..16d16557 100644
--- a/factory/tools/collect/hide.go
+++ b/factory/tools/collect/hide.go
@@ -76,15 +76,20 @@ const sep = `(?:[/\\]|%2f|%5c)+`
 // or a space as any other: a tool writes `anna.smith` as `anna-smith` in its folder names.
 func spell(text string) string {
 	var b strings.Builder
+	space := false
 	for _, r := range text {
 		b.WriteString("(?:" + regexp.QuoteMeta(string(r)))
 		for _, c := range []rune{r, unicode.ToLower(r), unicode.ToUpper(r)} {
 			b.WriteString("|%" + strings.ReplaceAll(fmt.Sprintf("% x", string(c)), " ", "%"))
 		}
-		if unicode.IsPunct(r) || r == ' ' {
+		if unicode.IsPunct(r) || unicode.IsSpace(r) {
 			b.WriteString(`|[\p{P} ]`)
 		}
 		b.WriteString(")")
+		if space && unicode.IsSpace(r) { // word writes a run of spaces as one
+			b.WriteString("?")
+		}
+		space = unicode.IsSpace(r)
 	}
 	return b.String()
 }
diff --git a/factory/tools/collect/hide_test.go b/factory/tools/collect/hide_test.go
index f6dc79aa..06e6c4f4 100644
--- a/factory/tools/collect/hide_test.go
+++ b/factory/tools/collect/hide_test.go
@@ -61,6 +61,11 @@ func TestHideNames(t *testing.T) {
 	if got := root.text("a/b"); got != "a/b" || !root.noName || root.shortName || h.noName || !h.shortName {
 		t.Errorf("root project %q, facts %v %v %v %v", got, root.noName, root.shortName, h.noName, h.shortName)
 	}
+	// The writer of a kind joins white space of any sort and length into one space before the pack reads it.
+	spaced := newHider(local.Store{Project: "/srv/Wumble" + string(rune(0x3000)) + " Shop"}, person{}, nil)
+	if got := spaced.text("in /srv/Wumble Shop/a, Wumble Shop"); got != "in <project>/a, <project>" {
+		t.Errorf("a folder with other spaces: %q", got)
+	}
 	if me := whoami(); len(me.names) == 0 || len(me.homes) == 0 {
 		t.Errorf("this machine gives %d names and %d homes", len(me.names), len(me.homes))
 	}
```
