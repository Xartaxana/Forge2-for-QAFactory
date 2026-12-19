# Re-review t-10577LOQ: node N1 TRANSCRIPT READER fix round (t-10571LOQ, diff 45070fb0..10df67ba)

Critic, diff gate, re-review against the first verdict (20261219-t-10571LOQ-dashboard-transcript-review.md) and hand-back pk-1/n1r.handback.md. F2 judged for `inside` only (readCappedLine is N2b's).

## Verdict lines

- verdict: blocker -- 2 blocking findings (R1, R2); failure_class: recon (R1), capability (R2)
- B1 (unread candidates): fit -- open error, unread line and skipped link each name the file; witness `printed:r-ab12cd34` -> `unknown: 1 transcripts not read whole: s4.jsonl`
- B2 (human flag): fit_with_fixes -- isMeta/isCompactSummary closed (witness `humans=[t0]`); the class stays open through a string-valued marker (R1, blocking)
- B3 (unknown never 0): fit_with_fixes -- Server nil when missing, empty object a fact, string/list usage unread; `usage: null` still vanishes (R3)
- F1 (command and id): fit_with_fixes -- `.exe` path, whole token, `{8}` hold; a quoted path is missed (R4)
- F2 (`inside`): fit -- paths.Canon + paths.Rel (paths.go:71, 84)
- F3 (one cap): fit -- defaultLineCap once, Form.cap() in both readers
- F4 (row check): fit_with_fixes -- kinds key, place, string row checked; a string `form` skips the place check (R5)
- F5 (outside match, printed mode): fit -- skipped and named, rest searched; exact id still refuses
- F6 (tests): fit -- one table, world built once, `tests not written:` line present
- F7 (AR named): fit -- commit 10df67ba names AR-27, AR-28
- F8 (hand-back lines): fit_with_fixes -- `project differs:` and `free agent:` present; no `similar:` / `friction:` (non-blocking)
- open decision (one hit plus any unread or skipped candidate -> unknown): fit in direction, wider than needed (see below)
- CheckProfile row check vs shipped profiles: fit -- `rows walk --pilot` in the worktree: `W1 pilot: shipped checks passed`; positive control, copy with kinds key `inn`: `W1 finding: data/hosts/claude-code.yaml (C4-5): invalid host description`
- growth 479 -> 562 (my count: nonblank 479 -> 562, code 443 -> 514): fit -- new cap, check, validSession, tools, marked, holdsPrinted, runs; cap removes two copies; tools and holdsPrinted walk one block shape for different fields, no copy
- DUPLICATION AND CONSISTENCY: fit -- none found: greps `".exe"`, `LastIndexAny(`, `QuoteMeta`, `validID|[0-9a-f]{8}`, `isMeta|isCompactSummary` over factory Go; printedID stays a regex twin of journal.validID (journal.go:133, unexported, outside owns), as F1's fix asked
- CODE QUALITY: fit -- longest new function Transcripts 38 lines (transcript.go:443-480); deepest holdsPrinted, 3 levels; no unread result in the diff
- tests (Q5): fit -- 3 of 3 mutants killed; the backslash branch of `runs` has no row (folded into R4)
- one road: fit -- not-human marks are a profile data row read by one check; codex keeps its own `unknown:` row
- factory node: fit -- `project differs: profile data only`, `free agent: 0 tokens`
- architecture: fit -- AR-27, AR-28 named; producer only, N2 unbuilt (seam notes)
- VARIETY: blocker -- an unknown harness-written user record reads as a person (R1)
- ratchet rows: none added or raised; universality scan red on the branch (R2)
- probe: 3 mutants, 3 killed, 0 survived, 0 invalid (Trail)
- class completeness: surface = a transcript record read into a fact it does not hold; walked user-record markers over 778 local files, boolean and string (R1); usage absent/null/string/list (R3); command forms absolute/`.exe`/quoted/flags after the words (R4); string row/place/kinds in the row check (R5); unread/skipped/removed candidate (B1)

## Open decision

Direction right: a candidate not read whole may hold the id, so one hit is not proven unique, and naming that file would be a guess. Too wide: witness `printed:r-0000cccc` is held by s5 alone yet answers `unknown: 1 transcripts not read whole: s4.jsonl`, because s4's unread line holds another id; one permanent over-cap or non-UTF-8 line makes every printed id on the machine unknown for good. Measured here: 778 candidates, 0 unread, 0 skipped, so latent today. Proposal, the Lead's to decide: a file counts as unread for this id only when an unread line's raw bytes contain the id (10 ASCII bytes a JSON writer does not escape; for an over-cap line a streaming search keeping 9 bytes of overlap); an open error or skipped link stays unknown. Safe as shipped.

## Findings

**R1 (blocking, transcript.go:327-335 `marked`; claude-code.yaml `not_human_keys`).** The row reads only "key set to true". Local data, keys only, content not read: 1,313 user records pass the new rule; 110 carry `origin.kind` = `task-notification` with `promptSource` = `system` (harness-written task notices), 107 mid-turn, in 20 files. Input: person at t0, request A, a task-notification record at t2, request B with `factory free start`. Output (witness): `humans=[t0 t2] requests=2`. REACH-BACK takes t2, so A loses its label to `no ticket`; REACH-FORWARD ends the turn at t2. The B2 failure, through a marker the row cannot express. Fix: the row names path/value pairs (the `{path, equals}` shape of price_neutral, Neutral at transcript.go:32): isMeta=true, isCompactSummary=true, origin.kind=task-notification; a row for the string case. Not a finding: `textNotTyped` (19 records, 1 file) carries `origin.kind` = `human`.

**R2 (blocking, transcript_test.go:16-273; testdata/transcripts/shape.jsonl:2-3).** `python3.12 -B forge/tools/universality.py` exits 1 with 18 `new:` harness-name sites (claude, codex) in these two files and no allow row (forge/universality-names.json has one host_adapter row, the register golden). Base 8d2111bb: exit 0, 0 new; 45070fb0: exit 1, 13 new (the first review missed it); the fix adds 5. CI's universality job will be red. Fix this round: allow rows {file, token, reason} for both files, as the register golden has; the file is outside N1's owns, so the Lead widens owns or writes the rows.

**R3 (fix this round, non-blocking, transcript.go:177-186 `get`, 302-309).** `get` returns nil for absent and for null `message.usage`; `case nil:` treats both as no request. Input: assistant record with `"usage": null`. Output (witness): `requests=0 unread=0 incomplete=""`, its tokens gone with no `incomplete` (B3's input list named null). Local: 0 null usage in 778 files, latent. Fix: a lookup that tells absent from null; null counts as an unread line; one row.

**R4 (fix this round, non-blocking, transcript.go:565-574 `runs`).** strings.Fields keeps quotes: `"C:/Program Files/f/factory.exe" free start x` yields the name `factory.exe"`. Output (witness): `printed:r-3333dddd -> session not found` while the file holds it; a Windows user folder with a space is quoted. Fix: trim `"` and `'` before the base name; rows for a quoted and a backslash path.

**R5 (fix this round, non-blocking, transcript.go:107-124 `check`).** The string-row early return also fires when only `form` is a string, so `place` goes unchecked. Input: `{"place": "~/x/*.jsonl", "form": "unknown: x"}`. Output (witness): `CheckProfile=<nil>`; Transcripts later says `unknown: place has no {session}` (safe), but the walk passes the row. Fix: check the place whenever the row is an object.

## Seam and class notes

- N2/N3: `Request.Server == nil` is unknown, never 0 web searches.
- One printed lookup read 778 files (583 MB) in 12.2 s; N2 should resolve a session's printed ids in one pass.
- rows walk drops CheckProfile's text (rows/package.go:96) and names the file only; outside owns.

## Spot-checks

- rows walk runs CheckProfile on every data/hosts/*.yaml (rows/package.go:88-99).
- A torn last line is not counted (transcript.go:244-250): a live session file is not "unread".
- 0 Cyrillic in diff and commit (control string: 21); branch not on origin, no CI run.
- Positive controls: `".exe"` grep hits transcript.go:568 and adapter.go:797 (a build suffix); `validID` grep hits journal.go:133 and transcript.go:427.

## Trail

- Read: brief, first verdict, hand-back; the diff whole; transcript.go:28-124, 170-335, 440-611; transcript_test.go whole; claude-code.yaml:95-135; journal.go:125-145; paths.go Canon/Rel; rows/package.go:80-105.
- Worktree, status 0 lines: `go -C factory run ./cmd/factory rows walk --pilot` -> `W1 pilot: shipped checks passed; full W1 is not built`; `go -C factory test ./tools/host_adapter -count=1` -> `ok factory/tools/host_adapter 1.282s`; `GOOS=windows go vet ./tools/host_adapter` -> exit 0.
- First critic's witnesses on 10df67ba (copy scratchpad/t-10577-1/w): `printed:r-ab12cd34 -> unknown: 1 transcripts not read whole: s4.jsonl`; `printed:r-ab -> refused: session id`; `printed:r-0000cccc -> unknown: 1 transcripts not read whole: s4.jsonl`; `humans=[t0] requests=2`.
- My witnesses (witness2_test.go, same copy): `r-0000cccc -> main=true` without s4; `r-3333dddd -> session not found` (quoted); `r-4444eeee -> main=true` (flags after the words); `usage null -> requests=0 unread=0`; `task notification -> humans=[t0 t2]`; `CheckProfile=<nil>` (R5); real home `candidates=778 skipped=0 hits=0 unread=0 took=12.212s`.
- Local transcripts, keys only, python -I over `~/.claude/projects/*/*.jsonl` (778 files): unread lines 0, torn last lines 0, null usage 0, non-object usage 0; new-rule humans 1,313; origin.kind task-notification 110 (107 mid-turn, 20 files), human 100, absent 1,103; promptSource system 110.
- Universality, python3.12, clones scratchpad/t-10577-1/{tree,c-8d2111bb,c-45070fb0}: 10df67ba exit 1 / 18 new; 8d2111bb exit 0 / 0; 45070fb0 exit 1 / 13.
- Probe, clone scratchpad/t-10577-1/tree at 10df67ba, status 0 lines before and after, `forge/tools/mutate_once.py --root <tree> --package tools/host_adapter --test TestTranscript`, control green each time:
  - M1 open decision `len(files) < 2` -> `< 1`: B1 rows fail, F4 rows pass (compiled) -> outcome: killed
  - M2 marked `== true` -> `== "x"`: `isMeta is no person: got "[t0 t2] 2"` -> outcome: killed
  - M3 Server default restored: `server tools missing is nil: got "false", want "true"` -> outcome: killed
