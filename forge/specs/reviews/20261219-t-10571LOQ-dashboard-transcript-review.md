# Review t-10575LOQ: node N1 TRANSCRIPT READER (t-10571LOQ, w/t-10571LOQ at 45070fb0, diff 8d2111bb..45070fb0)

Critic, diff gate. Card: forge/specs/20261219-dashboard-free-cut-draft-b.md section 4 N1; spec 1b N1 and section 2 READ, DEDUPE, TRANSCRIPT, BOUNDS; measure/runs/20261213-transcript-usage-read/notes.md; factory/RULES.md; builder hand-back pk-1/n1.handback.md.

## Verdict lines

- verdict: blocker -- 3 blocking findings (B1-B3); failure_class: capability (B1, B3), recon (B2)
- owns: fit -- six files, all in owns; adapter.go +2 lines (the field only)
- read table (1b N1 verbatim): fit_with_fixes -- every row present except the second half of "torn last line not taken, then taken after its newline" (F6)
- Transcripts table: fit -- ../x, printed once (e-), twice -> `ambiguous: 2`, echo -> no match, none, refused char, depth-2 child, symlink out
- red-before: fit -- builder's two mutant reds match the card's two lines; my 3 mutants all killed (Trail)
- edge row absent -> `unknown: not in profile`, loads: fit (TestTranscriptsOutsideAndAbsent)
- edge path outside the place -> refused, named: fit (mutant 2 killed); blast radius in F5
- edge identity (printed id only in its own command's result): fit_with_fixes -- the call/result pairing holds; command text and id matched as substrings (F1)
- edge unknown never 0 (AR-28): blocker -- B3 (server tools absent -> empty map; usage of another shape dropped silently)
- DoD: fit -- go test ok (my rerun), `rows walk --pilot` "shipped checks passed" (my run), 0 Cyrillic and 0 control bytes in the diff (my count); AR-5 and reader Greps: not in the hand-back, not verified
- size 443 vs 420: fit -- +23 nonblank non-comment (my count 443), `estimate, not verified`; no size row read; branch not pushed, so no CI run to read
- portability (go-windows): fit_with_fixes -- `GOOS=windows go vet` clean (my run); HOME and USERPROFILE both set in the world; Windows `factory.exe` command form never matches (F1)
- decision absent neutral field -> `incomplete: <field>=missing`: fit -- safe direction; 24,523 of 24,523 local usage records carry all three fields
- decision unknown form -> `unmeasured: no usage form: <text>`: fit -- 1b's `for <harness>` needs the harness, which only N2 holds (seam note)
- decision prefix map in code: fit -- r-/e- are the cut's two printed writers (part B section 5 row "no profile session id"), package-internal, not project variety; the command-text match is F1
- decision profile id in two project folders -> `ambiguous: n`: fit -- never guessed
- decision dedupe inside one file, tool names of all records kept: fit -- 1b N2 owns "dedupe across files"
- decision usage record with no key -> unread line: fit -- the session turns `incomplete`
- decision no row check in CheckProfile: fit_with_fixes -- unknown keys are refused at decode (strictObject); kinds map keys, `{session}`, the `unknown:` word are not (F4)
- decision line cap 16,777,216: fit -- spec value; code repeats it twice (F3)
- decision synthetic fixture: fit -- shape.jsonl read whole: invented ids and values
- decision "line over the cap skipped uncounted, fixed": fit -- the 17 MB row counts it (Unread 2)
- one road: fit_with_fixes -- every harness fact is a data row of the profile, codex says its own word; command-form match in code (F1)
- factory node (`project differs:` / `free agent:`): fit -- carried by the card; the hand-back summary lacks the report's own lines (F8)
- seams: fit -- claude-code.yaml and codex.yaml rows appended last, adapter.go field appended; nothing reordered
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F2 (`inside` beside paths.Canon/paths.Rel; readCappedLine beside launch.go readLine; printedID beside journal.validID)
- CODE QUALITY: blocker -- B1 is an unread result (scan's count and error discarded); no function over 60 lines (longest Transcripts, transcript.go:385-417); printedFiles has 3 control levels plus a closure (transcript.go:464-483), not over the rule, flattened by B1's fix
- tests (Q5): fit_with_fixes -- killing power 3/3; F6 (two tables, world built twice, the torn half missing with no `tests not written` line)
- architecture / AR named: fit_with_fixes -- touches AR-27 and AR-28; the commit names neither (F7); the reader N2 is not built, so the producer is walked against 1b's reader text only
- VARIETY: blocker -- an unknown human marking (B2) and an unknown usage shape (B3) take a default silently
- ratchet rows: none added or raised in the diff
- probe: 3 mutants, 3 killed, 0 survived, 0 invalid (Trail)
- class completeness: surface = the reading of a transcript record or file into "nothing": walked open error, read error, over-cap, non-UTF-8, non-JSON, torn line in the printed search (B1); human, meta and compaction user records (B2); absent object fields usage, server_tool_use, cache_creation, model, speed (B3, seam note); outside-place match in both modes (F5)

## Findings

**B1 (blocking, transcript.go:464-483, 400-416).** printedFiles calls `scan` with `_, _ =`: a candidate that cannot be opened, or whose lines are unread, counts as "does not hold the id". Input: s1 and s4 both ran `factory free start` printing r-ab12cd34; s4's result line holds one non-UTF-8 byte. Output (witness, Trail): `printed:r-ab12cd34` -> main = s1, Why "". Right: s4 is unknown, so the answer is not one file (1b TRANSCRIPT "two or more -> ambiguous, never guessed"; RULES "an unknown is never reported as a fact"). Same with a file removed between Glob and scan, and with 0 hits -> "session not found" where the truth is "not read". Fix: printedFiles returns the files it could not read whole (open error, read error, Unread > 0 with no hit); one hit plus any of those -> `unknown: <n> transcripts not read whole`, 0 hits plus any -> the same, not "session not found".

**B2 (blocking, transcript.go:268-280; claude-code.yaml `human`).** The human flag is "type user and no tool_result block". Measured over the 774 local main transcripts (keys only, Trail): 1,822 records pass that rule, 519 of them carry `isMeta` or `isCompactSummary` (harness-injected), 325 of those come mid-turn (after an assistant record or a tool result) in 11 files. Input: person message at t0, request A, an isMeta user record at t2, request B with `factory free start`. Output (witness): Humans = [t0 t2]. REACH-BACK takes "the last human message before" the start = t2, so A loses the request's label to `no ticket`; REACH-FORWARD (part A, Q1) stops at the next "human message" and cuts its turn early the same way. Fix: a form row naming the record keys that mark a non-human user record (claude-code `isMeta`, `isCompactSummary`), read by the human check; a fixture row per key.

**B3 (blocking, transcript.go:281-283, 307-311).** 1b READ: "A named field missing -> that kind `unknown`". (a) `server_tool_use` absent -> `q.Server` is an empty map, the same value as "no server tool used": N2 and N3 price 0 web searches, exact, no `incomplete`. (b) `message.usage` present but not an object (null, a list, a new shape) -> the record is silently no request and no unread line: its tokens vanish without `incomplete`. Local data: 0 of 24,523 usage records lack server_tool_use, so latent here, but the form row exists for every harness. Fix: a missing server-tools field marks the request (a `Server` nil vs empty, or an `unknown` entry the reader prints); a non-nil, non-object value at `usage` counts as an unread line. Sibling axis: `model` and `speed` missing read as "" (seam note).

**F1 (fix this round, transcript.go:376, 381, 472, 474).** The command is matched by `strings.Contains(command, "factory free start")` and the id by `strings.Contains(text, id)`. Witness: a call `C:/f/bin/windows-amd64/factory.exe free start x` whose result prints r-0000cccc -> "session not found" (START.md: `factory.exe` on Windows). `printed:r-ab` -> found the file that printed r-ab12cd34. printedID allows 1-64 hex while journal.validID (journal.go:133) is exactly 8. Fix: compare argv0's base name without `.exe` and the two words after it; match the id as a whole token; `{8}`.

**F2 (fix this round, transcript.go:452-461, 183-197, 376).** `inside` re-implements tools/paths (paths.Canon, paths.Rel: "the one comparison of two paths", case fold on Windows/macOS, Abs error returned), already reused by install.go:162. readCappedLine is a second capped line reader beside launch.go:485 readLine; launch.go is outside N1's owns: proposed node, executor N2b (owns launch.go), the Lead to open it. printedID: F1.

**F3 (fix this round, transcript.go:245-247, 468).** The 16 MiB default is written twice beside the data row, and printedFiles uses `max(f.LineCap, 1<<24)`: a profile cap of 1 MiB is honoured by ReadTranscript and ignored by the printed search. Fix: one constant, the form's cap in both.

**F4 (non-blocking, transcript.go:80-88).** CheckProfile refuses unknown keys but passes a `kinds` key outside kindNames (a typo makes that kind `unknown` in every request, unnamed), a place without `{session}`, and a string row that is not `unknown: ...`. Fix inside owns: Form/Transcript UnmarshalJSON validate them, so `rows walk` names the row.

**F5 (non-blocking, transcript.go:442-445).** One outside match refuses the whole lookup; in printed mode the pattern is every session, so one linked project folder refuses every printed id. Safe direction; with B1's fix, a refused candidate becomes one more unknown candidate.

**F6 (non-blocking, transcript_test.go:141-208).** Two parameterised tables plus a world built twice (TestTranscripts, TestTranscriptsOutsideAndAbsent); the symlink and codex rows fit TestTranscripts' world as cases. The torn row checks "not taken" only; "then taken after its newline" is the ordinary complete-line path, equivalent, but the report owes a `tests not written:` line.

**F7 (non-blocking).** Commit 45070fb0 names no AR-n; the fix commit names AR-27 and AR-28.

**F8 (non-blocking).** The hand-back as saved carries no `project differs:`, `free agent:`, `similar:` or `friction:` line; the DoD asks for the first two in the report.

## Seam and class notes

- N2 consumes `Found.Why` words: "session not found" and `ambiguous: 2` (card text) differ from 1b's `unmeasured: session not found` and `ambiguous: <n> transcripts`; N2 adds `unmeasured:` and `for <harness>` (D2).
- `Request.Model` and `Speed` are "" when missing; N3 must read "" as unknown, never as the default speed.
- A child's `ToolUseID` at depth 2 names a call in its parent child's file, not the main file; N2 reads ToolAt of that child.
- `Read.Unread` and `Incomplete()` are per file; N2 sums them per session.

## Spot-checks

- Unknown keys refused in the row: strictObject with DisallowUnknownFields (transcript.go:71-78) under local.DecodeJSON; positive control: the shipped row loads (rows walk pilot green).
- No other dotted-path walker or union decoder: grep `UnmarshalJSON` over factory Go -> 2 hits, both transcript.go; grep of the split-on-dot shape -> 1 hit (transcript.go:143); positive control: the same grep finds transcript.go.
- Path resolver twin: grep `EvalSymlinks|func inside|func within` -> paths.go:29,76, install.go:162, transcript.go:452-454.
- Printed id form: journal.go:133-141 validID, length 10, 8 hex.
- Real data claims are key counts only; no content read into this file.

## Trail

- Read: transcript.go whole; transcript_test.go whole; diff of adapter.go, claude-code.yaml, codex.yaml, shape.jsonl; launch.go:146-158, 455-505; adapter.go:195-240, 860-870; local/json.go:1-60; paths.go:1-90; install.go:155-170; journal.go:60-75, 133-141; draft-b section 4 N0-N1b; 1b N1 and section 2 READ, DEDUPE, TRANSCRIPT, BOUNDS; draft A REACH-BACK/REACH-FORWARD lines; notes.md; RULES Identity, Money, Writing, Universality, One action; mutate_once.py.
- `go -C factory test ./tools/host_adapter -count=1` (worktree) -> `ok factory/tools/host_adapter 1.138s`; `-run 'TestReadTranscript|TestTranscripts' -v` -> 3 PASS (0.41 s, 0.01 s, 0.01 s).
- `go run ./cmd/factory rows walk --pilot` -> `W1 pilot: shipped checks passed; full W1 is not built`. `GOOS=windows go vet ./tools/host_adapter` -> clean.
- `git ls-remote origin refs/heads/w/t-10571LOQ` -> empty (no CI run).
- Scratch clone `scratchpad/t-10575-1/tree` at 45070fb0, `git status --porcelain` 0 lines before and after; runner `forge/tools/mutate_once.py --root <tree> --package tools/host_adapter`, control green each time:
  - M1 count: drop `i >= 0` -> TestReadTranscript `10^13, negative, string: got "unknown -1 unknown"` -> outcome: killed
  - M2 inside: drop the `..`+separator prefix check -> TestTranscriptsOutsideAndAbsent `a link out of the place: {Main:.../link.jsonl ... Why:}` -> outcome: killed
  - M3 keep: `>` to `>=` -> TestReadTranscript `tie keeps the earlier: got "2 9 [later]"` -> outcome: killed
- Witness, separate copy `scratchpad/t-10575-1/w/factory`, file witness_test.go (mine): `printed:r-ab12cd34 -> main=true why=""` (B1); `printed:r-ab -> main=true` (F1); `printed:r-0000cccc -> main=false why="session not found"` (F1); `humans=[t0 t2] requests=2` (B2).
- Local transcripts, keys only, python over `~/.claude/projects/*/*.jsonl` (774 files): `human_by_builder_rule 1822, isMeta 488, isCompactSummary 31`; meta mid-turn 325 in 11 files; usage records 24,523, server_tool_use, cache_creation, iterations, inference_geo present in all.
