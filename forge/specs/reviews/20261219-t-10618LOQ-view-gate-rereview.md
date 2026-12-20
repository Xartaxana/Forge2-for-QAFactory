# Re-review t-10632LOQ: N1c fix round (w/t-10618LOQ, e4e237cc over 827cd97f)

critic: t-10632LOQ. Tree: /home/user/wt/t-10618LOQ, HEAD e4e237cc, `git status --porcelain` empty before the first mutant and after the last.

## Verdict lines
- overall: fit_with_fixes -- 0 blocking findings; findings 1-6 of t-10622LOQ fixed; R1 (named fail-open) and R2 (cost) do not block; node N1e proposed.
- F1 Check raw OR view (local/store.go:39-49): fit -- fixed. Check judges `value`, `ModelView(value)` and the zero-width-free view; LRM+bearer and U+2066+bearer are refused, an innocent LRM is accepted (probe, Trail 3, shipped table). Probe M1 (raw form dropped) killed.
- F1 class sibling, knowledge view raw first (knowledge/knowledge.go:890-892, :931-935): fit -- fixed. `view` = `RedactText(ModelView(RedactText(text)))`; `Quoted("x\u200ebearer ...")` = `x<secret>`; `Redacted` still returns her bytes when nothing matches (it compares with `local.ModelView(text)`, which equals the view when neither redaction changed anything). Probe M2 killed.
- F2 / N1d zero-width form (store.go:44, :52-60): fit -- fixed. `dropZeroWidth` (U+00AD, U+200B, U+2060, U+FEFF) is used by Check only; ModelView and every shown text are unchanged (diff: ModelView untouched); Thai text with U+200B accepted (test row and probe). Residual on shown text: proposed node N1e below.
- F3 / N6e install report redactor (cmd/factory/project.go:50-57): fit_with_fixes -- fixed, with a named fail-open (finding R1, does not block). Probe M3 (redactor not installed) killed.
- F4 `modelView` forwarder (knowledge.go): fit -- fixed; `grep -rn "modelView\b\|modelView(" factory --include=*.go` 0 hits; positive control `grep -rnic "modelview("` tools/knowledge = 2 (the two `local.ModelView` calls).
- F5 LF row (local/store_test.go:224): fit -- fixed; the row is cut, finding 1's rows added.
- F6 AR-n naming: fit -- fixed; the commit names AR-15, AR-9, AR-27; the fix touches the same three (AR-27 now holds: a raw-only match no longer passes).
- tests (Q5): fit -- 3 of 3 mutants killed; each new row guards its own case arm (the 4 zero-width rows each kill a dropped `case` member; LRM and RLI rows are the two bidi ranges); expected values sourced in `expected from:` lines; no duplicate row; no new file.
- cognitive check, base vs head: fit -- equal: `go_checks.py cognitive` prints `cognitive: 2 findings` on both base 827cd97f and head; both lines are gocognit `some packages have type errors` warnings (local go1.24.7 against `go 1.26.0` in factory/go.mod), no function over the ceiling 15 on either. Direct scores, base -> head: `(Store).Check` 3 -> 5, `installPackage` 1 -> 4, `Redacted` 1 -> 1, `dropZeroWidth` new 1. The red is the environment; CI decides.
- one road: fit -- no language, project or host branch; the Thai/Khmer mention is a comment; one table (AR-15).
- factory node: n/a -- bug-factory fix round (L-521LOQ), no node text.
- VARIETY: fit -- an unknown character is kept and judged on every form; no default, no hand-off.
- architecture: fit -- AR-15, AR-9, AR-27 named and walked (producer Check / reader every door's view, both ways, positive control = the probe rows).
- DUPLICATION AND CONSISTENCY: fit -- none found: grepped `ModelView(`, `modelView`, `0x200B`, `0xFEFF`, `func view` over factory; `dropZeroWidth` and ModelView's switch are two drop sets in one file by the Lead's edge (judged only vs shown), not a second implementation.
- CODE QUALITY: fit_with_fixes -- no function over 60 lines or 3 levels, no dead branch; CRLF 0 in all six files; Cyrillic 0 in the diff and the commit (control "абв" = 1). Finding R2 (cost of three table runs, does not block).
- ratchet rows: none changed.
class completeness: the raw-vs-view axis walked over Check, view, field, quoted, viewAll, Redacted, Outside (knowledge.go:890-985, all through `view`); the drop-set axis walked over Check (fixed) and the shown text (node N1e); every install-time print walked (`report(..., nil)` sites: rows.go, exit_cli.go, main.go:86 print argv or package errors, no stored text; install swap.go:116 CheckWork is the only stored-text refusal of install).

## Findings
R1. (does not block; cmd/factory/project.go:51-55) The nil fallback is a FAIL-OPEN, named: when `filepath.Abs` or `secretrows.Load` fails, `redact` stays nil and `report` prints the Run error unredacted. Scenario: a package whose digest the operator approved but whose `data/secret-patterns.yaml` is absent or invalid (`readTable` errors), plus a session-written `secret_patterns.AKIA...` row in knowledge.yaml: install reaches CheckWork (swap.go:116) and prints the joined key whole. Not a regression (base printed it unredacted always) and reachable only on a defective approved release; storeAction does not share it (openStore returns the Load error before any stored text is read). Fix (the Lead's choice): on a Load error, redact with a function that withholds the message and names the load error, e.g. `func(string) string { return "install refused; reason withheld: " + loadErr.Error() }`; or a row in TestInstallReportRedactsStoredKey's world with the table removed. Severity: not blocking because no stage stops and the exposure needs a broken release.
R2. (does not block; local/store.go:44, knowledge/knowledge.go:891) Every Check now runs the table three times and every view twice, also when the forms are equal. Measured once each with the shipped table, 1 MiB of `word `: Check 0.95 s (base) -> 2.41 s (head); 1.2 MB of mixed LRM/CR/ZWSP text: Check 1.18 -> 2.93 s, view 1.16 -> 3.08 s (Trail 4). Fix: skip a form equal to one already judged (`v == value`, `zw == v`); plain text then costs one run, as at base.

## Proposed node
- N1e "a stored zero-width-split key prints whole at the doors", owner the Lead (under L-521LOQ). Check now refuses it, but a session-written knowledge.yaml row is parsed with `local.Store{}` (CheckWork) and shown through `view`, which keeps U+200B: `Quoted("<an AKIA prefix and 8 Q>\u200bQQQQQQQQ")` = the key whole (probe, Trail 3); the install report prints it the same way. Base did the same (not this diff's miss). The Lead's edge "shown text unchanged" keeps Thai text intact; the node would redact on the zero-width-free form and map the hit back, leaving innocent U+200B shown.

## Seam and class notes
- Redactor read before verification: installPackage loads the table of the not-yet-verified package; a crafted table can only replace words of the refusal with `<secret>` (exit code unchanged). Named, not judged a defect.
- Per-character drop subsets: `x\u200ebear\u200eer <20+ chars>` passes Check at base and head (raw splits `bearer`, the view loses `\b`; only dropping the second LRM alone would match). No finite set of whole-set forms closes this; named, not a defect of this round. Battery row proposed for forge/batteries.json: "encoding: a character a judging form drops sits inside a word-boundary pattern's word and another sits at its boundary".
- Collect seam unchanged in kind: a zero-width-split key in collect words or a Doubt is now refused whole (the previous review's seam note applies to the new form too).

## Spot-checks
- Builder's claim "innocent LRM accepted": true at head (probe, shipped table) and the test row `left\u200eright and \u2067text`.
- Claim "shown text unchanged": `git diff 827cd97f..e4e237cc -- factory/tools/local/store.go` leaves ModelView's body untouched; probe `Quoted` of Thai+U+200B = input bytes.

## Probe (runner `python3.12 -B forge/tools/mutate_once.py --root /home/user/wt/t-10618LOQ`, control green inside each)
- M1 store.go `range [...]string{value, v, strings.Map(dropZeroWidth, v)}` -> without `value`, TestCheckJudgesModelView: outcome: killed (`LRM before bearer accepted`, `RLI before bearer accepted`).
- M2 knowledge.go `s.RedactText(local.ModelView(s.RedactText(text)))` -> `s.RedactText(local.ModelView(text))`, TestViewKeepsRawOnlyMatch: outcome: killed.
- M3 project.go `redact = load` -> `_ = load`, TestInstallReportRedactsStoredKey: outcome: killed (report printed `<an AKIA key of 20 chars>`).
- After: `git status --porcelain` empty.

## Battery
- magnitude: empty Check nil; one char nil; 1 MiB linear but 2.5x base (R2).
- nesting: n/a (flat text).
- encoding: BOM-led text accepted (U+FEFF dropped only for judgment), CRLF accepted, non-UTF-8/NUL refused before any form (line unchanged).
- empty or broken input: empty accepted; truncated UTF-8 refused (unchanged line).
- limits: n/a, no limit added; the 1 MiB caller cap measured above.

## Trail
1. Read: the brief; review 20261219-t-10618LOQ-view-gate-review.md; `git diff 827cd97f..e4e237cc` and the commit message; store.go 30-80; knowledge.go 120-145, 880-990; project.go 20-200; install.go 90-170; swap.go 95-125; secret_rows.go 81-260; data/secret-patterns.yaml row bearer-token; go_checks.py 1-140; journal rows 1544, 1573.
2. DoD `go test ./tools/local/ ./tools/knowledge/ ./cmd/factory/ 2>&1 | tail -4`: `ok factory/tools/local 0.028s` / `ok factory/tools/knowledge 0.771s` / `ok factory/cmd/factory 1.517s`.
3. Probe via `go test -overlay` from scratchpad/t-10632LOQ-1 (no file in the tree), shipped table: `x\u200ebearer ...` Check=secret detected view=`x<secret>`; `x\u2066bearer ...` refused, `x<secret>`; innocent LRM/RLI text nil; Thai+U+200B nil, shown unchanged; empty nil; `AKIA..\u200b..` refused, view keeps the key; `x\u200ebear\u200ber ...` nil; `x\u200ebear\u200eer ...` nil; soft hyphen and BOM text nil.
4. Size probe, same overlay, base tree from `git archive 827cd97f` in scratchpad: numbers in R2.
5. Cognitive: `python3.12 -B forge/tools/go_checks.py cognitive --root <tree>` for head and base: both `cognitive: 2 findings` (type-error warnings); gocognit v1.3.0 direct `-over 15 .` 0 lines on both.
