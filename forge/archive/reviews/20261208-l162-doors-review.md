overall: blocker -- 5 blocking findings (F1-F5), plus class leftovers F10 that block unless the Lead moves them; failure_class: capability

# Code review t-9766JGZ: L-162JGZ doors on id refusal texts (branch w/t-9764JGZ, diff fea0212..61e6d45)

critic: t-9766JGZ. Commits f0c1dc2 (doors) and 61e6d45 (fix round). Against: re-review t-9748 finding D, the dispatch edges, part4b-2 (B8, F237 (a) in plan, carriers row), spec part9 card B19 door form. Tree: /home/user/wt/t-9764JGZ. `git status --porcelain` printed nothing before and after my runs. The only `--ignored` line is `forge/hooks/__pycache__/`, which was there before my runs.

## Verdict lines

- D sites (door constant + row): blocker -- 7 of the 8 D sites have both. words.py:266 (exist_findings malformed, t-9748's words.py:238) has the constant but no row: F3.
- pre-push measure_cleared (F237 (a)): blocker -- every case is handled correctly: live word clears, absent, unreadable, superseded with the newer id named, decision refused, each one a row. But the door is inline in the text, against the B19 door form, and the printed `door:` line and the journal both still say only an owner-word line clears: F1.
- builder's deviation (regex widened to W or D): fit_with_fixes -- not blocking, F6.
- words.id_expect shared with refs.L_DOOR: fit -- refs.py:36 reads `words.id_expect("L")`. words.py:47 is the only text.
- hook reaches words only through HIO.tool_module: fit -- pre-push:123 `HIO.tool_module("words").resolve_id`. `grep -ic 'import words\|from words'` on pre-push gives 0. The same grep on ratchets.py gives 1 (positive control).
- ratchets.RESOLVE_DOOR row: blocker -- the row is owed, F4.
- tests: blocker -- F3, F4 and F5. Rows run in-process with one world builder per file. No subprocess per check, no duplicate row. F7 is a row to cut.
- duplication and consistency: blocker -- F2: id_cause re-implements ratchets.resolve. F8 is not blocking. Tokenizer: not touched. Refusal-text builder: refuse_git/door_of exist in pre-push and are bypassed (F1). Path resolver: not touched.
- code quality: blocker -- F5: a table cell that lies about what it expects. No new function is over 60 lines or over 3 nesting levels. No dead branch.
- one road: fit -- no branch on a language, project or case. Each door text is the same on every path of its family.
- factory node: fit -- not a factory node: the diff has no factory/ path.
- VARIETY: fit -- an unreadable or absent registry is refused with a named cause (B8 edges: an outward act fails closed, P13). Nothing defaults silently and nothing is skipped.
- architecture: fit_with_fixes -- AR-9 is touched (each change adds a door) but neither commit names it: F9, not blocking. The new reader of forge/owner-words.yaml in pre-push is the one named in part4b-2's carriers row ("C1-5 pre-push when measure_cleared names a W-id"). It reads through words.resolve_id, the one reader, so there is no second reader.
- ratchet rows: none added or raised. No refs.json, baselines or ci-jobs edits.
- class completeness: F1 neighbour DOORS["measure"] (pre-push:39), same artifact. F10 leftovers in words.py and carry.py. worklist.py is out of scope (non-goal, N2). rule_cuts.py:409 reaches ratchets.resolve and inherits RESOLVE_DOOR, no edit needed.
- probe: none -- the role allows a probe only through a runner with `--root` and forbids a copy, edit or restore by hand. No such runner exists in forge 2 ("tool: none yet"). The dispatch's scratch-copy mutants contradict the role text (question 1). Killing power was traced instead, under Spot-checks 3.

## Findings

F1. BLOCKS (door form, AR-9). Spec part9 card B19 (door form, review t-9123 F1) says: "no refusal text carries an inline door", and "the journal line of a refusal carries the door that was printed". pre-push:139 puts MEASURE_ID_DOOR (pre-push:32) into the text and returns key "measure". So door_of prints DOORS["measure"] (pre-push:39) as the last line, and the journal stores only that. I ran measure_refusal read-only on a scratch root:
`TEXT: measure/ in the pushed range: cannot resolve W-9: not in forge/owner-words.yaml or the registry is unreadable (door: the Lead records ...)` / `DOOR LINE: measure/ leaves the machine only after the owner clears it: measure_cleared is an owner-word line (F88)`.
The person sees two doors. The last one, the only one journaled, denies the id road that F237 (a) and B8 ("or a live W-<n> of kind word") have just opened. Neighbour in the same artifact: DOORS["measure"] is also stale for the null and malformed refusals. Fix: no inline door. Either one DOORS entry names both clearing forms and the Lead's word record, or an id key gets its own DOORS entry, which measure_refusal returns. The rows assert through `pp.door_of(res[1])`. Files: pre-push:32, :39, :139; test_hooks.py:324, :327.

F2. BLOCKS (re-implementation, W-88). id_cause (pre-push:121-129) repeats ratchets.resolve (ratchets.py:185-196) branch for branch: words.resolve_id, then None, then newer, then kind. The texts have already drifted: "or the registry is unreadable" against "or registry unreadable", and the two doors differ for the same defect. Failure scenario: a later change to what counts as live (for example scope or executed) lands in one copy, and a push clears an id that the ratchets refuse, or the reverse. Fix: one cause function, for example in words.py, returning a cause or None for a set of kinds. ratchets.resolve appends RESOLVE_DOOR and the hook uses its DOORS key (F1). Where it lives is the Lead's decision. The hook keeps HIO.tool_module.

F3. BLOCKS (owed row, dispatch edge). words.py:266 `"%s: %s malformed id; %s" % (where, rid, id_door(rid[0]))` is in exist_findings (closed work-list records, history notes, the factory design, registry fields). No row reaches it. `grep -n 'malformed id' forge/tests/*.py` gives one words hit, test_words.py:338. That row goes through line_findings and then cite_findings (CLAUDE.md is a rule line), not exist_findings. The same grep finds refs rows 85, 86, 89 and 92 (positive control). Traced mutant: drop `; %s` at :266, and every row stays green. Fix: extend one existing exist-path row (for example a closed work-list record citing `W-401KQ`) with the expected `+ words.id_door("W")`.

F4. BLOCKS (owed, as the dispatch asks to judge). RESOLVE_DOOR (ratchets.py:182) appears in all three resolve texts (:190, :193, :195). The rows test_ratchets.py:231, :310 and :319 assert `"cannot resolve D-1" in o`, a substring. Traced mutant: drop the RESOLVE_DOOR tail, and those rows stay green. Fix: extend one of those expected strings with `ratchets.RESOLVE_DOOR % ...`. No new row. In the same line, :195 joins kinds with " or " in the cause and with "/" in the door, two separators for one list in one message. Use one.

F5. BLOCKS (lying table cell). test_hooks.py:316 `("D-7", REG, None)` reads the same as `("W-401KQZ", REG, None)`, "clears". The body then special-cases D-7 into a refusal (:323-324). Someone extending the table from that cell gets the expectation backwards. Fix: `want = "kind decision, wants word"` and drop the D-7 branch.

F6. NOT BLOCKING (deviation: regex W or D, pre-push:137). Judged against F237 (a) and B8, B8 names "a live W-<n> of kind word". Before the change a D id was refused as "malformed". Now it is refused as "kind decision, wants word". The direction is the same, the cause is clearer, and row D-7 pins it. The one new pass road is a registry record `{"id": "D-n", "kind": "word"}`. words.py:150 makes that record red in the `words` CI row, and ci.py runs after the measure step, so the push still stops. Neither commit body names the deviation. Fix: name it in the merge commit as a widening against B8's text. Whether B8's carriers line takes an amends is the Lead's decision.

F7. NOT BLOCKING (row to cut, weakest). test_words.py:339-340 `import refs` / `assert refs.L_DOOR.startswith(words.id_expect("L"))` pins how a constant is built, which is script structure, not behaviour at a door. test_refs.py:85 already asserts the refs check output. Cut both lines.

F8. NOT BLOCKING (t-9748 A class, fragment level). "an allow row in forge/refs.json" is copied into DOOR, HEAD_DOOR and PLAN_DOOR (refs.py:35, :38, :39). Spot-check 4 shows the allow road holds for every kind, so the text is true. Fix: one constant for that exit.

F9. NOT BLOCKING. Commits f0c1dc2 and 61e6d45 name no AR-n. AR-9 is touched, along with the B19 door form. The merge commit should name both.

F10. CLASS LEFTOVERS (blocks unless the Lead moves them by the Fix-the-class exit, with an id). These id refusals have no door, in files this diff edits: words.py:235 and :268 `no such record`, words.py:237 and :270 `superseded by`, carry.py:402 `decider %r is in no form`. They belong to the class t-9748 D proposed ("one door form on every refusal that names an id"). Executor: this builder, in the same round, or a node the Lead opens.

## Seam and class notes

- Touched additively: constants added beside their neighbours, nothing reordered, LF kept (CR count 0 in pre-push, words.py, refs.py, carry.py, ratchets.py, test_hooks.py).
- No Cyrillic in the added lines or the commit bodies: python scan, 0 hits, control string 2.
- CI: `git ls-remote origin refs/heads/w/t-9764JGZ` printed nothing, so the branch is not pushed and there is no CI run to read. The ratchets are the batch's.

## Spot-checks

1. D sites to constant and row: refs:230 card line goes to HEAD_DOOR, row `# card: B99`. refs:274 goes to HEAD_DOOR, row `cites B99`. refs:280 goes to PLAN_DOOR, row `plan 3.2`. refs:578 goes to STATUS_DOOR, row B5. carry:300 goes to L_HOME_DOOR, CELLS row L-1KQZ. words:205 goes to id_door, test_words:338. words:238 goes to id_door with no row (F3). pre-push:126 goes to MEASURE_ID_DOOR, which has rows but the form is wrong (F1). The "headings in" branch takes HEAD_DOOR too: the parentheses are around both arms (refs.py:236).
2. measure_cleared edges, traced and run: W-401KQZ/REG gives None. W-9 gives "not in". The registry absent gives read_raw err, then resolve_id None, then "unreadable". A corrupt file takes the same err branch. W-5 gives "superseded by W-6". D-7 gives "kind decision, wants word". W-401KQ is not owner-word, not W and not D, so "malformed".
3. Killing power, traced on head: M1 (id_cause `found is None` returns None) makes rows W-9 and W-401KQZ/None give res None, and `res[1]` raises TypeError: killed. M2 (kind check returns None) makes row D-7 give None: killed. M3 (D dropped from the regex) makes row D-7 give "malformed", and the assert at :324 fails: killed. Survivors: RESOLVE_DOOR dropped (F4) and words.py:266 door dropped (F3).
4. The allow road for HEAD_DOOR and PLAN_DOOR is true: judged_reds (refs.py:459) skips every kind whose (rel, tok) is not open, and allow_key is (file, token).

## Trail

- Read: t-9748 re-review; `git diff fea0212..61e6d45` (9 files) and both commit bodies; pre-push header, DOORS, line_refusals, door_of, id_cause, measure_refusal; _io.py tool_module, refuse_git; words.py read_registry, resolve_id, common_problems, cite/exist/line_findings; ratchets.py resolve; refs.py judged_reds, allow_key; part4b-2 lines on B8 and the carriers row; plan F237 (a); part9 B19 door form; test_ratchets resolve rows.
- Greps: `malformed id` over forge/tests (5 hits, 1 words); `import words` (pre-push 0, ratchets 1); id refusal texts over carry, words, refs and pre-push; `words` in ci-jobs.json (1 row).
- Read-only call: measure_refusal and door_of on scratch root /tmp/claude-0/s/162320899550/scratchpad/t-9766JGZ-1/root (output quoted in F1). No file of the tree was changed.
- In /home/user/wt/t-9764JGZ with FORGE_SESSION=t-9766JGZ-critic:
  - `python -B forge/tools/refs.py check` -> `refs: green`
  - `python -B -m pytest forge/tests/test_refs.py forge/tests/test_carry.py forge/tests/test_words.py -q -p no:cacheprovider` -> `386 passed in 4.36s`
  - `python -B -m pytest forge/tests/test_hooks.py -q -k "pre_push or measure" -p no:cacheprovider` -> `45 passed, 289 deselected in 7.18s`
  - `python -B -m pytest forge/tests/test_ratchets.py -q -p no:cacheprovider` -> `181 passed in 1.16s`

questions: 1) The dispatch asks for scratch-copy mutants, but the critic role allows a probe only through a runner with `--root` and forbids a copy by hand. Which rule decides? (Lead's decision; I followed the role text.)
