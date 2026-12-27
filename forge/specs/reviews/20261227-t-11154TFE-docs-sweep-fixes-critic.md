# Review: nine wording edits of the docs sweep (t-11154TFE, critic, 27.12.2026)

Reviewed: commit 40a79988 on `w/t-11154TFE` (base 9446788e), against the nine rows marked `fixed (planned, not yet in the tree)` in `forge/specs/recon/20261227-docs-sweep-list.md`. Line numbers are of the worktree at 40a79988.

## Verdict

- whole diff: blocker -- one blocking finding (F1, edit 2); the other eight edits can merge as they are
- failure_class: spec -- the builder applied the list's proposed text word for word; the text itself is wrong
- edit 1, FACTORY.md:39, launch grant sentence removed (row 4): fit -- the grant left (D-89IMT); the sentences on both sides still join
- edit 2, FACTORY.md:55, prevention and exit check (row 6): blocker -- F1; also F2
- edit 3, FACTORY.md:338, `run_stage.py` removed (row 13): fit -- `record.py` is still named in section 6 (line 217), so the sentence has an object
- edit 4, FACTORY.md:395, «хуков» removed (row 15): fit -- the list in brackets reads correctly
- edit 5, FACTORY.md:396, «хуков» removed (row 16): fit -- as edit 4
- edit 6, RULES.md:17, "the factory's own command executes the chosen one" (row 30): fit -- `factory free resume --choice` does it
- edit 7, RULES.md:17, "last allowed return" (row 31): fit -- the gate gives one return; F4 is an older gap beside it
- edit 8, RULES.md:61, "a hook refusal" removed (row 35): fit -- the factory has no hook, so no friction turn is lost
- edit 9, RULES.md:74, "launch card" removed (row 36): fit_with_fixes -- F3, not blocking
- RULES.md heading pass, Refusals and doors: fit -- no stop, door, ban or option added, removed or changed
- RULES.md heading pass, Measurement and money: fit -- the other friction cases and the before/after report stand unchanged
- RULES.md heading pass, Writing factory code: fit -- one number per role, one threshold, "removes at least as much" all unchanged
- RULES.md heading pass, Changing the factory: fit_with_fixes -- F5, the invariants are not named
- commit message: fit_with_fixes -- English, 0 Cyrillic characters, `axes:` and `tier:` lines present; F5 on the tier line
- E1 (only the nine rows, the proposed text): fit -- the nine replacements applied to the base give HEAD exactly
- E3 (owner's verbatim words): fit -- no quoted word of the owner is in a changed span
- E4 (a RULES.md demand changed): fit -- none
- E6 (other bytes): fit -- two files, no CR before or after, final newline kept
- Q1 fit to the spec: blocker -- E2 is hit by edit 2
- Q2 silent points: fit -- the builder chose nothing of its own
- Q3 seams: fit -- local edits, nothing reordered
- Q4 class completeness: walked, axes and neighbours are in "Seam and class notes"; F1, F2 and F3 name what is left
- tests (Q5): n/a -- no behaviour and no test changed
- DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- edit 2 repeats the paragraph at line 48, its error included (F1)
- CODE QUALITY (Q7): none found: no code in the diff
- hygiene (Q8): fit -- no CR, `git diff --check` prints nothing
- ratchets (Q9): none raised in the diff; the builder reports `size_ratchet.py` exit 0, not re-run
- architecture and VARIETY (Q10): fit -- AR-11, AR-12 and AR-25 are the nearby invariants; no producer, reader or unknown value is touched
- role judgment into code (Q11): fit -- none
- one road (Q12): fit -- no harness, language or project is named
- factory node: n/a -- no text or code of the shipped program changes; `project differs:` and `free agent:` have nothing to answer
- otherwise: n/a -- no choice is added; the options in RULES.md:17 are untouched
- `similar:` and `friction:`: `similar:` is right, both leftovers are in the list (row 32; "Found on the way" item 2)
- probe: none -- a wording diff, no new behaviour
- replacement texts: F1, F2, F3 re-read in place; not re-read: none

## Findings

**F1. blocks. FACTORY.md:55 (edit 2), with FACTORY.md:48 and :285.** The new sentence says the factory's check is «на выходе стадии» and points to the paragraph «Хуков у фабрики нет», which says «на выходе каждой стадии». The code does not do that:

- `factory/tools/free/changes.go::changes` returns at once unless `r.lastOnRoute(st)`. Its comment: "run at the route's last exit alone ... (D-126CWD)".
- D-126CWD (25.12.2026, later than D-87IMT): a change outside the outputs "is asked about once per request, in one question".
- `origin/w/story-flow` has the same condition, so the story flow does not make the sentence true either.

Input: the executor changes a product file the plan does not name. The text says: asked at that stage's exit. What happens: the checkers run first, and the question comes at the last exit. In the paragraph about protection this promises an earlier check than exists.

Fix for line 55, first sentence:

> Предотвращение опасного действия — у самой среды; фабрика сверяет изменения в проекте один раз за запрос, на его последнем выходе, и спрашивает вас (решения D-87IMT и D-126CWD).

The next sentence («Если одно действие недоступно…») follows it without a break. The same false statement stands in two places outside the nine. Fix them in the same round, after the coordinator adds them to the list as rows of pair 2.1, whose `now` cell ("at each stage exit in a flow") needs the same correction:

- line 48, from «Фабрика на выходе каждой стадии» up to «: оставить или вернуть»:

> Фабрика один раз за запрос, на его последнем выходе, сверяет по git, что изменилось в проекте с начала запроса, и о том, что вышло за открытые вами места и за места, которые план назвал для результатов, спрашивает вас

- line 285, last sentence:

> То, что держал бы хук, проверяется по git один раз за запрос, на его последнем выходе (раздел 2).

**F2. does not block. FACTORY.md:55, the link «См. карточки A38–A46».** The edited paragraph now says prevention is the environment's, then sends the reader to cards that start with A38 "One decision before access", which owns `hooks/`. In `forge/worklist.yaml` A38, A41, A42 and A45 (L-369JGZ, L-372JGZ, L-373JGZ, L-376JGZ) are `dropped`. The list covers the cards file (row 71), not this link. Fix:

> См. [карточки A38–A46](specs/20261212-light-security-cards.md); A38, A41, A42 и A45 сняты.

**F3. does not block. RULES.md:74 (edit 9).** "launch card" was removed because it has 0 hits in code. "charter" and "injection" in the same brackets also have 0 hits in Go and yaml, here and on `origin/w/story-flow` (control: `gate_return`, 47 hits here). "packet" has 0 hits here but is used by `record_cli.go` on `origin/w/story-flow`, so it stays. Fix: `(packet, brief with its side files, form)`. The sum and the threshold do not change, since the two parts do not exist.

**F4. does not block, older than this diff. RULES.md:17 (edit 7).** The rule asks that the last return "says so (meet them, name a reason, or ask the person what blocks)". The `gate_return` text in `factory/data/assignments.yaml` says to repair what is named and finish; it does not say that this is the last return, and it does not offer naming a reason. The edit leaves the demand as it was, so this is not its defect. Proposed node: "the gate_return text says it is the last return and names the three ways"; owner: the Lead; the coordinator gives the id.

**F5. does not block. Commit message and report.**

- `tier: builder`: `forge/COORDINATOR.md` asks a Lead-tier `tier:` line beside `axes: not a mechanism (...)`. `factory/RULES.md` and `forge/*.md` are on `dispatch.py::MECHANISM`. Fix: the Lead's merge commit carries both lines at its own tier; the builder's commit is not rewritten.
- `factory/RULES.md`, Changing the factory, asks the commit or report to name the invariants touched. Neither the commit nor the report as quoted in the dispatch does. Fix, one line in the merge message: `invariants: AR-11, AR-12, AR-25 read, none changed (wording only)`.

## The coordinator's three points

- **Edit 2.** Against the next sentence: fits. Against the paragraph it cites: it agrees with it, and both are wrong on when the check runs (F1). The removed sentence also named the task's remaining budget. That part is still true in another form (`next.go::hand` calls the ceiling check before each step), and the table in section 11 (line 314) says it, so nothing is lost.
- **Edit 6.** True. `free.go::resume` takes `--choice`, refuses a choice the question did not offer, then `answerAt` records `resumed` or ends the request, and `ledContinue` prints how to go on. The agent then runs `factory free next`. That is "with existing commands".
- **Edit 7.** "return" is the code's own word (`giveBack`: "the gate's one return"; row kind `gate_return`). A person's `retry` is a different thing with its own name, so the two are not confused.

## Seam and class notes

- Surface of F1: a statement of when the factory checks. Neighbours walked: FACTORY.md lines 48, 55, 59 and 285, BOOT.md provision 8. Lines 48 and 285 are wrong; line 59 and BOOT.md are not.
- Axis "dead names in the edited paragraphs": FACTORY.md 39, 338, 395 and 396 have none left. FACTORY.md:55 has F2, RULES.md:74 has F3.
- RULES.md:17 keeps two known leftovers. The story cap clause is row 32. `go_on_without` is "Found on the way" item 2, and it is not a simple rename: the code's `without` goes on without an answer to a waiting question, while the rule means passing a debt. Both need the Architect's decision; proposed as one node, owner the Architect, the coordinator gives the id.
- The frame spec parts 3b and 8 still say "last allowed relaunch". They are specs of the story route and outside this diff.

## Spot-checks

- Nine old texts, each found once in the base; applying the nine replacements gives HEAD byte for byte in both files. Worktree files equal HEAD.
- Sizes agree with the builder: FACTORY.md 119763 -> 119553, RULES.md 33283 -> 33263; CR 0 in all four; Cyrillic in RULES.md 0.
- `run_stage`, `launch card`, `relaunch`, `go_on_without` in Go, yaml and json under `factory/`: 0 each, case-insensitive; control `free next`: 22 by the same command.
- `--replace` under `factory/`: 0; control: the word `replace` without dashes, 219 hits in Go, yaml and json. `host_adapter/adapter.go` answers `grant` with "there is nothing to grant".
- The removed phrases are left only in the list, scout returns, specs, archive, one decision record and measurement files; no test or tool pins them. Control: a kept phrase of RULES.md:61 is found in RULES.md.

## Trail

- Read: the whole diff; FACTORY.md lines 39-61, 285, 338, 395-396; RULES.md, the three edited headings and Changing the factory; the list rows 1-48, 71 and its closing notes; the pairs file; D-87IMT, D-89IMT, D-126CWD, W-689IMT, W-690IMT, W-699IMT in `forge/owner-words.yaml`; frame spec section 1 by search.
- Code read: `factory/tools/free/` `free.go` (Usage, resume, offeredAt, answerAt, ledContinue), `next.go` (lead, gateHanded, hand, sendBack), `run.go` (gate, planLeft, giveBack, deadEnd), `changes.go` (exitChanges, changes); `factory/data/assignments.yaml` (`gate_return`, `part_dead_end`, `part_ask`).
- Commands: `git show`, `git diff --word-diff=porcelain -U0`, `git diff --numstat` (3/3 and 5/5), `git diff --check` (empty), a Python rebuild of HEAD from the base (`rebuilt==HEAD True` twice), `git grep` on HEAD and `origin/w/story-flow`.
- `git status --porcelain` in the worktree printed nothing at the start and at the end.
- Not done, by the dispatch: no test set, Go build or CI run. The builder's `ci.py --local` and `size_ratchet.py` results are taken from the report.
