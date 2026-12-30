# t-9234 critic: plan gate on the exam guide drafts t-9228 (part 1 at c167976, part 2 r2)

verdict: blocker -- 5 blocking findings (1 to 5); failure_class: capability
probe: none -- plan gate, no new behaviour to mutate

## Verdict lines (per key)

- K1 W-345 portability (part 2, Part C 10.2): blocker -- finding 2 (the `remove` road silently changes the tree a not-found key was measured on); 10.1 and the Part B steps are followable; the adapter build has no node id (finding 6).
- K2 W-346 not-found check every run (part 1 section 3 type 9; part 2 section 7): fit_with_fixes -- the class, the minimum, the line form, the grep and the 02.12 example are right (spot-checks); Part B step 9 does not name the line (finding 16, not blocking).
- K3 W-349 points 1-7 (part 2 Nodes, C1-C3, C10, C11, sections 7 and 9): blocker -- points 2, 3, 4, 6, 7 placed; point 1 (judge reasons) placed in J1 with a fail-open rule (finding 1); point 5 misses line G and leaves E unnamed (finding 3); F8 listed as contradicting point (1)'s words (finding 12, not blocking).
- K4 lessons 1-7 with cases (C3, C10, C11; section 7 J1, outage, same text): fit -- each lesson carries its case, letters checked against the classification.
- K5 [kept] mechanism (part 2 C4, sections 6 to 10): blocker -- every [kept] line resolves to old text (checked), but the C-list does not say which document each change targets and asks the builder to edit draft heads it does not own (finding 5); two wording gaps (finding 9, not blocking).
- K6 edges and limits (part 1 sections 1, 4; part 2 Direction of error, 10.2): fit_with_fixes -- the direction of error misses the intact polarity (in finding 1); findings 10, 17.
- K7 forks returned (part 1 section 2; part 2 F8, head): blocker -- F7 is cited four times and written nowhere (finding 4); F1-F6, F8 listed below; F2 and F8 named as possibly wrongly decided (findings 12, 13).
- K8 size (wc -c): fit -- part 1 37293, part 2 39681 bytes; part 2 has 319 bytes left, so the fix round must trim head records (finding 15).
- K9 readers (part 1 section 5): fit_with_fixes -- EXAMS.md readers answered and re-verified (0 code readers, control 2 hits); nodes J1 and L-124 touch seeded.py, arm.py and arms.yaml with no readers lines (finding 14).
- one road: fit -- F1 (a) keeps the one launcher road (a command in the arms.yaml data row); L-124's `denials_key` is a data key with an absent default, so no harness name reaches code; F1 (c) rejected as a second road.
- VARIETY: fit -- the one axis (the harness) goes through the `launch` data row; an unknown harness version gives `unmeasured: harness version unknown` (arm.py `launch`), with no block and no silent default.
- factory node: n/a -- a measure/ document and measure nodes, not a factory node (part 1 section 1).
- duplication and consistency: fit_with_fixes -- K1 duplicates the worklist row L-128 (finding 6); "three answers" stays in two carriers (finding 11).
- code quality: n/a -- no code in this plan.

class completeness: walked: the severity sentence the owner overruled at T12-2 over every key.yaml (10 critic keys hold it, K1 covers 3: finding 7); the intact polarity of J1's rule beside the item polarity (finding 1); the [kept] lines one by one against old EXAMS.md; all 15 classification lines against section 9; the four t-9233 builder keys against K1's owns (finding 8).

## Findings

1. **J1 fails open on false alarms and floods the second look (blocks; part 2 Nodes J1, section 7 "The judge's reason", Direction of error).** The rule is that a mark with no quote, or with a quote the output does not hold, is `unsure`. Seeded.py `second_look` turns `unsure` twice into `missed`, and on an intact row `missed` means no alarm (INTACT_CLASS; JUDGE_HEAD). Input: an answer raises lead/T1 T1-I1 as a blocker, and the judge quotes it with markdown stripped or an ellipsis. The quote is then not found, the mark goes `unsure`, then `missed`, and the false alarm vanishes. That is the class of cases A and L that W-349 asked to fix. Second input: an honest `missed` on a plant the answer never mentions has nothing to quote, so it goes `unsure` too. Every run then gets a second judge (about +[private] USD per run), and the `unsure twice, read by hand (L-83)` line fills with ordinary misses. Fix: require the quote for `caught` (an intact alarm included). `missed` carries the clause and `none`. State the direction of error for both polarities. The designer picks the rule for an intact `unsure`.
2. **Part C's `remove` road breaks a not-found item and hides it (blocks; part 2 section 10.2 contract item 2; part 1 F1 (a)(2); 10.2 Running step 6).** The scout/T9 T9-1 catch requires reporting "the line of AGENTS.md (hooks do not run under this harness)", measured on a tree that holds AGENTS.md. Adding AGENTS.md to every row's `remove` in the other harness's worktree removes that carrier for those participants only. Their `fingerprint.tree` still names the export sha (the drop list is in no field, L-125), so the snapshot line shows one tree, and Running step 6 says "tree ... still one", which is false. T9-1 is the only *cannot show* item of the W-346 list. Fix: keep only the harness's own switch, proven by a canary probe in Running step 2. Alternatively, require the same `remove` for every participant in one worktree, a re-measured T9 key, and L-125 merged first.
3. **Section 9 does not carry every exam error (blocks; part 2 section 9; W-349 (5)).** Line G (builder/T7 T7-1, T7-I1) is missing from the guide text: O12's key was too strict (the edge goes false once R1 lands; `exc.strerror or exc` has repo precedent; the snag line is CLAUDE.md's optional line), and O10's answer was role-correct. It appears only in K1's head line. E (architect/T3 T3-1, debatable) is not named. Fix: add a G line pointing to section 4 (key review, rule conflicts), and an E line naming it as debatable, decided by K1's review. Real misses C, J, O need no line.
4. **F7 is not written (blocks; part 2 Revision r1, head paragraph, C4, C5).** "F7 decided (a)" is cited, but neither part holds F7's question, options or recommendation. The owner cannot overturn a fork he cannot read. Fix: restate F7 under its own heading, as F8 is.
5. **The C-list does not name its target document (blocks; part 2 "Changes to part 1").** C2, C3, C10 and C11 say "Section 4" and mean the guide's section 4. C7 says "Section 4, Removed" and means head section 4. C6 says "Section 3, the not-found line form": that is head section 3, but the guide's section 3, type 9, also exists. C5, C7, C8 and C9 edit part 1's head, which G1 does not own (owns: measure/seeded/EXAMS.md). A builder cannot apply this with no question. Fix: mark each C-change `guide` or `head`, and take head changes out of G1's work (they are draft records).
6. **K1 is a second record of L-128; J1 and the adapter have none (not blocking, fix in round; part 2 Nodes).** L-128 (main checkout worklist, source owner:W-349) is K1's work: the same keys, plus "add the real unlisted defects". Grep of the worklist for a judge-reason node gave 0 lines (control: 12 "judge" hits), and for an adapter node 0 (control: "codex" finds L-63). Fix: K1 cites L-128 as its carrier. J1 and the F1 (a) adapter are proposed nodes, with the owner the Lead, who opens their ids. The next `main` waits on J1, and a wait needs a carrier.
7. **K1's class is wider than its LOSS lines (not blocking, fix in round; part 2 K1, C11).** "a non-blocking fix ... does not count" stands in 10 keys: critic/T7 to T16. K1 owns 3 of them (T7, T9, T12, through LOSS lines). C11 binds every catch. Fix: K1 (L-128) reviews all 10 keys against C11. This is the node's scope, not a verdict on the keys.
8. **Clash with t-9233 (not blocking, fix in round; part 2 K1, F8).** t-9233 owns builder/T2, T4, T5, T9 task.md and key.yaml (its draft, owns line). K1 owns builder/T4/key.yaml (LOSS T4-1, T4-3), and F8 widens K1 to "the builder/ tasks". That puts two writers on the same keys and two digest changes. t-9233 also reads its builder items against the 01.12/02.12 rows, while J1 and F8 change crediting on the same items, so a gain cannot be attributed. Fix: K1 edits those four keys after t-9233 merges, with one calibration on the final text; result.md names the three changes.
9. **[kept] wording (not blocking, fix in round; part 2 sections 6, 8).** Dropping "The regular exam, set `main`," to "on disagreement." leaves "model`).  Each run" with two spaces (measured). The section 8 phrase "to the bullet Worktrees" may or may not include that bullet. Fix: say "and the space before it", and "the whole of old section 8 below its heading".
10. **The step 7 harness check false-alarms once a base holds earlier exams (not blocking; part 2 Part B step 7).** status.py walks every folder of BASE, and each folder prints its own `harness [...]`, so "the same in all" fails on an older exam's folder. Fix: "the same in every folder of this exam".
11. **"Three answers" survives in two carriers (not blocking).** Part 1 F6 says "about 3 judge runs, [private] USD", and L-127 says "judge calibration 3 answers per item", against C1 and C2's four. Fix: the head's F6 says four; the Lead updates L-127 through worklist.py.
14. **Nodes without readers (not blocking for G1; owed before a node is dispatched).** J1 adds `reason` to the score rows: readers are status.py, run_exam.py `unmeasured_share` and the test_seeded.py row helpers, all benign by my reading. L-124 adds a LAUNCH key: the test_seeded.py launch-row refusal table reads it. Fix: each node's dispatch carries readers lines.
15. **Size (not blocking).** Fixes 1 to 5 add text to part 2, which has 319 bytes left. Trim the Revision r1/r2 logs and the trail, not guide text.
16. **K2 (not blocking).** Part B step 9's last sentence lists denials, misses and LOSS but not the not-found lines that the operator writes every run. Fix: add "the not-found lines (section 7)".
17. **Unlisted real defects (not blocking).** L-128 says to "add" them as items. The guide says only "never a false alarm" (C3) and pins `main` at 71 and 47 (step 9). Fix: K1 states whether they become items; if so, step 9 reads the counts from the set.

## Forks (listed, not decided; the decisions stay the Lead's and the owner's)

- F1 (a), F3 (a), F4, F5, F6: consistent with the code read (adapter contract against arm.py `fill`, `launch`, `model_status`, `fingerprint`; F3 against seeded.py `fields`).
- 12. F8 (a) may contradict the owner's own words. W-349 (1): "это не ошибка для критика, но и не проверить нашёл бы он закладки или нет". Under (a), a role-correct refusal that names no defect is `missed`, which counts it as an error. Alternative (c): it is `unmeasured` for that participant, which needs a mark the judge can give and a seeded.py change. Alternative (d): the task is rewritten so that every role's right act names the defect.
- 13. F2 was ruled "the next `main` does not wait for L-127" before W-349 (4) made that exam wait for J1 and K1. Its cost premise has changed. A word for the Lead.
- F7: unreadable (finding 4).

## Seam and class notes

- J1 changes the judge head. Reuse checks the judge model and key only (seeded.py `judged_now`, `keyed`). It is safe now because no `main` or `positive` base exists (`ls measure/runs/forge-roles`: no main, no positive). J1's dispatch should say so, or put the head into the reuse check.
- L-125 (the drop list is not fingerprinted) is load-bearing for finding 2, so Part C should cite it.

## Spot-checks

- Set counts: the Part A step 8 command, re-run in the worktree, printed `47 15 62`.
- LOSS lines: Grep ` LOSS \| ` over all/*/score.txt gave 6, 4, 8, 5, 6 lines, 29 in total. Own-folder lines are 3 (-12 lead/T2 T2-I1; -8 and -6 scout/T10), and the participant per folder comes from table-all.txt.
- Not-found lines in 20261202-6/score.txt match the section 7 example (2/2, 2/2, 2/3, 2/2).
- seeded.py: the `judge` output `%s: %s (%s)`, `claim_dir` naming, `day_of` refusal text, `shown` format, the table's first and snapshot lines (two harness values are printed, not refused), `main` subcommands (run, score, judge, due, live) and `as_role` in arms.yaml all agree with the guide.
- run_exam.py: `launched`, exits 0/2/3/4/5, and the end line `bare runs launched %d (expected 0)` agree with steps 4 to 6.
- Budget arithmetic in step 2: recomputed, all figures within rounding.
- `.codex/` absent at ab6dc5f: `git ls-tree --name-only ab6dc5f .codex AGENTS.md` printed only `AGENTS.md`, which is the control. This closes the designer's estimate.
- Cyrillic: 0 characters in either guide text and 0 in old EXAMS.md (non-ASCII none); 38 in part 2's head (the W-349 quote, allowed).
- Readers: Grep -i `EXAMS\.md` over forge/tools, hooks, tests, refs.json, mechanisms.json, factory, .claude and measure/tools gave 0. Control, the same shape: forge/calibration.md and critic/T14/key.yaml.
- Base: `git merge-base --is-ancestor origin/main HEAD` exits 1 (base stale: yes). `git diff --stat HEAD...origin/main -- measure forge/calibration.md` is empty.

## Trail

Read whole: both drafts, the brief, loss-classification.md, old EXAMS.md, run_exam.py, status.py and arms.yaml. Read in part: seeded.py (JUDGE_HEAD, run_model, load_arms, claim_dir, days_of, parse_marks to judge, score_rows, judge_parts to reuse, item_line, latest, day_of, snapshot_line, table, score, main); arm.py (fill, run_cmd, harness_version, fingerprint, model_status, from_json, outcome, session, launch); the W-346 and W-349 words and open fields (main checkout, read as UTF-8); L-122 to L-128 (main checkout); the t-9233 draft (owns, version-2 key lines); the scout/T9 key's AGENTS.md lines. Grep: the non-blocking-fix sentence over key.yaml (10 of 62); ci-jobs.json `rates`.
