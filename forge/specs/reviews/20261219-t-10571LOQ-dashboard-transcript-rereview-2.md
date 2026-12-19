# Re-review 2, t-10588LOQ: node N1 TRANSCRIPT READER fix rounds (t-10571LOQ, diff 10df67ba..f13f1952)

Critic, diff gate, tier re-read (round 0bfbc521 on the Lead's model; f13f1952 data only). Checked against the re-review R1-R5 (20261219-t-10571LOQ-dashboard-transcript-rereview.md), R1 as the Architect ruled it (architect-queue-2, L-430PKP, N1), brief t-10571LOQ-r3, hand-back, D-76LOQ. No transcript content read; no transcript read at all (the ruling's measured facts are used as given).

## Verdict lines

- verdict: fit_with_fixes -- 0 blocking findings; 1 non-blocking fix (X1); 1 work-list item outside the fix diff (W1)
- R1 not_person / person_origin: fit -- `Form.marked` (transcript.go:344-357): any not_person pair holds -> harness; else `origin.kind` present with a value other than `human` -> harness (unknown future kind, and null, which prints `<nil>`); path absent -> judged by not_person alone. Matches the ruling word for word; claude-code.yaml:109-114 holds isMeta, isCompactSummary, isSidechain = "true" plus {origin.kind, human}
- direction-of-error comment: fit -- transcript.go:344-348 states both sides (harness read as person splits a turn, request to `no ticket`; person read as harness joins two turns under the earlier label; sums unchanged), as the ruling words it
- R1 rows: fit -- one per pair (isMeta, isCompactSummary, isSidechain), task-notification mid-turn, unknown origin kind, no origin plus origin human; M1 kills the unknown-kind row
- R2 / D-76LOQ allow rows: fit -- two rows, universality-names.json:31-32, named below; shape.jsonl carries no harness token (0 hits, control: 3 `model` hits)
- R3 null usage: fit -- `lookup` tells absent from null (transcript.go:190-201); null -> a request with `incomplete: usage=null`, tokens unknown; M2 kills its row
- R4 quotes: fit -- `strings.Trim(a, "\"'")` before the base name (transcript.go:595); rows for a quoted path with a space (s8) and a backslash path (s9)
- R5 place check: fit -- early return only for a string row (transcript.go:115-120); M3 kills its row
- codex row: fit -- left as the string row `unknown: no rollout read (N8)` (codex.yaml:26), unchanged in the diff; it reaches the one reader through `Transcript.Unknown`, the same road as before; row `codex` pins the answer
- universality on branch head c62fa79a: red, not N1's -- exit 1, 4 `new:` sites all in factory/tools/secret_rows/secret_rows.go (58, 65, 156, 166), 0 in host_adapter; inherited from session head 5e2eea85 via the merge, fixed on the session head by 2a9ca43c; head plus session head 049f5af8 merged in a scratch clone: exit 0 (W1)
- tests (Q5): fit -- 3 of 3 mutants killed, each by the row it guards; one table, the s8/s9 files join the one world; no duplicate row (`isMeta false is a person` and `no origin and origin human are persons` guard different keys)
- DUPLICATION AND CONSISTENCY: fit -- `Neutral.holds` is now the one pair comparison (price_neutral `incomplete` and not_person); `get` wraps `lookup`, no second walker; none found: grep `strings.Split(... "\.")` over factory Go -> 1 hit, transcript.go:191 (control: `func get(v any` -> 1 hit)
- CODE QUALITY: fit -- longest touched function `marked` 9 lines, `lookup` 12; nesting 2; no unread result. Style only: transcript.go:356 could read `!f.Origin.holds(v)` (equal on every value, null included); not a finding
- one road: fit -- person markers are profile data read by one function; codex stays on the string-row exit
- factory node: fit -- no new node; the node's `project differs: profile data only` / `free agent: 0 tokens` answers (first re-review) stand
- architecture: fit_with_fixes -- the fix touches AR-27/AR-28 (an unknown never reported as a fact: unknown origin kind, null usage); commits 0bfbc521 and f13f1952 name none (X1); no reader starved, N2 unbuilt
- VARIETY: fit -- unknown origin kind -> not a person (ruling's direction), null usage -> named incomplete, never 0; no block, no silent default
- ratchet rows: two allow rows added, named: (1) transcript_test.go::claude -- the test loads the shipped claude-code row by name (lines 16-21, 94, 279) and builds its place `~/.claude/projects` (58, 79, 156); (2) transcript_test.go::codex -- pins the shipped codex row's answer (274-275). Mechanism: universality allow list; carrier: D-76LOQ (kind decision, decided_by lead, open false) via the commit's `ratchet-raise:` lines; one row removed (shape.jsonl, model id made neutral)
- probe: 3 mutants, 3 killed, 0 survived, 0 invalid (Trail)
- class completeness: surface = a user record classified person/harness and a usage value read into a request. Walked: each not_person pair; `origin.kind` human / task-notification / unknown / null (traced: harness) / absent; `origin` present with no `kind` (path absent -> not_person only, the ruling's literal); a string "true" (holds matches, errs toward harness, stated in the hand-back); usage absent / null / object / string; command forms quoted with a space, single-quoted, backslash, a quoted directory named `factory` followed by a space (traced: no false match, the next word is not `free`); row check string row / string form with a place / object form

## Findings

**X1 (non-blocking, fix before merge; commit message 0bfbc521).** The fix diff touches AR-27 and AR-28 (a null usage and an unknown origin kind must not become facts) and neither fix commit names them; only 10df67ba does. Scenario: a reader of the session log looking for AR-27 changes finds the first round and misses the rule change that decides who counts as a person. Fix: the merge commit into the session names AR-27, AR-28.

**W1 (work list, outside the fix diff: merge c62fa79a).** Branch head runs universality red (exit 1; secret_rows.go:58, 65, 156, 166, `python` as a language token), brought in by the merge of session head 5e2eea85 and already fixed on the session head (2a9ca43c, t-10587LOQ). Scenario: the branch pushed alone opens a PR whose universality job is red for code N1 does not own. Fix: merge the branch into the current session head (measured: exit 0), or re-merge the session head before any push.

## Seam and class notes

- R3 form: the first re-review's R3 said "null counts as an unread line"; the ruling says "as the critic wrote"; the brief (Lead) says "a request with incomplete set", and the builder followed the brief. The brief's form is the more exact one, so no finding: `keep` (transcript.go:419-433) lets a later record of the same request with a real usage replace the null one (`out` known beats unknown), so a streamed request whose usage is known is not marked incomplete; a request whose only record is null stays `incomplete: usage=null` with unknown tokens. N2/N3: `Request.Incomplete` is the per-request flag; `Read.Incomplete()` counts unread lines only and will not show a null usage.
- `CheckProfile` checks neither the shape of `not_person` nor `person_origin` (an empty `equals` would mark every record that has an origin). Shipped data is guarded by the rows, which read the shipped row. A second host profile written later gets no such check; noted, not a finding (the ruling did not ask for one).
- f13f1952 is co-authored by the builder model; its content is data only (fixture model id, one allow row removed), so the tier rule for the code round holds.

## Spot-checks

- Red-before, consistency check against the old code at 10df67ba (traced, not re-run): old `marked` read only isMeta/isCompactSummary true -> isSidechain `[t0 t1] 1`, task-notification `[t0 t2] 2`, unknown kind `[t0 t1] 0`; old `case nil` -> `0 requests`; old `runs` keeps the quote -> `session not found`; old `check` returns early on a string form -> `<nil>`. All match the hand-back. The two rows that were green before (no-origin/human, backslash) are rows the ruling or R4 asked for; the hand-back shows a mutant for each.
- Removed key `not_human_keys`: 0 readers in factory, forge/tools, measure (hits only in reviews, journal, snapshots, a branch patch); the register golden carries no transcript row (`transcript` 0 hits), so no golden moves.
- Other readers of the host profile rows: adapter.go, rows/package.go (CheckProfile via rows walk), tests in host_adapter and free; `rows walk --pilot` -> `W1 pilot: shipped checks passed`.
- Cyrillic: 0 in the diff and in both commit messages (python count; control forge/worklist.yaml: 67673).

## Trail

- Read: brief cr-10571, re-review (R1-R5), architect-queue-2 L-430PKP, brief t-10571LOQ-r3, hand-back, owner-words.yaml D-76LOQ row, the fix diff whole, transcript.go:359-433, universality-names.json:28-32, transcript_test.go claude/codex lines, codex.yaml:26.
- Worktree /home/user/wt/t-10571LOQ, `git status --porcelain` 0 lines before the probes and after each.
- DoD: `go test ./tools/host_adapter/ -count=1` -> `ok factory/tools/host_adapter 1.159s`; `python3.12 -B forge/tools/universality.py` -> exit=1, `new:` 4, all `factory/tools/secret_rows/secret_rows.go::python` (58, 65, 156, 166), host_adapter 0.
- Session checkout 049f5af8: universality exit=0. Scratch clone scratchpad/t-10588-1/c-f13: at f13f1952 with `--base e0075255` exit=1, 2 `new:` lines `cannot resolve D-76LOQ` (the record arrives with the merge, as the hand-back says); c62fa79a merged with 049f5af8: exit=0, `go test ./tools/host_adapter/` ok 1.059s.
- Probe, `python3.12 -B forge/tools/mutate_once.py --root /home/user/wt/t-10571LOQ --target factory/tools/host_adapter/transcript.go --package tools/host_adapter --test TestTranscript`, control green each time:
  - M1 `return present && fmt.Sprint(v) != f.Origin.Equals` -> `== "task-notification"` (a list instead of the negative rule): `--- FAIL: TestTranscript/unknown_origin_kind_is_no_person`, `got "[t0 t1] 0", want "[t0] 0"` -> outcome: killed
  - M2 `switch u, present := lookup(rec, f.Usage); u.(type) {` -> `switch u, present := get(rec, f.Usage), false; u.(type) {` (old behaviour): `--- FAIL: TestTranscript/usage_null`, `got "0 requests", want "1 unknown [incomplete: usage=null]"` -> outcome: killed
  - M3 `if t.Unknown != "" {` -> `if t.Unknown+t.Form.Unknown != "" {` (old early return): `--- FAIL: TestTranscript/R5_string_form_does_not_skip_the_place`, `got "<nil>", want "transcript: place has no {session}"` -> outcome: killed
  - after: transcript.go sha256 707109a2... equals `git show HEAD:` of the file.
- work list: W1 -- branch head universality red from the merged session head 5e2eea85 (secret_rows.go), fixed on the session head; merge the branch into the current session head (measured exit 0)
