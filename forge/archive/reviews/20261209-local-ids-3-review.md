# Review: local ids 3 draft (LI3-1..29), t-9905JGZ, critic, 09.12.2026

Reviewed: forge/specs/20261209-local-ids-3-draft.md against part3b (forge/specs/20261125-forge2-light-factory-spec-part3b.md). Both files are byte-unchanged between c17b6e4d7d2e and HEAD 813477a032be (`git diff --stat c17b6e4 HEAD -- forge/specs/` lists neither), and the working tree equals HEAD for both (`git diff --quiet HEAD`).

draft LI3-1..29: blocker -- two blocking findings, both fixable at apply with the exact text given here. (1) LI3-15's New blurs N3 into a sentence that can be read against its own row (F1). (2) The class is not closed: C4-10's test cell `N9` is t-2119 review 3 N9, not frame N9, and the draft keeps it under a wrong reason (F2). The other 28 passages keep their meaning. failure_class: capability.

## Verdict per passage (meaning kept / changed; source row read)
- LI3-1: fit -- kept (tc1-seams R11: the `cases` row's `sha256`, written by `record.py` at add and revise); see N2
- LI3-2: fit -- kept (R15: a finding to the case author, revise through `record.py`; no refusal of the context, no new gate row). The delivery half of R15 is outside this G4.C sentence.
- LI3-3: fit -- kept (S3: `doc_sha256` on the round row, one per document read)
- LI3-4: fit -- kept (R11)
- LI3-5: fit -- kept (R11; the writer is named in LI3-4 of the same card)
- LI3-6: fit -- kept (S3, sources cell, no `;` added)
- LI3-7: fit -- kept (S3: "No `form:` line is imposed on a document")
- LI3-8: fit -- kept (S1: "the only source that counts is `answer:<qid>`"; the exceptions follow in the same passage)
- LI3-9: fit -- kept (S1 (a) G6.P never waived; "Any stop id is accepted ... stays verbatim" = "stored as said")
- LI3-10: fit -- kept (S10: `stand` `secret names` person-only); see N1
- LI3-11: fit -- kept (table R: R2 `auth-header`, R4 `url-userinfo-password`)
- LI3-12: fit -- kept (R4)
- LI3-13: fit -- kept (R1 `key-named-value`, with its residual of under 8 characters)
- LI3-14: fit -- kept (S2: a place inside the granted roots is followed, one outside them is person-only)
- LI3-15: blocker -- changed (F1)
- LI3-16: fit -- kept in this door's sense (the value named by its variable); drops S10's person-only half; see N1
- LI3-17: fit -- kept (S12: roots from the measuring card, not from findings; the C0-4 half is already in the sentence)
- LI3-18: fit -- kept (table R: R1-R4, R6, R8-R10 new, R5 widened; R7 rightly absent. Each id checked against the row's target cell, lines `| R1 |`..`| R10 |`)
- LI3-19: fit -- kept (R5's header; read after apply together with LI3-18)
- LI3-20: fit -- kept (R18 `limits.unescape_rounds` 8, `percent_rounds` 3, the old collector's)
- LI3-21: fit -- kept (R5)
- LI3-22: fit -- kept (R1-R3, R5, R6, R8-R10 -> eight names, R4 -> `url-userinfo-password`; checked id by id)
- LI3-23: fit -- kept (t-2119 review 2 N8: review 1 "holds three probe strings that the new rows match")
- LI3-24: fit -- kept (R5)
- LI3-25: fit -- kept (t-2119 review 4 N17: no deps line, node-table row or amended-by row named C4-11)
- LI3-26: fit -- kept (S1)
- LI3-27: fit -- kept (S1: a person-answer key, so it is not an onboarding topic)
- LI3-28: fit -- kept (S1: a found entry waives nothing; S10: `account` person-only)
- LI3-29: fit -- kept (S10)

## Findings
F1 (blocks the apply of LI3-15 as written; fix at apply). Draft LI3-15 New. After apply the C4-4 test row reads «content refusal -> gap row, exit 5 | a door that opens (a content refusal comes back unchanged at every retry);». Input: a builder reads the sources cell to learn why the row exists. Output: the cell asks for "a door that opens" and says, inside the brackets, that a content refusal "comes back at every retry". That can be read as a retry road for content refusals, which is the opposite of the row (gap row, exit 5). The source, review t-9621 (p2ab) N3, says: `bind` re-adds the batch unchanged, so a content refusal "comes back at every `bind`". Each time it exits 3 with "a door that never opens", and the fix is the gap road. "retry" is not the source's word. Fix, Old as drafted: New «exit 5 | a content refusal comes back unchanged at every `bind`, so exit 3 would be a door that never opens;» (no inner `;`, so the row separators are kept). Surface: a source rendered as a sources cell. Neighbours walked: the other sources-cell News (LI3-6, and F2 below) hold no inner `;` and no inverted clause.

F2 (blocking: class completeness against the edge "no draft-local id left except those kept with a reason"). C4-10 test cell «... x {`pre-commit`, `pre-push`} | R, AD, t-1984, N9.». The draft's f9 keeps `N9` as frame N9. Frame N9 is "no new roots in comparison/night: C3-6, C4-3, C4-5" (part3 section 4). It does not cite C4-10 and does not fit a hook-fixture test. The cell came in at 33c484b as «K3 rows {the fixture without `secret_rows.py`, a broken table} x {`pre-commit`, `pre-push`} | R, AD, t-1984, N9». That is t-2119 review 3 N9 (forge/specs/reviews/t-2119-factory-problems-apart-3.md): (b) the hooks' calls into `secret_scan.py`, "every forge commit and push crashes into a crash refusal, not the table door"; (c) the fixture "holds no `secret_rows.py`, so the import fails". So this is a draft-local id the draft does not replace. Proposed LI3-30 (counts 1 at HEAD, disjoint from every LI3 Old): Old «| R, AD, t-1984, N9.» New «| R, AD, t-1984, a fixture without the loader or a loader error crashing the hooks instead of giving the table door.». The census missed it because f2's C4-10 list (17 R and N8, "19") never classed the N9. The draft's arithmetic there is off by one: the listed tokens sum to 18.

N1 (non-blocking). S10 is worded three ways: LI3-10 "a field hers alone", LI3-16 "holds secret names, never values" (person-only dropped), LI3-29 "set by her alone". Optional, Old as drafted: LI3-16 New «never written (the `stand` row holds secret names, set by her alone);».

N2 (non-blocking). After LI3-1 the text reads «its row's `sha256` (the `cases` row's `sha256`, written by ...», which repeats the noun. Optional: New «(the `cases` row's, written by `record.py` at add and revise; data, equality;».

N3 (non-blocking, not applied text). Section 2i says "C4-1, C4-8, C4-9 still hold their 98 tokens in this tree (LI2 pending)". LI2 was applied at d1e60e7, so this is a stale base. It does not change any passage.

## Forks
- LQ3-1, under the LI2 verdict's keep test (carrier named in the card, and the id means one thing in the repository):
  - SC7: replace. Two drafts define SC7 with different meanings. In forge/specs/20261130-factory-problems-apart-draft.md it is "test secrets are assembled at run time, never stored as literals". In forge/specs/20261208-spec-walk-stop-closed-draft.md it is a passage on part3 C3-5's facts list. A third SC7 is cited in reviews/20261208-parallel-sessions-ids-rereview.md. C4-10 names no carrier for it: `factory-problems` counts 0 in C4-10, and the tables line names only the collector draft. That is the same failure as SC3 (LI2-59). Proposed LI3-31 (counts 1): Old «assembled at run time (SC7),» New «assembled at run time (a test secret is never stored as a literal: the secret hooks scan the tests too),».
  - `AD1-AD17` / "AD item(s)": keep. The tables line names the carrier (collector draft section 5, AD1..AD17 at `- AD1 prose:`). Every other file holding AD ids (p2c draft, factory-problems draft, re2 reviews, sd1) cites the same range as the same items. The cost the draft names, C4-9 and C4-10 reading differently, is cosmetic.
  - "table R" and the bare `R` of `| R, AD`: keep, for the same reason: the same tables line names the carrier, and after LI3 every R row id is rendered by its row name.
- LQ3-2: (a) agreed, with each node resolving carriers before it counts. F2 shows that a raw shape count classes review ids as frame ids. Counts at HEAD 813477a (lines, `\b[QREN][0-9]+\b` / `\bS([1-9]|1[0-2])\b`): part3 44 / 26, part4-2 12 / 9, part8 1 / 17. At c17b6e4 they were 45 / 26, 12 / 9, 1 / 20, which equal the draft's 2i; c496229 (history sections out) changed part3 and part8. Carriers are not resolved: estimate, not verified, as to how many are draft-local.

## Seam and class notes
class completeness: I walked every `(?<![\w-])[A-Z]{1,3}[0-9]+[a-z]?` token in the eight cards of the applied copy, plus F2 and LI3-31. Left: card and key ids (C*, K*, B4, B8, B17), A-cards and their lines (A32 L23, A37 L12), frame N4-N9 (N9 in C4-3, C4-5, C4-12 is the frame "no new roots": the contexts were read), frame forks F*, F216 (part10 `**F216**`), D1/D3/D4, G*, P*, X*, plan V*, W1, and the prefixed FK*/GQ*/PL*/SC10/SC12. SC10 and SC12 also exist in the parallel-sessions-landing draft with other meanings, but C4-11's tables line names their carrier, so they pass the keep test. Words outside the brief's shape, counted and not fixed: "review 1" and "review 3" in C4-10 name t-2119 reviews with no path.
DUPLICATION AND CONSISTENCY: fit_with_fixes -- the S10 wording (N1). Olds are disjoint: applying all 29 in order to a copy gives +1357 B (equal to the Lead's dry run), with 300 lines before and after. No New holds another Old. The R-row names are spelled the same way in LI3-11, 12, 13, 18, 21, 22, 24.
CODE QUALITY: n/a -- citation text only.
one road: fit -- no mechanism, branch or exclusion added.
factory node: n/a -- a forge spec part changed, no `factory/` file or RULES line.
VARIETY: none -- no value read by code changes.
tests: n/a -- docs-only. The draft's section 6 maps every id to a passage, which I checked above, except F2.
ratchets: none raised. AR-n: none touched.

## Spot-checks
- Every Old counts 1 in part3b at HEAD, on the card the draft names. Script over the 29 Olds; card found by the nearest `### ` heading.
- f2/f9 counter-check: frame N list read in part3 section 4 (N1..N9 with cited cards). The N9 cell's origin was read in `git show 33c484b`.
- f7: of 72 `N3` review lines, 3 match `bind|gap|busy|exit 3|exit 5`, and only p2ab's is about `bind` (control: the count of 72 itself).
- `refs.py check` is green at HEAD, and green with `--root` on a scratch tree (git archive of HEAD) holding all 29 LI3 passages plus F1, LI3-30 and LI3-31. After those, C4-10 holds no N9 and no SC7.

probe: none -- a draft gate of citation text, no new behaviour.

## Trail
Read: the draft whole; the LI2 verdict whole; part3b contexts of all 29 Olds (script); the C4-10 test, tables and K3 lines; tc1-seams R11, R15; p1 seams S1, S2, S3, S10, S12; p1b S10 lines; collector draft rows R1-R21 and AD1-AD5; p2ab review N3; t-2119 review 2 N8, review 3 N9, review 4 N17; factory-problems draft SC5-SC12; part3 section 4 N list; go-followups review N9; part10 F216.
Commands (scratch t-9905JGZ-1): olds.py -> 29 items, each count 1 on its card, delta 1357, lines 300/300; ctx.py; resid.py (census per card); `python -B forge/tools/refs.py check` -> "refs: green"; `--root <scratch>/tree check` -> "refs: green"; `git log -S't-1984, N9'` -> 33c484b.
