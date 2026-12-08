# Spec walk: how a stop closed, written in the record (D-41, L-152) -- Lead draft r1 (08.12.2026)

Written by the Lead (narrow node, `dispatch_skipped`); the clause F1-d leaves the L-14 draft (r5) and comes here. Ruling D-41 (forge/owner-words.yaml; forge/specs/reviews/20261208-architect-queue.md section L-152): the "awaiting your word" list of the report facts is read from the story record, where `run_stage.py` writes how each stage's stop closed. The L-14 draft part 2 applies together with this draft or after it. Base: the spec parts at HEAD (unchanged since 00dcf4c); every Old below is found once by `grep -cF`.

## 1. Scope, invariants, checks

- Cards: frame section 2a (record header; `at_stop` row), C3-1 (record schema), C4-1 (waiver passage, test), C3-5 (facts list, test, deps).
- Invariants kept: provision 3 (the record is the one carrier between stages; the journal stays run measurements, frame 2f, and no gate label or facts list reads it); frame 2a Absent and Unreadable (an absent or unreadable record is an error with its door, never an empty list); D-38 (G6.P is never waived); S1 (a waiver comes only from a person's answer).
- Who writes, who reads: code (`run_stage.py`) writes `stop_closed` and `stop_answer` in the same record write as the move to `exited`; code (`docs_build.py facts`, through `record.py`) reads them; no role writes them (a performer batch cannot reach the header).
- Edges, each with its invariant: a stage with no stop -> neither field (nothing is owed); a stop answered -> `answered` with its answer id; a waived stop -> `waived` with the answer id of the waiver (S1: `answer:<qid>` only); a stop re-asked after a reopen and approved -> the entry is overwritten to `answered`, its items leave the list (the newest close of the stage wins); a waiver revoked after the skip -> the entry stays `waived`, the items stay listed (the skip already happened; a revocation changes only later stops); an absent or unreadable record -> the record's own error and door, never an empty list (frame 2a); G6.P -> never `waived` (D-38), so it never lists itself.
- `project differs:` C3-1, C4-1, C3-5: n/a -- package-internal (the factory's own stops and record fields; how a project reviews its plan is the stop's document, unchanged).
- `free agent:` not worse: a free agent keeps no list of what it skipped; the factory now names every unconfirmed item at the report stop, from one file.

## 2. Passages

**SC1** frame 2a, record header. Old: «`stages` (state below + since)»
New: «`stages` (state below + since, and how its stop closed: `stop_closed: answered|waived` and `stop_answer: <answer id>`, written by `run_stage.py` with the move to `exited`; a stage with no stop has neither; a stop re-asked after a reopen overwrites both)»

**SC2** frame 2a, `at_stop` row, the approved move. Old: «approved -> `exited` (stage 3 sets `approved_plan_seq`)»
New: «approved -> `exited` with `stop_closed: answered` and the answer id (stage 3 sets `approved_plan_seq`)»

**SC3** frame 2a, `at_stop` row, the waiver. Old: «moves the state as on approved, journals it,»
New: «moves the state as on approved, journals it and writes `stop_closed: waived` with the answer id of the waiver,»

**SC4** part3 C3-1 Delivers. Old: «`header` (field -> type/enum, frame 2a);»
New: «`header` (field -> type/enum, frame 2a; a `stages` entry holds `state`, `since` and, once its stop closed, `stop_closed` (`answered|waived`) and `stop_answer` (an answer id), set by `run_stage.py` through the library, never by `add`);»

**SC5** part3b C4-1 waiver passage. Old: «`run_stage.py` moves to `exited` but confirms nothing (frame 2a: it stays "awaiting your word" until G6.P)»
New: «`run_stage.py` moves to `exited`, in the same record write setting that stage's `stop_closed: waived` and `stop_answer: <answer id>` (an answered stop gets `answered` and its answer id; a later re-ask that is approved overwrites the entry), but confirms nothing (frame 2a: it stays "awaiting your word" until G6.P)»

**SC6** part3b C4-1 test. Old: «waiver, G6.P, `critical` | S1, D-38;»
New: «waiver, G6.P, `critical` | S1, D-38; a waived stop -> `stop_closed: waived` and its answer id in the same write as `exited`, an approved one -> `answered`, a re-ask approved after a reopen -> `answered` | D-41;»

**SC7** part3 C3-5 facts list. Old: «rows awaiting the person's decision (defined in A30 (b)); Checked less»
New: «rows awaiting the person's decision (defined in A30 (b)); awaiting your word (frame 2a: the items of every stage whose `stages` entry reads `stop_closed: waived` -- sources, understanding and assumptions at G1.P; the test plan, its late REQs and proposed tests at G3.P -- read through `record.py`; empty when no stage reads `waived`; an absent or unreadable record is the record's own error with its door, never an empty list); Checked less»

**SC8** part3 C3-5 test. Old: «facts numbers and verdict equal the record | P21, frame 2d;»
New: «facts numbers and verdict equal the record | P21, frame 2d; a waived G3.P -> its plan items under awaiting your word; re-asked after a reopen and approved -> not listed; waiver revoked after the skip -> still listed; record unreadable -> the record's error, no list | frame 2a, D-41;»

**SC9** part3 C3-5 deps. Old: «C3-6 (`docs_place`, `doc_language`, `stops_waived`, form entries)»
New: «C3-6 (`docs_place`, `doc_language`, `stops_waived`, form entries), C4-1 (`stop_closed`, `stop_answer`: the one writer)»

## 3. Readers

| touched | readers | effect |
|---|---|---|
| frame, part3, part3b (text only) | forge/board/plan.json, forge/refs.json | unchanged: no heading or card id changes |
| `stages` entry fields `stop_closed`, `stop_answer` (new) | `docs_build.py facts` (C3-5) through `record.py`; `ask.py` at G6.P reads the facts (L-14 L14-6) | new reader of a new field; no other reader |
| `run_stage.py` skip journal line (C4-1) | the dashboard (C4-6) | unchanged: stays a measurement, no facts reader |

## 4. Siblings

- The L-14 draft r5 (F1-d removed; L14-6 names the list): this draft is the list's one source.
- C3-6 key `stops_waived` (project-wide): unchanged; it decides whether a stop is waited on, never what a story skipped.
- A30 (b) "awaiting the person's decision" rows: a different list (rows, not stops), unchanged.
