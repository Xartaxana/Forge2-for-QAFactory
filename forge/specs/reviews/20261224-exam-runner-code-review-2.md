# Code review 2: exam runner fixes, N1, N4, the tail of N6 (t-10977JEE)

Reviewed: `git diff 25f811fa..31deb91c -- measure forge/tests` (4 files) against spec r1 (20261224-exam-runner-fixes-spec.md, section 1, cards N1 and N4, "N6's tail"). Everything was run on copies of the two commits, never in the worktree, which has since moved on to 4910a779 (N5, not reviewed).

## Verdict

- N1 = L-124 (the run folder is the tree, `score --outages`, `denials`): fit_with_fixes -- the code is right on every value tried; one EXAMS.md sentence lets an unknown denial count pass unread (finding 1).
- N4 = L-44 (the set's residual in the score): fit_with_fixes -- recording, pin and refusals are right; a non-ASCII residual text that `run` accepts crashes `score` on a Windows code page (finding 2), and EXAMS.md names the file's place loosely (finding 3).
- N6 tail (`check_effort` calls `arm.effort_why`): fit -- 100 control pairs, 0 texts differ.
- Review 1 finding 1 (the fourth tree): fit -- the mutant that survived then is killed now.
- The diff as part of the runner pull request: fit_with_fixes. 0 blocking, 3 non-blocking, all fixed in this round.

## Findings

1. **N1: a measured run with an unknown denial count is only named, not read. Non-blocking, fix before merge.** Place: `measure/seeded/EXAMS.md` section 7, "An outage is not a miss", the clause "a row whose `denials` says `unmeasured:` had no readable harness output and is named in result.md".
   - Surface: the two `unmeasured:` texts of `seeded.py::denials`. Only `no raw.txt` means there was no output. `no <key> list in raw.txt` is also written for a readable answer without that key.
   - Input: a harness that answers with `result` and `modelUsage` but no `permission_denials`. This is exactly the JSON of the adapter contract, EXAMS.md 10.2 item 4, under a launch row that has `denials_key`; a harness version that renames the key does the same. My end-to-end run gave four arm rows `status: measured`, `denials: unmeasured: no permission_denials list in raw.txt`.
   - Goes wrong: the reader is told there was no readable output and does not read the answer, so an outage among these runs stays a miss (against I-a). The third clause ("read answer by answer") covers only a launch row with no `denials_key`.
   - Exact fix, text only: "a row whose `denials` says `unmeasured:` is named in result.md, and when its `status` is `measured` its answer is read too (the harness gave no list of denied calls)".
   - Origin: the sentence is the spec's own (card N1, EXAMS.md part); the builder followed it. Card N1 should get the same words.

2. **N4: `score` cannot print a residual text outside the console code page. Non-blocking, fix before merge.** Place: `measure/tools/seeded.py::score` / `::main`.
   - Surface: person-written UTF-8 text that reaches stdout. `set_residual` accepts any UTF-8; stdout is never set to it.
   - Input: a `residual-sets.txt` line holding `→`, stdout in cp1252 (`PYTHONIOENCODING=cp1252`). Result: `UnicodeEncodeError`, exit 1, 0 bytes written: no item line, no rank. The old code scores the same folder with exit 0. On the owner's Windows computer `score ... > score.txt` uses such a code page, and this shows only after the exam was paid for. No row is lost: `PYTHONUTF8=1` is a way round.
   - Today's only residual file, builder/residual.txt, is ASCII, so nothing breaks at this commit.
   - Exact fix: in the `if __name__ == "__main__":` block, before `main` is called, `sys.stdout.reconfigure(encoding="utf-8")`, as `calibration.py`, `dispatch.py` and `worklist.py` do. ASCII output stays byte-equal; in-process tests are not touched.
   - Neighbours: `judge` prints the judge's reason and has had the same weakness since before this diff; the same line repairs it. An `--outages` path with foreign letters goes the same way.

3. **N4: "the set folder's `residual.txt`" does not say which folder. Non-blocking, fix before merge.** Place: `measure/seeded/EXAMS.md` section 6, "Tools".
   - Input: for the regular exam `--set main`, a writer puts the text into `measure/seeded/forge/main/residual.txt`. `set_residual` reads only the folders of the tasks (`architect` to `scout`), so the text is never stored, and nothing says that file was passed over.
   - Exact fix: "Name it in `residual.txt` of the task's folder (`measure/seeded/forge/<folder>/`; ...)".

**Landing condition, not a finding.** The ruling on F1 (a) still holds: N1, N2 and N5 land in one pull request.

## Control values

**Score without the flag**, old code and new code over the same committed rows, both rules, sets `all`, `critic`, `scout`, `builder`:

| form | runs | result |
|---|---|---|
| `--table` | 8 pairs | byte-equal, exit 0 |
| `--date`, every folder | 50 pairs | 46 differ by one last line, `set residual: not recorded` (N4's own change); 4 pairs (two unfinished critic folders) give the same refusal |

**Score with `--outages`, against an independent oracle.** I rewrote `catch` to `unmeasured` by hand in a copy of the rows, ran the OLD code on it, and compared it with the NEW code reading the untouched rows with the flag. Five lists: the real three ids, 40 and 400 random ids, all 1618 ids, an empty list; `--table` and five `--date` folders; both rules. 60 cases, 0 differ apart from the added first and last lines. So no listed run stays a miss and no unlisted run becomes unmeasured. The sha256 over all files of the base is unchanged afterwards. The real list gives `3 of 3`.

**The ids file**, set `all`:

| input | answer |
|---|---|
| a cut id, an upper-case id, ids joined by commas, a `# x` line | refused, naming it |
| a judge's run id, in both forms; an id of set `all` under `--set critic` | refused, naming it |
| absent file; UTF-16 from PowerShell | refused, `absent or unreadable` |
| CRLF with a trailing blank | read, 3 ids |
| an id of another day folder | legal, `0 of 1` |

**Layout**, a whole `run` twice through the real arm.py with a fake harness, on the committed arms.yaml (repo paths and commands replaced; rows `new` and `bare`), task critic/T9:
- each arm's cwd is `<stamp>/<run>`, holds `input/`, and has no `out`, `probe`, `raw.txt`, `out.txt`, `run.json` or `launch.json` in it;
- after cleanup `<stamp>` holds `out`, `probe` and the judge prompt folders only; `out/<run>` has all five files for each arm and judge run;
- `denials` is 3 for a list of three, absent on judge rows, and moves no status; the second exam reused both bare runs, with their counts;
- the canary check reads the same two texts as before, raw and out; `test_seeded.py` holds it.

**N4 texts** (`set_residual` in a scratch git repo): CRLF and blank lines, a BOM-only file (none), U+2028 (two lines, each pinned), two folders in order, no row `new` (`no row new`), an untracked file (its own bytes). Not UTF-8, changed, or deleted while committed: refused. Over the real `main`: four builder lines with the full 40-character sha, then `set residual none: architect, critic, designer, lead, scout`. `run` calls it before `Exam` and `claim_dir`, so a refusal leaves no result folder (test row 3). `score` reads the result folder only.

**Reuse statements of the two commit bodies: true.** HEAD_DIGEST is `cd72a921...` at both commits. The exam and judge fingerprints and the key digest, built by both codes from their own launch rows for critic/T9 (new), scout/T9 (bare as worker) and lead/T1 (new), are equal in every field.

**N6 tail.** 10 level lists x 10 efforts through `check_effort` of both commits (empty, blank, padded, wrong case, Cyrillic, trailing newline, non-string levels): 0 of 100 texts differ. A `launch` that is no map is refused earlier, by `load_arms`.

## Mutants (forge/tools/mutate_once.py, clean clone at 31deb91c, control green first)

| node | change | outcome |
|---|---|---|
| N1 | `without_outages`: only a `missed` catch is changed, a `caught` on an intact passage stays | killed, by the `LOSS` assertion of `test_an_outage_is_not_a_miss` |
| N4 | `set_residual`: `packet` replaced by `raw` | killed, `assert 0 == 2` in `test_a_changed_packet_refuses_the_run` |
| review 1 row | `build`: `dropping` replaced by `row["remove"]` | killed, both rows, `None == 'rules_bundle'` |

For the N1 mutant my output filter cut the `outcome:` line; its failures are the assertions shown. The target was restored (`cmp` equal, status empty). The N6 tail got no mutant (cap of three); the 100 pairs stand for it, and the `REFUSALS` rows pin the texts.

## Standing questions

As in review 1, critic.md defines no Q1-Q12 list; they are answered by subject.

- fit to the spec: fit in the code -- every bullet and edge of both cards was read against it. Findings 1 and 3 are texts the spec itself gave.
- tests (Q5): fit -- expected values are named by card row; the red-before lines (16 and 4 failed) are failures of tests, not of collection. No duplicate row, no process per check. The two changed pins only make room for the new last line. The committed value of `denials_key` has no test; a slip there shows as `unmeasured:` on every row, never as 0.
- class completeness: axes walked: every place that names a run folder (`fresh`, `attempt`, `arm_rows`, both of `ask_judge`, `cleanup`, `judge`); every reader of `catch` behind the flag (item lines, ruler, rank, tally, origin, step, snapshot; the `unsure twice` list stays, spec section 6); every text `score` now prints (finding 2). forge/tools: no reader of the copies layout.
- duplication and consistency: none found: grepped `permission_denials|outage`, `effort_levels must|not one of effort_levels` and joins on `"tree"`/`"out"` over measure/tools and forge/tools (controls hit the new code). `packet`, `text_at`, `arm.doc_of` and `prior_rows` are reused; the pair `check_effort`/`effort_why` of review 1 is closed.
- code quality: none found -- longest touched function `run`, 32 lines; `set_residual` 18; no nesting over 3, no dead branch; the unused `glob` import is gone.
- seams: fit -- edits are local, nothing reordered; LF kept; `noqa` still 3 and 2. `summarise.py` matches by line pattern: neither the new first line nor the `set residual` lines match it.
- architecture (Q10): AR-27 (an unknown is said, never passed) is touched. Producer and reader walked: `denials` is written by `attempt` and read by a person only (finding 1 is that reader); `residual-sets.txt` is written by `run` and read by `set_residual_lines`. The commit bodies do not name AR-27; no input goes wrong by it.
- variety: fit -- no `factory/` path; the harness's field name is a data row with a default.
- one road (Q12): fit -- no harness, project or set name enters the code.
- factory node, package hygiene: not applicable, no package file.
- otherwise: tried at each choice: no `denials_key` (no field), no such list (`unmeasured:`), an id nobody holds (refused), a listed run of another day (counted, not found), a folder with no text (named), no row `new` (said), an old folder (`not recorded`). Work lost at one: finding 2.
- ratchet raises, exclusions, allow rows: none in the diff.
- EXAMS.md: the other changed sentences (Part B steps 1, 9, 11; section 6 "One effort"; section 7 result.md; section 8; section 9 K; 10.3 L1 and L3) are true against the code. No `NOT BUILT` of L-124 and no old `<run>/out` glob is left.
- commit bodies: true, but the title of fae5a610 ("a run whose every read was denied is unmeasured") says more than the code does: only a run the Lead lists is. Use the card's words in the pull request text.
- `similar:` and `friction:` lines of both reports: agree with the diff.

## Not checked

- A live harness: that `<run>/input` is read with no denial, and that a real raw.txt holds `permission_denials` as a list. No raw.txt is committed. Owed run of card N1.
- Windows itself: finding 2 was reproduced on Linux through the encoding variable.
- `lint` (pyflakes absent, nothing installed), `universality`, `crap`: CI judges them. The host lists 0 runs for 31deb91c, so no CI result was read.

## Trail

- Read: the dispatch header; spec r1; review 1; both builder reports; the whole diff and commit bodies; seeded.py from `overlay` to `score`, and `main`; arm.py `effort_why`, `run_cmd`, `fingerprint`, `compare`, `doc_of`, `session`; the new tests, `lay`, `stubbed`, `world`; EXAMS.md, changed lines and 10.2; arms.yaml; `summarise.py`, `status.py`; mutate_once.py. The plan review was not re-read (its findings are in r1).
- Run on the copy of 31deb91c: `python -B -m pytest forge/tests/test_seeded.py forge/tests/test_arm_prepare.py forge/tests/test_score.py -q -p no:cacheprovider`: `645 passed in 43.29s`.
- Probe folder: scratchpad/t-10977JEE-1 (`old`, `new`, `mut`; `oracle.py`, `edge.py`, `n4.py`, `eff.py`, `e2e/run.py`). No tracked file of the worktree was changed.
