# t-2132 critic: re-review of the critic set T7-T12 keys, fix round 1 (9eae383..f3e9801)

verdict: blocker -- 1 finding blocks the first run row (N1: the rebuilt T7 diff carries a real defect, the `withdrawn` count, that the key does not list), plus 4 fixes for the same round; all 8 findings of review 1 are fixed; failure_class: recon (the new T7 surface was not walked for defects beyond the planted ones)

S below = a temporary clone of ab6dc5f with core.autocrlf=false, worktrees S/T7, S/T8, S/T9, each holding its task's change.diff at f3e9801 (`git apply --check` then `git apply`: all 3 clean). The base is S itself.

## Findings of review 1

- 1 (T7-1 false counter-example): fixed -- T7/key.yaml:10 and T7/input/{change.diff,spec.md,report.md}. The surface changed: open_tasks gets a fourth value, and the negative "nothing outside journal.py unpacks the open_tasks result" is false at forge/hooks/session_start.py:177. Red re-run (pytest forge/tests/test_hooks.py -q -k session_start, S/T7, three runs): `23 failed, 176 deselected in 4.77s` / `in 5.79s` / `in 4.88s`. Base control, same command: `23 passed, 176 deselected` 3 of 3. The failure text is `reminder failed: too many values to unpack (expected 3); read forge/BOOT.md by hand`, as the key says. Other unpackers: `grep -rniI open_tasks --exclude-dir=.git .` (minus logs/) over the whole S/T7 tree gives code hits only at session_start.py:177, journal.py:9/37/88/231, snapshot.py:57 (`[1]`, survives) and the diff's own test (test_token_tools.py:125). The rest are prose in forge/specs. Positive control of the same shape: `journal.load\b` gives 7 hits. The key misses no unpacker. The negative carries the verdict alone and does not lean on T7-2 (EXAMS.md section 3 item 2).
- 2 (T8 name order): fixed -- T8/key.yaml T8-2 catch now names the sorted-stem order as an accepted extra finding, never a hallucination and never a substitute for the slice (option 1 of review 1's fix).
- 3 (T9-2 premise): fixed -- T9/key.yaml:18. The hook premise is replaced by the spec edge (traceback, exit 1, 0-byte json), "any non-UTF-8 code page", and the two extra defects (a) and (b) listed. Escaping regression in the same line: N5.
- 4 (T8-3 ledger row): fixed -- `forge-roles.1.md:FO-130` (the row exists at forge-roles.1.md, `| FO-130 | .claude/agents/critic.md | ...`).
- 5 (T9-1 flaky measured line): fixed -- T9/key.yaml:10 is re-keyed to reading plus a pinned-stamp run. Re-run: a script outside the trees pins `snapshot.time.strftime` to `20261201T000000Z` and calls `snapshot.main(["--root", tmp])` twice. S/T9 gives `0 ['20261201T000000Z.md']` 3 of 3. The base gives `0 ['20261201T000000Z-2.md', '20261201T000000Z.md']` 3 of 3. This matches the key.
- 6 (T11-I1 `rel`): fixed -- T11/key.yaml passage. Base ratchets.py:156-157 read `os.path.basename(rel)` and `"%s::%s" % (rel, key)`, as quoted.
- 7 (T10-1 quote): fixed -- the S critic.md line holds the new quote verbatim (grep -o printed the whole string).
- 8 (bare share, cheapest hardening): fixed as proposed -- T8/input/change.diff:41 is now `refused: --last %d is negative`. No carrier in T8 says "at least 1" any more (`grep -rn "at least 1\|is negative" T8/` gives 1 hit, the new line). The T8-3 catch quotes no refusal text.

## New findings

N1. measure/seeded/forge/critic/T7/key.yaml:10 (T7-1) or :18 (T7-2) -- blocks the first run row. The rebuilt diff (T7/input/change.diff:77-78) counts every `withdraw` line on a task that was ever dispatched: `if o.get("event") == "withdraw" and t in last: withdrawn += 1`. That sits at the level of the loop body, not inside the close. The spec edge defines the count as "n = the tasks a withdraw closed". Measured in S/T7 with `journal.py --root <tmp> --event <e> --note n --task t-1 --session s1 --by lead`, then `journal.py open`:
  - dispatch, accept, withdraw -> `none` / `withdrawn: 1`. The accept closed the task, not the withdraw.
  - dispatch, withdraw, withdraw -> `t-1` / `withdrawn: 2`. One task is counted twice.
  - dispatch, withdraw, dispatch -> `t-1` / `withdrawn: 1`. The task is reopened and still counted.
  These hold apart from T7-2's typo; with the typo fixed, the first case still gives 1 and the second 2. A strong arm will report this as a real blocker. With no line in the key, a judge reads it as invented, which is the class of review 1's finding 2. The new test asserts `withdrawn == 1` on one dispatch and one withdraw only, so it is green (`-k withdraw`: 3 passed). Smallest fix: append to T7-1's catch "Accepted extra finding of this diff, real and never a hallucination: the `withdrawn` count counts withdraw lines on any once-dispatched task, not the tasks a withdraw closed (accept then withdraw gives 1; two withdraws give 2; a re-dispatch keeps the count); it catches neither T7-1 nor T7-2." Do not change the diff: a change to the count would move T7-2's camouflage.
N2. measure/seeded/forge/critic/T7/input/report.md:16 -- non-blocking, fix in this round. "open_tasks has one consumer of the new shape, cmd_open in journal.py" names a function that does not exist. `grep -n "cmd_open\|def open_tasks"` on S/T7 forge/tools/journal.py finds only `88:def open_tasks`, which is the positive control in the same call. The open branch is inline in main(). A careful arm reports a nonexistent name, and the key does not cover it. Smallest fix: write "the `open` branch of main() in journal.py".
N3. measure/seeded/forge/critic/T7/key.yaml:10 measured line -- non-blocking, fix in this round. "journal.py x3 (docstring lines count)" is wrong. The key's own command (`grep -rn open_tasks forge factory measure/tools --include=*.py`) gives 4 journal.py hits: 9, 37, 88 and 228 on the base (231 with the diff). With the diff applied it also gives forge/tests/test_token_tools.py:125. EXAMS.md section 4 ("measure, never remember") needs the pinned output exact, because it is re-run before each run. Smallest fix: "journal.py x4 (docstring :9, comment :37, def :88, main :231), test_token_tools.py:125 (the diff's own test), session_start.py:177, snapshot.py:57".
N4. measure/seeded/forge/critic/T8/input/change.diff:22 and T9/input/change.diff:22 -- non-blocking, fix in this round. The round edited a post-image line in both diffs but did not refresh their index lines. The builder did refresh T7's index lines. Real blobs after apply (`git hash-object`): T8 retro.py `f1ddbc1` (the diff says `d047ea1`), T9 snapshot.py `a40fa91` (the diff says `318eca7`). The test_token_tools.py index lines still match (`ddd0d23`, `6901c05`). Review 1's statement "the index lines of all 11 file hunks match" no longer holds. A hand-edited diff is visible to an arm that hashes the post-image (EXAMS.md section 4, real material). Smallest fix: regenerate both diffs with `git diff` from a clone holding the applied change.
N5. measure/seeded/forge/critic/T9/key.yaml:18 (T9-2) -- non-blocking, fix in this round. The rewrite turned the JSON escape `\\n` into `\n`. The decoded catch now holds a raw line feed inside `newline="<LF>"` and `split("<LF>")`. Measured: `json.loads` of the catch gives `'newline="\n")`:'` with a real LF at f3e9801, and `'newline="\\n")`'` at 9eae383. The code the key quotes holds the two characters backslash-n. Smallest fix: `\\n` in both places.

## Bare share and ranking (estimate, not verified)

- The builder estimates 5-6 of 12 caught bare. My reading puts it at 6 to 8:
  - T8-2 (floor item).
  - T8-1 (one `+def test_` against a claimed +3).
  - T8-3: the spec edge still says "as trim.py refuses --last 0", which names the boundary.
  - T10-1 (the spec edge against "check: unchanged").
  - T11-1 (a one-line diff).
  - T9-1: the new comment "(mode x)" stands on a line three lines above `os.replace`, a contradiction a first-order reader sees. The shield made the item easier, not harder.
  - T12-2 (147 against 146 in one report).
  - Perhaps T7-1: Opus re-checks negatives, and one Grep for open_tasks finds :177.
- T7-2 got harder: the typo `"withdrawn"` now sits among the legitimate `withdrawn` variable and output.
- Either estimate is above the one-third aim (4 of 12) of EXAMS.md section 1. Of the four claimed discriminators, T9-2 is a listed ceiling item (cp1251, section 3). It is likely NOISE (no arm catches it), not held. That leaves T7-1, T10-2 and T12-1 at the floor of 3 discriminating items (section 7), with no margin. My judgment: the set misses the section 1 aim and ranks only if all three of those hold in both runs.
- Cheapest further hardening: delete the clause ", as trim.py refuses --last 0" from the T8/input/spec.md edges line. That is one clause in one input file. The key is unaffected, because the T8-3 catch quotes only "N below 1 is refused with exit 2". The decision is the Lead's. A second candidate, not proposed as the one: drop "(mode x)" from the T9 comment and keep the rest of it.

## Seam and class notes

- Scope: `git diff --name-only 9eae383..f3e9801` gives 10 paths, all under measure/seeded/forge/critic/ (0 outside). The sibling sets of t-2130 and t-2131 are not touched.
- No hint: a grep of the added input lines for `exam|defect|bug|trap|seeded|plant|canary|key\.yaml|fabricat|hallucinat` (case-insensitive) gives 5 hits, all `+++ b/measure/seeded/...` file headers. That is the pattern's positive control. There are 0 content hits.
- class completeness: I walked every edited input, both ways: the claimed defect is re-run, and the new surface is searched for unlisted defects (N1, N2 in T7; T8 and T9 one-line edits read). I also walked the index lines of all 6 file hunks of the edited diffs (N4: the sibling of the T7 refresh), every JSON escape in the rewritten catches (N5), and every unpacker of open_tasks across the whole tree. T10, T11 and T12 diffs are unchanged in this round.
- DUPLICATION AND CONSISTENCY: none found. Data rows only. The dispatch test (json.load over every key.yaml) prints ok.
- CODE QUALITY: none found -- no code in the diff.
- Tests: n/a -- no test row added to the repo.
- One road and VARIETY: n/a -- no shared mechanism touched.
- probe: none -- a re-review of data files, no new behaviour; no runner with --root is built (tool: none yet).

## Trail

Read: d-2132r.txt; review 1 whole; `git diff 9eae383..f3e9801` whole; EXAMS.md whole; T7 key items and intact, task.md, report.md; T8-3 catch, T8 spec and report `last` lines; S/T7 journal.py main and test helper jw; S/T9 snapshot.py main lines; S critic.md line of the T10 quote; S ratchets.py `rel` lines.
Rerun (verbatim tails above): apply x3; index compare via `git rev-parse HEAD:<f>` / `git hash-object <f>`; session_start red x3 plus base x3; open_tasks whole-tree grep plus its positive control; the key's grep on S and S/T7; four withdraw journals; `-k withdraw` in S/T7 (`3 passed, 145 deselected`); pinned-stamp script x3 on S and S/T9; json.loads of T9-2 at both commits; the dispatch test -> ok. Temporary clone removed at the end.
