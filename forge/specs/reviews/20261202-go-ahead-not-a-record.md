# Review t-9221: a go-ahead for one act is not an owner-words record (commit ea8dc57)

ea8dc57 (rule in forge/COORDINATOR.md, Owner's words and questions): blocker -- failure_class: capability; the clause names a carrier that does not exist for push and merge (F2), and the branch's words check is red until W-331 is in its registry (F3)
1. boundary for a weaker model: fit_with_fixes -- (a) is clear; (b) and (c) are right on a literal reading but open to keyword matching (F1)
2. siblings: fit -- no contradiction; each listed under Seam and class notes
3. carrier enough for later checks: blocker -- no journal event exists for a push or a merge, and no calibration row reads authorization (F2)
4. form: fit_with_fixes -- English, LF in the index (CRLF in the working tree) kept, size_ratchet exit 0, rules_coordinator 57307 of 57344; words check red (F3)
one road: fit -- one rule for every go-ahead, with no per-project or per-role branch
variety: fit -- an owner sentence that is neither a go-ahead nor a word is not a case here; the default is a word record (the text before the clause)
duplication and consistency: none found: grepped `owner-words|go-ahead|owner's word` in forge/COORDINATOR.md, CLAUDE.md, .claude/skills/session-handoff/SKILL.md and forge/carriers.json
code quality: n/a -- rule text only
tests: n/a -- no code, no test file
class completeness: walked the neighbours in the same block (Owner away, ask_owner, decision/word, purely technical, publication only on the owner's word), the trigger line, carriers.json, SKILL.md and CLAUDE.md; walked axis: other acts that need a W-id (ratchet-raise), see note 4
probe: none -- a docs-only diff, so no new behaviour to mutate

## Findings
F1 (blocks with F2, one replacement). Case (b) "commit only after the critic from now on" contains "commit", and the clause lists "(push, merge, commit)". Case (c) "no, don't merge it, first fix X" names a merge. A model matching keywords against the list files both as go-aheads, so no record is written, and the next session merges X unfixed or commits with no critic. The clause never says that a refusal, a condition or a rule for later acts is still a word.
F2 (blocks). The carrier "that act's journal line" does not exist. journal.py EVENTS has no push or merge event. The only nearby line, the t-9216 `accept` at 12:47:34Z, was written BEFORE the go-ahead ("waits for the owner's word on push and merge"). Merge commit 8e72df2 has only the PR title as its body, so it does not name who allowed the merge. A push makes no commit of its own. So for W-324 and W-330 (push go-aheads) the rule names no place where a Lead can write it. Carriers that do exist: a commit's message; a push or merge goes through a PR, so the PR text (or `gh pr merge --body`).
Replacement for F1 and F2 together (+31 bytes, so 57338 of 57344):
old: `a go-ahead for one act (push, merge, commit) is no record: that act's journal line or commit names it (W-331); `
new: `a go-ahead for one act (push, merge, commit) is no record, its commit or PR text names it; a no, a condition or a from-now-on is one (W-331); `
F3 (blocks the merge, merge order). `words.py check` in the worktree exits 1 with `red: forge/COORDINATOR.md:98: W-331 no such record`. The registry with W-331 is uncommitted in the main checkout, and the `words` CI job (forge/ci-jobs.json) runs this check. Fix: land forge/owner-words.yaml with W-331 on main, merge main into w/t-9221, then rerun `python -B forge/tools/words.py check` until it exits 0 before the merge.

## Seam and class notes
1. Trigger line (Journal, sessions and retro): applied, no conflict. It writes what the next session will not see. A go-ahead whose act is done is visible in the commit or PR. A go-ahead still pending at session end is something the next session must follow, so it is written, and the trigger already covers that.
2. forge/carriers.json row "the owner's words and decisions", and SKILL.md (it points to carriers.json and the trigger line): not applicable. They name the carrier, not what counts as a word, so they do not contradict the clause.
3. CLAUDE.md "owner's words stay verbatim", "a decision is never the owner's word": not applicable.
4. Owner away (a push or release outside forge 2 waits for her) and "publication only on the owner's word": applied. Under the new clause her go-ahead lives in the act's commit or PR text, which the replacement in F2 provides. A ratchet raise is not in the list, and ratchets.py refuses a raise with no W-/D- id, so a misread fails loudly.
5. Q3: forge/calibration.md has no row that reads push or merge authorization (grep `push`: 0 hits; positive control `merge`: 3 hits). The only readers are the Owner away rule, "already-authorized tasks" while degraded, and the publication rule. Each needs a findable text, and after F2 that text is the commit or the PR.

## Trail
- `git show ea8dc57`: one line changed in forge/COORDINATOR.md; commit carries rule-reworded, axes, tier.
- `words.py show` W-331, W-319, W-323, W-324, W-327, W-330 (main checkout, read only); `worklist.py show` does not exist (verbs: view, list...), L-117 not opened.
- Read forge/COORDINATOR.md lines of Owner's words and questions, the trigger line, degraded line, publication line; SKILL.md lines 3, 37; CLAUDE.md lines 8, 24; forge/carriers.json; journal.py EVENTS; words.py docstring; ratchets.py RAISE_RE; calibration.md grep.
- `python -B forge/tools/size_ratchet.py`: exit=0, `rules_coordinator: 57307 bytes (ceiling 57344)`.
- `python -B forge/tools/words.py check`: exit 1, `red: forge/COORDINATOR.md:98: W-331 no such record`.
- `git ls-files --eol forge/COORDINATOR.md`: `i/lf w/crlf`; the added line has no Cyrillic.
- Byte counts of the replacement: python len(encode) diff +31.
