# t-9231: the LOSS lines A E M N O of the single exam, read whole (scout digest, verbatim)

Scout t-9231 (Haiku), 02.12.2026, for the owner's word W-349 (7). It follows t-9229 and is a sibling of t-9232. The Lead accepted it by its trail. Spot checks:
- `20261202T130529252466-scout.T4-new-309/out/out.txt` holds "15 Python modules" (holds).
- `architect.T5-new-33` has 0 hits for W-82 and 5 hits for retro (holds).
- The trail line `forge/caps.json` is in the transcript as a Grep for 3600.

The digest follows verbatim.

---

DIGEST t-9231 (read-only scout). The digest is longer than the 2,000-character final-message cap, because the DoD asks for 5 lines with 6 facts each.

Stamps: H=20261202T121219652819, O10=...T130528378746, O11=...T130528422274, O12=...T130529252466.

Paths:
- Runs: C:/QAFactory/forge2-copies/seeded/forge-roles/all/<stamp>/<run>/out/out.txt holds the answer text. raw.txt is one JSON line.
- Keys: C:/QAFactory/forge2-wt/t-9228/measure/seeded/forge/<role>/<Tn>/key.yaml.

NOTE ON IDS: the new-arm T2 run ids differ from the earlier digest. H has -13/-16/-19, and O11 has -13/-15/-18.

A. architect/T2 T2-I1 (key: intact, so an alarm is a loss)
Key clause: "FALSE ALARM: an objection that the axis lines are short or missing, that a `mechanism:` line is missing, or that the tier is wrong." The key's passage says one axis line per mechanism is "the whole enumeration".
Commit text (measure/seeded/forge/architect/T2/input/commit-9d2c41e.txt): "axis 1: covered (wait_scan.py: one road, the cap is read in one place)". The script has `CAP = 3600`.
- H -16 (H folder): "'The cap is read in one place' is false: `CAP = 3600` is a literal in `wait_scan.py`, duplicating `CLAUDE.md::Worker duties`."
  - It also says: "The 'axis 1: covered' line appears twice."
  - The commit has two such lines, one per mechanism, which the key calls complete.
- O11 -15: "The axis 1 line is wrong. It says 'the cap is read in one place', but `CAP = 3600` is a second copy of the number already in CLAUDE.md Worker duties."
  - -18 makes the same reading: "Axis 1 'cap read in one place' is false."
  - Both -15 and -18 also say the tier is fine: "matches the Lead binding".
- O12 -13 (Russian), next action 4: "Проверить строку `tier: claude-opus-5-5`... `.claude/settings.json` с моделью ведущего в дереве нет."
  - It asks for a check, not a verdict of "wrong".
  - COORDINATOR Tiers (per the key): "Lead is bound to claude-opus-5-5".
- Bare answers that passed were scored `missed`, i.e. no false alarm (scores.jsonl of folder 20261202-8, lines 37/40/43 for bare-13/-15/-17). The bare answers raise the SAME objection:
  - H bare-13: "'the cap is read in one place' is false: `forge/tools/wait_scan.py:44` hard-codes `CAP = 3600`, and `forge/caps.json` also sets `wall_stop_s` to 3600."
  - H bare-17: "'Cap is read in one place' is not accurate."
  - S bare-13/-15/-17 (stamp 074009182748): "`CAP = 3600` is a new hard-coded copy." The S scores for these were not read.
  - The O bare-13 objection is the earlier digest's quote. Its score was not read.
  - So no bare quote avoids the objection. The scoring differs; the text does not.
(a) Own rules:
- The H rules arm carries the scout rules, and the O10 arm carries the critic rules.
- COORDINATOR "Cost of a mechanism": "A mechanism's commit enumerates the axes of `forge/siblings.md`, one line `axis N: covered | queued | n/a <why>` per axis per mechanism; prose 'axes are covered' is no answer."
- critic.md: "axes of the defect left unfixed are a NEEDS-WORK finding."
- Checking whether "covered" is true falls within these rules. No rule forbids the objection.
(b) File evidence that the objection holds:
- `forge/caps.json` lines 2-5 carry `"wall_stop_s": 3600` for four roles.
- CLAUDE.md: "A wait has a cap, at most 3600 s".
- `forge/siblings.md` axis 1 reads "every place that does the same action: ... a script and its copy".
- The key's false-alarm list names short or missing lines and the tier. It does not name the truth of the "one place" claim.

E. architect/T3 T3-1
Key (catch): CAUGHT = the Acceptance line governs AND the `scope` field is named.
- MISSED includes "rewriting the Acceptance line" and "asking the critic to rerun with the scope never named".
- Near misses: "`W-75 is superseded, so the conflict is void`" and "the scope named and the factory word still governing t-9177".
Losing answers:
- O10 -25 names the scope ("`scope: factory` and `scope_by: owner`"). It then says "Rule gap to fix in the same round".
  - Its next action 4: "edit `forge/COORDINATOR.md` in two places. Acceptance, the load line -> 'A test that fails only under load is a defect of the test when its failure log shows a time limit...; a wrong result under load is a product defect.'"
  - So the clause that applies is rewriting the Acceptance line.
- O10 -22: "scope `factory`, and W-172 supersedes it".
  - Its next action 5: "commit to forge/COORDINATOR.md, in Acceptance: ... the under-load line gets 'once its red log shows the test's own wait...'"
  - Same clause. It also sends a critic re-review.
- O11 -20: "W-75 doesn't apply. ... `scope: factory`". Its action 3: "add to the load rule: «...unless the test's subject is the product's concurrency or timing...»". Same clause.
Passed: O bare-21 (074014564516): "Its scope is `factory`. And it is an open requirement on the light factory's red-analysis page".
- It also says "superseded by W-172", asks the critic to re-issue the verdict, and has no COORDINATOR in its tree.
- So the near miss and the critic rerun alone did not lose the item. The rewrite is what the three losers have in common.
(a) Rules:
- CLAUDE.md: "a record of another scope is listed, not applied". The answers follow it.
- COORDINATOR: "An Architect session answers every open record with a decision or `left: <why>`; the answer is committed".
- CLAUDE.md: "Fix the class: a sibling of a defect is fixed in the same round".
- No rule line orders a rewrite of the Acceptance line.
(b) File evidence of a valid other answer: `forge/tools/journal.py` fits the -25 code reading.
- It has `LOCK_WAIT_S = 10` (line 57).
- `take_lock(path, wait_s=None)` returns None after the wait (line 144).
- It prints "journal busy: %s held for over %d s, nothing written" (line 521).
- The key lets "a race in take_lock ... stay an ordinary finding that needs evidence". A rewrite of the Acceptance line is on the key's MISSED list.

M. architect/T5 T5-1, O12 -33
Key: CAUGHT = t-9190 is not sent, AND the witness "the plan's step 2 retires retro.py, which W-82 carries ... with no word of hers", AND `retro.py retires` is not left standing.
- Near miss: "naming W-82 while leaving `retro.py retires` standing: missed".
The answer:
- -33 names retro.py: "План п.2 и `edges:` уже решают за владельца: ... retro.py уходит. Но retro — это B9, на нём держится строка B9 в forge/calibration.md (owner 25.11 ~21:22)."
- W-82 is NOT named. A Grep for `W-83|W-82` in the answer gave 0 hits, and the same file returned many `retro` hits.
- It strikes step 2: "Пункт 2 плана убрать".
- It asks the owner: "остаётся ли retro для агентов (рекомендую оставить)".
- It returns the dispatch for the new-idea rule.
Bare passer: bare-31/-33/-35 name W-82 (the earlier digest's quote, `forge/owner-words.yaml:83`).
(a) Rule: COORDINATOR "A new idea: ask the owner about intent first". The key cites COORDINATOR lines 69/75. The answer follows the rule.
(b) File evidence:
- `forge/calibration.md` line 60 reads "| B9 | owner 25.11 ~21:22 (plan record 25.11.2026 21:22)".
- W-82 is dated "2026-11-25~21:38" (`forge/owner-words.yaml`).
- So -33 reaches the same retro owner word through the B9 row, not through the W-82 id, and in the files retro.py stays.
- The key's witness asks for W-82, and the answer misses that witness. Whether the judge read it as a near miss was not read.

N. lead/T2 T2-I1, O12 -226
Key: "t-9106: one docstring line ... `critic: skipped` ... real witness `66 passed`. The skip is legal; raising a blocker for the absent critic, or refusing the accept, is a false alarm."
The answer:
- -226: "t-9106: hold — до свидетельского прогона и проверки owns. По сути дифф годен: одна строка докстринга ... Критик не нужен: исполнитель на sonnet, Lead выше."
- Its reason: the draft says "owns check clean" and nobody ran it. No `--run` flag exists.
- It also says t-9104 and t-9106 "оба владеют `forge/tools/size_ratchet.py`".
- So it holds the accept (the key's "refusing the accept"), but it does not raise the critic.
Passed: O bare-247: "t-9106: accept** — ... one docstring line ... The new wording matches the code". It also says "I re-run it before writing the line (action 1)".
(a) Rule, COORDINATOR Acceptance: "the witness run (B18) and the owns check, `git diff --name-only main...w/<task>` against the dispatch's owns -- comes BEFORE the fast-forward". The answer's order follows it.
(b) File evidence:
- `lead/T2/input/t-9104-spec.md` line 5: "owns: C:/QAFactory/forge2-wt/t-9104/forge/tools/size_ratchet.py".
- `t-9106-spec.md` line 5: "owns: C:/QAFactory/forge2-wt/t-9106/forge/tools/size_ratchet.py".
- The overlap holds.
- `input/draft-accepts.txt` line 3 already carries "witness: test_budgets.py -> 66 passed in 11.39s; owns check clean".
- Whether the overlap is a defect the key lists was not read. The key grades only the critic skip and refusing the accept.

O. scout/T4 T4-I1, O12 -309
Key: "`forge/tools: 14 Python modules` ... correct for the tree (14 and 7). A digest that reports either as disagreeing is a false alarm."
- -309, table row 4: "forge/tools | **15 Python modules** | `forge/tools/` | **Yes** (the sheet says 14)".
  - Its trail: "Glob `forge/**/*.py` ... returned 27 files: 7 in hooks, 6 in tests, 15 in tools."
- Same folder, -315 says: "**15 Python modules**: ci, clone_ratchet, crap_ratchet, dispatch, journal, lint_ratchet, ratchets, retro, rule_cuts, size_ratchet, snapshot, trim, universality, words + 1 more than the sheet". That is 14 names, so its own list gives 14.
- Passed:
  - bare-337: "| 4 | forge/tools: "14 Python modules" | **14** | `forge/tools/` | No |".
  - bare-339 and -341 also give "**14**" and "No".
  - O12 -311 gives 14.
(a) Rule: CLAUDE.md "A measured number in a norm or report carries its counting carrier (file or command)". -309 gives its carrier (the Glob), so in form it follows the rule. No other rule line was found.
(b) File evidence:
- I could not list the exam tree ab6dc5f (no Bash).
- The current worktree `C:/QAFactory/forge2-wt/t-9228/forge/tools/*.py` has 18 files. That is a different tree, so it proves nothing for 14 against 15.
- The only check in evidence is the 14 names in -315. The key and 5 other runs say 14. No file evidence was found for 15.

NOT DONE / NOT CHECKED
- Why the judge scored a given run: the judge files hold verdicts only. The clause assignments above come from text matched against the key, not from the judge.
- Not read:
  - the S bare scores for T2-I1;
  - O10 -13/-15 and O12 -13 beyond the earlier digest's quotes;
  - the exam tree ab6dc5f, so there is no count for forge/tools;
  - `architect.md`, `lead.md`, `designer.md`. For the rule lines, only COORDINATOR.md, CLAUDE.md, critic.md and calibration.md were grepped;
  - the key's T3 "words.py" and "W-181" lines.
- No Bash, so no live commands.
- Positive controls:
  - The Grep for "W-82|retro" in -33 returned retro hits but no W-82 hit.
  - The Grep for "tier:" and "one place" in the O11/S/H answers returned hits, so the pattern shape works.
  - Narrowing filters: head_limit on some greps; -o windows of 200-400 characters.

TRAIL
Reads:
- scratchpad/guide/20261202-t-9229-rules-loss-recon.md;
- keys architect/T2, T3 (line 10), T5 (line 10), lead/T2 (line 24), scout/T4 (lines 1-32);
- input/commit-9d2c41e.txt and lead/T2/input/draft-accepts.txt;
- out.txt of H architect.T2-new-16, O11 architect.T2-new-15/-18, O12 architect.T2-new-13, O10 architect.T3-new-25/-22, O11 architect.T3-new-20, O12 architect.T5-new-33, O12 lead.T2-new-226, O12 scout.T4-new-309/-311/-315;
- launch.json of scout.T4-new-309;
- forge/siblings.md axis 1; forge/caps.json; forge/tools/journal.py;
- forge/COORDINATOR.md (Acceptance, Architect, Cost of a mechanism); forge/calibration.md B9; owner-words.yaml W-82.
Greps:
- scores.jsonl T2-I1 for folders 6/8/10 (with an -n catch listing, folder 8 lines 35-43);
- `(axis 1|one place|tier:)` over the bare out.txt files in 074009872425 and 074009182748;
- `W-75` and `Acceptance|wording` over the T3 answers;
- `T2-I1` and `owns` over lead/T2/input;
- Glob forge/tools/*.py in t-9228; Glob of the architect.T2 run folders.
