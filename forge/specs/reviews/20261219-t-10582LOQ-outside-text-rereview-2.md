# Re-review t-10608LOQ of t-10582LOQ fix round 3 (L-346JGZ, safety draft N6)

Tree /home/user/wt/t-10582LOQ, branch w/t-10582LOQ, HEAD 20467a47. Fix diff cee326ae..20467a47 (632d09f3, 20467a47): 9 files, +143/-77. Earlier verdicts: 20261219-t-10582LOQ-outside-text-review.md and -rereview.md (R1-R7). Owns were widened by the Lead to free.go and knowledge/cli.go (journal dispatch 21:43:50Z).

## Verdict lines
- verdict: blocker -- failure_class: capability (2 blocking findings: S1, S2; 1 non-blocking: S3)
- R1 (scope name with LS forges an index row): fixed -- rowText folds the scope with `field`, and the index "other scope" line uses `inline(field(s, w))`. The row in TestEveryDoorOneView (scope "stand:x"+LS+"- KN-4") counts 3 index rows.
- R2 (askedText/news unredacted): in part -- the stage words go through `stageWords` -> `Outside` (fixed). Her reply goes through `s.RedactText` without the view (S2).
- R3 (Line redacts before removal): fixed -- `Line` = `flat(rowText(s, e))`, and rowText views first. W4 prints through `Outside`. The "line" door is in the row.
- R4 (order unguarded for raw callers): fixed -- the "outside" door feeds raw text. Mutant M1 (view swap) killed.
- R5 (leads and breaks): fixed -- `blank` adds Other_Default_Ignorable, Variation_Selector and U+2800. `lineEnds` adds VT, FF and U+001C-U+001E. There is one row per form.
- R6 (row-line lead): fixed -- wholeRows trims with the shared `blank`. The row has forged leads for space, tab, ZWSP and NBSP.
- R7 (label twice): fixed -- one helper, `stageWords` (ask.go).
- F2 (removal before redaction), open: in part -- fixed at Outside, field, Line and the index, slot and copy. It is not fixed where the view reads an encoding of the text (S1) or at her reply (S2).
- deviation 1 (her reply redacted in the status print too): fit -- see Seam notes. It inherits S2.
- field's fold after redaction: fit in the code (probe: the shipped auth-header line is redacted by `field`, and leaks when the fold runs first). No row guards it (S3).
- analog Store.Check: same class, different node -- see Seam notes, proposed node N1c.
- tests (Q5): fit_with_fixes -- 3 mutants: killed, killed, survived (S3). No subprocess, one store per row. The rewritten TestOutsideTextRedactedAfterRemovalAndRowLinesHold keeps its behaviours in TestEveryDoorOneView (slot/index/copy split key, forged rows quoted). Fence -> `plain` in the fence rows is a rename only.
- one road: blocker -- Outside's comment says "Every model-facing outside text goes through it, or through field". The get, list --all and context doors view an encoding (S1), and her reply skips the view (S2).
- factory node (project differs / free agent): fit -- carried by draft N6 unchanged.
- VARIETY: fit -- an unknown code point passes through; no block, no default, no hand-off.
- architecture: the draft's 1.3 "One action, one way" (one reader/one form). S1 is a second form: encode-then-view beside view-then-encode (index `inline(field(...))`). No AR-n of the frame is touched.
- DUPLICATION AND CONSISTENCY: S1 -- two one-line forms of a field: `inline`/`strconv.Quote`/`json.Marshal` (keys.go:224, knowledge.go:1099, cli.go:145, knowledge.go:834) and `field`/`flat`. They run in opposite orders against the view. Also grepped: `lineBreaks` is gone (`flat` is the one fold); `blank` is the one lead predicate; `Fence(` gives 0 hits (control: `knowledge.Outside(` gives 3). There is no second tokenizer, refusal builder or path resolver in the diff.
- CODE QUALITY: none found. New functions are 1-6 lines (view, field, flat, Outside, blank, fence body unchanged, stageWords); TestEveryDoorOneView is about 40 lines, 2 nesting levels; `gofmt -l tools/free tools/knowledge` prints nothing.
- ratchets: none touched. `git branch -r --contains 20467a47` prints nothing, so there is no CI run to read.
- hygiene: CR count 0/0 for all 9 files at cee326ae and 20467a47.
- class completeness: surface = the secret table against the form a model reads (the view), at every door and every RedactText/Redact caller. Walked: Outside, field, Line, rowText, index (incl. other scope), Rows/wholeRows, selected notes, ContextWithIDs (key rows, JSON notes, areaLine, skipped), get, list --all, list (Context), askedText (words and reply), news, writtenNotes, brief.go said. Siblings below.
- probe: 3 mutants via mutate_once.py --root on a scratch clone, each after a green control: killed, killed, survived (Trail).

## Findings
S1 (blocks merge) The view runs over an encoding of the text, not the text, at doors the round names as on the view: `knowledge get` (cli.go:201 over keys.go `clause` -> `inline`, which `%q`-quotes when any control char is present), `list --all` (cli.go:145-150 `json.Marshal`), and the context (ContextWithIDs: key rows via `clause`, notes via `json.Marshal`, `areaLine` via `strconv.Quote`). This context is the onboarding slot (brief.go:355) and `knowledge list`. The encoding turns U+200E into the text `\u200e` and CR/LS/VT into escapes, so `modelView` and the line-anchored patterns see neither. Probe (shipped secret table):
- set commands.test "run AKIA"+8Q+U+200E+8Q+TAB+"z": get prints `"run AKIAQQQQQQQQ\u200eQQQQQQQQ\tz"`, so the key leaks (context leaks too). Control without the tab: redacted.
- note "x"+CR+"Authorization: Bearer abcdef0123456789XYZ" (also with LS and VT): Store.Check accepts it, and list --all, the context and get (for a key value) print the token. Line, index and copy redact it.
At cee326ae these doors had the same encoding under `s.RedactText` (pre-existing by reading). This round claims they are fixed, and TestEveryDoorOneView says get and list --all "print it too": its split key holds no control char, so `inline` leaves it raw. Fix: view each field before it is encoded. Use one helper, e.g. a viewed copy of an Entry (Text, Key, Source, Scope through `view`), that listAll, ContextWithIDs, renderValue/clause and areaLine read, then encode. Add one row: a split key with a TAB in a key value at get and context, and a CR+auth line (line-anchored fixture pattern) at list --all and context.

S2 (blocks merge) ask.go:143: `s.RedactText(q.Reply)` is the secret table without the view. Probe: Reply "use sk-SEC"+U+200E+"RET1 there" gives a final brief line `reply used: use sk-SEC\u200eRET1 there` (the key is kept). The control without the LRM is redacted. This reply reaches the final stage, which did not ask, so the Lead's word "a secret never reaches a stage that did not ask" fails on the F2 form. Two comments claim more than their bodies check. Outside's comment says every model-facing text goes through it or field. TestStageWordsAndRowLineRedacted's comment says "her reply ... redacted, a key split by U+200E included", but its Reply is "use sk-SECRET1 there", unsplit. Fix: redact the reply on the view and keep her bytes when nothing matched. For example, export from knowledge a `Redacted(s, text)` that returns `view(s, text)` when it differs from `modelView(text)`, else `text`. This keeps "verbatim but for the secret table". Put the split key in the row's Reply. Always viewing her reply (her bidi controls dropped) is the alternative, and the Lead's call.

S3 (fix this round, does not block alone) Mutant M3 survived: `field` folded before redaction (`s.RedactText(flat(modelView(text)))`). It is not equivalent. At get, a value "x"+LS+"Authorization: Bearer ..." is redacted by `field` and leaks under the mutant (probe: field leaks=false, flat-first leaks=true). The order the field comment states has no row: every fixture pattern in TestEveryDoorOneView is unanchored (AKIA regex). Fix: add a line-anchored pattern to that row's Redact and an LS+auth key value at get/index/context.

## Seam and class notes
- Deviation 1 fits. state.go:582's status print is read by her session's agent, a model that did not ask. RULES (Text shown to a person) binds "verbatim" to the asking stage's performer only, and part_answer does not change. Redacting her own reply in her own print errs the safe way (draft 1.5) and costs her nothing she lacks. One askedText for both prints keeps "one packet does not contradict itself".
- The analog Store.Check (local/store.go:39) is the same defect class: the table runs on raw text, not the view. Probe: Check is nil for "x"+CR/LS/VT+"Authorization: Bearer ..." (control: "\n" is refused). TestEveryDoorOneView itself stores a U+200E-split AKIA through `Set` with redaction on. It is not N6's: it is the input gate shared by journal, host_adapter, collect, record, save and the exit/record CLIs. Draft N1 `secrets` names "s.Check (the one detector)", and the architect's split (worklist L-343JGZ, 19.12) makes the secret slice its own cards. Proposed node N1c "Store.Check on the model view", owner the Lead, opened under L-343JGZ. It would give modelView one home that local and knowledge both call (local cannot import knowledge), and compare `RedactText(mv) != mv` so an innocent LRM is not refused. collect.go:215 Doubt (RedactText then Check into the doubt file) joins N1c. S1 stays N6's: a door must hold whatever the store holds (a person may edit knowledge.yaml).
- Siblings, every RedactText/Redact caller in factory/ (non-test):
  - knowledge.go:905 `view`: the order.
  - ask.go:143: off the view (S2).
  - store.go:39 and collect.go:215: inbound gates (N1c).
  - run.go:384 runnerWords: the runner's own last error words into her dead-end print, not N6's outside list. Estimate, not verified that no runner error quotes stage text.
  - brief.go:352 (store read error), brief.go:431 (fault classifier words), free.go:223 (host profile error), project.go:122/145/176 (error reports): factory error text.
  - save.go:39/297: the saver's fixed reasons (save.go:285-288).
  - record/details.go:21 briefText: drops any text with a non-printable rune after redaction, so a split key never passes.
  - collect.go:103: the record body before Check (N1c).
- Seam: askedText and news gain a Store parameter. All callers are updated (brief.go:276, state.go:582, free.go:334). The exported `Fence` is gone (0 hits in factory/).

## Spot-checks
1. "Only Outside calls fence": `grep -rn 'fence(' knowledge.go` gives Outside alone (`Fence(` 0 hits; control `knowledge.Outside(` 3).
2. R1 count: the "other scope" line "- other scope stand:x - KN-4: ..." does not match RowLine (`other` is followed by a space).
3. list --all, LRM form: json.Marshal leaves U+200E raw, so the row's split key is removed. S1 is the CR/LS/VT and quoted forms.

## Trail
- Read: the brief, both earlier verdicts, draft N6, 1.3 and 1.5, N1 `secrets`; RULES (Text shown to a person, One action); the full fix diff; knowledge.go 811-852, 1048-1100; keys.go 216-245; cli.go 114-203; store.go 30-50; run.go 375-390; brief.go 340-355, 415-436; save.go 32-40, 285-298; details.go 15-25; collect.go 205-218; state.go 577-590; secret-patterns.yaml auth-header; builder dispatch dn6c.txt; journal t-10582LOQ.
- DoD in the worktree: `ok knowledge 0.818s / ok free 52.666s / ok rows 1.057s / ok cmd/factory 1.513s`.
- Scratch /tmp/claude-0/s/381213511738/scratchpad/t-10608-1: `head/` = `git archive 20467a47 factory`, probes zz_probe_test.go in tools/knowledge (S1, S3, analog) and tools/free (S2); `clone/` = `git clone --shared`, at 20467a47, status empty before and after.
- Probe output, verbatim: `CR: check=<nil> add=<nil> list-all leaks=true line leaks=false index leaks=false copy leaks=false` (same for LS, VT); `newline note check=secret detected: ...`; `field leaks=false flat-first leaks=true`; `get="\"run\\rAuthorization: Bearer abcdef0123456789XYZ\" (source: found:x)"`; `context leaks auth=true`; `get leaks=true context leaks=true line leaks=false get="\"run AKIAQQQQQQQQ\\u200eQQQQQQQQ\\tz\" (source: found:x)"`; `no-control control: get leaks=false`; free: `split reply: holds LRM-split key=true; plain reply redacted=true`.
- Controls: TestEveryDoorOneView, TestFenceForgedLabelAndRanges ok; TestStageWordsAndRowLineRedacted, TestAskedTextFencesTheStageWords, TestSaidTextIsRedacted ok.
- Mutants (`python3 -B forge/tools/mutate_once.py --root .../t-10608-1/clone --package tools/knowledge --test TestEveryDoorOneView`):
  - M1 view `s.RedactText(modelView(text))` -> `modelView(s.RedactText(text))`: `outcome: killed` (all, outside, line, get doors).
  - M2 cli.go runGet `field(s, value)` -> `s.RedactText(value)`: `outcome: killed` (get keeps U+200E).
  - M3 field `flat(view(s, text))` -> `s.RedactText(flat(modelView(text)))`: `outcome: survived`.
