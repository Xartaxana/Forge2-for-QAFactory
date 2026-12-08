SF-1 draft r4 (forge/specs/20261208-stops-free-words-draft.md, the Lead's fix, diff c6fa08fdf042..cdf8bb94dafc, 39,903 bytes), re-review t-9803JGZ (tier check, card round 4 of 4) against re-review t-9799JGZ: fit_with_fixes -- 0 blocking findings, 1 non-blocking (R1, a narrowed neighbour of M2 (1)); M1 fixed, M2 (2) and (3) fixed, M2 (1) fixed in its pointer but its prose drops the found road

## Findings of t-9799JGZ
- M1 (SF25 "`default` ... is always a declared variant, read so by `stand.py`'s one resolver (C4-11)"): fixed -- SF25's New now reads "`default` (the key's own address and commands) stays declared beside every written variant, by A9's VARIANT RULE (none written -> `default`, as now); `since: 1`". This is t-9799JGZ's fix text word for word. (a) The sentence now separates "written" from "declared". A9's second branch ("variants declared and none given -> refused") fires only when a variant is written. Its third branch ("none declared -> `default`") is the parenthesis "none written -> `default`, as now". So the common project keeps `default` (trace T1). (b) The C4-11 carrier is gone. 0 hits of "always" and "one resolver" in SF25. The draft's one remaining "one resolver" (SF27) keeps C4-11's own meaning, the `stand` secret values. SF27b K11 ("`default` still declared after the first variant, an earlier `default` run still counted") agrees and stays as written. The change log line N3 was reworded to match.
- M2 (1) (section 4 Producers "via the relaunched performer"): fixed in the pointer, narrowed in the prose -- the line now reads "variant writes -> `knowledge.py` (C3-6) by the performer that receives her words (C3-6 CALLERS, GK-1)". "relaunched performer" has 0 hits. The fix asked for "finds or receives". The `found:<how>` road of the `product` performer at its own launch (SF25 "found by the `product` performer as the address is (edges), set `found:<how>`") is no longer listed as a producer. See R1.
- M2 (2) (section 5 small choice): fixed -- it reads "`default` declared beside every written variant (A9 VARIANT RULE)". "with the first variant" has 0 hits.
- M2 (3) (GK-1 dependency in Seams): fixed -- Seams opens with "GK-1 lands first: SF11b, SF25 and section 0 item 4 point at C3-6 CALLERS, GK-P12's New". Each of the three names `C3-6 CALLERS` at HEAD (grep, trail). SF35 K10's "the confirming question" also rests on GK-P12 ("one confirming question about that key"). The ordering "GK-1 lands first" covers it, so the omission from the list is not a defect.

## Verdict lines
- M1: fixed.
- M2: fixed, with R1 left in (1).
- Olds once in target: fit -- 58 anchors (55 Old, 5 After), each found exactly once, with no self-overlap. I re-ran the t-9795JGZ script at HEAD, after OB-2's later commit 24c09a1.
- no overlap with the other 20261208 drafts: fit -- the only hits are the three applied drafts' News (prestart-gaps part2 SF31, part1b SF40, rewalk SF38), as in t-9799JGZ. Nothing hits the rewritten GK-1 draft or the changed agent-path-publish and onboarding-extras drafts.
- size: fit -- 39,903 bytes (wc -c), under 40,000. R1's fix adds about 17 bytes.
- dispatch test T1 (a project with no variants, a run with no `--variant`): fit -- see trace T1.
- dispatch test T2 (a project with `stage` written, a check with no variant): fit -- see trace T2.
- one road (Q12): fit -- the variant write from her words has one carrier, GK-P12 CALLERS ("writes what it found or was told with `set` and `add`"). The fix opens no road per answer (W-405JGZ). `default` is a data reading inside A9's one VARIANT RULE, with no second rule.
- factory node (`project differs:`, `free agent:`): fit -- section 3 is unchanged ("none -> `default`").
- VARIETY: fit -- an unknown or empty `variants` field gets `default` as now. A written field adds names beside `default`. Nothing on that path blocks, defaults silently, or hands the choice to the person.
- duplication and consistency (Q4): fit_with_fixes -- R1. No second reader of declared names is left: the readers are A9's VARIANT RULE (`record.py`, `run_tests.py`, `evidence.py`, `stand.py probe`), C3-1 K8 (SF24) and `exit_check.py` G4.2/G6.2 (SF21, SF23, SF37-SF39). Grepped `always|one resolver|relaunched performer|with the first variant|C4-11` and `default` in the draft. Control: 14 `default` hits.
- code quality (Q6): n/a -- no code.
- tests (Q5): fit -- the pre-variant twin that t-9799JGZ asked for stands. SF27b's New keeps "none declared -> `default`." ahead of K11, and A9 K10 ("none while `variants` is declared -> refused; none declared -> `default`") is untouched.
- class completeness: axes walked -- the siblings A9 VARIANT RULE (all three branches), K10, K11, G4.2 (SF23), G6.2 (SF37, SF38, SF40 and A9's "variant <v> not declared"), the SF21 frame field, SF24 C3-1 K8, SF36c/K16 lease unit, and C3-6 CALLERS in GK-P12 at HEAD. Neighbours: section 0 items 4 and 6, the section 1 Checks and error-direction lines, section 3, section 4 Producers and Seams, section 5.
- probe: none -- plan gate (spec text only, no new behaviour in code).

## Traces
- T1. A project with no `variants` field; `run_tests.py run` with no `--variant`. C3-6 `absent_means` gives one variant `default`. Under SF25 nothing is written, so "stays declared beside every written variant" adds nothing, and "none written -> `default`, as now" applies. A9's branch 1 is not reached because no name was given. Branch 2 needs written variants, and there are none. Branch 3, "none declared -> `default`", applies: the row is written `variant: default`. SF36c leases `<name>/default`. G6.2 does not fire "variant not declared". Result: runs as `default`, the same as today.
- T2. `stand.variants.stage` written; check CHK-1 with no `variant`.
  - Planning. The `plan` performer leaves the field out, which SF24 K8's door allows.
  - Stage 4. The `tests` group holds `<name>/default` (SF36c "none: `default`, as `absent_means`").
  - A run with no `--variant` is refused with the declared list printed, which SF25 makes `default, stage`. That is A9's branch 2 and K10 as written.
  - `--variant default` passes branch 1 because `default` stays declared, and runs on the held unit. `--variant stage` takes `<name>/stage` or is busy (SF36c, K16).
  - Counting. G4.2/G6.2 for a no-variant check count "any declared" (SF21, SF39), so a `default` or `stage` green counts by the build rule. An earlier `default` run from before `stage` was written is still declared and still counted (K11). A later `record.py add` with `variant: default` is accepted.
  - Result: A9's rule as written, with no contradiction left.

## New findings
R1. non-blocking, fix in round or at apply. Draft section 4, the Producers bullet (line 204), now reads "variant writes -> `knowledge.py` (C3-6) by the performer that receives her words (C3-6 CALLERS, GK-1)". That prose leaves out the second producer that SF25 states: the `product` performer, which finds variants at its own launch and sets `found:<how>`. GK-P12's CALLERS covers both roads ("writes what it found or was told"), but the prose names only the told road.
  - Scenario: an applier or a C3-6 builder walking section 4 for the `product` performer's writes finds no variant write. The walk then reads as if `found:<how>` variants had no producer, while SF25 says they do.
  - It does not block because section 4 is not applied text: SF25 and GK-P12 carry both roads.
  - Fix: "by the performer that finds it or receives her words (C3-6 CALLERS, GK-1)".
  - failure_class: capability.

## Seam and class notes
- GK-P12 at HEAD (GK-1 r1) still holds the label `CALLERS` and the confirming-question sentence that SF11b, SF25, SF35 K10 and section 0 item 4 rely on. The GK-1 r1 header says "GK-P5 and GK-P12 stable for SF-1's pointers". If GK-1's next round renames either, these four follow (executor: GK-1's fix round, or SF-1's applier re-greps `CALLERS` in part3 before applying).
- PN2l still depends on SF15's New tail byte for byte. Unchanged.
- Per the dispatch, a further blocker would go to the Architect. This verdict has none.

## Spot-checks
- A9 VARIANT RULE, part4-2 A9 Delivers: "a name key `stand` `variants` does not declare -> refused, the declared list printed; variants declared and none given -> refused; none declared -> `default`". K10: "`--variant clen`, or none while `variants` is declared -> refused with the declared list; none declared -> `default`".
- GK-P12 New at HEAD: "CALLERS (W-407JGZ, W-405JGZ): every performer launch ... writes what it found or was told with `set` and `add` ...; A person-only key from words she gave to another question is refused by A10 with its door, one confirming question about that key."
- `CALLERS` hits: SF-1 lines 4, 33, 88, 136, 204 and 205; GK-1 GK-P12; OB-1 F19. Part3 0 (the one `callers` hit there is the `secret_patterns` row's `load` callers, another meaning). The control is the same grep finding GK-P12.
- After cdf8bb9, HEAD moved to 24c09a1 (OB-2 and OB-1 only). `git diff --stat cdf8bb94dafc -- <SF-1 draft> <GK-1 draft>` is empty.

## Trail
- `git diff c6fa08fdf042 cdf8bb94dafc -- forge/specs/20261208-stops-free-words-draft.md` is byte-equal to the given sf1-r4.diff (`diff` printed nothing, "SAME"). Read the whole diff (4 hunks: change log N3, SF25, section 4 Producers and Seams, section 5).
- `git merge-base --is-ancestor c6fa08fdf042 cdf8bb94dafc`: ancestor. `wc -c` on the draft: 39903.
- Read part4-2 A9 (amends, Delivers, edges, keys). Read SF21, SF22, SF24, SF25, SF27, SF27b, SF35, SF36c, SF36f, SF38, SF39 and draft lines 12, 33, 35, 188 and 200-210 through grep and sed.
- GK-1 draft: GK-P12 line read whole. Read the r1 header and change log, and its diff hunks naming GK-P12.
- `python3 -B scratchpad/t-9795JGZ-1/olds.py` (read-only) printed 58 lines with count 1, then "anchors: 58 Old: 55 After: 5", then "OVERLAP SF31 ...prestart-gaps-part2...", "PARTIAL SF40 ...part1b...", "OVERLAP SF38 ...rewalk-fixes...". The same output at cdf8bb9 and at 24c09a1.
- `grep -n -i "always\|one resolver\|relaunched performer\|with the first variant\|C4-11"` over the draft gave 2 hits (SF27's C4-11 secret resolver and line 200's C4-11 `load`), both with their own meaning.
