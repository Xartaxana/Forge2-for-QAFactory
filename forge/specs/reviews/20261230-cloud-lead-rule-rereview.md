# Re-review: T1, T2, T3 of the cloud-Lead rule (t-11734EIN)

re-review: blocker. Reviewed: the section "Ruling after the review" of `forge/specs/20261230-cloud-lead-rule-draft.md` at c8c33de70, against `forge/specs/reviews/20261230-cloud-lead-rule-review.md` (R1 to R3, F1 to F9).

## Verdict lines

- T1: fit_with_fixes -- it is R1 plus one sentence; R1 does what F2, F3, F4, F6, F7, F8 ask; the added sentence needs N1
- T2: fit -- equals R2; one hit in `forge/CLOUD.md`; adds nothing
- T3: fit -- equals R3; meaning unchanged; 0 bytes in sum
- the F5 ruling: fit_with_fixes -- the direction is right, its premise is wider than what was measured (N1, N2)
- contradictions (Q12): fit_with_fixes -- N1, against Before the start, "For Lead-class work name"
- duplication (Q6): fit -- the added sentence is near "A card is a start only when the owner is there to click it" (last bullet), but adds what follows from it: a refused start
- added duties: none beyond the first verdict's findings
- class completeness: walked owner there / away, session begun / not begun, records / `records: none`, and every bullet of Before the start; no leftover beyond N1
- probe: none -- rule text, no code

## Findings

**N1. Fix before merge; does not block. When a card is "left", and what becomes of it.** The four recorded answers to cloud start calls (two of 27.12, two of 30.12) all say that the app creates the session "within ~10 minutes" while the conversation is open, that only "if it cannot" does the task stay a card, and that the model was ignored. So at the call nobody knows yet whether a card is left. T1 does not say when to judge, nor that the card is withdrawn.

Failure: at night the starter reads "ignored" as a card left, takes the records back and gives the work to subagents. Then the app creates the session, or the owner clicks the card in the morning, as "For Lead-class work name" tells her to. The work runs twice. The check in First command stops this only for records whose take-back has landed, and never for `records: none`.

Replace the Architect's sentence with:

> With the owner away, a start call whose session has not begun in the time its answer names has left a card, which is a refused start: withdraw the card first.

**N2. Correct in the draft; does not block; no rule text changes. The F5 premise.** "With the owner away the card does not start" is an inference: the ruling's own cases all had the owner there. The ruling names no carrier for its measurements, nor for "the owner's word of 27.12.2026". The words I found («Лид должен быть опусом») stand in a personal memory note and not in `forge/owner-words.yaml` (0 hits; control, a phrase of W-990EIN: 1). It needs a `word` record.

## Consistency of the Architect's sentence

- First bullet today, "For Lead-class work name": agrees with the owner there; away, see N1.
- Last bullet, "The app refused a cloud start while": agrees.
- Role and acceptance, "restarts it on the Lead's model or lets it run": agrees. A session that did begin is no refused start; it reports its model and goes on without waiting. The ruling's "Nobody chooses" does not cancel "lets it run".

## T3

- The dropped "in the project's chat language" stands in `CLAUDE.md`, Worker duties, "In chat with the owner write in". The duty and its moment stay; the pointer is what F1 asks.
- `forge/COORDINATOR.md`: 52997 bytes before, 52997 after (+6, -6). Row `rules_coordinator`: 63146 before and after, ceiling 63187.
- The replaced strings stand once each on `origin/main` and on `w/t-11696QAK` too, so the landing branch can take them.

replacement texts: N1 re-read; not re-read: none. Traced: away and begun (not refused; Role and acceptance holds); away and not begun (withdrawn, then the last bullet); owner there (first bullet); refused outright, no card (T1's next sentence).

## Trail

- Read whole: the four `given:` files. In part: `owner-words.yaml` (W-990EIN, D-177EIN), the talk-texts spec (State), the review of pull request 332, two memory notes, the start calls' answers in the transcripts of sessions 2cf7c849 and f8fc2e00.
- A script on a copy in `scratchpad/t-11734EIN-1`: `T1 minus addition == R1: 1 True`; `T3 hits 1 6`, `T3 hits 1 -6`, both `in R3: True`; `bytes 52997 52997`; `row [52997, 6068, 4081] 63146 after 63146`; `T2 hits 1`. Matches are exact, on UTF-8 text; the file holds no CR.
- `git grep -i` for the replaced phrases: no test or tool pins them.
- Not checked: a live start with the owner away; `rule_cuts.py` (the first verdict ran it).
