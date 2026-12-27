# Code review: collect base and second cleaning (t-11123ALQ, t-11124ALQ)

Reviewed: `git diff 0ac715a7..f1f423d1 -- factory`, head f1f423d1. Every verdict proposes; acceptance is the Lead's.

## Verdict lines

- t-11123ALQ (collect.go, collect_test.go): accept -- E-a to E-j hold in probes; no fix
- t-11124ALQ (hide.go, hide_test.go, store.go): blocker -- F1 to F4 leave people's names in the pack, F5 turns CI red. `failure_class: spec` for F1 to F3 (the order and the border are the spec's), `capability` for F5
- question (1), the Lead's proposed fix: blocker -- it closes `ann-marie` and `ann.lee`, not `Anna Smith`, and it opens a leak that is closed today (F1); use the replacement below
- question (2), size: fit_with_fixes -- cut list below; the size is mostly owed
- Q1 fit to the spec: blocker -- step 3 is built as written and the written form leaks (F1); H1, H2, H4 to H10 as spec 3.3, H11 (no leak) fails
- Q2 silent points: fit_with_fixes -- "each of its words" taken with its comma (F4)
- Q3 seams: fit -- `Plain` is one added function; exported signatures of collect unchanged
- Q4 class completeness: walked below
- Q5 tests: fit_with_fixes -- three mutants, three kills; rows for F1 to F4 and F7 are missing; F5, F8
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: grepped `user.Current`, `UserHomeDir`, `gitignore`, `ReadDir(`, `collect/` over `factory/**/*.go`. `stop.go` reads one account name, `transcript.go` one home to open files; neither joins sources. `place` and `ignoreFile` have other rules on purpose (spec section 6). `list` replaced the old lister, no second one stays
- Q7 CODE QUALITY: fit_with_fixes -- no function over 60 lines or 3 levels; cuts below
- Q8 hygiene: fit -- no carriage return in the diff, `git diff --check` empty
- Q9 ratchets: blocker -- no row raised, but `universality.py` exits 1 with two new Cyrillic sites (F5)
- Q10 architecture: fit -- AR-15 (one secret table: only `RedactText` and `Check`), W-848CWD (`create` is the one record writer, and `ignore` runs first). The commit messages name W-848CWD, not AR-15
- VARIETY: fit -- no unknown value blocks, defaults silently or goes to a person; an uncleanable text is hidden whole
- Q11 role's judgment in code: fit -- the code hides the known user and paths; other names stay the role's
- Q12 one road: fit -- no language, project or harness branch; the script list in `nameRule` is the ruled table (R7)
- factory node: fit -- `project differs:` and `free agent:` stand in spec 3.6 and hold for these slices; no harness is named
- otherwise: fit_with_fixes -- tried: ignore file as a folder (kept, write goes on); collect folder a link or a file (error, never an empty list); gap or kind unknown (kept, unchanged code); project at `/` (no rule); no name found (`noName`); display name `Petrov, Ivan (QA)` (F4); four homes in a row (F2); project folder that is a home (F1)

## Findings

All outputs are from a run of `hider.text` in a scratch copy. Project is `/srv/app` unless named.

**F1. Blocks. What follows a known folder's name leaks** (`hide.go::placeRule`).

| own home | input | today | Lead's fix | replacement |
|---|---|---|---|---|
| `/home/ann` | `/home/ann-marie/x` | `<home>-marie/x` | `<home>/x` | `<home>/x` |
| `/home/ann` | `/home/ann.lee` | `<home>.lee` | `<home>` | `<home>` |
| `C:\Users\Anna` | `C:\Users\Anna Smith\x` | `<home> Smith\x` | `<home>\x` | `<home>\x` |
| `C:\Users\Anna` | `cd "C:\Users\Anna Smith"` | `cd "<home> Smith"` | the same leak | `cd "<home>"` |
| `C:\Users\Anna Smith` | `at C:\Users\Anna Smith now` | `at <home> now` | **`at <home> Smith now`** | `at <home> now` |
| `/var/people/zed` | `/var/people/zed-marie/x` | `<home>-marie/x` | `/var/people/<user>-marie/x` | `<home>/x` |
| `/var/people/zed` | `/var/people/zed lee/x` | `<home> lee/x` | `<home> lee/x` | `<home>/x` |
| project `/home/ann` | `/home/ann lee/x` | `<project> lee/x` | `<project> lee/x` | `<project>/x` |

The fifth row is why the general rule must not run first: it stops at the space inside the person's own home, which the own rule hides today. The fix also leaves the project rule open. (I built the Lead's fix in a copy: general rule first, the four strict ends.) The order of the spec stays; the end of a known folder changes instead: the rest of its name goes with it.

**F2. Blocks. Two runs are not enough for the general home rule** (`hide.go::twice`). Its match takes the next path's first separator, so `/home/e1 /home/e2 /home/e3 /home/e4` gives `<home><home>/home/e4`; eight homes joined by `:` leave `e4` and `e8`. Fix: run until nothing changes (`settle`). It ends, since each change removes a folder or a name and labels are stepped over. On about 1 MB: prose 1.17 s before, 1.13 s after; `/home/ann:` repeated 0.85 s and 0.39 s.

**F3. Blocks. Another person's home with a space or an apostrophe at its end** (`hide.go::anyHome`). `"C:\Users\Eve Brown"` gives `"<home> Brown"`; `C:\Users\O'Brien` gives `<home>'Brien`. Fix: a closing `"` or backtick within 64 characters ends the owner as a separator does; an apostrophe ends nothing.

**F4. Blocks. A display name written by a directory** (`hide.go::identity`). `Name` = `Petrov, Ivan (QA)` makes the word `Petrov,`, so `ask Petrov` stays `ask Petrov`. Fix: trim marks from each word.

**F5. Blocks the merge. Cyrillic in `factory/`** (`hide_test.go:21`, `hide_test.go:40`). `python -B forge/tools/universality.py` exits 1: `new: factory/tools/collect/hide_test.go::cyrillic` at both lines. Fix: Greek does the same work (test block below); scan clean after it.

**F6. Fix before merge. A false warning** (`hide.go::newHider`). The name `李雷` sets `shortName`, so the pack will say it is too short to mask everywhere, though R7 masks it everywhere (`x李雷y` gives `x<user>y`). Fix: one `pathOnly` for the rule and the flag.

**F7. Fix before merge. A login as a tool spells it in a folder name** (`hide.go::spell`). The harness keeps transcripts under `~/.claude/projects/*/` (`claude-code.yaml`), with a path's marks turned to `-`. Home `/home/anna.smith`: `/x/.claude/projects/-home-anna-smith-app/a.jsonl` keeps `anna-smith`; `ask anna smith` stays too. Fix: a mark or a space in a name matches any mark or space.

**F8. Fix, for the Lead, two texts.**
- Spec 3.3. In step 3, the sentence on `<x>` becomes: ``<x>` runs to the next separator, `"` or backtick on the same line when one follows within 64 characters, else to the next white space. What goes on after the project's or a home's own last part (`-marie`, `.lee`, ` Smith`) is hidden with it by the same limits.`` In "Path form", the last sentence becomes: `A letter or a digit right after the last part makes it another folder.` The last paragraph's "so a bordered rule is applied twice" becomes `so each rule is applied until nothing changes`.
- `forge/TESTING.md`, Layer-3 functions, add: ``- `collect.hider.text` (L-379JGZ): one string by place form, name length and script, neighbours and labels; rows by those combinations.`` The table is of an unlisted function today (rule 2).

## Replacement code for hide.go (F1 to F4, F6, F7 and the cuts)

These functions replace those of the same name; `settle` replaces `twice`. Two call sites change with them: in `text`, `twice(v, ` becomes `settle(v, ` (both), and in `newHider`, `utf8.RuneCountInString(n) <= 2` becomes `pathOnly(n)`. Everything else stays.

```go
func identity(homes, names []string, full string) (p person) {
	add := func(to *[]string, v string) {
		if v = strings.TrimSpace(v); v != "" && !slices.Contains(*to, v) {
			*to = append(*to, v)
		}
	}
	names = append(names, full)
	for _, w := range strings.Fields(full) { // a directory writes `Petrov, Ivan (QA)`
		names = append(names, strings.TrimFunc(w, unicode.IsPunct))
	}
	for _, h := range homes {
		if at := segments(h); at != nil {
			add(&p.homes, h)
			names = append(names, at[len(at)-1])
		}
	}
	for _, n := range names {
		for _, half := range strings.Split(n, `\`) {
			add(&p.names, half)
		}
	}
	return p
}
// spell is the pattern of a text in which each character may stand in its percent form, of either letter case, and a mark
// or a space as any other: a tool writes `anna.smith` as `anna-smith` in its folder names.
func spell(text string) string {
	var b strings.Builder
	for _, r := range text {
		b.WriteString("(?:" + regexp.QuoteMeta(string(r)))
		for _, c := range []rune{r, unicode.ToLower(r), unicode.ToUpper(r)} {
			b.WriteString("|%" + strings.ReplaceAll(fmt.Sprintf("% x", string(c)), " ", "%"))
		}
		if unicode.IsPunct(r) || r == ' ' {
			b.WriteString(`|[\p{P} ]`)
		}
		b.WriteString(")")
	}
	return b.String()
}
// settle runs a rule's step until nothing changes: a match takes the character beside it, so one run passes over a neighbour.
func settle(v string, step func(string) string) string {
	for next := step(v); next != v; next = step(v) {
		v = next
	}
	return v
}
// upTo is the rest of a folder's name, spaces too, to a separator or a closing mark within 64 characters of the same line.
const upTo = `[^/\\\n]{0,63}?(` + sep + "|[\"`])"

// placeRule hides one folder in any separator and drive form. A name that goes on after it (`ann-marie`, `Anna Smith`) is
// another person's and goes with it; a letter or a digit right after it is another folder.
func placeRule(path, label string) (rule, bool) {
	at := segments(path)
	if at == nil {
		return rule{}, false
	}
	head := sep
	if driveRe.MatchString(at[0]) {
		letter := spell(at[0][:1])
		head, at = "(?:"+letter+spell(":")+"|"+sep+letter+")"+sep, at[1:]
	}
	for i := range at {
		at[i] = spell(at[i])
	}
	return rule{regexp.MustCompile("(?i)" + head + strings.Join(at, sep) + "(?:(" + sep + "|[\"`])|[^\\p{L}\\p{N}/\\\\\n]" + upTo +
		`|[^\p{L}\p{N}\s/\\][^\s/\\]*|(\s)|$)`), label + "${1}${2}${3}"}, true
}

// anyHome hides a home nobody told of, another person's too.
var anyHome = rule{regexp.MustCompile(`(?i)(?:[a-z](?::|%3a))?` + sep + "(?:" + spell("home") + "|" + spell("users") + ")" + sep +
	`(?:[^/\\\n]` + upTo + `|[^\s/\\]+)`), "<home>${1}"}

// pathOnly tells a name so short that it is hidden only in a path (R7); two characters of a script without spaces are not.
func pathOnly(name string) bool {
	n := utf8.RuneCountInString(name)
	return n < 2 || n == 2 && !strings.ContainsFunc(name, func(r rune) bool {
		return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul, unicode.Thai)
	})
}

// nameRule hides a name by its length in characters (R7): a short one only where it cannot be a common word's part.
func nameRule(name, label string) rule {
	before, after := "", ""
	if pathOnly(name) {
		before, after = `([/\\~]|%2f|%5c|%7e)`, `([^\p{L}\p{N}]|$)`
	} else if len(name) <= 4 && utf8.RuneCountInString(name) == len(name) { // %20 before a name is a border, though it ends in a digit
		before, after = `(^|%[0-9a-f]{2}|[^a-z0-9])`, `([^a-z0-9]|$)`
	}
	return rule{regexp.MustCompile("(?i)" + before + spell(name) + after), "${1}" + label + "${2}"}
}

var labelRe = regexp.MustCompile(`<secret>|\[masked\]|<project>|<home>|<user>`)
```

Test, `hide_test.go`: in `identity(...)` the Cyrillic name becomes `"Άννα"`, then `"o.lane"` is added, and the full name becomes `"Petrov, Ivan"`; the row `inflected` becomes `{"Άννας", "<user>ς"}`; added rows:

```go
"another, quoted":    {`"C:\Users\Eve Brown" C:\Users\O'Neil`, `"<home>" <home>`},
"longer than a home": {`/var/people/zed-marie/x C:\Users\Anna Smith Lee\x`, `<home>/x <home>\x`},
"home, then a word":  {`at C:\Users\Anna Smith now`, `at <home> now`},
"four homes":         {"/home/e1 /home/e2 /home/e3 /home/e4", "<home><home><home>"},
"name as a folder":   {"-home-o-lane-x", "-home-<user>-x"},
```

On the reviewed code four of these rows and `second word of Name` fail; `home, then a word` passes and guards against the general-first order. With the replacement `go test ./tools/collect ./tools/local`, `go vet`, `gofmt -l`, staticcheck and the Cyrillic scan are clean.

What it costs: a bare folder followed by words and a slash loses the words between: `in /srv/app the page a/b is missing` gives `in <project>/b is missing`. The spec allows a wider mask, and the general home rule does so already.

What it still leaks, each by the spec's fixed limits:
- a home with a space, not the user's own, unquoted and with no separator after it: `C:\Users\Eve Brown` gives `<home> Brown`; the same for `C:\Users\Anna Smith` when the own home is `C:\Users\Anna`. Nothing in the text marks where the name ends;
- another person's home outside `/home` and `/Users`, or below a second level: `/home/corp/eve/x` gives `<home>/eve/x`.
No more code is asked: spec part B, step 5 of the skill page, already has the role read the whole file and name every person it sees, before anything is sent.

## Cut list

hide.go is 197 nonblank lines by `grep -c`, 17 of them full-line comments. Not needed, all removed in the code above:
- `spell`: the byte loop and the check for repeated forms (a repeat in an alternation is harmless); 7 lines become 1;
- `placeRule`: the `switch` and its case for a path with no leading separator; `head := sep` serves every path; 3 lines;
- `nameRule`: the empty case, `n` and `ascii`; the script test moves to `pathOnly`;
- `twice`: its comment about cost and the special case for no change.

About 15 lines go and the fixes take them back: 198 after. Stays, with its reason: `whoami` apart from `identity` (the test plants the sources), `segments` (volume roots, H-rule), `outside` (labels), `rule`, `keep`, `noName` and `shortName` (the pack prints them). The estimate missed the percent forms, drives, labels and table R7, all ruled.

collect.go: nothing to cut. 78 added nonblank lines, 31 lines removed. `list` (about 34) is the old lister moved, plus the two link checks of E-i; `ignore` (16) has one branch per state of E-d; the rest is `mask`, the word lists and comments that say why.

Tests: 159 added lines against more than 250 of code, within rule 5; no cut is owed. Weakest first if room is needed: `empty`, `home percent letter`, `another, at the end`, then `root read-only` of `TestCollectStaysOutOfGit`.

## Seam and class notes

- Surface: text to pattern matching. Walked: separator, quote, comma, dot, dash, underscore, percent form, end of text; own home, other home, project; space and apostrophe in a name; repeated neighbours; name length and script; label collisions; 1 MB texts.
- `/api/users/42/orders` gives `/api<home>/orders`: a finding about a web address loses its number. Allowed (wider mask), named here.
- For the pack card: words of a display name count for `shortName` too, so `Juan de la Cruz` raises the short-name line; true for `de` and `la`, and what the spec says.
- Not measured: on Windows a second first write that meets the ignore file still empty may be refused by the rename. A repeat succeeds.
- No layer from the builder was attached to the dispatch; I ran the narrow targets. `./tools/dashboard`, `./tools/free` and CI: not run by me, and no CI result was given.

## Spot-checks

- Mask order: `postgres://admin:S3cr!et9Zq@db.firm.com/x` gives `<secret>db.firm.com/x`, before `postgres://admin:S3cr![masked]/x`; the `%40` form too; `40% of cases` stays.
- A refused input (missing file, blank words) leaves no `collect` folder; `collect/findings` as a link and `collect` as a file: `collect/findings is a link or not a folder`.
- `C:\Users\Anna Smith\x`, `/c/`, percent and doubled forms: hidden, today and after.

replacement texts: F1 to F8 re-read; not re-read: none. The code was run on every input of this file, the builder's whole table, and `/srv/apple/x` (kept), `%2Fsrv%2Fapp%2Fa.go`, `{"cwd":"/home/ann","file":"/srv/app/x"}`.

## Trail

Read whole: spec part A, the plan verdict, the diff, `hide.go`, `store.go`, TESTING.md. In part: `collect.go`, `RULES.md` (Universality), `page.go::place`, `swap.go::ignoreFile`, the t-11123ALQ dispatch. The first t-11124ALQ dispatch (H1 to H11) was not found: its header file now holds this review's, and git has no copy; I judged by spec 3.3 and the short form in my dispatch.

Run, in clones under the scratchpad (go1.27.5); the reviewed tree stays clean:
- control: `ok factory/tools/collect 0.249s`, `ok factory/tools/local 0.008s`
- probe 1, `mask` without its first `RedactText`, TestWords: `outcome: killed`
- probe 2, `anyHome` not added, TestHideNames: `outcome: killed`
- probe 3, `twice` runs once, TestHideNames: `outcome: killed`
- `go_checks.py staticcheck`: 0 findings; `size_ratchet.py`: exit 0; `universality.py`: exit 1 (F5)
- the replacement: `ok factory/tools/collect 0.244s`, `ok factory/tools/local 0.009s`
