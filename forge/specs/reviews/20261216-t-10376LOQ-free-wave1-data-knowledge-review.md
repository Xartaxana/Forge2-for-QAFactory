# Review t-10376LOQ: wave 1, data and knowledge (R1, NK)

Critic, 16.12.2026. R1 = `git diff 842021b w/t-10376LOQ` (head 7dd9283d); NK = `git diff 842021b w/t-10375LOQ` (head 6b5a95e2). Cards: part B "## R1" with the part C section 2 delta "**R1.**"; part C section 3 "### NK". Size, refs and rule-cuts are red on the base too (the Lead measured this), so they are not judged here.

## Verdict lines

- R1: fit_with_fixes -- the table, reader, walk refusals, E10 pairs, launch and gate rows, briefs and the free-row reorder meet the card. I recomputed four golden briefs from the mocks myself and they match byte for byte. Fixes 1-4, none blocks the merge.
- NK: fit_with_fixes -- Index, Rows, Selected and Areas meet the card, and the refactor into `fenced` leaves Context's output unchanged. Fixes 5-6, none blocks the merge. Finding 7 is a spec gap left to the Lead.
- tests R1: fit_with_fixes -- the RenderBrief refusals have no row, while weaker pins on shipped data took the budget (finding 1).
- tests NK: fit_with_fixes -- the over-1-MiB assertion takes the code's own output as its expected value (finding 6).
- one road: fit -- no language, project or case branch. The stage ids, route words, exits, limits and rights set all come from data rows: free-stages.yaml, gate-rules.yaml, knowledge-keys.yaml `source_must_be`.
- factory node: fit -- each commit carries `project differs:` and `free agent:` as the card words them. The S8F is named by its key, not quoted whole as "Common to every code card" asks (finding 8, not blocking).
- duplication and consistency: fit -- none found. Grepped: `%\(` renderers over factory/tools and cmd (one: rows/brief.go::slotRef); cut helpers `"..."` (context.go::safeTaskLine, journal/commands.go: both cut by bytes at 100, so neither can serve the mock's character cut); fence printers (NK moved the one printer into knowledge.go::fenced and reused it).
- code quality: fit_with_fixes -- the order of R1's refusal text changes between runs (finding 2). No function is over 60 lines or nested more than 3 levels: free_stages.go::FreeStages is 40, walk.go::walkFree 38, knowledge.go::selected 26.
- architecture / VARIETY: fit -- AR-1 is named in the R1 commit and kept. NK names "one reader (`read`, `live`)". Neither diff blocks, defaults silently or hands work to a person on an unknown value: an unknown id goes to `unknown`, and a broken free table refuses the way launches.yaml does.
- class completeness: the surfaces walked are redaction against truncation (Index, the Rows and Selected fences, context.go::safeTaskLine as the control), an unread size bound (every knowledge reader goes through `read`), the order of findings from map iteration (walk_data.go::checkLaunches; Walk sorts, checkPlanData does not), and fragment conventions held only by a test (Cut, Rtrim). No sibling is outside the owns of these nodes, except the size bound (finding 6, proposed node).
- probe: none -- forge 2 has no runner with `--root` (tool: none yet). critic.md forbids a hand copy or edit, so I traced the mutants instead (findings 1 and 5).

## Findings

1. **R1 tests: the RenderBrief refusals are unguarded.** Fix before merge, does not block. Files: rows/brief_test.go and rows/free_stages_test.go::TestShippedFreeStages.
   - **The gap:** a mutant of rows/brief.go::RenderBrief that always returns `out, nil` survives. Every TestGoldenBriefs case supplies every slot and requires `err == nil`, and TestPartRows only asserts that `part_solo` renders without an error.
   - **The card's rows were dropped:** the RenderBrief rows (unfilled, extra, empty) and the `part_dead_end` six-slot row. The budget is full at 228 code lines against 224 test lines.
   - **Weaker rows were written instead:** TestShippedFreeStages pins the shipped ids and labels list and `len(routes["story"]) != 6`. These are pins on data values; TESTING 1 says data is judged by the card's keys, not tested.
   - **Fix:** cut those two pins. Write one table:
     - unfilled slot -> error
     - unused slot -> error
     - empty value -> empty
     - `part_dead_end` with {step, why, without, task, task_id, choices} -> no error
   - **The N9 label row:** the builder was right to drop it. Whether `step` is the label is decided at the call site, N4a `deadEnd`, so the row belongs to N4a's test (seam note).
2. **R1 code: refusal order changes between runs.** Fix before merge, does not block. File: rows/walk_data.go::checkLaunches. `for id := range known` iterates a map. Walk sorts the findings, but rows.go::checkPlanData joins them unsorted into the refusal that every `rows.Routes` caller prints. Two stages missing a `performer` launch row give one broken table a refusal in a different order from run to run. Fix: iterate `stages`, then `free`, in table order.
3. **R1 seam: the fragment conventions live only in a test.** Fix in R1's round, does not block. Files: rows/brief.go and the NB dispatch.
   - **The conventions:**
     - TestGoldenBriefs renders `part_exec_pages` with only its first line when the plan names no `executor_pages`.
     - It renders `part_unmade` with only its first line when there are no said blocks (golden `Cut`).
     - It trims a trailing "," from the `results` slot (`Rtrim`; the mock's `results.rstrip(",")`, fd35e9c stages.py `second-led` branch).
   - **Why it matters:** NB reads these rows and must apply these rules, but no data or code carries them, so a correct NB without them prints both lines.
   - **My judgment of the builder's finding:** one row per fragment kind follows card B-4's six kinds, so the convention is legitimate.
   - **Fix:** a doc sentence on RenderBrief naming both rules and the two kinds. The Lead's NB dispatch quotes it. Splitting the rows into separate rows is the alternative; that changes the card and is the Lead's decision.
4. **R1 data text claims more than happens.** Fix, does not block. File: forge/mechanisms.json, rows `gate:T1`..`gate:T4`. Their `pays` is copied from the free-stages row ("every free request reads it once per stage start; the runner's author edits one row"), but a gate rule runs at its stage's exit. Fix: say it is checked once at each stage exit.
5. **NK security: a secret cut in half escapes redaction.** Fix in NK's round, does not block. File: knowledge/knowledge.go::index.
   - **Mechanism:** index cuts each row at 110 runes, then redacts the joined text.
   - **Trace:** take a note of 76 "x", a space and `ghp_` followed by 36 alphanumerics. The cut keeps `ghp_` plus 29 characters. The `github-token` pattern `gh[pousr]_[A-Za-z0-9]{30,}` (data/secret-patterns.yaml) no longer matches, so 29 of the token's 36 characters reach the planner's brief. Rows and Selected redact the same row whole.
   - **Why it does not block:** the first layer, local/store.go::Store.Check in every add or set, keeps a matching secret out of the store. The leak needs a hand-edited store, or a pattern added after the row was recorded, which is exactly the case C-13's redaction covers.
   - **Fix:** redact `rowText(e)` before the cut, the order context.go::safeTaskLine already uses. Count the bytes on the redacted text so the length of the secret does not show.
6. **NK tests: the over-1-MiB row pins a defect.** Fix before merge, does not block. File: knowledge_test.go::TestChosenKnowledge.
   - **The premise is false:** the card says "over 1 MiB store -> the existing errors", but local/store.go::Store.Read has no bound. Store.ReadBounded exists, and knowledge.go::read does not use it. Reproduced by reading.
   - **The assertion is illegal:** the builder asserts that a 1 MiB + 1 store reads whole (`... (1048577 bytes)`). That expected value is the code's own output, which TESTING 4 rules out as a source.
   - **Fix:** delete the assertion and report it as "not written -- the premise does not hold".
   - **Proposed node** (failure_class spec, owner Lead): bound the knowledge.yaml read at 1 MiB through Store.ReadBounded. The executor would be NS, which writes knowledge.go after NK. That node changes every knowledge reader, Context included, which NK's card keeps unchanged.
7. **NK spec gap: rights rows can never show on a real store.** No fix in NK. knowledge/keys.go::keyRule.permits refuses any `source_must_be` other than `any`. A store holding a person key therefore fails `read` for every reader; the existing TestUnknownKeyEventIsSkipped expects "key access_scope is protected" (positive control). The builder's claim reproduces. Its TestSelectedRights runs `selected` on `parse` plus `loadRules`, bypassing `read`; that is the only way to meet the card's row, and I accept it. Proposed owe line (owner Lead): the node that brings a person-row writer (QC2) widens `permits` and runs TestSelectedRights through `Selected`. Until then the rights set is empty, which matches K1 and the NK edge "QC2 leaves none".
8. **Both nodes: S8F named by key.** Does not block. The commit messages write `free agent: S8F; ...`, but "Common to every code card" asks S8F "carried whole in every code commit". The fix is the NX squash message, or each node's next commit.

## Seam and class notes

- NB reads R1's fragments under the conventions of finding 3, and reads NK's `Rows` with no trailing newline (eb9446b wrote `knowledge.md` with a final "\n"), so NB adds it if the byte form matters. `Selected` returns "" when no row is shown, and NB then uses `part_knowledge_none`. `Index` carries no header, and NB puts `part_knowledge` in front.
- N4a `deadEnd` owns the N9 row: `%(step)s` takes the label, never the id.
- NS follows NK on knowledge.go: the `fenced`, `rowText`, `wholeRows` and `Areas` calls stay as they are, and the bound in finding 6 lands there if the Lead opens it.
- R1 builder findings, judged:
  - The rows not written: finding 1.
  - The card-line form: `// card: C3-2, A27` matches 9 other files of the rows package. Refs has no form for a plan-node id; that is a forge tooling snag for the Lead, outside R1's owns.
  - The first-newline convention: finding 3.
- NK builder findings, judged:
  - The empty rights set: finding 7.
  - The unbounded read: finding 6.
- R1's `git checkout` on its own assignments.yaml breaks CLAUDE.md's rule against rolling back with checkout. The file is right: the diff removes only the 4 moved free-row lines (`grep -c '^-[^-]'` = 4), the order matches B-2, the sorted-set sha256 test passes, and the golden briefs reproduce from the mock independently.

## Spot-checks

- I recomputed four golden briefs from the mock texts with my own script (ast constants, `%` formatting), not from R1's rows: "PLAN, all rows", feed_first and feed_next (fd35e9c), and "PLAN, chosen mode" (eb9446b, KNOW_FIELD placed before KNOW_AT, KNOW_INDEX added in front). All 4 are equal.
- No percent form other than `%(name)s` or `%(name)d` appears in any assignments.yaml row, so RenderBrief misses nothing (scan printed nothing; control: fd.py has 0 `%%`).
- The free row's lines are in the order no flow, refile, untrusted, knowledge, record, collect, craft, as B-2 says. Readers of `.Lines`: context.go iterates them, verbs_test and context_test read whole sets, and no reader uses a bare index (grep `\.Lines\b|Lines\[`).
- After expansion no `"*"` reader of LaunchAt remains (grep `LaunchAt`, `"\*"`).
- Cyrillic: none in either diff's files. Control: the same grep finds a scratch file holding Cyrillic. CRLF: 0 on base and head for every changed file.
- The eb9446b index form ("- %s: %s (%d bytes)", a 110-character cut, utf-8 bytes) matches NK::index (runes against Python characters, `len` against utf-8).

## Trail

- Read: critic.md; part B R1 and Common sections; part C revisions, sections 0-2, NQ (context) and NK; TESTING.md items 1-5; R1's diff (all Go, data, mechanisms) and golden.json case list; NK's diff; knowledge.go::read, parse, validate, live; keys.go::checkKeys, permits, lookup; local/store.go::Read, ReadBounded, Check, RedactText; secret_rows.go::redact; secret-patterns.yaml; context.go::safeTaskLine; rows.go::table, checkPlanData, allStages; assignments.go; mocks `git show fd35e9c|eb9446b:measure/free-path/road/stages.py` (scratchpad copies).
- Line counts: R1 `code+ 228 test+ 224`; NK `code+ 120 test+ 106` (git diff --numstat).
- Mechanical layer re-run, uncached, both trees clean before and after (`git status --porcelain` | wc -l: 0, 0):

```
cd /home/user/wt/t-10376LOQ/factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/rows/ ./tools/pages_check/ ./tools/context/
ok  	factory/tools/rows	0.620s
ok  	factory/tools/pages_check	0.180s
ok  	factory/tools/context	0.130s
cd /home/user/wt/t-10375LOQ/factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/knowledge/
ok  	factory/tools/knowledge	0.171s
```

  `./tools/context/` was added as the control for R1's edge "context_test stays green after the reorder". WALK and RATCHETS were not re-run: the builder's witnesses `W1 pilot: shipped checks passed`, `pages check: ok` are taken as given, and the ratchets belong to CI.
