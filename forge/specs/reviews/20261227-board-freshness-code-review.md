# Code review: the board stays true (t-11230CWD, critic, 27.12.2026)

Reviewed: commit bc12b6255 on `w/t-11225CWD`, against `forge/specs/20261227-board-freshness-spec.md` v2.

## Verdicts

- Overall: fit_with_fixes -- the gate does what section 3 says and no session is left red without a door. Four fixes, none blocks: one misleading rule sentence (N1), two untested edges the spec names (N2), two on numbers and records (N3, N4).
- 3.1 `named_and_left`: fit -- each row of section 4 has its outcome; whole id on both sides, slash included.
- 3.2 `base_check`: fit_with_fixes -- code right on all four edges; "unreadable at the base" has no test (N2).
- 3.3 H1, H2, H3: fit -- they print after the write and change no exit code; one selection for the milestones.
- 3.4 rule text: fit_with_fixes -- all six sentences stand word for word, R4 within the ceiling; R5 as ordered misleads (N1).
- 6 mechanism row, K26: fit_with_fixes -- the known `cost` number (N3).
- Q1 fit to the spec: fit. Q2 silent points: fit (settled edges below).
- Q3 seams: fit -- additive; `red` keeps its order, `BASE_DOOR` stays on the `base_problems` lines.
- Q4 class completeness: fit -- walked: the five fields that can hold an id, both stores, both sides of each, the four places that print (G1, G2, H1, H2).
- Q5 tests: fit_with_fixes -- the gate mutant is killed, two edge mutants survive (N2). No duplicate table; 87 nonblank test lines against 113 of code. Weakest row: "a new card names a record closed before it", same class as the first card of the row "new in the change, closed in it".
- Q6 duplication: fit -- see Seams; `git_list`, `parse_bytes`, `by_id`, `read_registry`, `counts` are reused.
- Q7 code quality: none found: every new function is under 25 lines and 3 levels; no dead branch or unread result.
- Q8 line ends: fit -- `worklist.py` holds no CR.
- Q9 ratchets: none raised; `forge/budgets.json` is not in the diff.
- Q10 architecture: fit -- `worklist.py` stays the one writer; the function reads and writes nothing. VARIETY: fit -- an unreadable registry is exit 2, an absent one an info line.
- Q11 role judgment in code: fit -- code joins ids; the look stays the session's.
- Q12 one road: fit -- ids only, no language or project read.
- Factory node: n/a, forge only.
- otherwise: fit -- tried: a card in_work of the pusher's own session (info, never red, as the spec orders); an id in a slash list (Seams); a card taken and freed with no note (flagged, untested, N2); a card named by two records (two lines, one `set` clears both).

## Findings

**N1, fix before merge. `forge/tools/worklist.py:15`, module docstring; spec 3.4, R5.** "With --redecide the note names it" sends the wait to a place the gate may not read. The tool has two notes: `--note` goes to `history`, which G1 does not read; `--note-ru` goes to `note_ru`, which it reads.
Input: L-1 `held` with `redecide`, its history note "waits for L-2"; L-2 closed in the range. Output: `([], [])`. The same words in `note_ru`: `L-1: names L-2, closed in this change`.
This is the plan verdict's F1 coming back through the wording. Fix, in the docstring and in R5 of the spec alike: replace "with --redecide the note names it" with "with --redecide name it in --note-ru (--note goes to history, which is not read)".

**N2, fix before merge. `forge/tests/test_worklist.py`, `test_named_and_left` and `test_named_and_left_in_a_repo_and_names_it`.** Two mutants of load-bearing edges survive:
- `looked_at` without `e.get("note") and`: a card taken and freed with no note leaves two history entries with an empty note and the same state. The mutant reads them as a look and the card passes unread. The spec says the entry "carries a `note`".
- `left_behind` without its first `if why:`: an unreadable registry at the base reads as an absent one, so the run is judged without G2 instead of exit 2. The spec says "at the base or at the head"; only the head is tested.

The code is right in both places. Fix, one row in the table, above the row "closed at the base already":
```
    ([AFTER, OPEN], [C("L-1", "after L-2", history=[{"note": "", "to": "in_work"}, {"note": "", "to": "open"}]), SHUT], [], [LEFT], []),  # taken and freed
```
and five lines at the end of the repository test:
```
    subprocess.run(g + ["add", "forge/owner-words.yaml"], check=True)
    subprocess.run(g + ["commit", "-q", "-m", "broken words"], check=True)
    words_file(*edited)  # the base is the broken side now
    code, out = box("check", "--base", "HEAD")
    assert (code, out.startswith("cannot judge: ")) == (2, True), out
```
Both ran green on the unmutated code in my clone. I did not rerun the mutants against them (three runs is the cap); by reading, the first gives `[]` for `[LEFT]` and the second an exit other than 2.

**N3, known, seen. `forge/mechanisms.json:59`, `cost`.** "49 flags" becomes "58 flags".
My recount over the same 220 ranges prints 14 G1 and 45 G2 lines, 3 info. The builder's script counts a card once per trigger, hence 13 and 58. As distinct cards per range it is 57. The spec's number stands.

**N4, not blocking; the registry is the Lead's. `forge/mechanisms.json:59`, `forge/calibration.md` K26.** Both cite "the owner's word of 27.12.2026" with no W-id. I found no record of that word in `forge/owner-words.yaml` of the main checkout: no record holds «Пройдись по всем карточкам», and the records from 27.12 that mention the board are D-150DJU, D-157CWD and D-158CWD, all decisions (control: the same script prints W-791CWD). Fix: add the word with `words.py add`, then put its id beside the date in both places.

**The known line of `forge/TESTING.md`, seen.** It should cite the task, `t-11225CWD`: the docstrings of `closed_milestones` and `words.cards_line` already name it as their card. Not D-157CWD, which decides which story cards are dropped and says nothing of this function. Proposed line:
"- `worklist.named_and_left` (t-11225CWD): one card by its state, the field that names an id, the id's borders, the named record's state on both sides, and what changed in the card; rows by those combinations."

## The plan verdict's findings

- F1: applied -- `waits_text` reads the five fields, `discovered_from` and `history` are out; the probe row exists. The R5 half is applied with a new ambiguity (N1).
- F2: applied -- `LEFT_DOOR` prints once, after the last G line.
- F3: applied -- K26 is the proposed reading; the existing mechanism row is extended.
- F4: applied -- section 8 asks for each difference explained; section 2 holds 13 and 45, reproduced (N3).
- F5: applied -- `test_start_tools.py`.
- F6: applied -- the reach is stated in sections 1 and 2; R1, R2, R6 carry both small changes.
- F7: applied -- all six inputs are in section 4 or 3.2 and in the code; the base side of the first is untested (N2).
- F8: applied -- `LOOK_FIELDS` plus the history rule; hyphen and slash guarded on both sides.
- F9: applied -- `closed_milestones` serves `cmd_unclosed` and `cards_text`.
- F10: applied -- the text stands; the size ratchet is green.
- F11: applied -- the spec now says 25 dropped, 10 closed, 19 put right, with the counting script named. I did not rerun that script.

## The edges the builder settled

1. Added and closed inside the range counts as closed: right. It is the spec's literal "was not closed at the base", and it errs to the flag. It needs a card that named the id before the record existed.
2. One line per card and id: right, the spec's line form holds one id.
3. H2 silent with no work-list file: right. Absent is not unreadable; `read_store` tells the two apart, and unreadable prints `unknown`.
4. No owner-words on either side, G1 only: right, with the info line. A file only at the head and unreadable is still exit 2.
5. `flat`: right and needed. Without it an id after a line break reads `nL-1` and is missed; a table row holds it. A literal backslash before `n` can only add a flag.

## Seams and class notes

- **One form for `CITE_RE` and `whole_id`: no.** `CITE_RE` finds unknown ids in prose and must catch both ids of "W-1/W-2"; the slash guard would hide them from `words.py check`. `whole_id` tests one known id and must not fire inside a path. Two jobs, two borders.
- Nearest twin of `whole_id`: `forge/tools/carry.py:669`, the same per-id form without the slash. `refs.LIST_ID`, `memory.RECORD_ID` and `product_docs.NAMED` share its borders. Joining them would change what those tools match; not asked here.
- The cost of the slash guard, measured on the live stores: of 588 ids named in cards one is missed ("D-54HOU/D-55HOU" in the closed L-200HOU); of 38 in live cards none; of 559 card ids in owner-words none. No change.
- Readers of `words.py add`: `forge/board/serve.py:169` takes the id by `^added (\S+)` on its own line, so the new second line does not reach it. No other parser of that output was found in `forge/tools`, `forge/hooks`, `forge/board`.
- Readers of the start line: `cards_text` is called once in `session_start.py`; its cut form points to `unclosed`, which prints the same selection.
- No door missing: `set --note` works on open and held cards with no session id; a card in_work is never red. The store is written in the main checkout only, as before.

## Spot-checks

- `check --base origin/main` in the worktree: exit 0, one info line for L-698CWD, as reported.
- Six rule sentences compared with the spec by script, white space folded: six of six.
- `refs.py check`: green. Commit body: the `rule-reworded:` line and the line for axis 1, the only axis of `forge/siblings.md`.

## Probes

Runner `forge/tools/mutate_once.py --root <clone>`, on a clean clone of the worktree at bc12b6255; the control run was green each time and the clone was clean after.
1. `base_check`, `return found + lost + left` to `return found + lost`: `outcome: killed`, by an assertion.
2. `looked_at`, `e.get("note") and` dropped: `outcome: survived`.
3. `left_behind`, first `if why:` to `if False:`: `outcome: survived`.

replacement texts: N1, N2, N3, N4, the TESTING.md line re-read; not re-read: none. N2 inputs run: taken and freed; registry broken at the base.

## Trail

- Read: the spec, the plan verdict, the whole diff; `worklist.py` in part (store reading, `set`, `repeat`, `place`, `check`, `git_list`); `words.py` (registry reading, `append`); `serve.py` (`answer_question`); `TESTING.md` items 1 to 8 and the layer-3 list; `siblings.md`; COORDINATOR by search; the builder's `recount.py`; records W-791CWD, D-157CWD, D-158CWD.
- Run in the worktree, read only: `size_ratchet.py`, `refs.py check`, `worklist.py check --base origin/main`, `unclosed`.
- Run in the clone: the three probes; then, with N2's rows added, the narrow test: `35 passed, 473 deselected in 46.47s`.
- Own scripts, under the session scratchpad: `t-11230CWD-1/m.py` (borders, rule sentences, N1), `t-11230CWD-1/fix.py` (N2's rows), `t-11230CWD-1/bad.py` (a malformed probe in the clone's store: no crash), `t-11230CWD-2/r.py origin/main` (`{'info': 3, 'touches': 57, 'red ranges': 35, 'G2': 45, 'G1': 14}`), `t-11230CWD-2/w.py` (N4).
- One command was refused by the `foreign_write` hook (a `git checkout` in my clone); it was not needed and was left out.
- Not run: the full suite, CI. The live store and the reviewed worktree were not changed.
