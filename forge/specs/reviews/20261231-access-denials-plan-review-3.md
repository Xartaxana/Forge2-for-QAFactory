# Plan review, third round: the person's lasting no and yes (A39), t-11794YGR

Spec at ba7911496, diff `ec8ee6c4d..HEAD`. **Overall: blocker**: 2 blocking findings, both in N1's texts, 4 that do not block. failure_class: `spec`. The code of N1 and N2 builds and the whole suite is green. The saver model is right in every row I ran; it leaves out one rule. What still fails is the order of two answers: the texts say "older", "later", "earlier", and nothing the stage sees tells which that is.

- N1: blocker -- H1, H2 (H3, H4, H5 do not block)
- N2: fit_with_fixes -- H3
- N3: fit -- all old texts occur once; the three texts of 3e match `forge/FACTORY.md`

The seven fixes of round two:

- G1: not held in one order -- the new no is stored, but the last stage may end it (H1)
- G2: held -- the command stores a no beside a row of `learned`; but a no that was lifted later is stored as well (H1)
- G3, G4, G5, G6: held -- G4 for the non-live mode only (H3)
- G7: held for plan outputs, not for a place allowed earlier (H3)

Standing questions:

- Q1 fit to the brief: blocker -- H1 (R4, R5: the last word)
- Q2 silent points go the safe way: blocker -- H2; H3 does not block
- Q3 seams: fit -- P3b, P3c, P3d untouched
- Q4 class completeness: blocker -- H2: `story_report` has no twin of the general `stale` sentence of the free stages
- Q5 tests: fit_with_fixes -- H3 adds two cases to planned rows
- Q6 duplication: fit -- none found: `opened.Read` beside `standing` keeps the error; no second reader
- Q7 code quality: fit -- none found: gofmt and vet clean, functions short
- Q10 VARIETY: fit -- an unknown stand, name form or branch is kept
- Q12 one road: fit -- a no goes by the command in all four texts that store one
- factory node: fit -- `project differs:`, `free agent:` and the harness answer stand
- otherwise: blocker -- cases tried: a reply added to an earlier question (lost, H1); "ask me each time again" (not kept, H2); a damaged deny after an allow (read as allowed, H3)
- volume: fit -- code 77 nonblank lines, measured (N1 48, N2 29); tests about 57, estimate; 0 of either on the branch yet

class completeness: axis 1 walked over `part_answer`, `part_said_midwork`, `free_execute`, `free_final`, `free_onboard`, `story_report`, `part_acts`, `part_acts_unread`, the craft and docs pages; neighbours: order of answers, two answers at once, a sibling request, taking back a yes, damage in either store.

## Findings

**H1. Blocks. "Older" and "later" cannot be told, and the number misleads.** Surface: the order of answers. The person may add a reply to an earlier question (`ask.go::late`, `feed.go::writeReply`). A `denied` row and the printed answers show only the question's number, no time. Three orders:

(a) A no is lost. Question 1: "never restart". Question 2: "from now on you may". Then a second reply to question 1: "no, never restart it". The second no is stored at once as KN-2, source `answer:<task>/1`. The last stage sees two rows citing answer 1 and a lift in answer 2. By number both are older, so 1d and text B tell it to end both. Run: the saver accepted both end rows, nothing refused; only `allowed.restart` was left.

(b) A lift is undone. The no in answer 1 was missed; answer 2 lifts it for good. Text A and text B store "a no in any reply there" when no row holds it, with no exception for a later lift. Run: the command takes it, and `denied.restart` binds beside `allowed.restart`. The person's last word was yes.

(c) A sibling's newer no is overridden. Request A holds "yes, restart it" from 10:00; in request B the person says "never" at 10:05. A's next brief carries B's row, but 1d ends with "An answer given in this request goes before both", so A restarts. This contradicts the sibling row of section 2.2. Read, not run.

The time of the answer file is the time of its last reply, and `writeReply` is its only writer. Edits:

- 1d, old `and no later answer forbids the act again`, new `and no newer answer forbids the act again`.
- 1d, last paragraph, old `An answer given in this request goes before both.` New:
  > An answer given in this request goes before a row whose answer is older, and a `denied` row whose answer is newer goes before it. Which answer is newer: the time of its file `.light-factory/free/<task>/questions/<n>.answer.md` tells it, never the number, for a reply can be added to an earlier question and then stands last in its file. When you cannot tell, the no holds.
- 1f and 1f2, old ``unless their words keep it to this request or a `denied` row of your brief that``, new ``unless their words keep it to this request, a newer answer of theirs lifts it for good, or a `denied` row of your brief that``.
- Texts A and B (and `golden.json` once), old: from `unless their words keep it to this request, gets no row here` to `store it at once`. New:
  > unless their words keep it to this request or a newer answer lifts it for good (the time of `questions/<n>.answer.md` tells it, not the number; when you cannot tell, the no stands), gets no row here: when no `denied` row of this brief holds it, not counting a row lifted before this no was said, store it at once
- Text B, old `with no later answer that forbids the act again`, new `with no newer answer that forbids the act again`.
- Section 2.2, a row: `| A no added as a second reply to an earlier question, after a lift | The time of the answer files decides, not the number; when it cannot be told, the no holds |`.

**H2. Blocks. In a story a yes that is taken back stays in force.** Surface: the end of an `allowed` row. An earlier request left `allowed.stop process 8080`. In a story the person says "from now on ask me each time". That is no refusal of an act, so no `denied` row is due. A free stage has the general sentence "A row that is no longer true is ended by ..."; `story_report` has none. It is told to end only `denied` and `stops` rows, and a story's earlier step has no list. It keeps a text row; the `allowed` row stays live, and the block tells the next request to act without asking. Run with those two rows: the save refuses nothing, and the block still holds `allowed.port`. The same row also revives when a no that covered it is lifted with "but ask me".

- 1d, bullet `allowed`, before `It never covers sending`, insert: `If they take it back, or want to be asked each time again, end the row in the same way as above. `
- Text B, after the `{"stale": ...}` of the lift, add: `` One that takes back an `allowed` row, or wants to be asked each time again, ends that row in the same form.``
- Text B, old `(an act they allowed for good: the key`, new `(an act they allowed for good and did not take back: the key`.

**H3. Fix before merge, not blocking (N1, N2). A damaged or unreadable `opened.jsonl` still reads as "allowed" or "none yet".** An allow for `closed/**`, then a deny whose line is cut short. Run on the spec's code: `closed/a.md` is in neither list, so it passes unasked. The live brief says "`closed/**` on every branch: changes allowed" with no warning. With the file over its bound, the live brief says "none yet". Section 5 claims "all is asked". It does not block: only outside damage or a cut write does this, and today's factory does the same.

- 1c, the condition becomes `err != nil || unread != nil || skipped > 0`, in every mode.
- 2b, the last case becomes `case !settled(qs, c) && (skipped > 0 || !opened.Allowed(places, c.Rel)):`
- `part_acts_unread`, after `permits nothing in this brief.` add:
  > When `opened.jsonl` is the one, what this brief says of answers about changing files ("changes allowed", "none yet") may lack a refusal: before you write in such a place ask again, or, with no way to ask, leave it undone and name it.
- Section 5: drop `outside the live mode` from the row on `opened.jsonl`; in the row "Store unreadable" keep it, since it speaks of the denied file places.
- Tests: N1 row 2, the damaged file in both modes; N2 row 1, an allow before the cut deny.
- Price: until the line is removed, every live brief carries this block, and allowed places are asked about too.

**H4. Fix before merge, not blocking. The model omits one rule by which a row ends.** `knowledge.go::moved`: a row kept as text at `project`, because its stand or area was unknown, is ended when a row with the same place and key is written once the place is known, if `answerRule` permits. No `knowledge_staled` row and no `ended` line are written. Run: `stand qa: denied.qa: no go`, stand `qa` now known, a `denied.qa` row with scope `stand:qa` in save.json: the old no is gone and the end print does not name it. By the command the old row stays. So "a no only by the command" protects here too, and nothing is lost if texts are obeyed. Add:

`| S14 | A row kept as text because its place was unknown is ended, with no line in the end print, when a row of the same place and key is written after the place became known (`knowledge.go::moved`); by the command never for a row of theirs (run) | one row once the place is known | a `denied` row in a list could end an older no unseen: hence the command |`

In section 5, row "A stage writes a `denied` row into a list all the same", old `the end print names what it ended`, new `the end print names what it ended, but for a row S14 ends`.

**H5. Fix before merge, not blocking. Two sentences to complete.**

- S1 says a stopped request saves nothing. `stop` at the final list of questions does save (`free.go::closeList`). Add to S1: `; "stop" at the final list of questions closes the request as done and saves`.
- Section 5, a known limit: `| A yes queued by an earlier stage of a free request, taken back in an answer to another question | the yes is saved, since no later stage may edit that list; the end print shows it as kept, so the person can correct it | named, not solved |`.

**H6. For the Lead, not blocking.** If a sibling request lifts a no and saves before the request that stored it has ended, the last stage of the latter sees the no in its replies and no row in its brief. Text A then stores it again, unless it knows of the other request's answer. The error is on the safe side and the final answer names the row. A line in section 5 is enough.

replacement texts: H1 to H5 re-read; not re-read: none. Run on a scratch copy, `go test ./...` green (16 packages ok, one has no tests): every edit of `assignments.yaml` and `golden.json` in H1 to H3, and H3's code. H3's inputs: a whole allow and deny, a cut deny after an allow, a file over its bound, each live and not: with the fix `closed/a.md` is asked in all three, and the whole file gives no false warning. Read only: the lines for the spec's own tables. A green suite shows that the texts render, not how a model obeys them.

## The saver model, row by row

- S1: right, but for H5. S2: right (`gather`, `saveOnboard`, `free-stages.yaml`).
- S3, S4: right (`ends`, `turn`), read. S5: right (`owners`, `answerOwners`), read; its refusal was run in round two.
- S6: run, end rows of answer 2 written from save.json. S7: run, a list row replaced `denied.qa`.
- S8, S13: run, a taken name is refused by the command. The name is taken only at the same scope; elsewhere a second row is added, which is harmless.
- S9: run, "no live entry". S10, S11, S12: right, read.
- Missing: S14 (H4).

## Spot-checks

- `apply.py` against the spec: every quoted block of 1a to 3d and every code line was found in the edited copy by my own script; the one miss is the old text of 1e, as it should be. No difference found.
- The lead's "suite green": reproduced on my copy, 16 packages ok.
- Onboarding: a topic settled only by a no may name the `KN-<n>` the command printed; `onboard.go::doneProblems` accepts it (read).
- base ba7911496: 0 commits behind `origin/main`.
- Not measured: a model's behaviour over these texts (section 9 of the spec).

probe: none -- a plan gate; the experiments ran on scratch copies, never in the repo.

## Trail

- Read: the spec, its diff, the brief, both earlier reviews, `factory/RULES.md`, `save.go`, `knowledge.go`, `keys.go`, `cli.go`, `opened.go`, `branch.go`, `onboard.go` in part; parts of `run.go`, `ask.go`, `feed.go`, `stop.go`, `state.go`, `changes.go`, `free.go`, `flow.go`, `brief.go`; the rows of `assignments.yaml` named above; `forge/project/ROLES.md`, critic.
- Experiments, in `/tmp/claude-0/-home-user-Forge2-for-QAFactory/e2b40f61-b4e0-5183-967e-20a740cdd79b/scratchpad/t-11794YGR-1`: `w` (the spec as written), `f` (with my fixes), `cmp.py` (spec against copy), `fix.py` (H1 to H3), `w/tools/free/zz_test.go` (the probes).
- Commands, in `w/tools`: `go test . -run ZZLateReply -v` in `free` (H1 a), `-run ZZMissedNoAfterYes` (H1 b), `-run ZZModel` (H2, H4, S7, S9), `-run ZZDamagedDeny` (H3). In `f/tools`: `go test ./...`.
