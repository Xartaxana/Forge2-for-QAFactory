# Re-review t-11045VCS: fix diff a7dc03b5..baf01c4b

Branch `w/t-11045VCS`, two files. Against: F1 to F4 of `20261225-t-11045VCS-mask-line-after-review.md`, and F5 of the brief.
T = the 24-character sample token, H = `hunter2` twice, K = an `AKIA` key id with U+200B in its middle.

**Verdict: fit_with_fixes. Blocking findings: 0. One fix for the same round: G1 (too much is masked, nothing leaks).**

## Verdict lines

- F1: fixed: `factory/tools/knowledge/knowledge.go:975-978` (`exact`). The counter-example and its `password:` twin give `<secret>`; 0 leaks in 400,000 texts.
- F2: fixed: `knowledge.go:971`. U+001C, U+001D and U+001E between word and token are masked, in `Redacted` and `OneLine`.
- F3: fixed: `hiddenSpans`, `knowledge.go:1001-1008`. The copied scan is gone; no mask word, or a first piece that does not start the reading, hides the whole reading. CI is green on it.
- F4: fixed: `knowledge_test.go`, rows 21 and 22 and the two-sided probe. Three mutants of the new behaviour are killed.
- F5: fit_with_fixes: the guard is right and a text with no secret comes back byte for byte. One case breaks "today's value returns whenever the one-line reading adds nothing": G1.
- Tests: fit_with_fixes -- the new rows kill; G1 needs one row. Expected values come from the brief; no duplicate row; 67 nonblank test lines against 92 code lines (builder's count).
- One road: fit -- no language, project or case is named in the diff.
- Factory node: fit -- `project differs:` and `free agent:` as in the brief's section 6; harness: package-internal, none is read.
- otherwise: fit_with_fixes -- cases tried: separators U+3000, tab, VT, FF, U+0085, U+2028 (white space, read alike), U+001F and NUL (dropped by the model view, as today); a kept piece not found (G1).
- VARIETY: fit -- nothing blocks, asks or refuses.
- Architecture: fit -- the secret table (AR-15) is untouched; `view` is untouched.
- DUPLICATION AND CONSISTENCY: fit -- the copy of `RedactJoined`'s scan is removed. None found otherwise: the builder's grep for `FieldsFunc` and `0x1c` names only `local/store.go::lineEnds`, unexported and with another job.
- CODE QUALITY: fit -- `gocognit` v1.3.0: `hiddenSpans` 11, `Redacted` 8; no function over 60 lines or 3 nesting levels.
- Ratchets: no row added or raised. Universality exclusions: none.
- class completeness: axes walked: line-end kind, separator kind, zero-width split, literal and torn mask word, invalid UTF-8, several hits, one-line texts. Neighbour: `OneLine`. The first verdict's sibling list stands.

## Finding

**G1, fix in this round, does not block the merge. `knowledge.go:973-981`: text today's value shows is lost although the one-line reading hides nothing more.** Shipped table:

```
in     K+" a\u200bb and the  rest "+K+" end"      (one line, a doubled space)
today  "<secret> ab and the  rest <secret> end"
new    "<secret>"
```

The same happens with `\n` in place of the doubled space, and in `OneLine`. With single spaces the result is today's value.

Trace: `RedactJoined` replaced one run from the first key to the second and dropped the U+200B between them, so the kept piece is not in `base`. `was` then hides to the end and `exact` is false. The one-line view failed to align the same way, so its spans run to the end too. Nothing is covered, and the merged spans hide everything.

Why it does not block: it errs toward masking, and it needs two split keys with another zero-width character between them. The F1 wording of the brief permits it, and the first verdict named the cost. F5 widened it from texts with a line end to one-line texts, and the dispatch's edge asks for today's value here. It is a real loss of the person's words: `free.go:393` stores the result.

Fix, replacing lines 973-974 and 979:

```go
		was, across := hiddenSpans(base, today), view(s, line)
		added := onText(base, reading, hiddenSpans(reading, across))
```
```go
		same := lead+strings.Join(strings.Fields(today), " ") == across // the one-line reading hides nothing more
		if !same && slices.ContainsFunc(added, func(a maskSpan) bool { return !covered(a) }) {
```

It is safe: what returns is today's value, and its words are exactly the words the one-line view shows. F1's own case still gives `<secret>`, since there the two differ.

Row for `TestRedactedLineAfter`, after row 21 (then run `gofmt -w`, the comment column moves):

```go
		{K + " a\u200bb and the\nrest " + K + " end", "<secret> ab and the\nrest <secret> end"}, // the one-line reading hides nothing more
```

Sentence for the brief's F1 bullet: "Today's value also returns when its words, joined by one space after the lead, equal the one-line view: then that view hides nothing more."

Measured in a scratch copy: the row is red on baf01c4b (`"<secret>"`) and green with the fix; the 400,000-text fuzz stays at 0 leaks; the six packages are `ok`; `Redacted` goes from cognitive 8 to 9.

## Sibling question: do the six callers' prints change on a text with no secret?

By a run: no, with one named look-alike. A scratch test drove all six sites with the shipped table, once with baf01c4b and once with the second view switched off (today's behaviour): `askedText`, `askText` alone and beside the list, `factory free status` for `why it stopped` and for the question, and `resume --file`.

- 11 texts with no secret gave identical output at all six sites. They held doubled spaces, U+00A0, U+3000, U+2028, an indent, CR LF, U+200E, U+200B, U+00AD, U+001C, Thai, an invalid byte and a literal `<secret>`.
- Positive control: `"Bearer\u00a0"+T` differs at all six (`<secret>`), as intended.
- The look-alike: `"password\u00a0: obligatoire sur la page"` now prints `<secret> sur la page` at all six. French typography puts U+00A0 before a colon. With a plain space today's masker already gives the same, so this is the brief's named limit (section 2), now reaching U+00A0. Name it in the pull request text.
- Repository prose, 1,229 paragraphs of 60 `.md` files in 4 forms (as is, one line, doubled spaces, U+00A0): 0 differences from today.

## Runs

- Narrow run in `/home/user/wt/t-11045VCS/factory`, the dispatch's command: six `ok` lines (knowledge 3.472s, free 20.601s, journal 1.802s, dashboard 3.289s, secret_rows 1.288s, local 0.026s).
- Fuzz, 400,000 texts of 1 to 12 fragments, 6 samples, own seed. The one-line view hid something in 170,533 of them.
  - sample shown that today's view hides: 0
  - sample shown that the one-line view hides: 0
  - neither view hides anything, yet the text changed: 0
  - the one-line view is unchanged, yet the result is not today's: 0
  - the text is its own one-line reading, yet the result is not today's: 0
  - one-line texts that differ from today: 224; with G1's fix 151
- `OneLine` against its form on main, 60,000 texts: 242 differ, 0 show T where main hid it. Its existing rows are green in the narrow run.

## CI of baf01c4b

`gh api "repos/Xartaxana/Forge2-for-QAFactory/commits/baf01c4b5311d974187a023cdcd5e36ce3f57778/check-runs?per_page=100"`, last read 05:40 UTC:

- `go-cognitive`: green (job `quick-c`, log `cognitive: 0 findings`, `ok   go-cognitive`). Red on a7dc03b5.
- `go-crap`: green (job `go-cover`, log `go-crap: 0 findings`, `ok   go-crap`). Red on a7dc03b5.
- Also `success`: list, compare, both builds, both install-smoke jobs, go-windows, go-race, go-staticcheck, go-crap4go, quick-a, quick-b.
- Still `in_progress`: `suite`. `all-green` was not listed yet. The Lead reads both before the merge; G1's commit starts a new run.

## Probe

By hand in scratch copies, as the dispatch orders (no mutation tool). Unmutated control `-run TestRedacted`: `ok factory/tools/knowledge 3.187s`.

1. `exact` dropped from `covered`: killed, row 21.
2. Guard back to "the text has a line end": killed, row 23 and the seeded probe (14 texts).
3. U+001C to U+001E dropped from the split: killed, row 22.

Each kill is an assertion failure. The reviewed worktree was not touched: `git status --porcelain` prints nothing.

## For the pull request text

Covered through `knowledge.Redacted`, 6 sites:
- `factory/tools/free/state.go:314, 316`; `factory/tools/free/ask.go:164, 619, 633`; `factory/tools/free/free.go:393`

Covered through `knowledge.OneLine`:
- `factory/tools/free/state.go:339, 441, 518, 530, 579, 581, 593, 648`; `factory/tools/free/ask.go:336`
- `factory/tools/journal/account.go:35`; `factory/tools/dashboard/testing.go:138, 227, 303, 695`

`origin/w/story-flow` adds `factory/tools/free/story_rows.go:40`, covered once both land.

Now also masked: a word and its token on one line with U+00A0 or another Unicode space between (the first verdict's O1, closed by F5), and with U+001C to U+001E between.

Named limit: an ordinary sentence after `password:` is judged as on one line, now with U+00A0 too.

Stays open, the node "secret masker: remaining readings" proposed in the first verdict (the Lead of this session opens it and gives the id):
- `Authorization:` or another header name, then a bare value on the next line
- `view`'s other doors: `Outside`, `Quoted`, `flat`, `viewed`, the rows and the index
- `local.Store.Check`: a pair split over two lines is stored
- direct `RedactText` callers: 28 lines outside tests

## Checks

- replacement texts: G1 re-read; not re-read: none.
- `similar:` and `friction:` of the builder hold against the diff.
- The builder's estimate that both CI checks pass is confirmed by CI. His 200,000-text run was not repeated; the fuzz above stands in its place.
- The seeded probe builds its line with `strings.Fields`, not as `Redacted` does (the brief's words). It has no U+001C to U+001E fragment, so the two are equal on its texts: no fix asked.
- Hygiene: 0 CR and 0 Cyrillic characters in the diff; the commit message is English.

## Trail

- Read: the first verdict, the brief, the builder's round 3 report, the whole fix diff, `knowledge.go` 895-1090, `local/store.go` 60-175, `secret_rows.go` 1-140, `secret-patterns.yaml`, the six call sites.
- Scratch: `/tmp/claude-0/s/839847990649/scratchpad/t-11045VCS-rr1` (`factory` with the added tests, `mainver`, `m1` to `m3`, `fix`, `fuzz.log`, `corpus.log`, `factory.out`, `mainver.out`).
- A hook refused one command, a `git checkout` inside a scratch clone, before anything ran; plain folder copies were used instead.
- Not done: the CI jobs `suite` and `all-green` were not seen finished; no run of the built `factory` program, the callers were driven through the package's own `Run`.
