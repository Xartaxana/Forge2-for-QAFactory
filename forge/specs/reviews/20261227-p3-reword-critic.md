# Critic: principle P3 reworded (commit 9345eb74), t-11159TFE

**Verdict: blocker, one blocking finding.** The direction is right and follows D-89IMT. But "no command" is false of the shipped program and D-89IMT does not say it. The other findings do not block. One replacement line settles F1, F2, F3 and F4.

failure_class: recon

## Findings

**F1. Blocks. forge/PRINCIPLES.md:12, "Code starts no stage and no command".** "No stage" is true. "No command" is not:

- When a request ends, the program starts its own command `factory dashboard page --end` as a separate process and does not wait for it: `factory/tools/dashboard/end.go`, `StartEnd`. The shipped executable switches it on: `factory/cmd/factory/main.go:107`. The callers are `free/save.go:362, 379, 557`.
- It also runs `git` itself: `factory/tools/changes/changes.go:54`.
- D-89IMT removes "the stage runner, the starting of a harness process, the launch grant, the test launch". It does not say that code starts no command.

Failure: the owner agrees to a principle that is already broken, and a later critic must call the dashboard build a breach of P3. The RULES.md clause, "the agent calls the factory's commands itself", has a milder form of the same fault.

**F2. Does not block; fix in this round. Same line, "the agent in the chat leads the work ... and calls its commands itself".** Two inaccuracies:

- The subagents are missing. D-89IMT continues: "each brief to a subagent with a fresh context where the harness has them". Without that, the line can be read as one agent doing everything itself. The owner corrected that reading in W-618LOQ, after a measurement in which one agent in one context hurried through the checks.
- The leading agent is not the only caller. The brief of a stage tells its worker to run `factory free ask` (`assignments.yaml`, `part_ask`). "Its commands" is also unclear: the agent's or the factory's.

**F3. Does not block; fix in this round. Same line, "prints the next brief and checks the stage at its gate, and a question ... is passed to the person by the agent".** Each part is true, but:

- The order is reversed. `factory free next` first checks the finished stage, then hands out the next brief (`next.go`, `leadOn`: `gateHanded`, then `stages`). As written, the brief seems to come before the check.
- The next brief is not the only result. A failed gate returns the same stage once (`sendBack`).
- The question goes only one way. Code prints it, the agent shows it, and the agent also passes the answer back (`park`, `part_ask_led`, `free said`, `free resume`). The old line tied code to the moment a question appears; the new one leaves out what code still does then.

**F4. Does not block; fix in this round. The annotation at the end of the line.** It is truthful: it says whose wording it is, that her word gives none, what it replaces, and that her agreement is awaited. One gap: the head of PRINCIPLES.md says that in doubt the owner's words named at a line's end decide. Here those words are only «Переписать P3», which decide nothing. Name what decides until she agrees: D-89IMT, recorded as decided by the owner and resting on her word W-699IMT («Убираем»).

**F5. Does not block; fix in this round. Class: two places still state the old idea, and one record is stale.**

- `forge/specs/20261125-forge2-light-factory-spec.md:274`, "code launches", and `:311`, "owner: code launches tests, no hard restriction". The sweep's table has no row for either; its only row naming this file is row 1, about README. Fix: add one row (n = 2, pair 1.1, `open: L-579IMT`, the record that holds the story flow's cards) and recompute the counts: change 1 becomes 277 places and 226 with a card; all becomes 336 and 239; places not fixed, 315 of 336.
- `L-689TFE` in `forge/worklist.yaml` still says that two questions about P3 wait for the owner. Fix: a note through `worklist.py` that W-859TFE answered them and that the wording waits for her agreement.

## Replacement texts

P3, whole line (F1 to F4):

> - P3: Code starts no stage: the agent in the chat leads the work by the factory's prints and gives each stage's brief to a subagent where the harness has them. The commands the work needs are called by the agents. At a stage transition code checks the finished stage at its gate and prints what comes next, usually the next brief; when a question to the person appears, code prints it, the agent shows it to the person and passes the answer back. (reworded on the owner's word W-859TFE of 27.12.2026, which asks for the rewrite and gives no wording: the wording is the Architect's, after decision D-89IMT, and waits for her agreement; until then D-89IMT decides for this line; it replaces the wording of W-421HOU)

factory/RULES.md:17. Replace from "the agent calls the factory's commands itself" up to and including "that triggered it;":

> the agents call the commands the work needs, and at a stage transition code checks the finished stage at its gate and prints what comes next (P3); every `dead_end` site names the problem that triggered it;

Rows 30 and 39 of the sweep list quote both texts and must follow them.

Traced against the code: an ordinary transition, a failed gate, a stage's question, a dead end, the last stage ("what comes next" is then the end or the list of questions), a harness with no subagents, and the dashboard build at the end (not a command the work needs).

## Points for the owner's reading

- **What the old line loses on purpose.** P3 once meant that routine commands are run by code, not by a costly leading agent (the old forge's recon: the conductor is "not a command launcher"). The new line says the opposite about who calls. This follows from W-699IMT and D-89IMT, but it is a change of the principle, not only clearer wording, and she should be told so when asked.
- **Runs with nobody to ask.** In comparison and night modes, or after the person chose to go on without an answer, a stage's question is recorded and not shown. P3 need not say it: P22 is worded as generally, and RULES.md, Refusals and doors, holds the exception.

## Edges

- **E1:** "agent leads", "no stage", "prints", "gate" and "question" are true; "no command" is false (F1); order and callers are inexact (F2, F3).
- **E2:** no contradiction with another principle. P1 (the role calls the script), P22 (the chosen option is executed with existing commands), P26 and P27 agree. D-89IMT loses its subagent clause (F2). W-421HOU's P3 part is replaced on W-859TFE; its P18, P22 and P25 parts stand, and those lines need no change.
- **E3:** true, with the gap of F4.
- **E4:** the sentence is grammatical, and "it" still refers to the dead end. The meaning for a writer of factory code does change: before, "have code run routine commands"; now, "leave them to the agent". D-89IMT intends that. The rest of the sentence still holds: the agent calls `free resume`, and that command executes the chosen option. The rest of the heading does not conflict with the clause.
- **E5:** the only live citations of principle P3 are PRINCIPLES.md:12, RULES.md:17 and the frame spec's line 42, which cites it with P22 for "every stage state has a move" and still holds. Role files, craft pages, START.md, BOOT.md and COORDINATOR.md have none. FACTORY.md lines 45 and 59 already say that code does not start stages. The leftovers are in F5.
- **E6:** rows 30 and 39 quote the diff exactly. Recomputed from the rows: 334 places, 21 fixed, 32 true today, 18 history, 237 with a card, 26 without, 0 questions; the commit moved exactly two places. All agree with the head of the list. F5 would change them.

## Spot-checks

- "Code starts no stage": search for `os/exec`, `exec.Command`, `StartProcess` in `factory/`, tests excluded: two files, `changes.go` (git) and `dashboard/end.go`. Neither starts a stage or a harness. The two hits are the positive control.
- Old wording in Russian: the first pattern found nothing; a wider one found FACTORY.md:45 and :59, which is its positive control.
- Old wording in English, live texts: only the new P3 line and unrelated sentences. Control: the same script found "code launches" at the frame spec's lines 274 and 311.
- P3 citations: the same search finds PRINCIPLES.md:12 and RULES.md:17; the other hits are priorities, test page ids, diagram nodes and spec part names.

## Verdict lines

- forge/PRINCIPLES.md P3: blocker -- "no command" is false of the shipped program (F1)
- factory/RULES.md clause: fit_with_fixes -- follows P3's new text (F1, F3)
- annotation: fit_with_fixes -- true; says nothing of what decides until she agrees (F4)
- forge/owner-words.yaml W-859TFE: fit -- her word verbatim, and `open` says the wording waits
- sweep list and pairs: fit_with_fixes -- counts agree with the diff; one row to add (F5)
- Q1 fit to the spec: blocker -- E1 fails on one clause
- Q2 silent points: fit -- the missing wording was marked as waiting for her, not presented as hers
- Q3 seams: fit -- one line or clause per place, nothing reordered
- Q4 class completeness: axes walked: citations of P3, old wording in English and Russian, records about the question, the other lines of W-421HOU; neighbours: all of PRINCIPLES.md, the Refusals and doors heading; leftover: F5
- Q5 tests: n/a -- no behaviour and no test changed
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: P3 and the RULES.md clause say the same thing, and FACTORY.md agrees (grepped as in Spot-checks)
- Q7 CODE QUALITY: none found: no code in the diff
- Q8 hygiene: fit -- no CR in the changed rule files, `git diff --check` empty
- Q9 ratchets: none raised in the diff
- Q10 architecture and VARIETY: fit -- AR-11, AR-12 and AR-25 are named as read, none changed; no unknown value is touched
- Q11 judgment into code: fit -- none moved
- Q12 one road: fit -- no harness, language or project named
- factory node: n/a -- wording only, no program behaviour; harness answer: a harness with no subagents is covered by "where the harness has them"
- otherwise: fit -- choice: what follows a stage; cases tried: failed gate, question, dead end, last stage; "what comes next" takes each. Choice: subagents or none; without them the print tells the agent to do the step itself
- replacement texts: P3 line, RULES.md clause re-read; not re-read: none
- probe: none -- a wording diff, no new behaviour

## Trail

- Read: the whole diff of 9345eb74; PRINCIPLES.md whole; RULES.md lines 10-24 and 80-94; START.md whole; BOOT.md provisions; FACTORY.md sections 1 and 2 in part; `free/next.go` whole; parts of `free/run.go`, `ask.go`, `free.go`, `state.go`, `save.go`; `dashboard/end.go` whole; `changes.go` in part; the leading-agent texts of `assignments.yaml`; the sweep list's head and matching rows.
- Records: D-89IMT, W-421HOU, W-859TFE, W-699IMT by `words.py show`; W-617LOQ, W-618LOQ in `owner-words.yaml`; L-201JGZ, L-689TFE, L-579IMT by `worklist.py show`.
- `python -B forge/tools/words.py check` -> `exit 0`; `git diff --stat 9345eb74~1 9345eb74 | tail -1` -> `5 files changed, 10 insertions(+), 9 deletions(-)`.
- `go test ./tools/dashboard/ -run End -count=1 -v` -> 5 passed, `ok factory/tools/dashboard 0.152s`. This shows the end-build tests are green; that the shipped program starts the build is read from `main.go:107`, not observed in a live request.
- Not done: full test sets and CI, by the dispatch.
