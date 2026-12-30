---
name: evidence
description: Short rules for the moments where an agent loses time or overclaims -- an unresolved fork, a second failure of the same kind, a spike before a design, a requirement that changed mid-work, a review of a head that moved, two parallel changes about to converge, urgency mixed up with release, the choice of the next card. Use at such a moment, or when asked how strong a piece of evidence is. Not a workflow and not a stage -- the free move stays the norm, and nothing here grants permission to act.
---

# evidence: rules for forks, repeated failures and spikes

Each rule is used at its moment and skipped otherwise. They are what one pull request proposed as optional tools, kept as rules and
not as tools: each tool asked its caller to type the judgment in, so the judgment is the rule. The record of
where each came from and what was left out stays in the forge's own repository. Origin:
`none -- prediction`; no effect on a model is measured. A rule here never replaces a safety rule, the owner's authority
or acceptance evidence.

## The evidence ladder

Rate evidence for the specific claim and environment. A local observation is not a claim about another build, task,
target or owner decision.

| Level | Kind of evidence |
| --- | --- |
| 0 | Assumption or untested hypothesis. |
| 1 | External evidence not reproduced here: documentation, an article, a benchmark, someone else's result. |
| 2 | Direct static inspection of the relevant code or artifacts, without a run. |
| 3 | Isolated run: a script, a fixture, a simplified simulation. |
| 4 | Run in a near-target environment or a representative simulator that keeps the relevant conditions. |
| 5 | Direct observation on the actual target within approved scope (the target may be non-production). |

Keep the source, the result, its limits and its effect on the choice. Unknown is not a pass, and a high level does not
make an unrelated conclusion stronger. Use the cheapest evidence that can tell the options apart; never ask for a real
environment only to climb the ladder. The level is a label its author gives; nobody raises it by reading it.

## At an unresolved fork

1. A product preference, a priority the agent cannot judge by importance (the questions `worklist.py` prints), a release or access decision, or a step that cannot be undone, is the owner's: ask
   about the named dependency only (a worker: a question in its hand-back; the Lead: forge/COORDINATOR.md, Owner's words
   and questions); work that does not depend on the answer goes on.
2. Technical and reversible, and neither answer would change the choice: state the assumption and take the reversible
   step within the permission you already have.
3. Technical and reversible, and the answer would change the choice: one probe pays when it is a read, a test or a
   simulation inside your scope, fits about 15 minutes, and its two outcomes are named beforehand and lead to different
   options. Both outcomes lead to the same option, or the probe is out of scope or over the budget: no probe; keep
   the choice open and go on with work that does not depend on it.
4. An answer or an observation someone reported is not proof: read its source and limits before comparing options.

A statement nobody made (is it reversible? would it change the choice?) is unknown, never "no": keep the choice open
and go on with work that does not depend on it.

## After a second failure of the same kind

Two failures in a row with the same symptom and the same approach: no third attempt of that kind. The cause is unknown.
Find the first mismatch between what is observed and what is expected, then test ONE different hypothesis by one of:

- trace one recorded input to the first mismatch;
- look for one difference from a known-good example;
- compare the observations on either side of one boundary.

Confirm with one narrow control that differs in that factor only. A pass, an inconclusive result or a changed approach
breaks the streak. Independent work is not held. Moving the task up a tier after two rejects is forge/COORDINATOR.md,
Escalation and delegation.

## Running a spike

Before a design or an estimate of a new idea, ask which spikes could run before the task, and for each its question, how the
answer changes the decision and its budget; in Russian where `chat_language` of
`forge/project/project.json` is `ru`:

> Какие спайки можно запустить перед этой задачей? Для каждого: вопрос, как ответ изменит решение, бюджет.

Name a spike only if its answer can change a decision; none can: say so and continue. A proposed probe is not
authorization to run it. A spike is a short probe that informs one choice, not a small delivery and not acceptance
evidence by itself.

1. **When.** Name the material unknown that prevents estimating, choosing or starting, and how an answer would change
   the move. Start at the junction with the highest cost of being wrong. Skip the spike when a known invariant or an
   existing test already answers it, when neither result changes the decision, or when an authorized, cheap-to-revert
   change with direct feedback costs less.
2. **Input.** One question or hypothesis, only the relevant context, the alternatives, and what changes for each answer.
   Pin the input, environment and revision, the baseline or control, and the observable decision criterion. Agree a time
   budget and, when spending, a token, API or money limit. A credential, when one is needed, is scoped to the task, and
   never lands in an evidence artifact.
3. **Run.** Build only enough to see the risky junction work. With no approved real interface, model the behaviour from
   documentation or recorded runs, label the substitute and never equate it with a live result. Compare on the same
   inputs and conditions. Never widen access or use production only to earn a stronger evidence label.
4. **Stop.** Stop once you can decide, once another answer would not change the choice, or at the budget or the scope.
   A weak, missing or conflicting result is inconclusive, not success.
5. **Output.** The measured facts, a reproducible step or artifact, the evidence level, what was not checked and why,
   and what changes in the task, spec or tests. Keep it with the existing task, decision or hand-back. Throwaway code is
   discarded unless separately accepted; a reproducible failure becomes a deterministic check where that fits.
6. **Respect the reader's attention.** The recommendation or the open decision, the decisive measured fact and any
   caveat that matters go first. Ask for a decision only when it belongs to that person. Show only as many options as
   they will really review, on the same criteria. Detail is linked, never pasted; a limitation that changes the
   recommendation is never hidden.

Brief: `question -> options and what changes -> input and control -> budget`.
Readout: `recommendation + decisive evidence and caveat -> choice or next unknown`.

Adapted from Refat Ametov's talk "Evidence-based SDLC": [slides](https://www.refatametov.com/talks/evidence-based-sdlc/)
(13-24, 36-37, 41-42), [recap](https://ai-dev.live/recaps/evidence-sdlc/).

## A requirement changed mid-work

Write the delta, not the whole spec again: what is new, what corrects an old requirement, which invariant must stay.
Name the checks whose result is now stale: every check tied to a changed, added or removed requirement, a check that was
detached from it included. Only the changed part is agreed again. Before review walk the explicit links once: a
requirement with no plan item or no check, a check that names no requirement or a removed one, a requirement that
changed while its criterion stayed old. Each is a finding; none blocks unrelated work. Links that agree prove neither
coverage nor a passing run.

A worker already running on the old statement: decide at once, not when its work is reviewed. If the delta undoes what it
is writing, tell it to stop and hand back done and not done. If the delta only adds, let it finish and send the delta as
the next round; a critic reads the work only after that round.

## Before a critic reads the work

The critic gets the criteria, the exact reviewed commit (forge/COORDINATOR.md, Acceptance: `reviewed:<sha>`), the changed
paths and the open findings. A verification result counts only for the commit it ran on: a run on another commit is
stale and is rerun or labelled stale, a result with no commit is unknown, and the builder's own report is never
independent verification. A re-review gets the fix and the neighbouring places it touches.

## Before two parallel changes converge

Disjoint files are not enough. Against the one common base, list for each side the requirements and the checks it
changed. Look again where both sides changed the same requirement or the same check (identical edits too), where one
side changed a requirement and the other its check, and where two different changed requirements share one check: those
checks, removed ones included, are read or run again after the merge. An empty overlap means only that no explicit link
overlaps.

## Urgency, release and readiness

Three separate facts. "Fix it now" does not put a card into the release; a release mark proves neither readiness nor
publication; a milestone named `release` is not a mark. To show the owner a what-if, list the current marks
(`python -B forge/tools/worklist.py view --release`) beside the proposed additions and removals. A mark the owner set changes
only by the owner's word (`worklist.py owner-set`); an agent's mark shows `release_by: agent` and is a proposal.

## Choosing the next card

The queue rank is the list's one order (the owner's values over an agent's). An `open` row is not evidence that work can start: readiness, dependencies, DoD and
verifier are unknown until read. `held`: read the hold; `in_work`: check the holder; a card with a question: compare the
question with the recorded answers; an idea: clarify the intended outcome first (`.claude/skills/idea-goal/SKILL.md`).

## A finding met on the way

When a new record is legal (forge/COORDINATOR.md, Acceptance, No tails), add it with
`worklist.py add ... --discovered-from L-<n>`. This is provenance only: it sets no blocker, parent, owner, priority or
release mark. A finding that does block the work is said so in its text.
