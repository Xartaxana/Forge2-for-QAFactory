# Review t-11045VCS: `knowledge.Redacted`, a token on the line after its word

Diff: origin/main...a7dc03b5 (branch `w/t-11045VCS`, two files). Spec: `forge/specs/20261225-mask-line-after-brief.md` and the dispatch's edges.
T = the 24-character sample token, H = `hunter2hunter2`, K = an `AKIA` key id with U+200B in its middle.

**Verdict: blocker. Blocking findings: 3 (F1, F2, F3); F4 is fixed in the same round.** `failure_class: spec`: F1 and F2 follow the brief's section 3 as written, and the branch F3 is best fixed by removing was ordered there.

## Verdict lines

- K1 rows and edges: blocker -- the 20 rows pass, but the edge "a piece not found masks to the end" does not hold in the result (F1), and three line ends the model view folds are not read alike (F2).
- K2 floor and leak: blocker -- the floor (never more than today) holds: 0 hits in 150,000 texts with harder fragments, and by argument. The other half, never showing what the one-line reading hides, fails with the shipped table (F1).
- K3 tests: fit_with_fixes -- 2 of 3 mutants killed; the fail-closed mutant survives, and the seeded probe checks only the floor (F4).
- K4 size: blocker -- CI is red on `hiddenSpans`; one branch of 11 lines can go with no row lost (F3).
- K5 the mask word: fit -- `marker` is unexported and outside owns, the comment names its home, and a drift reds the rows.
- K6 the brief's rule: fit_with_fixes -- the look-alike limit and the section 5 limits are honest and measured; the "covers" clause and the "one changed run" clause of section 3 need amending (F1, F3), and the U+00A0 limit needs naming (O1).
- K7 list for the pull request: fit -- below.
- Tests (standing): fit_with_fixes -- F4. Expected values come from the brief; no duplicate row; +62 test lines against +101 code lines, nonblank.
- One road: fit -- one masker, no language, project or case named in code; project patterns pass through the same `s.Redact`.
- Factory node: fit -- `project differs:` and `free agent:` are answered; harness: package-internal Go, no harness is read.
- otherwise: fit_with_fixes -- cases tried: line end U+001C to U+001E (F2); separator U+00A0 (O1); a piece not found (F1); another mask word (whole text or one run, never shown); an unknown secret shape (shown as it is, as today).
- VARIETY: fit -- nothing blocks, asks or refuses on an unknown value.
- Architecture: fit -- AR-15 (one secret table) is untouched: no second table and no data row. The report names the invariants in words.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the common head and tail scan at knowledge.go:1005-1014 repeats `local/store.go:69-75` (`RedactJoined`); F3 removes it. `masked` resembles the merge in `secret_rows.go::redact`, but that one is unexported and merges regexp hits before masking, so it is no reuse candidate inside owns.
- CODE QUALITY: blocker -- `hiddenSpans` is over both CI limits (F3). No function over 60 lines or 3 nesting levels.
- Ratchets: no row added or raised. Universality exclusions: none in the diff.
- class completeness: axes walked: line-end kind, separator kind, zero-width split, several hits, repeated content, literal mask word, another mask word, header plus pair. Neighbours: `OneLine` (fixed through `Redacted`), `view`'s other doors, `local.Store.Check`, `RedactText` callers (open, K7).

## Findings

**F1, blocks. `factory/tools/knowledge/knowledge.go:975-980`: a token both rules say to hide is printed raw.** Shipped table:

```
in     K+" a\u200bb\nBearer\n"+T+"\n"+K
today  "<secret> ab\nBearer\n"+T+"\n<secret>"
new    "<secret> ab\nBearer\n"+T+"\n<secret>"      T raw
line   "- <secret> ab <secret> <secret>"
```

The same happens with `password:\n`+H. Trace:
1. `RedactJoined` replaces one run from the first hit to the last and drops the zero-width character between them, so today's kept piece `" ab\nBearer..."` is not in `base`.
2. `hiddenSpans(base, today)` fails closed: one span to the end of the text.
3. `covered` is then true for every one-line span, and `Redacted` returns `today`, which does not hide that span.

So the fail-closed span is used as proof that today's value is safe. In a fuzz of 150,000 texts, 47 showed a sample the one-line reading hides. Surface: spans rebuilt from a redaction that dropped characters. Neighbours: the same key without `a\u200bb` is masked correctly; a test double with its own mask word leaks the same way.

Fix: trust `was` only when it reproduces today's value.

```go
		exact := masked(base, was) == today // else a piece was not found, and was hides more than today does
		covered := func(a maskSpan) bool {
			return exact && slices.ContainsFunc(was, func(s maskSpan) bool { return s.from <= a.from && a.to <= s.to })
		}
```

Section 3 of the brief needs the same words: today's value is returned when `S` covers `L` **and `S` reproduces today's value**. Cost: in such texts more is masked than strictly needed (the input above becomes `<secret>`).

**F2, blocks. `knowledge.go:971`: U+001C, U+001D and U+001E are not read as line ends.** `"Bearer\x1c"+T` comes back unchanged, T raw, from `Redacted` and from `OneLine`. `local.ModelView` folds these three to `\n`, but `strings.Fields` does not split on them, so the "one-line" reading still has a line end. Section 6 says the line ends the model view folds are read alike. The neighbours CR, VT, U+0085 and U+2028 are masked correctly. Fix:

```go
		line := lead + strings.Join(strings.FieldsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || r >= 0x1c && r <= 0x1e }), " ")
```

**F3, blocks. `knowledge.go:1005-1015`: CI of a7dc03b5 is red on `hiddenSpans`.** `go-cognitive`: `new: 17 knowledge hiddenSpans`. `go-crap`: `crap 20.422528 > 20 (complexity 14, covered 17/25)`. The branch for "another mask word" serves only test doubles, since `secret_rows` writes one marker; no row covers it, and it repeats `RedactJoined`. Remove it and keep the fail-closed way:

```go
	if len(pieces) == 1 || !strings.HasPrefix(reading, pieces[0]) {
		return []maskSpan{{0, len(reading)}}
	}
```

The function's comment then ends: "A piece not found hides the rest of the reading, and a redaction with no mask in it (a redactor with another word) hides it whole." The dispatch's edge "another mask word is one changed run" has to be dropped by the Lead. My hand count of the result is cognitive 11, cyclomatic 8; the tool itself was not run on it.

**F4, fix before merge (not blocking alone). `factory/tools/knowledge/knowledge_test.go`: the fail-closed path has no killer.** The mutant that returns the spans without the tail survives. Add two rows (both red on a7dc03b5):
- `K+" a\u200bb\nBearer\n"+T+"\n"+K` -> `"<secret>"` (source: section 3, a piece not found masks to the end). By trace this row also kills the surviving mutant.
- `"Bearer\x1c"+T` -> `"<secret>"` (source: section 6).

In `TestRedactedNeverShowsMore`, add the fragments K and `a\u200bb`, and for a text whose model view holds `\n` also require: a sample absent from `view(s, lead+strings.Join(strings.Fields(text), " "))` is absent from `Redacted(s, text)`. On a7dc03b5 this finds 5 of 20,000 texts. K is built from parts for the commit scanner.

## K2: why the rest holds

- Greedy search can place a middle piece too early, inside a hidden value (the builder's doubt). Then a byte is shown by position that the reading hides there, but its content is a piece that reading shows anyway.
- A byte written by `masked` lies outside both span sets, so a whole token shown there is inside a kept piece of both readings. The only escape is the early return of `today` when `was` does not reproduce it: F1.
- `onText` cannot lose a word: both sides hold the same words in one order.

## K4: what can go

- The branch in F3: 11 lines, no row lost.
- F1, F2 and F3 together: +92 nonblank code lines instead of +101.
- Tried and not recommended: mapping `onText` by counting non-space characters (same line count, other output on adjacent masks); dropping `covered` for a plain comparison with `today` (changes today's value on adjacent masks).
- The rest is needed while the redactor returns only a string. A redactor that returned its spans would remove `hiddenSpans`; that is outside this node's owns.

## K7: for the pull request text

Covered through `knowledge.Redacted` (6 sites):
- `factory/tools/free/state.go:314` (saved question) and `:316` (why it stopped)
- `factory/tools/free/ask.go:164` (reply line), `:619` and `:633` (question texts)
- `factory/tools/free/free.go:393` (resumed words)

Covered through `knowledge.OneLine`, which already caught the plain pair and now also catches a header line that ends in the word (`Authorization: Bearer`, then the token):
- `factory/tools/free/state.go:339, 441, 518, 530, 579, 581, 593, 648`; `factory/tools/free/ask.go:336`
- `factory/tools/journal/account.go:35`; `factory/tools/dashboard/testing.go:138, 227, 303, 695`

`origin/w/story-flow` adds a caller, `factory/tools/free/story_rows.go:40`; it is covered once both land.

Stays open. Proposed as one node, "secret masker: remaining readings"; the Lead of this session opens it and gives the id:
- `Authorization:` (or another header name), then a bare value on the next line.
- O1: a word and token on ONE line with a non-breaking space between (`"Bearer\u00a0"+T`): `Redacted` shows it, `OneLine` masks it. The edge "today's value when there is no line end" asks for this, so it is not a builder defect.
- `view`'s other doors: `Outside`, `Quoted`, `flat`, `viewed`, the rows and the index.
- `local.Store.Check`: a pair split over two lines is stored.
- Direct `RedactText` callers: 28 lines outside tests.

## Checks

- replacement texts: F1, F2, F3, F4 re-read; not re-read: none. F1 to F3 were run together in a scratch copy: `knowledge`, `free`, `journal` and `dashboard` green, fuzz 0 hits on both halves. The F4 tests were red on a7dc03b5 and green on an earlier variant of the fix (F2 as given, F1 as a plain comparison with `today`), and `TestRedacted*` with them is green on the final one.
- `similar:` holds, except that it calls `RedactJoined` different while `hiddenSpans` copies its scan (F3). `friction:` n/a holds.
- Builder's claims: 6 `Redacted` sites and 28 `RedactText` lines reproduced. Red-before is an assertion failure, not an import error. No file of `factory/tools/free` is in the diff; its tests are green in the scratch copy with the fixes.
- Hygiene: no CRLF in either file before or after; no Cyrillic in the diff or the commit messages (code-point count 0; positive control 21).

## Probe

Runner: `python -B forge/tools/mutate_once.py --root /home/user/wt/t-11045VCS --package tools/knowledge --target factory/tools/knowledge/knowledge.go`. Unmutated control: `ok factory/tools/knowledge 2.285s`; the runner's own control passed each time.

1. `return append(spans, maskSpan{at, len(reading)})` -> `return spans`, `TestRedactedNeverShowsMore`: `outcome: survived` (F4). The row table was not run on this mutant: the limit is 3 runs.
2. `masked(base, append(was, added...))` -> `masked(base, added)`, `TestRedactedLineAfter`: `outcome: killed` (rows 14, 17 to 20).
3. `if i == len(pieces)-2 {` -> `if i < 0 {`, `TestRedactedLineAfter`: `outcome: killed`.

`git status --porcelain` printed nothing after each run and at the end.

## Trail

- Read: the brief; the three builder reports; the whole diff; `local/store.go` 25-175; `secret_rows.go`; `secret-patterns.yaml`; `view` and its neighbours in `knowledge.go`; `factory/RULES.md` 79-107; `forge/TESTING.md`; AR rows of the frame spec by grep only.
- Scratch: `/tmp/claude-0/s/839847990649/scratchpad/t-11045VCS-critic` (copy of `factory/`, fuzz test, fix variants).
- CI of a7dc03b5, finished: `quick-c failure` (go-cognitive), `go-cover failure` (go-crap), `all-green failure`; every other job `success`.
- Not done: no live `factory free status` run; the CI ratchets were not run on the proposed fix.
