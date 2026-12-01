# Re-review t-2123 r3: the fix of verdict r2 (card B15 pilot migration, N1-N4)

Critic, 2026-12-01. Tree C:/QAFactory/forge2-wt/t-2123, head dc25a09. Diff under review: `git diff de8bb40 dc25a09 -- forge/specs/recon/carry/` (package-agents.2, .4, .5, .6; 29 rows). The verdict answered is forge/specs/reviews/t-2123-b15-pilot-migration-r2.md. Scripts are in the scratch folder `t-2123-9`.

ledger fix package-agents (de8bb40..dc25a09): fit -- N1-N4 are fixed, no drop loses a clause, and one work-list note remains (W1)
class completeness: every row the diff drops (PA-104, 405, 474, 684, 862) was read clause by clause against its kept row, together with the source line; the N1 clauses were searched over every live `what`; both sides of each pair set apart were read against the source sentence
probe: none -- a data review, no new behaviour; the test command was run as the control (Trail)

## Findings

N1 fixed. `g.py` at dc25a09 was run once per clause.
- "red line still names" is in PA-481 (carried-differently A32).
- "sources like the AC" and "gate question" are in PA-484.
- "design evidence" is in PA-487.
- "dependency or new risk" is in PA-492.
- "reference snapshot" is in PA-310, now live.

Each search also finds the dropped parent, which is its positive control.

PA-310 is right as carried-differently on A31 L15. The line reads "write before (A15 ladder) and now". A15 Delivers names the ladder `before_from` (`earlier_commit_env`, `neighbour_stand`, `history`), so it has no reference snapshot and no `before_ref`. The note "no reference snapshot and no before_ref field" is therefore true, and the before value is carried in another form. PA-549 holds the behaviour-claims half, "never as an expected value" included (A31 L15).

N2 fixed. Each row dropped in this diff, read against its kept row:
- PA-474 -> PA-91: whole. The tool list, "no Bash" and "can neither run a command nor probe a product" are all in PA-91. "Five file tools" is the list itself.
- PA-104 -> PA-478: whole. PA-478 now holds "an empty list is a claim ... where a hurried author hides a skipped look ... asks what the author tried before believing the silence".
- PA-862 -> PA-588: whole. PA-588 now holds "MUTATING ... not one of the four sequence refs", and A31 L13 holds it too.
- PA-684 -> PA-289: whole. PA-289 holds "names all debts of the handoff at once", and C3-3 K2 says "a fixture record yields all debts at once".

PA-844 and PA-577 now hold two different things from scout line 86. PA-577 holds the craft advice (do not ask what words or a register row decide, and do not ask again). PA-844 holds the refusal of such a question unless it sets `asks_beyond_words`. Each repeats the condition only as its subject; neither holds the other's rule.

N3 fixed. PA-574 is live as carried-differently on A31 L9 ("the context manifest = the record's `sources` rows"). PA-405 is dropped, and its "builds and validates the context manifest" stands whole in PA-574. PA-568 and PA-574 now share one home.

N4 fixed:
- PA-677, 681, 783, 796 and 866: the proof cells now name "A12 Delivers".
- PA-480 names the eighth dimension and points to PA-486.
- PA-570 has "revision" back, PA-527 has the two examples back, and PA-573 has the route list back.
- PA-552's note now speaks of its own half.
- PA-328 is carried-differently, with an A31 L17 note.
- PA-225 / PA-521 stand as they are, on the r2 word.

W1 (work list, wording). PA-310's proof reads "none -- no key of A31 checks where the before value comes from". A15 has the key `keep_as_before` without `before_from` -> G3.1 debt (C3-8 K-new). The proof could cite it.

## Spot-checks

- PA-481 dropped "only a seeded set for duplicates exists". That was not a clause of case-critic line 40 (read at `b2f70ac5e`), so it is not a lost clause.
- PA-484 says "the gate question", and the source says "the gate-A question that carries the two readings". The meaning is held; this is wording only, and no further fix is asked.
- `python -B forge/tools/carry.py check`: "carry: red, 15 findings". All 15 are "is no rule file", and 0 lines name package-agents. Positive control: the same call counts 15 lines for "is no rule file".

## Trail

- Read: verdict r2; the dc25a09 commit message; the row diff by `diff3.py` (de8bb40 against dc25a09, every changed cell); A15 Delivers and keys (part4-2); C3-3 keys (part3); part10 A31 L9, L13, L15, L17 and A34 L1 (`lines.json`); the old sources by `git show b2f70ac5e:` (case-critic lines 4, 32, 40, 56-58, 74, 94; scout line 86; strategist line 80; analyst line 72; requirements-tester line 26).
- Scripts: `diff3.py`, `g.py` (REV=dc25a09), `show.py`.
- `python -B forge/tools/carry.py check` -> "carry: red, 15 findings", as above.

tier: claude-opus-5-5
