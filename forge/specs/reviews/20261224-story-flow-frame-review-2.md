# Second review of the story flow's frame plan, v2 (t-10971CWD)

Plan gate on forge/specs/20261224-story-flow-frame-plan.md at f73d11cf (v2), against the first verdict (t-10968CWD). "The branch" is w/story-flow at 779925c7. Fixes are proposals; each decision stays the Architect's.

## Verdict

frame plan v2: blocker -- 16 of 20 findings are fixed, N1 and B10 in part, B1 and N6 wrongly; three blocking gaps remain (R1 to R3), each closed by a few sentences in the frame; no new recon is needed
failure_class: spec

1 findings of the first verdict: blocker -- B1 and N6 fixed wrongly together (R1), B10 fixed in part (R2, R3), N1 in part (R4); the rest fixed
2 new defects: blocker -- R1, R2, R3; no contradiction with an owner's recorded word on a changed fork
3 writers: fit_with_fixes -- 21 of 21 sections and 20 of 20 cards have exactly one part; `craft-pages.yaml` has no writer (R5)
4 five designers in parallel: blocker -- all five would guess the thin cut (R3), S1 and S2 the row form (R1), D and S2 the first run (R2)
one road: blocker -- R1: the frame does not say whether there is one reader or two for the leader
factory node: fit_with_fixes -- `project differs:`, `free agent:` and the harness answer are there; R8
VARIETY: fit -- spine 4 sends an unknown to the executor, then to the person, and names it with nobody to ask; it never passes
otherwise: fit_with_fixes -- cases tried: a change that cannot be read (F6, held); a harness with no subagent (held); a gate that cannot judge (held); a story brought in with ready cases (no home, R7); a kind-2 question when nobody is asked (R2)
DUPLICATION AND CONSISTENCY: blocker -- R1; R4 (two places for one record)
CODE QUALITY: n/a -- no code in the plan
tests: n/a -- no code and no test in the plan
class completeness: walked -- all 20 findings, 7 spine points, 10 forks, 21 sections, 20 cards, 13 data files of the branch, the three modes
probe: none -- a plan gate, no new behaviour

## The first verdict's findings

- B1: fixed wrongly -- two tables stand (spine 2, F2; W-608LOQ is kept), but "one row form, one reader" clashes with the N6 fix: R1.
- B2: fixed -- part S2, by W-465JGZ and A3; question 2 is gone.
- B3: fixed -- What stands, F6, part C, the outcome "the change could not be read". See R6 for who judges completeness.
- B4: fixed -- What stands; part S2 owes the source of the knowledge list and the grouped check.
- B5: fixed -- What stands, spine 6, part S2.
- B6: fixed -- spine 4, limits included.
- B7: fixed -- every section has one writer. One fact beside it is incomplete: R5.
- B8: fixed -- F7 and part C; the seam to P is named.
- B9: fixed -- C3-3 to S2; entry, take-back list and briefs to S1; S is split. One shared file is left: R5.
- B10: fixed in part -- the order, two factory runs, the kinds, the judge, the table's rows and the budget are in. The mode, the key and the cut of the thin pass are not: R2, R3.
- B11: fixed -- the last paragraph of Parts, writers and seams. See R8.
- N1: fixed in part -- the request's folder is ruled (spine 3, F3); the move from the branch's place is not said: R4.
- N2: fixed -- removed.
- N3: fixed -- spine 5.
- N4: fixed -- spine 1, part S1.
- N5: fixed -- F10 and Order, step 2.
- N6: fixed wrongly -- file names, the revision step and the field names are in, but the frozen form contradicts F2: R1.
- N7: fixed -- part P (the executor's word, A14).
- N8: fixed -- part S2 names A13, A22, A34.
- N9: enough for the drafts to start. The word exists (W-783CWD in the main checkout's registry, read; its text matches the quote), and the head says where. It is in neither origin/main nor this branch, so a designer in a worktree will not find it: the dispatches quote it. It must be committed before the plan merges.

## New findings that block

**R1. Three statements about the row form cannot hold together (S1, then S2).** Spine 2 and F2 rule "one row form, one reader". Spine 2 also says the free table "stays as it ships". N6's paragraph freezes the story's field names and forbids a rename.
The two forms share only `id` and `exit`, and `exit` differs in type:
- free: `label`, `runs_on`, `exit` as one gate id in a string, `groups_max`, page keys (`rows/free_stages.go::freeRow`);
- story: `name`, `outcome`, `reads`, `leaves`, `craft`, `exit` as a list, `critic`, `stop`, `grouped`, `parallel_max` (`rows/rows.go::Stage`).

Input -> wrong output: the shipped `free_plan` row read by the frozen form has no `name`, `leaves` or `craft`; a story row read by the free form is refused for an empty `label` and `runs_on`. One of the three statements must give, and S1 cannot know which.
Second half: only names are frozen, not values. The branch's `checkRouteStages` refuses any row whose `exit` is not empty or whose `critic` or `stop` is not `none`. S2 needs values there, and S1 owns the file.
Fix: say what is one. Proposed: each table keeps its own fields; the leader reads both through one stage type that holds what leading needs (id, name, brief, gates, critic, stop, groups). Freeze the values too: `exit` a list of gate ids, `critic` and `stop` `none` or a named row that S2 defines. Name the lifting of that refusal as S1's.

**R2. The first run has no mode and no key (D, S2).**
- Mode. Spine 4 says that in comparison nobody is asked. Success says the kind-2 question goes to the owner, who must be reachable (W-533PKP). In comparison mode the question is carried and she never answers; in live mode the run follows other rules for dead ends. The card A27 assumes comparison mode. The frame must say which mode the thin pass runs in, and that she answers inside it.
- Key. The judge reads "the truth table of the version `project.yaml` names" (v2026-12-23-owner). It holds 25 places of the app as it is and no seeded defect, so a judge with that table alone cannot score "the three seeded defects are found", and could count a found seed as a false bug. Part D owes the patches but no key for them.

Fix: name the mode; let D owe, with the patches, a key of the seeds (kind, place, what counts as found), kept from the runs and given to the judge beside the truth table. Say that the free-agent run gets the same seeded build. Add "the same set of confirmed bugs" to the pass line: section 15 (point 10) asks for it beside the verdict. The card A27 also leaves the choice of the story to the owner; name the story or put that question on her list.

**R3. "The thin nodes of every part" is not defined.** Success, F9 and Order (steps 7 and 9) rest on it, but no part is asked to mark its cut, and "no critic and no stop" is the only rule given. The one existing list is in the card A27. It is written for the launcher, hooks and `run_stage.py` that left, and D is rewriting that card in the same hours. By that list C3-4 and C4-2 wait whole and no G row is in. Five designers will draw five cuts.
Fix: add to what every draft carries a list "thin: / later:" for its nodes, with one rule (for example: only what one story needs to reach a checkable report, no critic, no stop), and let the Architect settle the cut in the seams file. State whether G1 to G6 are thin or later.

## New findings that do not block (fix in the same edit)

- R4. F3 moves the record and does not say so. On the branch it lies at `stories/<ticket>/record.yaml` and is keyed by the ticket (`record/storage.go::openFile`); a request's folder is `free/<request id>`. One ticket can have several requests, so the move decides what a resumed story reads. State the exact folder and the key: P keeps raw output beside it and D's default place depends on it.
- R5. Writers and seams still open:
  - `data/craft-pages.yaml` has no writer. It holds the action index and `critic_criteria`, which S2's critic brief and S1's briefs use. The rule for "a craft page line" does not name it.
  - `knowledge_writes` is also a tool-only section (`writer: tool` in the schema), and nothing in the branch's Go code names it. What stands lists four such sections; there are five. S1, its writer, must say which tool fills it or drop it.
  - Requests known now omit S2 to C and P: the red causes (C3-3) are the values of `reds.cause`, and A33's reasons are the values of `results.reason`. S2 owns the words, C and P the fields.
  - C to S2: the outcome "the change could not be read" is a row of `empty-outcomes.yaml`, which S2 writes.
- R6. F6: with no hunk list, code can check that names are present, not that every changed piece is there. Say that completeness is the plan critic's judgment, and that the thin pass, with no critic, does not check it.
- R7. Rules of FACTORY.md that touch two parts and stand in no part's line:
  - a story that starts from ready cases (section 6, direct entry; card C4-1): S1;
  - two performers per group, the case author and the automator, with cases returned to their author (section 3; W-415JGZ), and who may write `cases` (L-419PKP): S1 leads them, C holds the fields;
  - groups on one stand go one after another (P), while S1 leads the groups: name the order as a request from P to S1;
  - open critic notes travel on and are no dead end (W-482XPQ), and the report reopens an earlier stage only for a critical error (W-459HOU, W-462HOU): S2;
  - A28, independent work goes on while an answer is awaited: listed among S2's cards, absent from its text.
- R8. The frame's own `free agent:` answer gives the gain, not the asked yes or no, and does not say what the design gives a free request, though S2 extends the question path and S1 the leader that free requests use. Add: a free request's stages, gates and questions behave as before, shown by its own tests. The frame also asks for `otherwise:` and gives none for its own choices (route, mode, answer at a stop).
- R9. Each part names its cost and nobody compares the sum with five times the free agent. Give that to the Architect's seams step.

## What a designer would still guess, in the order it hurts

1. S1, S2: the row form and the values of `exit`, `critic`, `stop` (R1).
2. All five: what is thin (R3).
3. D, S2: the mode of the first run and the key of the seeds (R2).
4. S1, P, D: the record's folder and key (R4).
5. S1, C, P: two performers per group and the order of groups (R7).
6. S2, C, P: whose words fill `reds.cause` and `results.reason`; the writer of `craft-pages.yaml` (R5).

With R1 to R3 written, the five can start in parallel; R4 and R5 best go in the same edit. A re-read of the changed paragraphs is then enough.

## Seam and class notes

- The class of B1 and B2 (a fork against a recorded word) was searched again for every changed fork and for Success: no conflict in W-461HOU, W-465JGZ, W-492PKP, W-608LOQ, W-628LOQ, W-748IMT, W-627LOQ, W-395JGZ (sources, then understanding, at one stop), W-410JGZ (no critic at reds), W-490PKP. W-533PKP conflicts only through the unnamed mode (R2).
- The class of R1 is two fixes that contradict each other; the other pair found is B6 with B10 (R2).

## Spot-checks

- Sections and cards, counted by a script over the plan's text and the schema: S1 7, S2 2, P 3, C 8, D 1; none missing, extra or doubled; 20 different cards, equal to the expected list.
- "74 commits behind main, 4 ahead": reproduced, `74 4`.
- The numbers of LOCAL-1 and of release 1.2.0: both READMEs say the same.
- "`measure/mybooks` holds no seeded defects": confirmed: no `patch.diff` there, which `arm.py prepare --seed` needs; control: the same search over `measure/` finds 2.
- `saidQuestion` calls `opened.Add` for any option outside a changes question, and X7 is always unknown and ungrouped only (`check.go::Check`): confirmed in code.
- Negative, `knowledge_writes` in the branch's Go code: 0 hits. Control, `"runs"` with the same tool and filter: 7 hits.
- Negative, W-783CWD in this worktree and in origin/main: 0 and 0. Control, W-748IMT with the same command: 1 and 1.

## Trail

- Read whole: plan v2, the first verdict, cards-after-one-road-b, architect-queue-5; on the branch `record-schema.yaml`, `stages.yaml`, `routes.yaml`, `empty-outcomes.yaml`, `knowledge-keys.yaml`, `gate-rules.yaml`, `free-stages.yaml`, `free_stages.go`, `check.go`, `predicates.go`.
- Read in part: FACTORY.md (sections 1 to 10, 13 to 15), RULES.md, `rows.go`, `storage.go`, `ask.go`, the card A27, `truth.yaml`, `project.yaml`, BOOT.md, the notes of the 20 cards, both READMEs.
- Owner's words: a subject search over the words of factory scope, 69 records listed; the words named above read.
- Commands: `git diff 7bd7a03b f73d11cf --stat`; `git rev-list --left-right --count c6b645a1...origin/w/story-flow` -> `74 4`; `git status --porcelain` of the worktree before writing -> empty.
- Not done: no test run, no probe; the other cards' old spec texts were not read.
