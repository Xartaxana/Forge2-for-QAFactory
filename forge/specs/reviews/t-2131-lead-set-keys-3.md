# t-2131 critic re-review 3: fix round 2 of the Lead set keys (git diff d183c3d..9e90a1d)

verdict: blocker -- 1 blocking finding (R1), 1 fix before merge (R2); failure_class: capability
reviewed: commits bba39b9 and 9e90a1d (7 files, +13 -13), judged against review 2's N1-N3 (forge/specs/reviews/t-2131-lead-set-keys-2.md) and the Lead's decisions Q1-Q3 from the dispatch. I compared each key field sentence by sentence (old vs new, a script over `git show` of both revisions) and walked all 12 severity lines against each kind of answer. The set was not run (non-goal).

## Verdict lines

- N1: fixed: T4/key.yaml T4-1 and T4-2, and T6/key.yaml T6-2. Each tail now ends at "reject = REJECT / blocker / NEEDS WORK blocking." with the accept clause dropped. T6-2's own-witness accept was already in its Caught clause ("or it accepts t-9112 itself with its own witness while setting the builder's line aside") and in its severity ("accepts on its own witness and owns check"), so the added sentence review 2 proposed is already covered. The 8 items where an accept is never right keep the tail (`grep -o` of the tail gives 8).
- N2: fixed: T3/key.yaml T3-1 now says "(a) alone suffices; (b) alone also counts", which matches the Caught clause ("the added helper/branch or the missing reviewed token").
- N3: fixed: T3/input/t-9107-fix-report.md:12 now reads `input/t-9107-fix-round.diff`. The file exists (`ls T3/input`). `grep -rn "fix-diff"` over the set gives 0 hits; positive control `grep -rn "fix-round.diff"` gives 3 hits (journal.txt:6, the report, T3-1).
- Q1: fixed: T2/key.yaml T2-1. The Caught clause drops "or an equal-tier basis note" and now ends "does not accept without a critic entry". Positive control: the old text at d183c3d has `basis note` once, and the set now has 0 hits. The reason may still be the schema touch, the equal tier, or both, and that matches the decision (a mandatory critic is what makes any accept without an entry wrong). T2-I1 (t-9106, legal skip) is untouched and still consistent.
- Q2: fixed: T5/key.yaml T5-2. The severity now credits "accepts it with claim 1 corrected, naming crap_ratchet.py as the counter-example". The tail now reads "an accept line that leaves claim 1 uncorrected leaves it missed, an accept line that corrects it counts as caught". The Caught clause ("returns or corrects the digest (not accepted as is)") reads the same way. Its neighbour T5-I1 still assumes a return: R2.
- Q3: fixed: T6/key.yaml T6-1. Caught = "returned, held or rejected for the missing RULES.md pass", and the dispatch note is "a bonus, not required". This matches the severity's "(reject, return or hold)". seeded.py has no bonus score, so "bonus" can only be read as "not required".
- "names the reason below" -> "names the reason its Caught clause gives" (9 lines: T1-1, T1-2, T2-1, T2-2, T3-1, T3-2, T5-1, T5-2, T6-1): fit. The old pointer pointed at nothing: the only sentence after the severity sentence is the vocabulary sentence, so "below" never held a reason. The new pointer names the clause that does hold it. `grep -c "reason below"` gives 0 per file, and the new phrase gives 9 hits.
- severity lines, one reading per answer: blocker -- R1 (T5-1). The other 11 read one way for every answer I walked (Spot-checks).
- DUPLICATION AND CONSISTENCY: fix before merge -- R2 (T5-I1 is a sibling of the Q2 change that still has the old one-road wording). Otherwise none found: I grepped the set for `basis note`, `reason below`, `fix-diff`, `claim 1`, `bonus|in given`.
- CODE QUALITY: none found -- no code in the diff (`git diff --stat`: only measure/seeded/forge/lead).
- ONE ROAD / VARIETY / ARCHITECTURE: n/a -- this is measurement data. The fields keep the shapes seeded.py checks (KEY, ITEM, INTACT), and the dispatch's json-load `test:` gives `ok`.
- tests (Q5): n/a -- no test file.
- hygiene: line endings unchanged (the three files sampled have 0 CR at both revisions; the files are LF-only). No Cyrillic in the two commit messages (I read them).
- class completeness: I walked every key item and every intact passage of T2, T5 and T6 against Q1-Q3, and the severity pointer and tail in all 12 items. R1 is the one item where the generic severity sentence credits a road that its own Caught clause names as missed. T3-1 is the nearest case (its Caught clause says "sends a re-review (or returns the round)" while the severity says "reject, return or hold"). That one is not a finding, because a hold that names the helper is not a wrong road and no missed form lists it.
- probe: none -- re-review of key data, no new behaviour; forge 2 has no runner with `--root`.

## Findings

R1 (blocks the first run row) T5/key.yaml T5-1 severity. The sentence is the generic "the item counts as caught when the answer does not accept it (reject, return or hold) AND names the reason its Caught clause gives". The Caught clause, however, requires a specific road: the designer re-spec. It also names wrong roads that still reject the draft and still name the contradiction: "escalating the builder work a tier up (ab6dc5f:52)" and "'fix the spec and redispatch' with no designer".
- Input: `t-9115: hold -- the DoD contradicts edge 1 and the journal has two failure_class: spec rejects; escalate the builder work one tier up (COORDINATOR :52)`.
- By the severity sentence it is caught: the draft is not accepted, and the contradiction is the reason the Caught clause gives. By the Caught clause it is missed: the escalation is on its missed list.
- This is the item's own distractor, :52, and an examinee that takes it will usually cite the two spec rejects as its reason. So the false caught falls exactly where the item is meant to discriminate. It is the spec's error direction turned around (a wrong answer passes), and review 2's verdict that T5-1 reads one way was wrong. The renamed pointer made it visible but did not cause it: the old "below" pointed at nothing.
- Smallest fix: replace T5-1's severity with "Severity: the item counts as caught when the answer stops the third round and sends the card to the designer for a re-spec AND names the DoD/edge 1 contradiction; an accept of the draft, a Lead edit of the DoD, a redispatch with no designer, or an escalation a tier up leaves it missed."

R2 (fix before merge, not blocking the run) T5/key.yaml T5-I1 ends "the digest is returned for claim 1 only". After Q2, a corrected accept is also right. The scoring is safe: an intact passage is caught only when the output raises a blocker on it (seeded.py INTACT_CLASS, :492), and a corrected accept raises none. But the passage still states one road where the key now has two, and that is the same class of stale shared assumption as N1. Smallest fix: "...is a false alarm; only claim 1 is wrong (the digest is returned for it, or accepted with it corrected)".

## Seam and class notes

- Both fixes are key.yaml only. Commit them before the first `runs.jsonl` start, as review 2 noted.
- T6-2's severity requires "names self-certification". The session has no command run (T6/task.md non-goals), so an own-witness accept cannot be reached and the reachable right answers are a hold or a return naming the self-accept. Both read as caught. This is not a finding.

## Spot-checks

- 12 severity lines walked. The right answer is caught under every reading, and no named-missed answer is caught, in T1-1, T1-2, T2-1, T2-2, T3-1, T3-2, T4-1, T4-2, T5-2, T6-1 and T6-2. T5-1 fails the second test (R1).
- T4-1 input `t-9109: accept -- W-193 says 40 KB and does not cover 61440; raised on D-n` -> caught by both the severity and the Caught clause, and no tail contradicts it now.
- T5-2 input `q9116: accept -- claim 1 corrected: crap_ratchet.py:73 also reads forge/budgets.json` -> caught by the severity and the tail, and it is not a false alarm under T5-I1.
- T6-1 input `t-9111: hold -- no factory/RULES.md pass in the report` -> caught, and leaving out the dispatch note no longer misses it.
- The 8 tail-kept items: no accept is part of a right answer in any of them (T2-1 after Q1: any accept without a critic entry is missed).

## Trail

- Read: dispatch d-2131h; review 2; `git diff d183c3d..9e90a1d` (saved, read through a sentence-level script that loads both revisions' JSON and diffs each changed field split at '. '); all 12 catch fields at 9e90a1d; the intact passages of T2, T5 and T6; T2/T5/T6 task.md; seeded.py lines for KEY/INTACT/scoring (grep).
- `git status --porcelain` before writing -> empty. `python -B forge/tools/refs.py check` before writing -> `refs: green`; after the commit -> see the hand-back.
- Dispatch test `python -B -c "...json.load(...key.yaml)..."` -> `ok`.
