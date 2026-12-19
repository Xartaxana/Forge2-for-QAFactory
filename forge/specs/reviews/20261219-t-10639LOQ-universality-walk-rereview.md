# Re-review t-10643LOQ: w/t-10639LOQ fix round (fb02ea22..f9fd3a7d over base 141ef295), universality walk (W-662LOQ)

## Verdict lines
- fix round against review t-10640LOQ: fit_with_fixes -- all five findings are fixed (1 blocker, 4 fixes); 0 blocking findings left; one non-blocking fix (F-a) for two case-text rewordings that have no `rule-reworded:` line
- FO-114 clause: fit -- critic.md, last Critic bullet, now reads "except one whose primary draft started before the variety map landed (no walk owed, the critic answers itself)". The duty "the critic answers itself" is back. The meaning matches carry row FO-114 ("owes no walk and the critic answers itself"), and "one" refers back to "a package spec"
- rule-reworded coverage (both rounds): fit_with_fixes -- the head commit has 51 lines. Each old text is in base 141ef295 and each new text is in head f9fd3a7d (script check below). In 49 lines the match is byte-exact; in the other 2 it holds only with backticks stripped. Not covered: 2 case-text rewordings (F-a, does not block)
- rules lost by round 2 rewordings: none found -- the id sets of base and head are equal for both files except W-662LOQ, which was added (critic 1, designer 2). I walked each round-2 rewording for meaning (Spot-checks)
- the 7 "not read" lines of fb02ea22's message: one of them hid a real cut, the FO-114 line (round-1 finding 1, now restored). The other 6 hide no cut (Seam and class notes)
- tests: n/a -- role text; no door changed; live proof is the Lead's (dispatch `test:` line)
- one road: fit -- the round adds no language, runner or harness name; grep `harness` over both head files: critic.md:14 and designer.md:19 only, the two twin clauses
- factory node (project differs / free agent): n/a -- forge role text, not a factory node
- DUPLICATION AND CONSISTENCY: fit -- the designer/critic twins are now symmetric: both carry the harness answer, and both treat shipped-profiles-only as a block or a fork; none found otherwise: grep `harness` as above
- CODE QUALITY: n/a -- no code
- VARIETY: n/a -- no value-handling mechanism; the clause is itself a VARIETY rule
- architecture (AR-n): n/a -- role text; the commit's axis line ("axis 1: n/a") is unchanged in kind from round 1, which checked it
- ratchet rows: none raised -- rules_worker 45662 of 45664 (DoD below); budgets untouched
- class completeness: siblings = every carry and case id of critic.md and designer.md (dispatch `siblings:`). I diffed the id sets base vs head with a positive control: the same regex finds 142 distinct ids in base critic.md and 54 in base designer.md, FO-114 among them. Neighbours walked: every bullet that changed base..head, 37 lines, fragment by fragment
- probe: none -- docs-only diff (role text), no new behaviour to mutate

## Findings
Round-1 findings, one by one:
1. Blocker FO-114 cut: **fixed**. Head critic.md, Critic section, last bullet: "(no walk owed, the critic answers itself)". FO-114 stays on the `carry:` line (1 hit, as at base), and that claim is now true.
2. Designer `test:` subject: **fixed**. "...is a spec defect; `test:` lines are never one per finding, function or edge." Dropping "critic"/"spec" widens the rule (accepted in round 1).
3. rule-reworded per rewording: **fixed in part, enough to pass**. Round 1 had 8 lines; this round has 51. One `rule-reworded:` line is still missing for each of two case-text rewordings. See F-a.
4. Critic harness answer not among the carried answers: **fixed**. "it carries its `project differs:` and `free agent:` answers ..., and its harness answer: it works on a harness no package file names (W-662LOQ); a missing answer ... blocks". Silence on the harness question is now a missing answer, as in the designer twin (designer.md:19).
5. (a) "the Lead's command": **fixed**. It now reads "with a command for the Lead to run", which restores the meaning of a command the designer names. (b) "BEFORE": **fixed**. "Lead acceptance BEFORE" is byte-equal to base.

New in this round:
- F-a. **Fix, does not block the merge, commit message of f9fd3a7d (and fb02ea22).** Two rewordings in critic.md case parentheses have no `rule-reworded:` line in either commit: "an unknown passed because the dispatch was silent on that edge" -> "an unknown passed: the dispatch was silent on that edge" (Fit to the spec bullet), and "a raise inside the diff that adds the site was green in-tree" -> "a raise in the diff that adds the site was green in-tree" (ratchet bullet). The dispatch edge asks for a line for every rewording. Both keep their meaning: the colon carries the cause, and "in" = "inside" here. Case text is not a carried rule, so the gap costs only evidence. Fix: record both lines in the acceptance or merge text (the Lead's choice of carrier); an amend is not needed for meaning.
- Non-findings recorded for the record (no fix): (i) the head line for "one example of many" gives as its new gist unchanged head text ("project knowledge reaches every role one way, not a way per role") and not the substitution itself; fb02ea22's line ("e.g. project knowledge ...") records the substitution, so the pair covers it. One old text stands for both files (1 hit in each base file). (ii) Two old gists drop backticks ("similar: and friction:", "and two more lines: questions: none"), so they are not byte-verbatim; rule_cuts strips backticks itself (its own `unused:` echo prints them stripped), so the line is still read.

## Seam and class notes
- Meaning walk of round-2 rewordings against base, one at a time: "re-implementing", "moving ... adding", "adding or raising", "rewording" are gerunds of the same clause. "before starting" (FO-21/FO-141, whose carry text itself says "before starting") keeps its meaning. "a decision taken" (FO-19/FO-140 say "already taken"): "taken" keeps the past state, so it is kept. "helper no door exposes" drops a relative pronoun only. No condition, case id or carry id is lost.
- The 7 "not read" lines (rule_cuts on fb02ea22's gists): they are "not read" because each gist's new text is absent from the current head, either because round 2 superseded it or because backticks/titles were dropped. Walked: (1) designer factory-node gist: additive, no cut. (2) `test:` "never one per": a subject loss, fixed (finding 2). (3) "no exception to one road ... the designer, not only the critic, holds it" -> "no exception ...; the designer holds it too": FO-2065 (forge-roles.3.md) is kept. "too" carries "not only", the `## One road` heading and the bullet's first sentence carry "to one road", and the pronoun "it" is looser than before (advisory, no cut). (4) The FO-114 variety gist: the REAL cut, hidden behind a 0.83 pairing; restored in this round. (5) "e.g.": no cut. (6) "blocking count; over 20 items": no cut. (7) "then `questions: none`": no cut; "always has four lines" stays (critic.md Final message).
- rules_worker is 2 bytes under its ceiling (45662 of 45664). The next edit to these files has to find its own bytes; a raise is the owner's call.

## Spot-checks
- Every head `rule-reworded:` old text is in base and every new text is in head: a script over `git show 141ef295:` / `f9fd3a7d:` of both files. 51 lines, 0 misses, 2 match only with backticks stripped. Positive control: the same script flags as UNCOVERED the 2 case-text fragments above, which shows it can report a miss.
- Ids: base vs head diff of `grep -oE` id sets per file. Only `W-662LOQ` was added (critic +1, designer +2); nothing removed.
- No Cyrillic in f9fd3a7d's message: a codepoint count gives 0 of 8839 chars. Positive control: the same counter finds Cyrillic in forge/owner-words.yaml.
- CRLF: `file` reports ASCII with no CRLF for both files at base and at head.
- Tree clean: `git status --porcelain` prints 0 lines. `base 141ef295 is origin/main: no` (origin/main ed70127a; size_ratchet measures the working tree against it, so the byte count holds either way).

## Trail
- Read: the dispatch crl522b.brief.md; review 20261219-t-10639LOQ-universality-walk-review.md; `git diff --word-diff=plain fb02ea22..f9fd3a7d` (all hunks); `git log -1 --format=%B` of f9fd3a7d and fb02ea22; forge-roles.1.md rows FO-114, FO-19, FO-21, FO-140, FO-141; forge-roles.3.md row FO-2065; head critic.md:14, :75, designer.md:19, One road section.
- Ran: scratch script scratchpad/t-10643LOQ-1/chk.py (gist and fragment coverage); id-set diff; `python -B forge/tools/rule_cuts.py --base 141ef295` (full): 34 pairs, 7 "not read" (fb02ea22 gists), the rest "unused", "cuts: 0 fragments, 0 ids gone, 0 covered".
- Battery: magnitude, nesting, encoding (checked: ASCII, no CRLF, no BOM per `file`), empty/broken input and links do not apply to a role-text rewording. Limit AT: rules_worker is 2 bytes under its ceiling, which passes. No row to add to forge/batteries.json.
- DoD `cd /home/user/wt/t-10639LOQ && python -B forge/tools/size_ratchet.py 2>&1 | head -3; python -B forge/tools/rule_cuts.py --base 141ef295 2>&1 | tail -2`:
```
base: ed70127a8a3b6db4ce8b59b78eb2a5b0f940508a (origin/main as last fetched; no --base given)
rules_worker: 45662 bytes (ceiling 45664)
rules_coordinator: 63173 bytes (ceiling 63187)
unused: rule-reworded: "a missing answer, not said, a fixed form with no road for the person's word, or work the factory would do worse than a free agent blocks" -- "a missing answer, not said, a fixed form with no road for the person's word, work the factory would do worse than a free agent, or a node that works only on shipped profiles blocks"
cuts: 0 fragments, 0 ids gone, 0 covered
```
- No blocker; the decision to accept or reject is the Lead's.
