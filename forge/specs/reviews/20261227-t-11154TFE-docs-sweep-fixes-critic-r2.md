# Re-review: docs sweep fixes, round 2 (t-11154TFE, critic, 27.12.2026)

Reviewed: commit 1afd5cdf on `w/t-11154TFE` over 40a79988, against the first verdict, the list verdict and the list at 43d26d62. Line numbers are of the worktree at 1afd5cdf.

## Verdict

- whole diff: fit_with_fixes -- 0 blocking, 1 not blocking (N1, sentences outside the diff). The diff can merge as it is.
- edit 1, FACTORY.md:48, «Хуков у фабрики нет»: fit -- matches `changes.go::changes` (runs only when `lastOnRoute`), D-126CWD and START.md; the builder's nuance needs no change (see "Points to judge")
- edit 2, FACTORY.md:55, first sentence: fit -- agrees with line 48; both decisions are named
- edit 3, FACTORY.md:55, the cards link: fit -- L-369JGZ, L-372JGZ, L-373JGZ and L-376JGZ are `dropped`; the other five are `open` or `done`
- edit 4, FACTORY.md:189, «число возвратов»: fit -- agrees with «Один возврат на ворота» and «Обрыв шага» («Это не возврат») below it
- edit 5, FACTORY.md:260, the probe sentence removed: fit -- `host_adapter/adapter.go` on `probe`: "nothing is tested"; the bullet still reads
- edit 6, FACTORY.md:279, «Границы защиты»: fit -- the same statement as START.md; N1 is about its neighbours
- edit 7, FACTORY.md:285, item 3: fit -- agrees with section 2, which it points to
- edit 8, FACTORY.md:338, the blocked program: fit -- the two answers START.md gives, "Recover the assignment"; the owner's answer is quoted unchanged
- edit 9, RULES.md:17, "in the live mode": fit -- `mode.go` lists live, comparison, night; the same rule names the other two
- edit 10, RULES.md:74, "(packet, brief with its side files, form)": fit -- charter and injection: 0 files in Go, yaml and json under `factory/`
- edit 11, README.md:45, the plan's path: fit -- the file is in `forge/archive/` and not in `forge/specs/`
- RULES.md heading pass: fit -- Refusals and doors: the demand (recorded and counted, not refused) is unchanged, only the mode's name; Writing factory code: one number, one threshold and "removes at least as much" are unchanged; Changing the factory: the invariants are now named
- commit message: fit -- English, 0 Cyrillic; `invariants:`, `axes:` and `tier: builder` present; the Lead-tier lines are still owed in the merge commit

Findings of the two verdicts:

- first verdict F1 (lines 48, 55, 285): fixed
- first verdict F2 (link to dropped cards): fixed
- first verdict F3 (charter, injection): fixed
- first verdict F5: invariants fixed; the tier line is fixed only when the merge commit carries it, as the dispatch says it will
- list verdict F1 (sections 2 and 8): fixed
- list verdict F2, README.md: fixed
- list verdict F2, section 7, the probe: fixed
- list verdict F2, section 8, «Границы защиты»: fixed
- list verdict F2, "interactive road": fixed
- list verdict F4 (blocked program): fixed
- list verdict F5 (returns of the free request): fixed

Edges:

- E1 fit: no new sentence is false
- E2 fit: nothing named there is left unfixed
- E3 fit: no «…» quote and no W/D key lost from FACTORY.md; the only one gained is D-126CWD
- E4 fit: no demand of RULES.md changed
- E5 fit: no broken sentence, no dead pointer
- E6 fit: changed lines are README 45; RULES 17, 74; FACTORY 48, 55, 189, 260, 279, 285, 338 (line 55 holds edits 2 and 3)
- E7 fit: no wrong statement of when the factory checks changes is left in the three files

Standing questions:

- Q1 fit to the spec: fit
- Q2 silent points: fit -- one: D-126CWD is cited at the end of the sentence in line 48, not after «вернуть» as in the list; the meaning is the same
- Q3 seams: fit -- local edits, nothing reordered
- Q4 class completeness: axes walked: when the check runs, prevention by the factory, dead names in the edited paragraphs, mode names; neighbours: all of section 8, FACTORY.md 59, 63, 111, 115, BOOT.md provisions 4 and 8. Leftover: N1.
- Q5 tests: n/a -- no behaviour changed, no test changed
- Q6 DUPLICATION AND CONSISTENCY: none found: lines 48, 55, 279 and 285 now say the same thing (grepped «на выходе стадии», «на выходе каждой стадии», «оставить или вернуть»)
- Q7 CODE QUALITY: none found: no code in the diff
- Q8 hygiene: fit -- 0 CR, `git diff --check` empty
- Q9 ratchets: none raised in the diff; `size_ratchet.py` exit 0 is the builder's, not re-run
- Q10 architecture and VARIETY: fit -- AR-11, AR-12, AR-25 named, none changed; no unknown value is touched
- Q11 judgment into code: fit -- none
- Q12 one road: fit -- no harness, language or project named
- factory node: n/a -- no program text or behaviour changes
- otherwise: fit -- the one choice in the diff is edit 8's two answers; case tried: nobody can answer. START.md sends that to work without the program, so the request does not end.
- probe: none -- a wording diff, no new behaviour
- replacement texts: none

## Findings

**N1. Does not block; outside the diff. FACTORY.md:277-278, section 8, next to edit 6.** Edit 2's place lost its promise of a check before each action (round 1), and edit 6 now says the factory stops no write. Two bullets above it still read as such promises, and the list has no row for them:

- Line 278, «Данные и расход»: «До чтения проверяется источник, до передачи модели, в отчёт, журнал или collect — допустимые поля и получатель. У задачи единый остаток на все попытки и дочерних агентов.» The cards behind it, A38, A42 and A45, are dropped. `recipient` and `budget` have 0 hits in non-test Go and yaml under `factory/tools` and `factory/data` (control: `redact`, 23 files). What exists is masking of the factory's own records and a request ceiling of work time and steps.
- Line 277, «Красная зона»: «Обычный профиль закрывает прод, … разрушительные операции». That was A38, dropped with the reason "the harness's own permissions hold". The two shipped host profiles (`factory/data/hosts/`) name no closed operation: `deny`, `closed`, `forbid`, `permission`, `prod` have 0 hits there, case-insensitive (control: `session`, 3 and 4 lines).

Scenario: a reader takes line 277 to mean the factory blocks a write to production; line 279 says it does not.

These bullets state the zones the owner agreed to, so whether they become the agent's duty, the harness's settings or leave is not a wording choice. Fix: add both as rows of pair 2.1, `open: no card`, and open one node, "section 8 zones after the hook left: who holds each limit", owner the Architect, id from the coordinator.

## Points to judge

- **Edit 1, «спрашивает вас одним вопросом».** True as written. The sentence is bound to «перед закрытием ответа», and a stopped or dead-ended request closes no answer; `changesNote` then only shows the changes. START.md makes the same general statement. No git is said once, as a debt row. In comparison and night the question is closed with a `carried` row, which section 5 covers by its modes. After «вернуть» git is asked again, and a file still changed is asked about again; that is the same question repeated, not a check at each stage.
- **Edit 6, first sentence.** START.md: "Not guarded: a write the harness lets through is not stopped". The factory's ban question does not contradict it: the brief tells the agent to ask first, and no code stops the write.
- **Edit 5.** «Без этого согласия» leans on the choice of folder, as before; the removed sentence was not its antecedent. «Разрешённые копии» in the same bullet is an older leftover, already in the list ("Found on the way", item 10).

## Spot-checks

- Nine of the ten list texts for the edits stand in the files word for word; edit 1 differs only in where the decision is cited. Edit 5 is a removal.
- Sizes: README 5762 -> 5787, RULES 33263 -> 33236, FACTORY 119553 -> 119939; line counts unchanged; Cyrillic in RULES.md 0 (control: README 1421 by the same count). Worktree files equal the commit.
- «на выходе стадии» is left in FACTORY.md only about the gates' record check (111, 185); the same search finds BOOT.md provision 4, also about the record.
- `origin/w/story-flow` has the same `lastOnRoute` condition, so the sentences hold for the story flow too.

## Trail

- Read: the whole diff; both verdicts; the list's `fixed` rows and part of its notes; FACTORY.md section 8 and the edited paragraphs, parts of sections 5, 7, 11, 12, 15, 16; START.md whole; README.md 34-55; BOOT.md 28-34.
- Code: `free/changes.go` from line 1 to `changesNote`; parts of `ask.go`, `run.go`, `mode.go`; `host_adapter/adapter.go` (the `probe` line); `assignments.yaml` (`changes_question`, `ban_question`, parts of the briefs).
- Records: D-126CWD, D-87IMT, W-689IMT, W-690IMT, W-394JGZ by `words.py show`; L-369JGZ to L-377JGZ by `worklist.py show`.
- Commands: `git diff --word-diff`, `--numstat` (1/1, 2/2, 7/7), `--check` (exit 0); a Python compare of changed lines, quotes and keys, and list texts; `git grep` on HEAD and `origin/w/story-flow`. `git status --porcelain` in the worktree: empty.
- Not done, by the dispatch: test set, Go build, CI. The builder's `ci.py --local` result is taken from the report.
