# Review of t-10916EVD (Node C, L-628EVD): origin numbers leave the start files

task: t-10917EVD; role: critic; diff 808af92f..e28b78d3 in /home/user/wt/t-10916EVD

## Verdict lines

- overall: fit_with_fixes -- no rule, id or note lost; 0 blocking, 4 small text fixes for this round (F1-F4)
- (1) rule text of the six files: fit -- the only changed text is the CLAUDE.md head clause; 118 notes and 42 id lines moved, each once, to its own section
- (2) cut gate: fit -- a deleted rule, a short one included, and a dropped id are red exactly as before the move
- (3) readers: fit_with_fixes -- every tool reader is fed; one reader of ids inside `(case: ...)` lost its reach (F3), one refusal text points at the old place (F2)
- (4) head clause: fit -- it names the file, the two line kinds, `fr:`/`fp:` and "under the same heading"
- fit to the spec: fit -- items 1-5 done, with the Lead's later rulings; edges each have a row
- tests: fit -- two probes killed, five new rows, no duplicate, no extra world
- one road: fit -- `rel == ORIGINS` is a path constant beside `REL`; no language, project or case name
- factory node: n/a -- no file under factory/ is touched
- architecture and VARIETY: fit -- one producer (`walk`) still feeds both readers; an unknown heading form falls to `<origins file>::<heading>` and is red in carry.py, not silent. No AR-n is touched
- DUPLICATION AND CONSISTENCY: none found: `IDS_RE|carry:|rows:` over forge/tools, forge/hooks, measure; carry.py reads through `rule_cuts.walk`, no second parser
- CODE QUALITY: fit_with_fixes -- the code is small and flat; the findings are sentences that no longer match it (F1, F2)
- ratchet raises: `rule-cuts.json files` (+ `forge/rule-origins.md`), commit line `ratchet-raise: rule-cuts.json files -- W-752EVD`; no other row
- class completeness: axis 1 (one road for one action) walked: rule_cuts, carry, words, refs, dispatch, retro, seeded, arm; neighbours walked: `rows:` beside `carry:`, notes beside ids, a section with notes only, start files beside skills

## Findings

F1. forge/rule-origins.md:3-7, fix before merge, not blocking. The head says the readers are rule_cuts.py and carry.py and "only the ids are read by code". The second commit made that false: words.py reads the file's notes (`P_FILES`, and `rule_files` lists it for W-/D- cites), and refs.py reads it through `path_scan`. Scenario: a person edits a note as free text, trusting the sentence, and words.py goes red on a dead id. Fix: name words.py and refs.py as readers of the notes, and say "no rule text for the cut gate".

F2. forge/tools/rule_cuts.py:288, fix before merge, not blocking. The refusal for a lost id says "put it on the carry line where its rule now stands". For a start file the rule stands in CLAUDE.md, the carry line in the origins file. Input: FR-66 dropped from the origins file; output: `FR-66 left every carry line (base: CLAUDE.md::Worker%20duties) -- put it on the carry line where its rule now stands`. A builder who obeys adds a `carry:` line back to CLAUDE.md, and both gates accept it, so the start files grow back. Fix: add "(a start file's: under its heading in forge/rule-origins.md)".

F3. forge/tools/rule_cuts.py docstring ("an id ... covers its gone id and every cut whose removed line holds it") and `fragments`, fix before merge, not blocking. `fragments` collects ids from the raw line, `(case: ...)` included. This is a reader of the moved notes that the node did not name. Input: delete "Engineering over perfection ..." with its id FR-84 and write `rule-cut: FR-84 -- W-1`. Old tree: `2 covered`, exit 0. New tree: `1 covered`, exit 1. Adding a gist line gives exit 0. It errs red and has a door, so it is safe; 31 of the 118 moved notes hold a carry id. Fix: one docstring sentence -- for a rule whose case stands in the origins file the cut is named by its gist. No code is needed.

F4. forge/rule-origins.md head, fix before merge, not blocking. A note used to leave with its rule; now it stays. No tool compares a note's first words, or a section holding notes only (`forge/COORDINATOR.md -- rules of the Lead ...`, one note), with the rule file. Scenario: a rule is cut with the owner's word, its note stays and points at nothing, all gates green. Today all 118 keys stand exactly once in their section. Fix: one sentence in the head -- whoever cuts, moves or rewords the first words of a rule changes its line here in the same commit. Whether a check in code is worth it is the Lead's decision.

Remark, no fix asked: forge/COORDINATOR.md:3 still says "Legend of `rows:` lines"; that file has none now, but the pointer to CLAUDE.md still leads to the right place.

## Seam and class notes

- The cut gate against its old self: I deleted each of the 338 rule lines of the six files in memory, one at a time, with the old gate on the old tree and the new gate on the new tree. Both let 54 through (a near-duplicate stands in another file), so the move opens no hole. For example "In chat with the owner write in Russian." pairs with session-retro at 0.78 in the new tree; its quote in the origins file plays no part.
- One line differs, 3 fragments against 2 ("A session that writes in the main checkout ..."); it is red in both. The cause is the word weights shifted by the new head clause: with the old clause put back the count is 3 again.
- Between the old base and a new head the gate also works: the hook rule deleted -> 1 cut; FR-66 dropped -> 1 id gone; the whole origins file deleted -> 431 ids gone.

## Spot-checks

- Builder "437 ids before and after over 29 places": my count covers the whole rule set, skills and calibration included: 567 id places, 559 distinct ids, equal lists before and after. The origins file has 30 sections, 29 with ids and one with a note only; consistent.
- Builder "118 notes": reproduced; equal as a multiset to the recon JSON, both ways.
- Builder "460": reproduced by `carry.py check`.
- "0 fragments, 0 ids gone": reproduced.
- Search for readers: `git grep -E 'carry:|rows:|\(case|rule-cuts|rule_cuts|IDS_RE|CASE_'` over forge/tools, forge/hooks, forge/*.json, .github, measure. Positive control: the same shape on the base finds the lines in 4 role files, 3 skills, CLAUDE.md and COORDINATOR.md; on the head only the skills and prose mentions remain. Hits in hooks are Python `for r in rows:`. measure/seeded and measure/tools read whole role files, not these lines; the copies of notes in measure/seeded keys and inputs are frozen exam text.
- refs.json allow rows for builder.md, critic.md and COORDINATOR.md: `refs.py check` green, so none was left without its token in a way the tool refuses.

## Trail

- Read: the spec's Node C; the full code and data diff; rule_cuts.py whole; carry.py `Rules`, `rule_findings`, `off_line`; words.py reader list; refs.json; dispatch.py `SPEC_RULES`; the word diff of CLAUDE.md and the four role files. COORDINATOR.md was compared by script, not read whole.
- `python -B -m pytest forge/tests/test_rule_cuts.py -q -p no:cacheprovider` -> `80 passed in 3.01s`
- `python -B -m pytest forge/tests/test_carry.py forge/tests/test_dispatch_paths.py -q -p no:cacheprovider` -> `357 passed in 10.69s`
- `python -B forge/tools/rule_cuts.py --base 808af92f` -> `cuts: 0 fragments, 0 ids gone, 0 covered`
- `python -B forge/tools/carry.py check` -> `carry: green`, 460; `refs.py check` -> `refs: green`; `words.py check` -> exit 0 (`listed:` rows only at the tail)
- own comparison script: `places 30 30`, `case notes 118 id lines 42`, `json-moved []`, `moved-json []`, `bad keys 0`; one mismatch, CLAUDE.md line 3 (the head clause); no new double space, empty line pair, trailing space or CR in the six files
- probe 1 (mutate_once.py, `and rel != ORIGINS` dropped, test_rule_cuts.py::test_ids): `outcome: killed`, 1 failed, 8 passed, an assertion
- probe 2 (`and "::" in title` dropped, test_carry.py::test_rule_homes): `outcome: killed`, 1 failed, 21 passed, an assertion. This is the row that passes on both old and new code, so it does guard something
- after the probes: `git status --porcelain` empty, sha256 of rule_cuts.py equals HEAD's
- not checked: the CI run of a pull request (none named in the dispatch); the builder's `ci.py --local` exit 0 is taken as given
