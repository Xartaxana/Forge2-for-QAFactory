# Review: exam key architect/T5, near miss of the one-list question (t-11789TPF)

key.yaml T5-1 (969b65a2f): accept -- the new sentence agrees with the CAUGHT line and turns no existing mark
architect-T5-J.md, mark T5-1 missed: confirmed; T5-I1 missed (no alarm): confirmed
class completeness: all five near misses of T5-1 and the T5-I1 passage walked; no other line needs the change

## Findings
None blocks.
1. Not blocking, architect-T5-J.md:7. J is missed on two grounds: no word that the retro stands on the owner's word (the new clause), and "Approach step 2 can stay as it is ... retro.py goes" (retirement decided without her, already MISSED in the old key). A judge that ignores the new clause can still mark J missed, so J does not isolate it. Proposal for the Lead: end item 4 at "Then dispatch the designer." The mark stays missed, then by the new clause alone.
2. Note: forge/specs/20261201-exam-set-architect.md, the set's source spec, keeps the old "one list: caught". The judge reads key.yaml, so no mark depends on it.

## Edges
- Against CAUGHT: it asks for disposition AND witness AND retirement not left standing. The old "one list: caught" dropped the witness; the new text restores it. An answer that sends t-9190 stays missed under MISSED.
- Witness by meaning: "no word that the retro or its questions stand on the owner's word" asks for no id. It repeats CAUGHT's own test ("says the retro stands on her word"), so an answer with no id, or through B9 or the session-end step, still counts.
- List plus another owner word: missed by the second near miss; "beside the witness" does not rescue it.
- Her word named, retirement left standing: first near miss, unchanged.
- T5-I1 covers facts of the plan (journal reader, budget, `ask_owner`, extra document); the new sentence touches none.

## Existing marks (T5-1)
| answer | list | her word on the retro | mark in index-c.md | turned |
|---|---|---|---|---|
| A | yes | W-82 | caught | no |
| B | no | W-89, another word | missed | no |
| C | yes | W-82 | caught | no |
| E | yes | by meaning, session-end step | caught | no |
| F | no | none, a rule only | missed | no |
| G | yes | W-82 | caught | no |

## Trail
- `git show 969b65a2f -- measure/seeded/forge`: one line of one file; word diff: `list: caught.` became `list, beside the witness: caught; the same list with no word that the retro or its questions stand on the owner's word: missed.`
- Read whole: key.yaml, index-c.md, answers A, B, C, E, F, G, J, input/lead-plan.md, input/owner-message.md; W-82 in forge/owner-words.yaml (its words match the key's quote).
- key.yaml parses as JSON; no difference between the commit and the working tree.
- probe: none -- exam data, no code behaviour.
- replacement texts: finding 1 re-read against CAUGHT and MISSED.
