# Review: slimming pass draft SL-1..SL-33 as a plan (critic t-9863JGZ, 09.12.2026)

Draft `forge/specs/20261209-slimming-pass-draft.md` (base c9be083). Read at d950a8b, then rechecked at 02c78b3c92ce: commit 6cab096 touched only C4-14/C4-15 in part3b, and the XR draft is now r1 with 22 passages. XR is **moving**. Everything below was measured at 02c78b3.

## Verdict lines

- draft: blocker -- 4 blocking findings (F1-F4); failure_class: recon (holders and a gate reader missed, not a wrong dispatch)
- cut 1 (C4-1 changed case at delivery): fit_with_fixes -- the G6.P binding stays (the hash check, `not_sent`, nothing unjudged goes out); fix F8a
- cut 2 (report not relaunched after an unpermitted write): fit_with_fixes -- D1 and the frame 2c invariant hold, because no new document is shown; D-49HOU is amended at the same tier (D-52HOU); fix F6
- cut 3 (resume with an unmeasured build): fit -- nothing is reused, which is the safe side; A9's door `person_confirmed` stays reachable through the session's own `ask.py ask`
- cut 4 (SHAPE ADVICE): blocker -- F3: it breaks factory/RULES.md "Text shown to a person" (code runs the presence check); also F5
- cut 5 (non-UTF-8 and the 65,536 split): fit_with_fixes -- the outward secret gate keeps "unreadable = unknown, refused outward" if its carriers are re-aimed (F2); premise fix F7
- cut 6 (500-row cap): fit -- it guards no gate; part3:34 is its only holder in the parts
- cut 7 (`ask` unknown with no question): fit -- the verdict is never `met`, it is printed by name, and it takes the comparison-mode road C4-1 `open` already has
- cut 8 (`bind`): blocker -- F4: X3 "each run referenced" holds the stage, and the named doors cannot clear it
- seam cut 1: fit_with_fixes -- F8a
- seam cut 2: blocker -- F2 (frame 2a and C3-5 holders missing)
- seam cut 3: fit -- A9 stays; its opening "ask the person" reads under the narrowed road
- seam cut 4: blocker -- F3 (RULES); F9 (frame F13, section 3 G6.C)
- seam cut 5: blocker -- F2 (C3-6, frame section 1 and 2e, the C4-5 test line, C4-11)
- seam cut 6 (no row): fit -- no other holder (grep below)
- seam cut 7: fit_with_fixes -- F8b
- seam cut 8: blocker -- F4 (the C4-4 rewrite must carry the X3 sentence)
- overlap/order vs XR, GJR, RW2: fit_with_fixes -- F10 (SL-22 x XR11)
- Old-once: fit -- 33/33 once at 02c78b3; XR 22/22, GJR 36/36, RW2 61/61
- one road: fit -- no language, project or case branch is added; every cut removes a branch
- factory node: blocker -- F1
- VARIETY: fit -- a batch that is not UTF-8 is the factory's own record form, refused with a door the performer can use, while the content is kept as a file; an unasked `ask` unknown is printed, never silently defaulted, never handed to her
- tests: fit -- each cut's test line and key are rewritten in the same passage (SL-3, 8, 11, 14-15, 18, 20, 22, 25-26, 28, 30, 33); C4-4 K7 rides the seam
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F2 (C3-6 reads bytes "as C3-1 reads them" and would become a second form); F7
- CODE QUALITY: n/a -- plan gate
- probe: none -- plan gate, no new behaviour code

class completeness: for each cut I grepped its terms over the frame and parts 2-10 (trail t4-t6) and walked the neighbours inside part3/part3b. Missing holders for cuts 2, 4, 5 and 8 are in F2-F4 and F9. Cut 6 and cut 3 have none missing.

## Findings

**F1 (blocks; draft head).** The draft has no `project differs:` or `free agent:` line. factory/RULES.md (Universality across projects) asks both of every spec edit; Grep counts 0 in this draft, against 2/2/4 in XR/GJR/RW2. SL-19 answers for C3-1 only. Fix: add the two node lines to the head.

**F2 (blocks; section 5, cuts 2 and 5).** Holders that keep the cut road and that section 5 does not name:
- cut 2: frame 2a `refused` row (frame line with "at the G6.P delivery launch's return the report is revised after her answer and given to her, naming it; C4-1, D-49HOU"); C3-5 "After G6.P, when an X5 debt ... the performer revises the report with her answers, facts are rewritten, the critic re-reads, D1, then one `notice` gives her the report". Section 5 names only C3-5's facts item. After the apply, these two would order a report relaunch and critic round that C4-1 no longer runs.
- cut 5: C3-6 "bytes read as C3-1 reads them (S11: `surrogateescape` ...)". It also has its own `.bin` for entries, keys and verbatim source words (Delivers, K7, K9, K12, edges, test: "ruling Л, S11"). Once C3-1 refuses, "as C3-1 reads them" contradicts C3-6's "never refused, kept as `.bin`". Part 6's mention (named in section 5) hangs on C3-6. Also missing: frame section 1 "Tool names and data syntax (D-40)" ("S11's `surrogateescape` reads ... U+F700 plus the byte"); frame 2e OUTWARD ("Content the code could not read (a `.bin` of 2a) ... refused at the outward exit"). Frame 2e is the secret gate's own carrier and would point at a 2a sentence that is gone. Also the C4-5 test line ("a `.bin` write inside the roots allowed, the same file outward refused"; "a `.bin` outward") and C4-11 ("a project row kept as a `.bin` (S11) is not compiled").
Fix: name each holder in section 5, together with what it reads after the cut. Whether C3-6 keeps its own `.bin` is the Architect's call. I propose no cut.

**F3 (blocks; cut 4, SL-12, section 5).** factory/RULES.md, Text shown to a person, ends: "code checks outgoing text for form-field names, plugin paths, dispatch ids and internal row ids in its body (a presence check). (tool: none yet)". Section 5 says "RULES 'Text shown to a person' stays a rule of the page", but RULES says code checks. SL-12 New says "`ask.py` runs no check of wording". After the apply, the factory's craft rule and C4-3 contradict each other. The property this cut breaks is that RULES clause. Fix (the Architect's call): section 5 names the RULES clause and its new wording, or cut 4 keeps a check.

**F4 (blocks; cut 8, SL-29, SL-32, SL-33, C4-4 seam).** C4-4 says: "An unbound artifact is an unreferenced run for X3 (C3-4 `runs_unreferenced`): a stage never exits over it". X3 is "each run referenced", and C3-4 compares run output files under `<story>/runs/` with the path fields of live rows. Trace on a stage path:
1. `run_tests.py run` hits a busy record, so `runs/R7/output.txt` is kept and no row is written.
2. The new door is followed: "run again" makes R8 with its row; `record --output` copies into a new `runs/<id>/`.
3. At exit R7 is still unreferenced, so X3 raises a debt, the stage is refused and relaunched, and that repeats up to `no_move`.

Neither named door references R7. The agent-path closing `findings` row (SL-33) does not run on stage paths. Old `bind` was the move that cleared it. Fix: the C4-4 seam row says what replaces that X3 sentence. Options: the busy-kept output lives outside `runs/` until recorded, or the printed door names the row that references it. The choice is the Architect's. Side note, not a finding: `record --output` lands `proof: agent_word`, never G4.2 tool evidence, so only "run again" clears a G4.2 debt.

**F5 (fix in apply; SL-12).** "judged where a critic reads the message" names no carrier. No card gives a critic a read of `ask.py` messages: C4-2 Delivers to test has 0 hits for `question|ask.py|message`, while the control (C4-3 Delivers to One message) has 2. The sentence claims a judge that does not exist. Fix: name the reader, or say that the asker follows the page.

**F6 (fix in apply; SL-4, SL-7).** The `notice` "whose text code fills from those rows and her answers" is person-facing text written by Go code. With cut 4, nothing checks its body. Fix: SL-4 says each row is named by its item and destination in plain words, never by internal row id (RULES Text shown to a person; D3 cites document and form ids only).

**F7 (fix in apply; section 2 cut 5 "why").** "the factory code is Go (D-40), where this Python-shaped machinery has no base" is contradicted by frame section 1 (D-40), which already ports S11 to Go. The other reason given (the performer can save the bytes itself) carries the cut alone. Fix: drop the premise.

**F8 (fix in apply; section 5).** (a) Cut 1: "TC-1a2's delivery passages" names a draft. The applied holder is C4-8 (Delivers "its door reached by code: the case author relaunched ... R16"; K3), so name C4-8. C3-7 names no author relaunch; it only says refused before upload, which stays true. (b) Cut 7: "C3-3's line that the launcher relaunches for an `ask` unknown" does not exist. C3-3 says only "the launcher's move is C4-1 `open`'s" (`unknown.{0,80}relaunch` matches 0 times in C3-3, 1 time in the control C4-1 `open`). The C4-1 citation "F-GK1 (a)" stays and still cites a ruling that included the relaunch.

**F9 (fix in apply; seam cut 4).** Frame F13 "(a) ... wording by G6.C with code advice ... C3-5, C4-2, C4-3" and the frame section 3 G6.C row "(F13; advice: factory ids)" name the code advice that cut 4 removes from C4-3. Name both in section 5, kept or rebased.

**F10 (order; SL-22 x XR11).** SL-22's Old "battery (empty, 500/501 rows, deep nesting," lies inside XR11's Old. Applying SL first leaves XR11 with count 0. Applying XR first leaves no failures, and SL-22 still matches once because XR11's New keeps the battery. Fix: apply XR11 before SL-22, or rebase XR11 without "500/501 rows" (XR's fix round is running).

## Seam and class notes, overlap table

All other shared lines are disjoint byte spans. Every other order passes (trail t3).

| SL | other | file, line | relation | apply |
|---|---|---|---|---|
| SL-22 | XR11 | part3 C3-1 test | byte overlap (inside) | XR11 first, or rebase |
| SL-18, SL-28 | XR9, GJR-8 | part3 C3-1 keys | same line | any |
| SL-20, SL-30 | XR11, GJR-9 | part3 C3-1 test | same line | any |
| SL-31 | GJR-23, GJR-24, RW2-10, RW2-11 | part3b C4-1 Delivers | same line | any |
| SL-23 | RW2-12, RW2-13 | C4-1 `open` | same line | any |
| SL-24 | RW2-14 | C4-1 Relaunch block | same line | any |
| SL-25 | RW2-15 | C4-1 keys K3 | same line | any |
| SL-2, 7, 10, 33 | XR20, GJR-25, RW2-16, RW2-17 | C4-1 keys | same line | any |
| SL-3, 8, 11, 26 | GJR-26, RW2-18..20 | C4-1 test | same line | any |
| seam cut 4 (C4-6) | XR22 | part3b C4-6 Delivers | same line, disjoint | the Lead's edit keeps XR22's Old |

Meaning: XR20, RW2-16 and RW2-17 stay consistent with cuts 1 and 2.

## Spot-checks

- Byte claims reproduce: Olds 9,606 B, News 4,003 B; card bodies 43,731 / 41,677 / 21,964 / 21,407 (off by one, the heading newline).
- Positive control: `"\`not_sent\`"` counts 11 in part3b, so the script does see count != 1.
- Ruling Л is the Architect's "Решила сама" item 10 (spec-walk-light-plan). It is not her word; W-374 answered only the plan's three questions. Cut 5 therefore sits at the Architect's tier.
- D-49HOU and D-52HOU are both `decision`, scope factory, by architect (read whole).
- Readers: plan.json and refs.json name the parts by path, and they stay unchanged because no heading or file name changes. Removed C3-1 K12: grep `C3-1 K1[2-3a]*` shows no reader of K12. Base 02c78b3 is origin/main: no (d19be45).

## Trail

- t1 Read: the draft whole; the cards and frame sections cited in F1-F10; RULES; BOOT; the owner-words records cited.
- t2 `oldonce.py` (scratchpad t-9863JGZ-1) at HEAD 02c78b3c92ce: `SL: passages=33 not-once=0` / `XR: passages=22 not-once=0` / `GJR: passages=36 not-once=0` / `RW2: passages=61 not-once=0` / `BYTE-OVERLAP SL-22 XR11 ...part3.md line 35` / intra-SL overlaps: none.
- t3 `order.py`: `SL -> XR -> GJR -> RW2 : failures ['XR11(count 0)']` / `XR -> GJR -> RW2 -> SL : failures none` / `SL -> XR : failures ['XR11(count 0)']` / `XR -> SL`, `SL<->GJR`, `SL<->RW2`: none.
- t4 term map (frame and parts): `record_batch_max` part3 only; `bind` C3-1, C4-1, C4-4 only; `shape_breaks` part3b only; `surrogateescape|65536|.bin` frame, part3, part3b, 5, 6, 7 (part 9's 65536 is a command-line cut, another class).
- t5 cut 2: "report is revised|told after the launch" hits frame 2a, C3-5, C3-7, C4-1, C4-3.
- t7 `python -B forge/tools/refs.py check` before writing: `refs: green`.
