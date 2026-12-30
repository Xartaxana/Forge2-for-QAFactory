# Code review: `--memory` and the minimum of a brief (row F28)

critic: t-11742QAK, 30.12.2026. Under review: commit ab3486164 on `w/t-11738QAK` over a2b144012, against `forge/specs/20261230-brief-minimum-spec.md` (r1, r2).

forge/tools/dispatch.py: fit -- every piece of 2.1 to 2.4 as written; each edge of 2.6 I ran does what its row says
forge/tests (four files): fit_with_fixes -- F1, F2: two mutants of new behaviour survive
forge/docs/roles.md, forge/calibration.md: fit -- the words of 2.5
forge/mechanisms.json: fit_with_fixes -- F3, a stale number in the row of the changed tool
builder's deviations: fit -- both right; the first for a stronger reason than the one given (Class notes)

VERDICT: fit_with_fixes -- 0 blocking, 3 fixes, all before the merge

## Findings

**F1. Nothing holds the minimum and the header gaps to a designer.** `forge/tools/dispatch.py::refused_text`. Mutant `designer = a.project` (every role) survived `test_new_ties_the_task_to_a_card`, a table of builder refusals; no other row looks at a builder's flag refusal for the minimum. Failure it would let in: a builder refused for `--work` is told "a designer's brief holds at least ..." and a false `missing: carry` (`header_gaps` passes no carry line). Fix before merge, not a blocker. In `forge/tests/test_dispatch_checks.py::test_memory_flag`:

the last parameter line becomes

```python
    ("builder", "anything", 0, "memory line: anything"), ("builder", None, 0, None),
    ("builder", "a\nb", 2, "--memory holds a newline")])
```

and the last assertion becomes

```python
        assert out.count("the LEAD runs") == (said in (ABSENT, UNSOUND)) and {x in out for x in dispatch.BRIEF_MINIMUM} == {role == "designer"}, out
```

**F2. Nothing holds the moved DoD wrap.** `forge/tools/dispatch.py::new`, the two lines above `if bad or soft:`. Mutant `if a.dod and not bad and not TICKS...` survived `test_a_designer_hears_everything_at_once`, although that test's DoD is the plain `python -B x.py`. Failure it would let in: a designer who gave a plain `--dod` is told `missing: DoD (no backticked command)`, which `new` cures by itself. Fix before merge, not a blocker. The last assertion of that test becomes

```python
    assert code == 2 and all("missing: " + n in out for n in ("memory", "otherwise", "edges")) and "missing: DoD" not in out, out
```

**F3. A number in the tool's own row is stale.** `forge/mechanisms.json`, row `forge/tools/dispatch.py`, field `cost`: "1182 nonblank lines of code". Nonblank lines of the file: 1255 before the commit, 1302 after it. The metric is the row's own: at 6dc28ae49 the row says 680 and the file has 680. The number was stale before this node, and the node adds 47. Fix before merge, not a blocker:

> `1182 nonblank lines of code` becomes `1302 nonblank lines of code`

## The dispatch's edges

- **Only a designer's dispatch can be refused by the change: held.** `memory_problems` returns `[]` for another role, and the row is `None` in the role table of `problems`. A builder with `--memory anything` passes, with no flag passes, with no order word gets one line. One refusal reaches every role: a newline in a `--memory` that was given; 2.6 asks for it.
- **A stored header without the row reads as before: held.** `parse` and `check`, old code against new, over all 668 stored headers: 0 differ.
- **A refusal writes no journal line and takes no id: held.** Six refused calls: no `s1.jsonl`, no stored header. `refused_text` stands before `take_lock`.
- **The printed form: 9,477 bytes**, under 9,500, reproduced in the context of `test_form_once_a_session_beside_a_cap_warning`.
- **Siblings in the same refusal: held.** A designer's call with only a role, a session and bad paths heard 11 problems at once, `unknowns` and `otherwise` among them, none twice.

## Q1 to Q12

- Q1 fit to the spec: fit -- no unknown becomes a pass; the texts P1, P2, P3 are word for word
- Q2 silent decisions: fit -- no value picked beyond the spec; `tick` and the language table are moved as they stood
- Q3 seams: fit -- `NAMES` and `ONCE` grow at the end, `fact_lines` gains one term, nothing reordered but the two DoD lines the spec moves
- Q4 class: fit -- `--unknowns`, `--otherwise`, `--edges`, given and owns are heard together
- Q5 tests: fit_with_fixes -- F1, F2. One mutant killed, two survived. The builder's check would have shown the claimed effect failing: a call with no line, or an unsound one, is asserted refused with exit 2 and nothing written, and 20 rows are reported red on the old file (the builder's word, not rerun). Expected values come from 2.4 and 2.6. No duplicate row. Budget: 40 test lines added against 74 of code
- Q6 duplication and consistency: none found -- grepped `the LEAD runs`, `memory line`, `dispatch.refusal`, `refusal(a)`: the ask stands once, the minimum once, `ORDER_ASK` is shared by three users, the dead `refusal` is gone with its one caller moved
- Q7 code quality: fit -- the longest new function has 11 lines; `header` 19, `new` 16, `memory_problems` 6, `order_lines` 5, the other new ones 4 or less
- Q8 hygiene: fit -- LF files, no CR added
- Q9 ratchets: fit -- no ratchet row in the diff
- Q10 architecture, VARIETY: fit -- no frame invariant touched. A broken project file gets its own refusal and no guessed language; a search that cannot run has `not searched: <why>`
- Q11 judgment in code: fit -- presence and form only
- Q12 one road: fit -- the language enters by `chat_language` alone; no new name, no new exclusion
- factory node: n/a -- no path under `factory/`
- otherwise: fit -- tried: `Память: брифы / briefs -- ничего` -> stored byte for byte; `a / b -- c` -> refused with both forms; `none -- a rename` as an edge -> one line; `de` -> the general form; a broken project file -> its own refusal, no ask

## Class notes

- **No W-991EIN in the comments: right, and it must stay so.** The reason given (the word is not in this branch's registry yet) would invite somebody to add it after the merge. With the id put into the comment, `words.py check` is red for good: `forge/tools/dispatch.py:134: W-991EIN: a general file cites no record`. The spec's own snippet was wrong there; the comment's words, `the owner's word of 30.12.2026`, are the right form.
- **No `rule-reworded` line: right.** `rule_cuts.py --base a2b144012`: 0 fragments, 0 ids gone.
- Pages against the diff: `docs: forge/docs/roles.md` read; no sentence false. `forge/docs/journal.md`, `memory.md` and `forge/CLOUD.md` stay true.

class completeness: surface: a one-line flag value and the refusal built round it. Walked: absent, empty, the bare word, no reason, other case, not first, a newline, a repeat, another role, Cyrillic to the stored file, a broken project file, a soft-only refusal (exit 1), a plain and an absent DoD, an owns outside the root.

replacement texts: F1, F2, F3 re-read; not re-read: none. F1 and F2 were run together on a scratch clone: `-k "memory_flag or hears_everything"`, 16 passed. Inputs: a builder with a newline in the flag, every designer row of the table, a designer with a plain DoD. That they kill the two mutants is traced, not run (three mutant runs were spent).

## Request

The builder's tails for `python -B forge/tools/ci.py --local --head HEAD`, the second command of 2.9 and the PowerShell call are not in my dispatch, and the branch has no pull request, so no CI run was read. The Lead checks them before the accept.

## Spot-checks and probes

Probes: `mutate_once.py --root` on a scratch clone of ab3486164, clean before and after, each control green.

1. `if a.dod and not TICKS` to `if a.dod and not bad and not TICKS`; `test_a_designer_hears_everything_at_once` -> `outcome: survived` (F2)
2. `designer = a.role == "designer" and a.project` to `designer = a.project`; `test_new_ties_the_task_to_a_card` -> `outcome: survived` (F1)
3. `text.startswith(MEMORY_WORD) and bool(body)` to `bool(body)`; `test_memory_flag` -> 2 failed, 12 passed, `outcome: killed`

## Trail

- Read: the dispatch header, the spec, the plan review, the builder's dispatch; the whole diff; `dispatch.py` from `caps_line` to `carry_line`, `form_problems` to `clash_of`, the fact lines, `prepared` to `main`; `words.py::refusal_text`, `cites_record`; rows of `mechanisms.json`, K20; `forge/TESTING.md` to layer 3.
- `python -B -m pytest forge/tests/test_dispatch_checks.py -q` -> `166 passed in 64.44s`
- `pytest forge/tests/test_hooks.py -k form_once` with the size printed -> `CTX 9477`, 1 passed
- `rule_cuts.py --base a2b144012` -> `cuts: 0 fragments, 0 ids gone, 0 covered`; `refs.py check` -> `refs: green`; `words.py check` -> exit 0
- `crap_ratchet.py --local --list` -> the numbers of Q7
- old against new over the stored headers -> `668`, `differ: []`; positive control: a header issued with the flag holds the row
- Not run: the other three changed test files; the PowerShell call.
