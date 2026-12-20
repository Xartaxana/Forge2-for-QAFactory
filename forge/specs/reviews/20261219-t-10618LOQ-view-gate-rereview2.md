# Re-review 2 t-10641LOQ: R1, R2, N1e fix round (w/t-10618LOQ, f87e4ee9 over e4e237cc)

critic: t-10641LOQ. Tree: /home/user/wt/t-10618LOQ, HEAD f87e4ee9, `git status --porcelain` empty before the first mutant and after the last. Scope: the fix diff against R1, R2 and N1e of re-review t-10632LOQ (non-goals of the brief).

## Verdict lines
- overall: fit_with_fixes -- 0 blocking findings; R1, R2, N1e fixed; finding 1 (an innocent zero-width character between two hits is dropped; the commit's sentence claims more) does not block.
- R1 install report fails closed (cmd/factory/project.go:50-66): fit -- fixed. `installRedactor` returns a withholding function on a `filepath.Abs` or `secretrows.Load` error, never nil; `report` still exits 1. Probe M1 (withholding function -> `return nil`) killed: the report printed the zero-width-split stored key whole with the table removed.
- R2 cost (local/store.go:45-52, knowledge/knowledge.go:891-899): fit -- fixed. Counted with a counting redactor (Trail 3): plain text Check 1 run, view 1 run; LRM text 2/2; ZWSP text 2/2; LRM+ZWSP 3/3. A differing form is never skipped: probe M2 (`i == 1 && form == value` -> `i == 1`) killed (CR, LS, VT, split key accepted). Go precedence read: `&&` binds before `||`, so the condition is the two pairs as written. Builder's timing numbers (2.58 -> 0.79 s) not re-measured: estimate, not verified; the run counts carry the claim.
- N1e RedactJoined (local/store.go:56-123, knowledge.go:898, project.go:65): fit_with_fixes -- the key split by U+200B, U+2060, U+FEFF, U+00AD is redacted at the view and the install report; no shown secret left whole on any probed input; no innocent text replaced by the marker; finding 1. Probe M3 (`t = i + to - n` -> `t = i`) killed (`<secret>Q` left).
- tests (Q5): fit -- 3 of 3 mutants killed; TestViewJoinsZeroWidthKey has one row per zeroWidth member, exact expected value with Thai U+200B kept (`expected from:` the Lead's edge and N1e); TestInstallReportRedactsStoredKey keeps one world and adds the U+200B case and the table-removed case (R1), each a door case; no duplicate row (knowledge rows guard the view, install rows the report: two doors); no new file; R2 has no row and needs none (no door behaviour changes; a run count would be a pin on a measured constant).
- cognitive / size: fit -- RedactJoined 22 lines, shownAt 21 lines, nesting 3 levels in shownAt (for / if / if), at the limit not over; joined 14 lines.
- one road: fit -- no language, project or host branch; Thai and Khmer appear only in comments and the test's data; one zero-width set (`zeroWidth`) used by Check and RedactJoined.
- factory node: n/a -- bug-factory fix round under L-521LOQ, no node text.
- VARIETY: fit -- an unknown character is kept and shown; a load failure withholds and names the error, no silent default, no hand-off.
- architecture: fit -- the commit names AR-15 (one table, one zero-width set) and AR-27 (Check judges every differing form); producer Check (refuses on joined) and reader view/report (redact on joined) walked both ways: Check refuses the split key, LRM+ZWSP key, soft-hyphen+BOM key (Trail 3), the view redacts each.
- DUPLICATION AND CONSISTENCY: fit -- none found: grepped `for (head|i|p) < len(x) && \1 < len` over factory (1 hit, store.go:71 itself = positive control), `commonprefix|common head` (only the new comment), `0x200B` outside tests (store.go:122 only). `joined` replaces the old `strings.Map(dropZeroWidth, ...)`; ModelView's switch and zeroWidth stay two sets in one file by the Lead's edge (judged by the earlier review).
- CODE QUALITY: fit -- no function over 60 lines or 3 levels, no dead branch (`out == j` early return is a shortcut equal to the general path: head = len(j), empty run), gofmt clean, CRLF 0 in the diff, Cyrillic 0 in the diff and commit (control "абв" = 3).
- ratchet rows: none changed.
- class completeness: every door that prints stored text walked (Seam notes): the knowledge view family (Quoted, quoted, field, viewAll, Redacted, Outside) all through `view`; the install report through installRedactor; storeAction's warn (project.go:137) gets errors already built with `quoted(s, ...)` (knowledge.go:237) under the store's table, so it is joined-redacted at the producer; record/details.go:21 briefText withholds any non-printable rune (U+200B, U+2060, U+FEFF, U+00AD are Cf, `unicode.IsPrint` false); collect.go:103 Checks before writing; free/run.go:384 runner.log lines come from the same refusal builders. No sibling left.

## Findings
1. (does not block; local/store.go:70-77, commit text) Two hits in one text form ONE changed run, so every innocent zero-width character between them is dropped from the shown text. Input: split key + " " + Thai with U+200B + " " + split key -> view `<secret> <Thai without its U+200B> <secret>` (Trail 3, row "thai between"); also `mid\u200btext` between two hits -> `midtext`. No secret leaks and no innocent letter is replaced; the code comment names it, but the commit's line "shown text unchanged where no hit (the Lead's edge)" claims more than the body does (text between two hits is no hit, yet changes). Fix, the Lead's choice: (a) narrow the commit/comment sentence to "outside the span from the first to the last hit" and accept it as a named limit; or (b) map hits one at a time, e.g. re-run RedactJoined on the inner span shown[from':to'] after locating the first hit's end by redacting the joined prefix incrementally. Severity: not blocking; display-only word breaks inside a text that already holds two secrets.

## Proposed battery row
forge/batteries.json, generic encoding: "a character a judging form drops sits between two hits of a span-less redactor (it must stay shown)". The battery as given has no row for a multi-hit text; finding 1 is that edge.

## Seam and class notes
- The install redactor is `RedactJoined(load(m))` with no ModelView step: RedactJoined alone leaves an LRM+ZWSP split key whole (Trail 3, `redactjoined` column of row "lrm+zw"). It holds because every stored name in an install refusal is built with `quoted(local.Store{}, ...)`, whose `view` applies ModelView even with a nil table (N6d: refusals echo stored names on one view form). A future refusal that echoes a stored name outside `quoted` would reopen it; named, not a defect of this diff.
- The marker is opaque to RedactJoined (span by byte diff). A marker that shares the secret's head or tail only moves the run's edges; the output's non-zero-width bytes always equal Redact(joined) exactly (probe: a marker keeping the key's first 12 chars shows those 12 chars plus the U+200B, which is what the table itself chose to show).
- A greedy token row absorbs a word glued by a zero-width character: bearer + 24-char token split by U+200B + U+200B + "hello" -> `<secret>` whole. That is the model's reading (one token), the same as Check; not innocent text by the joined form.
- installRedactor loads the table of the not-yet-verified package (unchanged seam from re-review t-10632LOQ).

## Spot-checks
- "plain text costs one table run": counted, 1 Check run and 1 view run on 10 x "word " (positive control: LRM text counts 2).
- "Thai U+200B text unchanged": probe Quoted and Redacted of Thai = input bytes; Thai on both sides of one hit keeps its U+200B.
- "R1 names the load error": test row 2 wants `reason withheld: secret-patterns.yaml`; M1's red shows nil would print the key.
- "invalid bytes mapped back byte for byte": RedactJoined("\xff" + split key + "\xfe") = `\xff<secret>\xfe`; the view prints U+FFFD for them (ModelView's strings.Map, unchanged line); Check refuses non-UTF-8 before any form.

## Probe (runner `python3 -B forge/tools/mutate_once.py --root /home/user/wt/t-10618LOQ`, control green inside each)
- M1 project.go withholding function -> `return nil`, `--package cmd/factory`, TestInstallReportRedactsStoredKey: outcome: killed (case 2: the report printed the key split by U+200B whole).
- M2 store.go `if i == 1 && form == value || ...` -> `if i == 1 || ...`, `--package tools/local`, TestCheckJudgesModelView: outcome: killed (`CR accepted`, `LS accepted`, `VT accepted`, `split key accepted`).
- M3 store.go `t = i + to - n` -> `t = i`, `--package tools/knowledge`, TestViewJoinsZeroWidthKey: outcome: killed (4 rows, `<secret>Q`).
- After: `git status --porcelain` empty.

## Battery
- magnitude: empty -> "" (view, Check nil); one key alone -> `<secret>`; very large: builder's 1 MiB timing, not re-measured (estimate, not verified); run counts above.
- nesting: n/a, flat text.
- encoding: invalid bytes kept byte for byte by RedactJoined; BOM and soft hyphen inside a key redacted and refused; CRLF via ModelView (unchanged).
- empty or absent input: empty text, zero-width-only text (unchanged), absent table (R1 withheld).
- broken input: truncated UTF-8 refused by Check (unchanged line); invalid bytes in shown text mapped.
- limits: no limit added.
- path with a link: n/a to this diff; installRedactor resolves `root` with filepath.Abs as before, install.Run resolves its own.

## Trail
1. Read: the brief; re-review 20261219-t-10618LOQ-view-gate-rereview.md; the hand-back n1c3; `git diff e4e237cc..f87e4ee9` and the commit message; store.go 1-150; knowledge.go 120-165, 230-240, 790-960; project.go 28-66, 125-140; record/details.go 10-40; free/brief.go 420-436; free/run.go 375-390; collect.go 95-110; data/secret-patterns.yaml rows aws-key-id and bearer-token; mutate_once.py arguments.
2. DoD `cd factory && go test -count=1 ./tools/local/ ./tools/knowledge/ ./cmd/factory/ 2>&1 | tail -4`: `ok factory/tools/local 0.027s` / `ok factory/tools/knowledge 0.672s` / `ok factory/cmd/factory 1.208s`.
3. Probe by `go test -overlay` from scratchpad/t-10641LOQ-1 (no file in the tree), shipped table, keys built in code: two hits, whole+split, alone, zero-width around, invalid bytes, Thai+key, Thai between two keys, bearer split, bearer + glued word, a 12-char key-like innocent text (unchanged), a literal `<secre`+U+200B+`t>` (unchanged), Thai, zero-width only, empty, LRM+ZWSP, soft hyphen+BOM; a prefix marker and a near-key marker; run counts for R2; Check on the split, whole and LRM+ZWSP key (all `secret detected`).
4. Hygiene: CRLF count 0; Cyrillic count 0 (control 3); `gofmt -l` empty; grep commands of the DUPLICATION line.
