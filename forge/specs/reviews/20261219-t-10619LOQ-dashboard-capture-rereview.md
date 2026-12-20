# Re-review t-10638LOQ: dashboard N2 CAPTURE fix round (t-10619LOQ, 8e50dbbc over dc263679)

Prior review: `forge/specs/reviews/20261219-t-10619LOQ-dashboard-capture-review.md` (F1-F9). Input on the builder side: the Lead's summary of the hand-back (`dn2b.handback.md`), not the builder's own text.

## Verdict lines

- N2 CAPTURE fix diff: blocker -- 3 findings block the merge (N1-N3), 3 do not (N4-N6); failure_class: capability.
- F1 (unknown part in the second sum): in part -- `tallyOf` + `unknownCompared` + `addKinds` close (a) null usage, (b) total-only write, (d) unread lines, each a row (S7, S8, S9; mutant 3 killed); (c) main file not read is in code, no row (N4); the unknown-part class has one more member: a server-tool count that is not a number is summed as 0 (N2).
- F2 (two printed starts, one file): fixed -- `callers` joins units by main file; row "two printed starts of one file: one row each" (`1 1`); mutant 2 killed.
- F3 (child absent while spawned): in part -- `spawn_tools` is a profile data row (no harness name in Go); a spawn with no child file gives `child: unmeasured: file absent` (row on session C); the absent key is a silent default (N1).
- F4 (VARIETY): fixed -- unnamed usage source -> `not measured: usage source <v>` (row `result_line`); no date -> `unmeasured: no date` (row in TestCaptureEdges; `money` checks `validDay` too).
- F5 (rows): fixed -- person guard (mutant 1, the old survivor, now killed), stage ambiguous, no file, no journal, invalid line, missing rate; the P-row time-join red-before is still not attached (builder: not written), not blocking.
- F6 (duplication and quality): fixed as asked (`kinds` reused, `eventCounts` through the `omitempty` JSON tags, `Account.Ends`, `ambiguous: %d requests`, sorted day); the fix adds one new copy (N2).
- F7: fixed -- `Captured.Best` (row) and `Captured.Unmatched` (no row, N4).
- F8: in part -- measured by the builder (1.8-2.0 s, 142,408 KiB peak RSS; the carrier command is not in the summary I was given); whether the spec keeps the word "streamed" is the Lead's decision.
- F9: fixed -- the commit names AR-5, AR-27, AR-28; `similar:` / `friction:` / `project differs:` / `free agent:` are "present" per the Lead's summary only: not checked against the diff here (builder text not attached).
- config key `transcript.form.spawn_tools` absent default: blocker -- absent and `[]` both decode to an empty slice, so no spawn is owed and no word appears (N1).
- one road: fit -- `"Task"`/`"Agent"` only in `claude-code.yaml` and test fixtures (Grep `"Task"|"Agent"` non-test Go = 0; control with tests = 2 hits).
- factory node (`project differs:` / `free agent:`): fit_with_fixes -- carried by the spec for N2; builder lines not seen (F9 row).
- VARIETY: blocker -- N1 (absent profile key -> silent "nothing owed").
- architecture (AR-5, AR-27, AR-28): blocker -- AR-27 holds for token kinds, unread lines, files and children; broken for server counts (N2); AR-5 kept (capture opens no file: `read` goes through `hostadapter.ReadTranscript`).
- tests (Q5): fit_with_fixes -- 3 of 3 mutants killed; missing rows N4.
- DUPLICATION AND CONSISTENCY: blocker -- N2 (the server-count loop at `capture.go:540-544` copies `priceRequest` 393-397).
- CODE QUALITY: blocker -- N2 (nesting 4 in `tallyOf` 531-550), N3 (`models mixed` when no model was read); no function over 60 lines (`tallyOf` 528-568, 41 lines).
- ratchets: none touched; CI run not read here.

class completeness: walked every sum or comparison in `capture.go` and `price.go` with an unknown part (`addKinds`/`SumTokens`, `tallyOf`, `unknownCompared`, `verdict`, `money`, `priceRequest`, `Money`->`Sum`, the server count in both places, `days`/`slices.Min`, an empty `ev`); the profile-key axis (`spawn_tools` absent vs empty, compared with `children` absent and `line_cap_bytes` absent -> `defaultLineCap`); the unknown's carrier axis (Unmeasured with and without `Request`).

## Findings

N1 (blocks, capability, VARIETY/AR-27). `host_adapter/transcript.go:75` `SpawnTools []string` and `capture.go:174-209 read`: a profile with no `spawn_tools` makes `owed` empty, so `absent` = 0 and every spawn with no child file stays silently uncounted. Input -> wrong output: a profile form without the key, a main file with a spawn-tool call and no child file -> no `file absent` word, request total and recon read as complete (`agree` possible). Fix: tell absent apart from `[]` (`nil` vs a non-nil empty slice after decode, or a pointer); absent -> one named unknown (`child: not checked: no spawn_tools in profile`) in `tallyOf.unknown` and the warnings; `[]` keeps meaning "this harness spawns nothing". Row: form without the key -> the word.

N2 (blocks, capability + duplication + quality; AR-27). Surface: a count of unknown value inside a sum. `capture.go:540-544` (new, in `tallyOf`) and `capture.go:393-397` (`priceRequest`) add only `n.OK` server counts. `price.go:300` makes a request with server uses `unmeasured` ("N server tool uses with no rate"). Input -> wrong output: `"server_tool_use":{"web_search_requests":"3"}` (string) -> `count` (transcript.go:162) not OK -> `ServerTools` 0 -> a KNOWN price, whereas the known count 3 gives `unmeasured`: the unknown gives the more certain answer. Same in recon `money`. The loop is also copied (two places), and it is the fourth nesting level of `tallyOf` (531 for / 534 for / 540 for / 541 if). Fix: one helper (or `priceRequest` per request, summing its `ServerTools`) that names a non-OK server count (an `Incomplete` word or a `Why`); `tallyOf` calls it, dropping the inner loop. Row: a string server count -> `unmeasured`.

N3 (blocks, quality: a lying word). `capture.go:608-610 money`: `len(t.models) != 1` returns `not measured: models mixed` also for 0 models. Input: a launch whose transcript was read with no usage record (only a person's line), event tokens 1..5 -> `second sum: differs: in from 1 to 0, ...; money not measured: models mixed` -- no model was read at all. Fix: `0` -> `not measured: no model read`.

N4 (not blocking, tests). (a) `main file not read` (`capture.go:554-556`) has no row; the builder's reason (root ignores permissions) does not hold for another witness: a directory at the main path (`S10.jsonl/`) matches the glob and fails at read (`scan` opens it, transcript.go:280) -- `estimate, not verified`. (b) `SumTokens` returns `unknown` with no row where it is non-empty (R2 row wants `[]`; mutant `return sum, nil` would survive); F1 asked for "SumTokens with a write kind absent -> named". (c) `Captured.Unmatched` is carried with no row (`capture.go:79`; dropping it survives). One table row each in the existing tables.

N5 (not blocking, seam for N4). A caller session's `child: unmeasured: file absent` (`read(u.session, "", f)`, capture.go:248) and its siblings `child: unmeasured: <Why>` (287) and `spawn not found` (304) carry `Request: ""`, although the spawn's `ToolAt` time labels a request on the timeline. N4's per-request total then has an unknown part named only on the session. Fix of this round or the Lead's word: carry `at(t).request` on those rows.

N6 (not blocking). A spawn-tool call that failed (denied, error result) writes no child file and is counted `file absent`: a false unknown, safe direction; named so N4's wording does not say "lost".

## Seam and class notes

- `journal.go`: additive (`Account.Ends`, filled on the one pass; first path_end per matched request, as the old `capture.end` loop took it). `journal.Tokens` has `omitempty` on every field and `valid()` refuses `tokens:{}`, so a non-nil event with no kind cannot reach `verdict` and give a vacuous `agree` (checked: journal.go `valid`, `free/run.go` writer).
- `host_adapter/transcript.go`: additive (`Form.SpawnTools`, `Read.Spawns`, deduped by id); `Children` with a `Why` always have an empty `ToolUseID` (`readMeta`), so `absent = len(owed) - nameless` does not double-name.
- Joined printed units label rows with the head unit's session id (`printed:r-0000a5a5` for B's rows): one harness session, one id; N4's "by launch" view should not read it as A's launch.
- `days` with one empty date -> `slices.Min` = "" -> `unmeasured: no date`; `slices.Min` cannot panic: an empty `days` means 0 models and `money` returns before it.
- Battery: null usage (S7), sum with one part unknown (S7-S9, N2), comparison with an unknown side (S7-S9), absent token kind (S8), missing rate (bare row), two sessions one file (F2 row), empty input (no journal row); encoding, isMeta/isCompactSummary/isSidechain, quoted path, string-for-object, origin rows: N1's reader (host_adapter rows), N2 reads only `Read`; tier edge / correction path: N3; path with a link: capture opens no path (AR-5). Row to add to `forge/batteries.json`: `money: a count of unknown value inside a sum (a string server count) -> unmeasured, never 0`; `profile: an absent form key that switches a check off -> a named word, never silent`.

## Spot-checks

- Old F1 inputs re-traced on 8e50dbbc: (a) S7 -> `not measured: in, out, cache_read, cache_write, cache_write_1h`; (b) S8 -> `not measured: cache_write, cache_write_1h`; (d) S9 -> `unread lines: 1`; (c) traced: main not in `reads` -> `main file not read` (no row, N4).
- Negative: harness names in non-test Go = 0 with a positive control of the same Grep (2 test hits).
- Hygiene: CR count 0 in capture.go, transcript.go, claude-code.yaml at base and head; Cyrillic in the diff 0 (control: 20,223 Latin letters, python count); `gofmt -l` empty.

## Probe

- control: `git status --porcelain` empty before; the DoD run (TestCaptureWorld, TestReconcile inside) green in the same tree.
- mutant 1 `label`: `bounds[next].start && !spoke(t, bounds[next].at)` -> `bounds[next].start`: killed (TestCaptureWorld: no ticket `0` want `1`; P `23` want `22`).
- mutant 2 `callers`: `head != nil {` -> `head != nil && false {`: killed (TestCaptureWorld: `2 0` want `1 1`).
- mutant 3 `verdict`: `len(nm) > 0` -> `len(nm) < 0`: killed (TestReconcile: S8 `differs: cache_write from 4 to 0 ...`, S9 `agree`).
- `git status --porcelain` empty after.

## Trail

- Read: crdn2b.brief.md, dn2b.handback.md, the prior review; `git diff dc263679..8e50dbbc` (8 files); capture.go 60-130, 172-209, 210-330, 384-400, 484-620; transcript.go 312-325, 395-470, 634-646, `readMeta`, `count`; price.go 296-303, `validDay`; journal.go `Tokens`, `valid`, `ended`, `Accounting`; claude-code.yaml `transcript.form`.
- `cd factory && go test -count=1 ./tools/dashboard/ ./tools/journal/ ./tools/host_adapter/ 2>&1 | tail -4` -> `ok factory/tools/dashboard 0.213s`, `ok factory/tools/journal 3.118s`, `ok factory/tools/host_adapter 1.036s`.
- `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10619LOQ --target factory/tools/dashboard/capture.go ... --package tools/dashboard` x3 -> `outcome: killed` x3.
