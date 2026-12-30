# Code review: mask doors (t-11105GFU)

Verdict: blocker (C1 and C2 block). failure_class: spec: in both the code does what the brief says, and the brief's sentence is wrong. Reviewed: `git diff 0a20a9da..185b4b57 -- factory`.
T, H, D = the brief's samples; K = an `AKIA` key id. "Main" = the code at 0a20a9da. Every fix below was run in my scratch copy.

## Verdict lines

- A1 the pair reading: blocker -- items 1, 2, 4 and 6 are built as written and the floor holds; item 3's key masks ordinary lines after a complete header (C1); item 5 hides ordinary bytes beside a token the table already masked (C3).
- A2 `view` order and `RedactJoined`: fit -- table passes first, pair reading last; 0 of 120,000 texts show a sample more often than main at five doors.
- A3 rows: fit_with_fixes -- every table row and every door is there and decided as stated; seven named limits have no row (C6), and the G1 door row no longer tests G1 (C4).
- A4 the probe: fit_with_fixes -- I1 at the three places, I4, I5 and line ends are asserted; `mainView` is no true copy of main but a bound (C5); 20,000 texts are too many (C5).
- A5 raw callers, one home: fit -- the only raw `s.Redact` calls left are the two in `view` and the two inside the home; mask word, spans and line-end set stand once.
- B1 `replies`: fit_with_fixes -- the hand-out, return, page, answer turn, last stage and cut all write it, counted at composition; the count of a handed list is tested by nothing (C7).
- B2 `askedText`: blocker -- plain words said before an option are printed `reply used` though no brief held them (C2). One redaction, then the cut: right.
- B3 the builder's two silent edges: fit -- see "Silent edges".
- size: fit_with_fixes -- no unneeded code found; two test rows to cut (C6).
- tests (Q5): fit_with_fixes -- C4, C5, C6, C7.
- one road (Q12): fit -- no language, project or runner name; every door reads one function.
- a factory node: fit_with_fixes -- `project differs`, `any harness` and `otherwise` hold in the code; `free agent: no worse` fails on C1 until fixed.
- otherwise: fit_with_fixes -- cases tried are listed below.
- DUPLICATION AND CONSISTENCY (Q6): fit -- none found: `hiddenSpans`, `masked(`, `"<secret>"` and `lineEnds` grepped over `factory/`, tests aside; each has one definition.
- CODE QUALITY (Q7): fit -- no function over 60 lines or 3 levels. The optional last argument of `slots` spares some 25 test calls an edit; not a finding.
- VARIETY (Q10): fit_with_fixes -- unknown shapes print as main does; C1 is the exception.

## Findings

**C1 (blocks; `local/store.go::paired`; brief A1 item 3). An ordinary line after a complete header is masked when the header has no space after its colon.**
- `x-api-key:demo` LF LF `tests/Fixtures/orders.json`: main shows the path, the diff prints `<secret>`. The same for `Authorization:none` LF `role-based-access-control-v2` and `Cookie:a=b` LF the same value. With a space after the colon all are shown.
- Trace: the last field is the whole header `x-api-key:demo`, so the key is a header name with a value, and the auth-header row reads "scheme word, value" to the line end. Item 3 says the table does not know that field; it does. The form is in no named cost.
- Fix: F1. `Authorization:Bearer` LF T stays masked. `Authorization:Basic` LF T becomes shown, as `Authorization: Basic` LF T already is by a named limit.

**C2 (blocks; `free/ask.go::taken`, `replyPart`; brief B2 item 3). `reply used` is printed of words no brief held.**
- A changes question: words `why was it changed?`, then `option: keep`; no brief. The print is `reply used:` over both. The same for a permission question with words, then `option: allow`, and the request stopped.
- This is an ordinary road: `wordsNote` itself tells the caller to pass the option after the words, and says that words settle nothing. The second plan review traced this case and passed it; the ruling (item 7) and this dispatch's edge do not.
- Trace: `k` is the place of the option, and everything before `k` counts as used.
- The same loop has a second effect: a record written before the change, a permission answered `option: allow` and then carried, prints `not taken in` of an option code acted on (`taken` returns 0 before the option is looked at). It is main's print, but the edge forbids it.
- Fix: F2 judges each reply by itself. It cures both.

**C3 (fix in this round, not blocking; `paired`; brief A1 item 5). A line that already holds a masked token loses its ordinary part, after any word.**
- `files:` LF `exports/2026/`K: main prints `exports/2026/<secret>`, the diff `<secret>`. `"keys": [` LF `"`K`",`: main prints `"<secret>",`, the diff drops the quotes and the comma. With a project pattern `acct[0-9]+`, `reports/acct12345/summary` after `files:` is hidden whole.
- Trace: item 5 asks whether the pair hides the value's characters. The table hides them in `v` alone, so the word line plays no part. Not blocking: the line was partly masked already, and no refusal is new.
- Fix: F1 also asks the table about `v` alone.

**C4 (fix in this round; `knowledge_test.go::TestPairAtTheDoors`, `g1`). The G1 row pins nothing about the order.**
- Mutant "old view order" survives this test (probe 1). After G2's narrowing `DB1PASSWORD=` is no value line, so the early pair reading never masks it.
- `MY2_API_KEY` is still one. Fix: F3. With it the same mutant fails in 0.006 s and prints T at `Outside` and at `Redacted`.

**C5 (fix in this round; `TestPairReadingNeverShowsMore`). Size and bound.**
- It takes 23 s, and the package 32 s against about 4 s on main. That is too much for a narrow local run.
- It was large because it alone guarded the order; F3's row does that now. 5,000 texts per table: the package takes 9 s. Under the order mutant the first failing text was number 4,535.
- The comment `main's view` claims more than the body does. The last step is the table on the joined text (stricter than main), and `min` of two counts can exceed what main shows (looser). My run against main's real packages covers that gap once (Spot-checks). Say it in the comment (F3).

**C6 (fix in this round; `secret_rows_test.go`). Limits dropped without a word, two rows to cut.**
- No row holds these named limits: the marks `+ `, `* `, `1. `, `| `; after `Bearer` a value of one letter case; a code fence; the word and its `:` on different lines. I ran all of them: each prints as main does.
- Cut the tab indent and the second blank line: they repeat the space indent and the one blank line, and the brief names them first to cut. Fix: F4.

**C7 (fix in this round; `free/run.go::withList`). A surviving mutant in load-bearing code.**
- Without `hold(r.held, handed...)` the whole `free` package stays green (probe 2, then the whole package by hand in my copy).
- Failure it would let in: a list answered, a second reply said after the answer turn, the stage returned. The new brief holds both replies, and status would call the second `not taken in`.
- Fix: F5 extends an existing test; with it the mutant is killed.

**C8 (not blocking; the accept text and the brief).**
- Neither commit names AR-15, which node A touches (one secret table; producer and readers walked: still one). Name it in the accept.
- I4 as worded is not exact: 6 of 60,000 texts of my wider alphabet change on a second pass where main's do not; 2 with F1. All seen are a key name glued to another masked value (`password =`K`SECRET=` LF a quoted T). The second pass masks more and shows nothing. Add to A3's named limits: `a key name glued to another masked value on its own line: read only on a second pass`.

## Fixes

**F1**, `factory/tools/local/store.go::paired`. After `key = f[len(f)-1]` add:
```go
		key = key[strings.LastIndexAny(key, ":=")+1:] // "x-api-key:demo" is a complete header, no word
```
and replace the last `return` with:
```go
	if own == "" {
		return false
	}
	pair := s.Redact(key + " " + v)
	if strings.HasSuffix(pair, own) {
		return false
	}
	alone := s.Redact(v) // what the table hides without the word is hidden already
	return alone == Mask || !strings.HasSuffix(pair, alone)
```
Brief, A1 item 3, end: `of that field only what stands after its last ":" or "="`. Item 5, end: `nor with what the table leaves of v alone, unless that is the mask word whole`.

**F2**, `factory/tools/free/ask.go`. In `taken`, replace everything from `k = min(k, q.count())` to the end with `return min(k, q.count())` and `}`; its comment begins `taken is how many of q's replies the briefs held: the most a brief's row says.` and keeps its last sentence. The body of `replyPart`:
```go
	reply, k, n := knowledge.Redacted(s, q.Reply), taken(q, rs), q.count()
	if q.Reply == "" {
		return "reply used: not answered: " + cmp.Or(q.Carried, "no reply yet") + "\n"
	}
	used := func(i int) bool { // a brief held reply i+1, or it is an option code acted on
		return i < k || (q.Glob != "" || q.Changes != nil) && i < len(q.Replies) && isOption(q.Replies[i])
	}
	rest := "their words, not taken in: "
	if !journal.StateClosed(lastState(rs)) && q.Carried == "" && q.Changes == nil && !consumed(rs, q.N) { // partition's condition
		rest = "their words, waiting for their stage: "
	}
	out, from := "", 0
	for i := range n {
		if i+1 < n && used(i+1) == used(i) {
			continue
		}
		part := reply[from:]
		if i+1 < n {
			at := strings.Index(part, fmt.Sprintf("\n### reply %d\n", i+2))
			if at < 0 { // a mask swallowed the head line
				return rest + reply + "\n"
			}
			part, from = strings.TrimRight(part[:at], "\r\n"), from+at+1
		}
		if used(i) {
			out += "reply used: " + part + "\n"
		} else {
			out += rest + part + "\n"
		}
	}
	return out
```
A row in `TestReplyUsedByWhatTheRowsHeld`:
```go
	check("words, then keep, no brief", Q{N: 1, Changes: map[string]string{}, Reply: "### reply 1\nwhy?\n\n### reply 2\noption: keep", Replies: []string{"why?", "option: keep"}}, nil, "their words, not taken in: ### reply 1\nwhy?\nreply used: ### reply 2\noption: keep")
```
Brief, B2 item 3, second bullet: `an option that code acted on is used by itself, carried or not, in an old record too; every other reply is used when its place is at most min(handed(rs, q.N), t)`.

**F3**, `factory/tools/knowledge/knowledge_test.go`:
```go
	g1 := "pass" + "word:\nMY2_API_KEY\n\u200e= \"" + T + "\"" // the pair reading would mask the key name first
```
In `TestPairReadingNeverShowsMore`, `for range 20000` becomes `for range 5000`, and `20,000 texts each` in the comment becomes `5,000 texts each`. The comment over `mainView` becomes: `a bound on main's view, no copy: the raw text, the model view, then the table on the joined form`.

**F4**, `factory/tools/secret_rows/secret_rows_test.go`. Delete the rows `pw + "\t" + H` and `pw + "\n\n" + H`. Before the limits comment add:
```go
		{"Authorization:none\nrole-based-access-control-v2\nx-api-key:demo\n\ntests/Fixtures/orders.json", ""},
		{"files:\n  exports/2026/AKIA" + strings.Repeat("Q7", 8) + "\n\"keys\": [\n\"AKIA" + strings.Repeat("Q7", 8) + "\",", ""},
		{"Authorization:Bearer\n" + T, M + "\n" + M},
```
In the limits row, replace the end `"\n# " + pw + "# " + H, ""},` with:
```go
"\n# " + pw + "# " + H +
			"\nx\n" + pw + "+ " + H + "\nx\n" + pw + "* " + H + "\nx\n" + pw + "1. " + H + "\nx\n" + pw + "| " + H + "\nx\nBearer\n" + strings.Repeat("abcd", 6) +
			"\nx\n" + pw + "```\n" + H + "\nx\npass" + "word\n:\n" + H, ""},
```

**F5**, `factory/tools/free/ask_test.go::TestOpenListAfterAReturnedPass`. After `saidQ(t, s, rec, 1, "yes")` add:
```go
	testpkg.Ok(turn(t, s, rec))(t) // the answer turn; its return hands the list again, with the later reply
	saidQ(t, s, rec, 1, "and this")
```
and to the last `if` add `|| !strings.Contains(got, "\nreply used: ### reply 1\nyes\n\n### reply 2\nand this\n")`.

replacement texts: F1 to F5 re-read; not re-read: none. All code blocks were run together. Inputs traced to the end result: F1: the header lines, K after a path and in quotes, `Authorization:Bearer`, every A3 row. F2: words then option (both kinds), words-option-words, words handed then option, old record with and without an option, a count above the replies, no reply. The brief sentences are text only.

## Seam and class notes

- class completeness: C1 walked over the word line's forms (space or none after the colon, `=`, a quote opened on it, an open key after a value, prose ending in `:` or in `Bearer`); C2 over option before, after and between words, both kinds, stopped, carried, old record; C3 over a path, quotes, a comma, a list item, a project pattern. Neighbours left: none.
- F1 also stops reading a quoted value wrapped over two lines (`password="correct` LF `horse9battery9staple9x"`): shown, as on main. It was never a stated catch.
- otherwise, the case tried at each choice: a redactor that does more than its mask -> main's output; a header with no space -> C1; an option after words -> C2; a `replies` that is no object -> held 0, never `used`; a count above the replies -> all used; a swallowed head -> the whole text under the item 4 words.
- Silent edges: (1) a `replies` that is no object counts as nothing held: safe, since the factory writes only objects and it never claims a use. (2) A reply head followed by CR: the one writer ends heads with LF and `replyHead` does not match a head with CR, so no reply is miscounted: safe.
- Builder A's notes: "open key" for shapes (i) and (ii) is right by item 4. The deleted `mask` constant is better than an alias. A redactor with another mask word that changes nothing still gets the pair read: against A6's `otherwise` by the letter, harmless (it only masks, and the package loads one redactor). I5 without U+200B and U+200E: right, the brief itself excepts the split word.
- ratchets and exclusions: none raised in the diff under `factory/`. The CRLF count of the diff is 0 (Q8). Seams (Q3): additive. Q11: no judgment moved into code.
- `similar:` and `friction:` lines: not in what I was given, not checked.
- size: A 207 lines, of them 28 comments, about 41 moved helpers and 27 touched in `knowledge.go`, mostly renames. B 67. Sum 274; F1 adds 9 and F2 adds 13, so about 296, just under the audit line of 300. Test lines: A 200 against 207; B 73 against 67, over by 6, which F2's code absorbs.

## Spot-checks

- I1 against main's real code: main's `local`, `knowledge` and `secret_rows` copied beside the new ones; 60,000 texts of a wider alphabet per table (headers with no space, K after a path, U+00AD, U+2028, U+001C, bare `=`), at `RedactText`, `view`, `Redacted`, `OneLine`, `Outside`: 0 more shown, before F1 and after it. Positive control: the order mutant prints T on F3's input.
- "Only the probe guards the order": reproduced.
- Raw callers: `.Redact` grepped over `factory/`, tests aside. Positive control: the same grep finds the assignment in `project.go`.

## Probe

Runner `mutate_once.py --root` on my clone, clean before and after, each control green:
1. `view`: `raw := s.RedactText(text)`; `TestPairAtTheDoors`: `outcome: survived` (C4).
2. `withList`: the `hold` line removed; `TestReplyUsedAcrossTheSteps`: `outcome: survived` (C7).
3. `handCut`: the old row's `replies` not copied; the same test: `outcome: killed`, on the status print.

## Trail

- Read: the brief, the decisions, `forge/TESTING.md` whole; the second plan review nearly whole, the first in part; the README to its commands; `factory/RULES.md`, Universality only; the diff whole; `secret_rows.go` from line 18 and the table's patterns; `store.go` 28 to 150; `ask.go`, `next.go`, `run.go`, `brief.go`, `feed.go` where `replies` and briefs pass. Not read: the frame spec.
- Scratch: `/tmp/claude-0/s/875345977703/scratchpad/t-11105GFU-1` (`tree` the clone, `main` the base, `fuzz` with the fixes applied).
- The six packages of `test:` at 185b4b57: six `ok` (knowledge 32.5 s, free 29.4 s).
- With the fixes: `ok` for local, secret_rows, knowledge (9.1 s, without my own tests), collect, cmd/factory, free (16.8 s), dashboard, journal. The knowledge, collect, cmd/factory, dashboard and journal runs came before F2 and F5, which touch only `free`.
- Not done: the corpus measurement was not re-run (F1 only takes maskings away); no CI run was read, none was named; staticcheck was not run on the fixes.
