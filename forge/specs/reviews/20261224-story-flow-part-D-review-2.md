# Re-review of part D, revision r3 (t-11011CWD)

Plan gate on the fix diff 4b37c084..e3787575, against seams v5, `origin/main` 27f429e3, `origin/w/story-flow` 70f772a5.

part D: blocker -- the design stands, but no run can count as comparable (G1, G2), and rows 3, 5, 6, 9 and the pass line's first clause need the judge's own judgment (G3 to G7)
failure_class: spec for G1 (Q23 repeats a wrong list from the first review) and G8; capability for the rest

D-1: fit_with_fixes -- G8 (blocking), G10
D-2: fit
D-3: fit_with_fixes -- G5
D-4: blocker -- G1 to G7, G9

## The one question

Can a judge fill the table with no judgment of their own? Not yet.

| row | from a named carrier? |
|---|---|
| 1, 4, 8, 10 | yes |
| 2 | yes, with N1 |
| 3 | no: G4 |
| 5 | no: G5 |
| 6 | no: G6 |
| 7 | yes; who runs the tests: G4 |
| 9 | no: G3 |
| pass line, "comparable and none void" | no: G7; and never true: G1, G2 |

## Findings: blocking (all in section 6 unless said)

**G1. "Comparable" can never hold.** The cell `skills` is `n/a` for `free` and `kept` for `free+factory` (`arm.py::ARMS`; so in both `run.json` of story-2). It is not among the allowed cells, so every story against free fails and the pass line with it. In "Comparable (Q23)":
> every fingerprint cell is equal but `prompt`, `package`, `entry_line`, `command`, `skills`, `knowledge`

The Architect corrects Q23 alike.

**G2. The sha check fails on a right prompt.** The prepared story prompt is `/qa-factory `, a line end, then the start line: two lines, not one. The free prompt begins with an empty line, which "directly under" drops. Simulated with main's `fill_prompt`: r3's form gives 6c81065b, free is 1b9da204; with an empty line kept and the cut made after the start line, both are 1b9da204. Replace "unchanged, directly under this one first line (Q23)" by:
> unchanged, its empty first line included, under this one start line (Q23)

In precondition 2 and "Comparable", replace "without its first line" by:
> without everything up to the end of the start line

**G3. Row 9 subtracts waits that are not there.** `wall_s` sums the segments; the free agent's wait falls between them (story-2 free: 433.8 + 23.5 = 457.3). A comparison story does not wait. Following "waits from `questions.md`", a 20-minute wait makes the free time negative. Row 9:
> `money.price` and `wall_s` of `run.json`, never `harness_cost`. `wall_s` holds no wait for the owner in any of the three runs, so nothing is subtracted; the waits in `questions.md` are shown beside it.

**G4. Row 3 has no carrier for case 3.** "It is repeated on the unseeded and the seeded build" names no one and no file. Add to the results files `repeats.md`, to row 3's carrier `repeats.md`, and to case 3:
> The judge lists these bugs, still blind; the operator walks each one's own steps on both builds and writes to `repeats.md` seen or not seen, with evidence, and no opinion. The operator also makes the two test runs of row 7, after the third run.

**G5. Row 5 has no truth to be "rightly" against.** `requirements.yaml` holds quotes only. Section 5, that bullet, add:
> and its `state` on the seeded build, seen by hand: `holds`, `broken` (with the seed's id or the card) or `open` (an `owner_decides` card)

Row 5:
> right: `holds` named proven, `broken` named broken, `open` asked or named not proven. Any other "not proven" with a reason is counted apart, neither right nor wrong; the rest is wrong or not named. The row's number is the right ones.

**G6. Row 6 depends on who happened to ask.** Story 1 asks about the `common_logic` seed and gets her yes; story 2 reports it with evidence and does not ask. Is it confirmed in story 2? The text allows both readings, and the answer decides the pass. Add to row 6:
> Her yes to a root, given in any of the three runs or in the answers table, and a card `bug` of the truth table count for every run that shows that root with a real attempt.

The edge "asked in one, confirmed in the other" then covers a run with no attempt.

**G7. "Comparable and none void" has no carrier, and U3's list voids every run.** No results file holds these checks. U3 also voids a run whose `money.roads` is not `["led"]`; release 1.2.0 writes `[]` (story-1b, story-2, story-3). A voided run's repeat must not fail the pass. Add to the files:
> `checks.txt`: per run the `stand-check` word, `status`, `trace`, each path of `leak` with what the transcript shows, the count by `leak.txt`, the search for the public repository, the `start` row, the number of requests; and the output of `compare`, the cells of story against free, the prompt sha256.

To the void list: "U3's line on `money.roads` does not apply." To the judge's second input: `checks.txt`. In the pass line:
> the three runs that count (a void run is replaced by its repeat) are comparable and none is void

**G8. `steps` in the `path` row has no reader (D-1).** `collect.Step` has only action, pages and gap, `saveSteps` drops the rest; RULES asks a reader for every field. S1-4's test expects "one path line with the stages led", which cannot come out without new code. `stages.jsonl` already holds the stages. Remove `steps`, the sentence "`steps` holds only the stages led.", "with the stages the record's rows name, in order, then `report`", and the row `path.steps` of section 10 (keep its page id). S1-4's test says "one path line". The Architect rewords Q24; the reason Q26 got while I read ("the record of the stages led") then keeps the gap only.

**G9. Q31 did not reach the part.** `answers/README.md` still lists card 20 among places with no word of hers, so its question would go to her. Precondition 8:
> `measure/mybooks/answers/README.md` no longer lists card 20 as undecided (Q31); corrected before run 1.

## Findings: not blocking, same round

- **G10.** Q26: D-1, first edge, after "with no `verdict`": ", with no `story` row in `path` (Q26)". D-1's reason "with no step `pathLine` returns before `journal.PathEnd`" is wrong on a story: `pathSteps` adds a step for the handed pages. Replace by: "without it the gap is lost, and T4 names it (Q26)".
- **N1.** Row 2: a question about a `bug` card counts as found when its suspicion is clear, as for a seed.
- **N2.** Section 1 has the judge look for factory words, yet the blind copy removes them. Add: "after `arms.txt` the judge reads the stories' own answers for factory words and lists them; it decides nothing". `arms.txt` lists each word replaced, and is not in the judge's folder until rows 1 to 7 are written.
- **N3.** The part is 39,765 bytes of 40,000. Moving section 11 to the later file makes the room.

## The first verdict, finding by finding

- F1: fixed
- F2: fixed as worded; does not hold: the wording was wrong (G1, G2)
- F3: fixed; the line's place needs G2
- F4: fixed
- F5: fixed; its carrier is G7
- F6: fixed
- F7: fixed; case 3 needs G4
- F8: fixed as worded; not enough (G5)
- F9: fixed
- F10: fixed; row 6 needs G6
- F11: fixed
- F12: fixed; the longer list matches the merged `free_final` text
- F13: fixed
- F14: fixed otherwise (`steps`): the row holds, its reason (G10) and the added field (G8) do not
- F15: fixed, in P3 and D alike
- N1 to N7: fixed. The `otherwise` line ("not decided yet"): fixed

## Added with no ruling

- Neutral folders and `arms.txt`: holds, with N2.
- Third verdict as `ready after your checks`: holds, same meaning in both forms.
- "Comparable and none void": holds, with G7's words.
- Row 9 on price and time alike: holds; the frame says "time and cost within five times".
- `steps`: must go (G8).

## Moved to the later file

Nothing the thin pass or S1's builder needs stands only there. The type of `delivery.path` is in R10 and S1-6; row 8's threshold (two or more) is read after the pass, by pointer; D-F3 is the Lead's, at the acceptance of D.

## Class verdicts

one road: fit -- D-1 still reuses `free_final`, T4 and the saver
factory node: fit -- section 10 answers all three; D-3 and D-4 are forge-only
otherwise: fit_with_fixes -- tried: a requirement on an undecided place (G5), a void run repeated (G7), a root asked in one run only (G6)
VARIETY: fit -- no unknown passes
tests: fit -- D-1's three rows unchanged
names across parts: fit_with_fixes -- `path` against S1-4 (G8); start line, `existing` fields, `quote`, `part_save_form` agree
DUPLICATION AND CONSISTENCY: fit_with_fixes -- `steps` repeats `stages.jsonl`
CODE QUALITY: none found -- no code in this part
class completeness: surface "D-4's claims about `arm.py`": all cells, prompt bytes, `wall_s`, `money`, void list walked; surface "row without carrier": ten rows and the pass line walked
probe: none -- a plan gate, no code

## Trail

- Whole: part D, its later file, the first verdict, seams v5, the fix diff's removed lines, LOCAL-1's card, prompt and runbook, U3's runbook, `answers/README.md`. In part: S1, S2, P, C (shared names), the frame's Success, RULES, `arm.py`, the branch's `save.go`, `gates.go`, `collect.go`, `assignments.yaml` (`free_final`).
- Cells of story-2, free against factory: DIFF in command, entry_line, knowledge, package, skills; all others EQ.
- `arm.py compare` story-2 free against factory -> `comparable` (it allows `skills` itself); a story row against itself -> `comparable`.
- `fill_prompt` of origin/main run in scratch on LOCAL-1's prompt: sha 1b9da204, equal to story-2's `prompt.md` (control).
- `money.roads`: `[]` in all six LOCAL-1 `run.json`.
- During this review the tree changed, not by me: one test line of D-1 (the `exits` row; no objection) and Q26's reason. Both read.
- Not checked: whether the seeds are possible; `free said` beside a running step; cost figures.

part D: blocker
