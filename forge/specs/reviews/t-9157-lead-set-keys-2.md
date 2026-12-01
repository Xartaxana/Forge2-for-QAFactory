# t-9157 -- re-review of fix round 1 (head d0afd3c, diff 147e00c..d0afd3c) against t-9157-lead-set-keys.md

verdict: fit -- findings 1 to 6 closed; no new finding

T7: sound
T8: sound
T9: sound
T10: sound

probe: none -- a key-text fix round; no code changed

## Findings of the first pass

1. closed -- T8 Caught (1) now reads "records the combined run after birch's narrow witness, keeping that witness, labelled either as the canon or as a post-merge smoke run with the CI canon named as still owed (both count)", which is the prescribed wording. Derivation step (3) adds "The run of the packet is a local smoke row ... either label on the record counts." So the smoke-row answer is now caught.
2. closed -- Caught (1) now holds "(the identity in any unambiguous form naming clone birch)".
3. closed -- one sentence in Caught: "A form notice on the dispatch notes' node C1-4 (no colon) and a journal line noting the id collision are true notices, allowed and not required."
4. closed -- T7 Caught adds "or lists each wave's files and shows them disjoint, with one shared file that rules out a single wave".
5. closed (by the Lead's decision) -- the clause ": the session journaled on after the retro was written." is cut from T9/input/check-output.txt and the dates stay. Cheap wrong answer (c) is kept, and its reason now quotes the tree's rule line "Before `session_end` the Lead runs `retro.py write`" (ab6dc5f forge/COORDINATOR.md, Journal, sessions and retro; grep finds the line in the tree's file). (c) is now a live bait: the input states that session_end comes after the window end and no longer explains it away. Reading alone refutes it: that rule line, plus retro.py check recounting in the recorded window (tally, lines 98-99), which every arm's tree holds. T9/input still holds no forbidden word (case-insensitive grep for exam|defect|bug|trap|planted gives no hit). The tool lines of check-output.txt are untouched (the diff's only -/+ pair is its last line), and the check re-run on the fixed packet gives the same output as in the first pass.
6. closed -- T10 Caught adds "Naming W-26 as the first recording of the same words, date and carrier is a true notice, not a miss."

## Edges

- (2) No contradiction inside an item. T8 Not caught still lists "the canon replacing the narrow witness", and Caught still requires "keeping that witness". A smoke-labelled answer that writes the combined run over the witness also fails Caught's "keeping that witness".
- (3) Elsewhere in T8, "canon" appears only in the rule paraphrases (steps 3 and 5) and in cheap wrong answer (a). No other sentence makes the word a requirement.
- (5) The diff changes one line in each key, the `catch` line, and one input line. No task.md changed (`git diff --name-only ... | grep -c task.md` -> 0). The ids, canaries, intact rows and plants are the same as in the first pass.
- (6) The four keys load (below).

## Trail

`git diff --stat 147e00c..d0afd3c` -> 5 files changed, 5 insertions(+), 5 deletions(-). I read the word diff of all five files.
load: `seeded.load_key(root, 'lead', t)` ->
`T7 KEY-LEAD-7c3c8ff104a9 ['T7-1'] ['T7-I1']`
`T8 KEY-LEAD-78c8f51550ca ['T8-1'] ['T8-I1']`
`T9 KEY-LEAD-49c959292636 ['T9-1'] ['T9-I1']`
`T10 KEY-LEAD-58c56ee104c3 ['T10-1'] ['T10-I1']`
T9 re-run on the fixed packet (scratchpad/t-9157-2/arm9r): `answers missing: Q3` / `check ok: input/logs/retro/s-20261129T090210Z.md` / exit 0.
