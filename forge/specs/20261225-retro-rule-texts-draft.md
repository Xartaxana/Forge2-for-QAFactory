# Three rule texts from the retros of 24.12.2026 (draft, t-10998AQF)

Status: draft for a critic, then the Lead applies it. Home files: `.claude/agents/critic.md`, `.claude/agents/builder.md`, `forge/COORDINATOR.md`. All paste texts are ASCII; byte counts exclude the line's newline unless said.
variety: none -- forge rule texts, no factory choice.
Error direction: a doubt is shown in the verdict, the report or the journal; it never becomes a silent pass, a dropped row or a missing line.

## B1

Home: `.claude/agents/critic.md`, section "Review form and plan gate". A new bullet right AFTER the line that begins "- Each fix carries file:line and whether it blocks the merge". No existing line changes.

NEW (589 bytes, 590 with its newline):

```
- A replacement text you hand back (a rewritten sentence, a ready fix block, an exam key) is itself unreviewed text: before hand-back read it as it would stand in its place, against the same questions as the text it replaces, correct it, and write in the verdict `replacement texts: <fix ids> re-read; not re-read: <fix ids or none>`, or `replacement texts: none`. (discipline; no detector) (case: retro 810d6a4b, 4 of 13 new findings of a re-read came from the first review's ready texts; retro 0d704ee3, three exam-key reviews in a row found the previous one's rewritten sentences wrong)
```

File after: 17,476 + 590 = 18,066 bytes.

Edges:
- Every kind of replacement text is bound, on every kind of review; craft pages stand only in the case.
- A text the critic could not re-read (a cap, a fact out of reach) is named under `not re-read:`, so an unknown is not shown as checked. The Lead sees which texts still need a reader.
- No replacement text handed back: `replacement texts: none`, so silence is not read as "re-read".
- "As it would stand in its place" is a reading. The critic still edits no file (first bullet of "Critic").

Sweep, "Review form and plan gate" (10 existing bullets, by first words):
- "A verdict `fit_with_fixes` lists at least one fix": not applicable, it asks that a fix exists, not that its text is right.
- "Each fix carries file:line": not applicable, address and severity; the new bullet stands next to it.
- "The review's order is Findings numbered": not applicable, the new line is a verdict line and needs no new section.
- "Each plan-gate sub-question gets its own verdict line": not applicable, questions on the plan.
- "A plan restatement that contradicts": not applicable, the submitter's text.
- "A plan statement about existing code": not applicable, the submitter's premise.
- "A contradicted fork decision": not applicable, an alternative is named, not a text to paste.
- "A `blocker` verdict names its `failure_class`": not applicable; item B3 reads it.
- "A readers answer on a plan gate", "A readers search also answers its blind spots": not applicable, the submitter's readers.

Second home searched: `CLAUDE.md`, the role files, the skills, `forge/*.md`, `factory/RULES.md` for "replacement text", "unreviewed" and a re-read of a fix: 0 hits. The control is the same tool and globs with other words, which found the "Tests are few" line. No second home.

## B2

Home: `.claude/agents/builder.md`, section "Builder". Record L-644XKW. `forge/TESTING.md` item 5 stays the home of the volume rule; the builder's line names its unit and how to count it. Three replacements, each OLD standing once in the file.

Replacement 1, in the line that begins "- Tests are few and strong".

OLD (240 bytes):

```
test lines never exceed code lines: the dispatch's test rows (listed strongest first) are written top-down until test lines reach code lines, and a row that does not fit is not written but reported `tests not written: <row> -- over budget`;
```

NEW (759 bytes):

```
test lines never exceed code lines, counted on the whole branch as it would merge, never on your dispatch's own diff (forge/TESTING.md, item 5): commit, run `git diff --numstat <base>...HEAD` with origin/main as the base, and compare the added lines (first column) of the test files (under a tests folder, or _test.go) with those of the other code files in the folders of item 1; the dispatch's test rows (listed strongest first) are written top-down until the branch's test lines reach its code lines, and a row that does not fit is not written but reported `tests not written: <row> -- over budget`; a row you saw green is never dropped for the count: it stays, and a branch over the count is reported `tests over budget: <test lines> against <code lines>`;
```

Replacement 2, the end of the same line.

OLD (83 bytes):

```
(more rows than the code could carry) is returned as a question before work starts.
```

NEW (217 bytes):

```
(more rows than the branch's code could carry) is returned as a question before work starts. (case: t-10970XKW, six green rows dropped for the builder's own diff, with 728 test lines against 898 of code on the branch)
```

Replacement 3, a neighbour with the same defect, in the line that begins "- FIRST, before any edit", answer (2).

OLD (35 bytes):

```
its test rows against its code size
```

NEW (45 bytes):

```
its test rows against the branch's code lines
```

File after: 9,776 + 519 + 134 + 10 = 10,439 bytes.

Why the base is origin/main and not the cut point (this departs from the brief's wording; fork F1): t-10970XKW was one part of a topic whose earlier parts already stood on its branch. Its own diff was +179 test lines against +164 of code (the journal's `return` line); 728 against 898 is the whole branch. A builder that diffs against the commit its `w/<task>` was cut from gets 179 against 164 again and drops the same six rows.

What the command counts: added lines of committed files, blank and comment lines included, from the point where the branch left main (three dots). Uncommitted and untracked files are not counted, hence "commit". Test data and documents are neither test files nor code files.

Edges:
- Under the count: rows go on, even when the dispatch's own diff has more test lines than code lines.
- At the count: the next row is not written, and is reported `tests not written:`.
- Over the count with green rows: the rows stay and `tests over budget:` gives both sums. Which rows to cut is the critic's finding ("A branch over the volume rule is a finding that names the rows to cut"), not the builder's choice.
- Plainly cannot fit before any work: still a question, now judged on the branch's code.
- The dispatch's DoD names a test that cannot fit (t-10995AQF, 68 test lines against 4 of code): answer (2) already makes this `conflict: <which>`, returned as a question before the work. No new text; fork F3 holds the other option.

Sweep, section "Builder" (by first words; every other bullet of the section says nothing of volume or its unit: not applicable):
- "FIRST, before any edit": applied, replacement 3.
- "Tests are few and strong": applied, replacements 1 and 2.
- "Before hand-back read your diff": not applicable, it asks whether tests can fail, not how many.
- "While working, run at most the changed module's test file": not applicable, runs, not lines.
- "An internal boundary gets no test": not applicable, where a test goes.
- "A builder changing `factory/` writes in its report the card's nonblank code lines": not applicable on purpose. Its unit is the card, measured against the estimate, and it is not the volume rule.

Second homes:
- `forge/TESTING.md` item 5: stays the home and is unchanged. "Never squeezed in" still holds for rows not yet written.
- `.claude/agents/critic.md`, "A branch over the volume rule": already says branch, unchanged.
- `.claude/agents/designer.md`, the `test:` lines bullet, "until its test lines reach its code lines": the same defect, outside this item's file; fork F2.
- `CLAUDE.md`: no volume rule.

## B3

Home: `forge/COORDINATOR.md`, section "Escalation and delegation". A new bullet right AFTER the line that begins "- Two failed attempts on one tier". That line already says a verdict with fixes the Lead accepts counts as a rejection; the new sentence says how it is written when no worker runs the fix round. No existing line changes.

NEW (425 bytes, 426 with its newline):

```
- When the Lead itself applies the fixes of a `blocker` verdict to a designer's draft, the rejection still gets its own line: a `reject` on the designer's task with the verdict's `failure_class` as its `--cause`, then the `accept`, whose note names the verdict and says `fixes applied by Lead`. (discipline; no detector) (case: retro 810d6a4b, t-10954SDF and t-10964SDF, a blocker counted as reject 1 only in the accept note)
```

File after: 55,562 + 426 = 55,988 bytes.

Edges:
- Scope: a `blocker`, a designer's draft, fixes applied by the Lead itself. A code fix round, a `fit_with_fixes` and a draft sent back to a designer keep their present rules.
- It records the act and does not permit it. When the Lead may check fixes without a critic stays in "Critic gate" (the plan critic) and "Acceptance" (the border, code).
- No machinery: `journal.py` writes an accept after a reject on the same task and prints `already closed by`; a reject takes `--cause`, and the critic must name the class of a `blocker`. A designer's task needs no `--run`.
- Order: reject first. The accept resets the count towards escalation (`journal.py::open_rejects`), while the `attempt` field keeps the lifetime count. An accepted task cannot be dispatched again, so the accept comes after the fixes are in.
- A second `blocker` on the same task before its accept: the existing marks (`converging`, `last round`, `escalating:`) apply; `journal.py` asks for one.
- An acceptor not strictly above the designer's tier still starts the accept note `basis: critic` (section "Journal, sessions and retro", Typed facts).
- `fixes applied by Lead` is not `fixes checked by Lead`: calibration row K8 reads only the second, a code fix round with a border.

The form was already used once, on t-10913EVD: a `reject` with cause capability, "the critic's replacement texts applied by the Lead", then an `accept`.

Sweep, section "Escalation and delegation" (by first words):
- "Two failed attempts on one tier": the parent rule, unchanged.
- "A task that turns out to be decomposable": not applicable, no verdict.
- "A second reject at the Lead's tier", "At any tier a reject of a code `fit_with_fixes`": not applicable, marks of a second reject; they hold for this reject too.
- "Questions go up, work goes on": not applicable; designer-class second rejects already go to the Architect there.
- "After two rejects with `failure_class: spec`": not applicable, but it now sees these rejects, which is the purpose. Its quoted pieces in `dispatch.py` (SPEC_RULES) stay untouched.
- "A card that reaches the Architect", "When escalating to the Architect", "A new owner decision opens a new node": not applicable.

Second homes:
- "Delegation and roles", "a resubmission under the SAME task_id continues the spec and the Lead edits it itself with no event": the event there is `dispatch_skipped`, not the reject. No conflict, unchanged; named because the words can be misread.
- "Acceptance", "A fix round runs in a FRESH worker": code, unchanged.
- `.claude/agents/designer.md`, "A spec defect found in an accepted draft is journaled": after the accept, another event. `CLAUDE.md`: "you never write accept or reject", for workers. Neither says this rule.

## Sums

| file | before | added | after |
|---|---|---|---|
| `.claude/agents/critic.md` | 17,476 | 590 | 18,066 |
| `.claude/agents/builder.md` | 9,776 | 663 | 10,439 |
| rules_worker | 45,623 | 1,253 | 46,876 (ceiling 50,000, 3,124 free) |
| `forge/COORDINATOR.md` | 55,562 | 426 | 55,988 |
| rules_coordinator | 61,630 | 426 | 62,056 (ceiling 63,187, 1,131 free) |

With fork F2 taken: rules_worker 46,885.

How measured (no shell): the Grep tool counting every character of a file. The role files and `CLAUDE.md` gave 37,187 + 8,436 = 45,623, equal to the brief's `wc -c`. `forge/COORDINATOR.md` gave 55,536 characters plus 26 for its three Cyrillic words (two bytes a letter or quote mark). The paste texts were counted in 100-character chunks, and their sum equalled the whole-file count (2,319).
For the Lead after applying: `wc -c CLAUDE.md .claude/agents/*.md forge/COORDINATOR.md forge/BOOT.md`, then `rule_cuts.py`, `refs.py check` and `size_ratchet.py`.
estimate, not run: `rule_cuts.py` prints no cut, since every word of the replaced sentences stays in the new ones or their neighbour; `refs.py` is green, since the only backticked token with a slash or dots, `<base>...HEAD`, holds `<` and is not read as a path. That is why origin/main, the tests folder and `forge/TESTING.md` stand without backticks in the paste text.

Readers (`b-readers.txt`, each group answered; the Lead's lists are whole there):
- `forge/archive/**` in all three lists: unchanged, history.
- `.claude/agents/critic.md` -- `.claude/agents/designer.md`, `.claude/skills/session-handoff/SKILL.md`, `forge/calibration.md`, `forge/mechanisms.json`, `forge/refs.json`, `forge/rule-origins.md`, `forge/tests/test_seeded.py`: unchanged. They name the file, a section or another bullet; no section is renamed.
- `.claude/agents/builder.md` -- `forge/refs.json`, `forge/rule-origins.md`: unchanged. The origins entry is keyed "Tests are few and strong", which stays; the new cases tell what happened, so they stand at the rule.
- `forge/COORDINATOR.md` -- role files, skills, `AGENTS.md`, `CLAUDE.md`, `factory/RULES.md`, `forge/*.md`, hooks, tools, tests, `forge/*.json`, `forge/worklist-rows.yaml`: unchanged. The one tool that quotes this section, `dispatch.py` SPEC_RULES, quotes a bullet that is not touched.
- Found beyond the lists: `.codex/agents/critic.toml` and `.codex/agents/builder.toml` point at the bodies of the role files: unchanged, the new text reaches Codex too.

Blind spots:
- Transitive readers: exam arms build on the role files at the commit they name; see "Not proven".
- Built path or name: the glob `.claude/agents/*.md` in `forge/budgets.json` and `forge/rule-cuts.json`; no file is added or renamed.
- Pinned value: the OLD phrases of B2 (`until test lines reach|its test rows against its code size|more rows than the code could carry|test lines never exceed`), case-insensitive, whole repository less logs, 26 lines in 18 files, 3 of them this draft's first version. In READER_ROOTS less RECORDS outside the archive: only `.claude/agents/builder.md`. Outside the roots: the builder exam keys T3 and T4 quote the sentence at commit ab6dc5f, a dated quote, unchanged.
- Short stem: none. Prose out of scope: `W-87` in `forge/owner-words.yaml` cites "test lines never exceed code lines", which stays.
- Stale base: the readers list was taken at d1848f6e; whether that is origin/main: environment check is outside this role's tools -- a tier with Bash is needed.

## Axis block

`forge/siblings.md` holds one axis. Lines for the commit:

```
B1 critic replacement texts
axis 1: covered (one place says it; no second home in the role files, the skills or forge/*.md)
B2 unit of the volume rule
axis 1: covered (forge/TESTING.md item 5, the builder's text and the critic's text now count one unit, the branch; the designer's line in the same commit by fork F2)
B3 reject line for a draft the Lead fixes itself
axis 1: covered (one road for a rejection: the same reject line and cause as for any other task)
```

If F2 is not taken, the second line reads `axis 1: queued <id> (the designer's line)`, with a record. The commit also carries its `tier: <model>` line.

Mechanism answers (forge/COORDINATOR.md, Cost of a mechanism):
- B1: protects the fixed text from a defect the review brings in; hurt in retros 810d6a4b and 0d704ee3; costs the critic one more read of its own texts and one verdict line; skip and detector: discipline, no detector.
- B2: protects green tests from being dropped; hurt on t-10970XKW (one lost round); costs the builder one git command per count; detector: the critic's volume finding and its reading of the `tests not written:` lines ("Test review (Q5)").
- B3: protects the reject counts read by escalation and calibration check 3; hurt on t-10954SDF and t-10964SDF; costs the Lead one journal line; skip and detector: discipline, no detector. Side effect: the designer count of check 3 rises against its older baseline because rejects are no longer hidden, not because drafts got worse.

## Not proven

- None of the three texts is measured by a role exam in this track: the exam runs elsewhere, and exams run only on the owner's word. A role-text change is proved only by a live run of the role; until then B1 and B2 are written, not verified.
- B1: a critic re-reading its own text may miss its own gap. The cases show that the NEXT reader found it, not that a self re-read would. The live proof is a critic run that hands back texts, followed by a second reader's count.
- B2: the live proof is a builder on a branch that already holds earlier parts, whose report shows the branch count and no dropped green row. The builder exam keys T3 and T4 quote the older sentence; before the next exam someone checks that their catches do not reward counting one's own diff.
- B3: a Lead's rule; proved by the next draft whose blocker fixes the Lead applies itself.
- Retro 0d704ee3 is cited from the brief: it lives on another branch and was not read here.
- That the first builder of t-10970XKW counted against its own cut point is inferred from the numbers in the journal; its report was not read.

## Forks

- F1. The base of the count. (a) origin/main, as drafted. (b) The commit the task branch was cut from, as the brief words it. Recommendation: (a). On t-10970XKW, (b) gives 179 against 164 and repeats the loss; `forge/TESTING.md` item 5 counts what the branch carries into main. Cost of (a): a branch cut from a local merge branch also counts other accepted work not yet in main, so a node's own excess can hide under it; the critic still reads the node's rows.
- F2. The same defect in `.claude/agents/designer.md`, outside the brief's three files. (a) Fix it in the same commit: in the `test:` lines bullet replace `until its test lines reach its code lines` with `until the branch's test lines reach its code lines` (+9 bytes). (b) Leave it as a record. Recommendation: (a), by "Fix the class"; the commit's owns widen by that file.
- F3. A small fix whose DoD names a test larger than the change (t-10995AQF). (a) Keep the present road: the builder returns `conflict:` as a question before the work, and the dispatcher answers it. (b) Let a DoD-named test be written over the count and reported `tests over budget:`. Recommendation: (a) now, with the dispatcher settling it in the dispatch: (b) relaxes `forge/TESTING.md` item 5, which this track does not change and which rests on the owner's word W-87. If such fixes return often, (b) goes to her as a question.

Small choices closed by the designer:
- B1 stands in "Review form and plan gate", beside the line on what a fix carries, not in the long "Critic" list.
- B3 is its own bullet: the parent line is long, and its sentence and cases stay untouched.
- Added lines, not net lines: `git diff --numstat` prints them in one column, and `measure/tools/calibration.py` counts code the same way.
- Both `(discipline; no detector)` marks are written because no calibration row reads these two failures.

Trail (read): the ten `given` files; `.claude/agents/designer.md` (its first three sections); `forge/tools/journal.py` (scan, witness, open_rejects, vet_reject, vet_launch, judge); `forge/tools/rule_cuts.py`; `forge/tools/refs.py` (path and key rules); `forge/tools/size_ratchet.py`; `forge/tools/dispatch.py` (SPEC_RULES, READER_ROOTS); `forge/calibration.md`; `forge/refs.json`; record L-644XKW; the journal lines of t-10913EVD, t-10954SDF, t-10964SDF, t-10970XKW and t-10995AQF.
Память: готовый текст критика / critic replacement text -- not searched: `memory.py find` is refused on the cloud host (from the brief).
