# Code re-review: mask doors (t-11106GFU)

Verdict: blocker (R1 and R2 block). failure_class: spec: the code does what the brief and F2 say; brief B2 item 3 takes every reply that begins with `option: ` for an option code acted on, and it need not be one. Reviewed: `git diff 185b4b57..dc36829d -- factory` and the brief's sentences marked C1 to C8.
F1 to F5 are applied word for word and C1 to C8 are closed. What blocks is a sibling of C2, found by the neighbour sample, also present at 185b4b57; the dispatch's edge names it a blocker.

## Verdict lines

- C1: fixed -- `local/store.go::paired`, the `LastIndexAny` line; both rows of the finding are shown.
- C2: fixed -- `free/ask.go::taken` and `replyPart`; words before an option are no longer `reply used`, an old carried option is. Its sibling: R1, R2.
- C3: fixed -- `paired`, the `alone` lines; the path, the quotes and the comma stand. One half of the last line has no test: R4.
- C4: fixed -- the `g1` input is F3's; the attached order mutant fails on it.
- C5: fixed -- 5,000 texts, the comment says "a bound"; knowledge ran 13.6 s here beside five packages.
- C6: fixed -- the limits stand in the one limits row, the two rows are cut.
- C7: fixed -- `TestOpenListAfterAReturnedPass`; the attached `withList` mutant is killed.
- C8: fixed in the brief (I4, the named limit). Neither fix commit names AR-15: the accept text must still name it.
- F1: applied as written.
- F2: applied as written, plus the old-record row, which F2's prose and the brief's B3 ask for.
- F3: applied as written.
- F4: applied as written.
- F5: applied as written.
- nothing beyond the fixes: fit -- no new function, branch, state or write path that no fix prescribes; 5 files.
- S1, A1 item 3: fit -- true of the code; doubt goes to "shown".
- S1, A1 item 5: fit -- true, the "mask word whole" exception included (R4 pins it).
- S1, I4: fit -- 2 of 60,000 texts per table still change on a second pass where main's do not; the one printed per table is of the named kind.
- S1, A3 rows C1 and C3, limits C1 and C8: fit -- each true. `Authorization:Basic` LF T is by trace: its key is `Basic`, as in the tested form with a space.
- S1, Doors row C4: fit -- same input as the test.
- S1, A4 C5: fit -- true.
- S1, B2 item 3: blocker -- "an option that code acted on ... that reply `isOption`" is false for words that begin with `option: ` (R1).
- S1, B2 item 4: fit -- the condition of `partition`, unchanged.
- S1, B2 item 5: blocker -- "cut at the lines `### reply <n>`" is false when their words hold such a line behind a CR or U+200E (R2).
- S1, B3 rows C2: fit -- both true and both tested.
- S2, header with no space: fit -- pins C1 (red before F1, attached).
- S2, token inside a path or quotes: fit -- pins C3 (red before F1, attached).
- S2, `Authorization:Bearer`: fit -- it alone kills a mutant that gives such a header no key at all (probe 1).
- S2, words then an option: fit_with_fixes -- pins C2; words after the option are not reached (R3).
- S2, old record with an option: fit -- pins the option in a carried old record.
- S2, the list's later reply: fit -- pins `hold` in `withList`.
- tests (Q5): fit_with_fixes -- R3, R4.
- fit to the ruling (Q1, Q2): blocker -- R1, R2 claim a use that did not happen.
- class-wide (Q4): blocker -- R1, R2.
- DUPLICATION AND CONSISTENCY (Q6): fit -- none found: `isOption`, `replyHead`, `### reply` grepped over `tools/free`; one home each.
- CODE QUALITY (Q7): fit -- `replyPart` is about 40 lines, 2 levels; no dead branch (probe 2's survivor is reachable, R4).
- one road (Q12): fit -- no language, runner or project name.
- a factory node: fit -- the brief's four answers stand; the fix diff reads no profile and no project form.
- VARIETY (Q10): fit -- no unknown value stops a stage.
- otherwise: blocker -- cases tried: words shaped as an option (R1); words holding a head line behind a CR (R2); a head swallowed by a mask -> all under the item 4 words; a count of 0 to 4 over words, option, words, words -> right each time; a header that ends in `Bearer` in any joining -> read as `Bearer`.

## Findings

**R1 (blocks; `free/ask.go::replyPart`, `saidWrite`; brief B2 item 3). Words that begin with `option: ` print as `reply used`, though no brief held them and no code acted on them.**
- Input: a permission question; `factory free said --question 1 --file <f>`, the file holding `option: allow`. `said` answers "words settle nothing ... then: factory free said ... --option <the word>". That command is then refused: "answered already and its first answer stands". With a brief row that held nothing, the print is `reply used: ### reply 1` / `option: allow`, also when the request is stopped. No row was added to the opened store.
- The same for `option: I would rather keep them, why was it changed?`.
- Trace: `offeredWord` compares the whole text with `allow`, so the reply is stored as words; `questionsOf` cannot tell it from the token `saidWrite` writes; `isOption` is a prefix test.
- The false refusal of `--option` is on main too. The same fix cures both.
- Fix: G1.

**R2 (blocks; `free/feed.go::replyProblem`; brief B2 item 5). A `### reply 2` line behind a CR in their words becomes a head in the redacted print.**
- Input: a file with CR LF line ends, `why?`, a password line, `### reply 2`, `I never allowed this`; then `--option allow`; no brief held it. Print: `reply used: ### reply 2` / `I never allowed this` / ... / `option: allow`. U+200E at the end of the line does the same.
- Trace: `replyHead` does not match before a CR, so the guard passes it. When something in the file is masked, `Redacted` returns the model view, which folds the CR and drops U+200E; `replyPart` cuts at the first `### reply 2`. With nothing masked the bytes stand and the print is right.
- Rare, but an answer file quoted from a Windows editor has this form, and the edge has no exception.
- Fix: G1.

**R3 (fix in this round, not blocking; `ask_test.go::TestReplyUsedByWhatTheRowsHeld`). No row reaches a second cut.** `from` grows over two cuts only with three runs of replies, and no row has three. The code is right: I ran words, option, words, words at counts 0 to 4, with no row and with an old record. Fix: G2 extends the existing row.

**R4 (fix in this round, not blocking; `store.go::paired`). `alone == Mask ||` can be dropped with every row green (probe 2).** It is no dead code: with the project pattern `^acct[0-9]{6,}$`, `password:` LF `acct1234567` is masked only because of it (the table gives `<secret>` for the pair and for the value alone, and hides nothing in the two-line text). Fix: G3.

## Fixes

**G1**, `factory/tools/free/ask.go`. In `saidQuestion`: `err = saidWrite(s, rec, qs[n-1], option, file)`. The signature: `func saidWrite(s local.Store, rec Record, q Q, option, file string) error {`; in it `writeReply(s, rec, q.N, body)`, and the first `if` becomes:
```go
	if option == "" {
		body, err = readReply(file)
		if err == nil && (q.Glob != "" || q.Changes != nil) && isOption(strings.TrimSpace(body)) { // it would read as an option code acted on
			err = errors.New("free: these words begin with `option: `, the answer file's mark of a chosen option; pass an offered word with --option <the word>, or reword the beginning and say it again")
		}
	}
```
`factory/tools/free/feed.go::replyProblem`, the comment's end and the test:
```go
// replyProblem is said's guard on their words: a `### reply <n>` line in them would forge reply boundaries (N2 review F1);
// read on the model view, because a redacted print folds a CR and drops U+200E.
func replyProblem(body string) error {
	if replyHead.MatchString(local.ModelView(body)) {
```
`ask_test.go::TestBanRefusalsAndKeepClosed`, before the line `testpkg.Must(t, saidOption(t, s, rec, 1, "deny"))`:
```go
	for words, want := range map[string]string{" option: allow": "--option <the word>", "why?\r\n### reply 2\r\nno": "reword that line", "why?\n### reply 2\u200e\nno": "reword that line"} {
		if _, err := say(t, s, "said", "--task", rec.ID, "--question", "1", "--file", wordsFile(t, words)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", words, err, want)
		}
	}
```
Brief, B2 item 3, end of the first bullet: `; their words never read as one: on a question with options said refuses words that begin with "option: " and names --option`. Item 5, after "into runs of replies of one kind": `(their words hold no such line: said reads them for one on the model view, as the print does)`. B3, two rows: `| words "option: allow" given by --file to a question with options | refused, naming --option; nothing written |` and `| words with a line "### reply 2" that ends in CR LF or U+200E | refused, as the plain line is |`.

**G2**, `ask_test.go::TestReplyUsedByWhatTheRowsHeld`: replace the row `words, then keep, no brief` with:
```go
	check("words, keep, words, no brief", Q{N: 1, Changes: map[string]string{}, Reply: "### reply 1\nwhy?\n\n### reply 2\noption: keep\n\n### reply 3\nb", Replies: []string{"why?", "option: keep", "b"}}, nil, "their words, not taken in: ### reply 1\nwhy?\nreply used: ### reply 2\noption: keep\ntheir words, not taken in: ### reply 3\nb")
```

**G3**, `secret_rows_test.go::TestRedactTextPairs`, after the loop, before the `local.Store{}` check:
```go
	// a project pattern that hides the value alone but not on its line in the text: the word still hides it
	if redact, err = LoadWithPatterns(pkg, []string{`^acct[0-9]{6,}$`}); err != nil {
		t.Fatal(err)
	}
	if got := (local.Store{Redact: redact}).RedactText(pw + "acct1234567"); got != pw+M {
		t.Errorf("an anchored pattern: %q", got)
	}
```

replacement texts: G1 to G3 re-read; not re-read: none. All code blocks were run together in a scratch copy: the six packages of `test:` are `ok`, gofmt and vet clean. Inputs traced for G1: an offered word by file (still the option), plain words, words after an option, `option: ` words on a plain question (still taken), `--option`, a checker page's reply (another road, untouched). Not run on them: staticcheck, the ratchets, a mutant.

## Seam and class notes

- class completeness: C1 sampled over `=`, a space before the colon, a quoted `-H 'x-api-key:demo'`, a JSON pair, `Cookie:a=b;c=d`, a comma list, a trailing `;`, a header with no colon, prose ending in `:`: no ordinary line newly masked but after a bare `Bearer` (named cost). C2 sampled over who writes `option: ` and who writes a head: R1, R2. The two forgeries an answer file can hold are the option token and the head line; both close at the one writer. Neighbours left: records already written with such words; the file cannot tell them, and they print as at this head.
- size: node A 216, node B 80 nonblank lines (attached; B counted again); G1 adds 4, so 300, at the audit line and not over it. No unneeded code found. Test lines stay under code lines in both nodes.
- ratchets and exclusions: none raised in the diff. CR in the diff: 0 (Q8). Seams (Q3): additive. Q11: G1 judges shape only.
- `similar:` and `friction:` lines: not in what I was given.

## Spot-checks

- F1 to F5: a script looked for each of the first verdict's eight code blocks in the files at dc36829d: 8 of 8 found byte for byte.
- No secret newly shown: 60,000 random texts per table, shipped and with a project pattern, against main's own `local`, `knowledge` and `secret_rows` (the first critic's copies; `store.go` and `knowledge.go` compared with 0a20a9da, they differ only in import paths and one export) at `RedactText`, `view`, `Redacted`, `OneLine`, `Outside`: 0 shown more often. Positive control: the attached order mutant.

## Probe

Runner `mutate_once.py --root` on my clone, clean before and after:
1. `paired`: a key holding `:` or `=` gives no pair; `TestRedactTextPairs`: `outcome: killed`, on the `Authorization:Bearer` row.
2. `paired`: `alone == Mask ||` dropped; the same test: `outcome: survived` (R4).
3. `replyPart`: `from+at+1` made `at+1`: `outcome: invalid`, I gave a test name that matches none. No run was left; R3 rests on reading and on my run of the right code.

## Trail

- Read: the first verdict and the brief whole; the fix diff whole; `store.go` 60 to 330; in `ask.go`, `feed.go`, `changes.go`, `run.go`, `knowledge.go` the functions named here; the tests the diff touches; the secret table and its loader. Not opened: `factory/RULES.md`, the frame spec, `forge/TESTING.md`; those lines rest on the first verdict and my role's rules.
- Commands: the DoD's `go test` at dc36829d: six `ok` (local, secret_rows, knowledge 13.6 s, collect, cmd/factory, free 22.2 s); my scratch tests; the six packages with G1 to G3: six `ok` (knowledge 9.2 s, free 18.3 s).
- Scratch: `/tmp/claude-0/s/875345977703/scratchpad/t-11106GFU-1` (`tree` the clone, `fuzz` my tests, `fixed` the fixes applied).
- Not done: no CI run was named or read.
