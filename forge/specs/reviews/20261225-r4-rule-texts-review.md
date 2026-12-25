# Review t-11054BVJ: rule texts, commit af2974db (branch w/r4-rule-texts, base 21ce3c4a)

estimate clause: blocker -- it says the Architect's ruling exactly, but `.claude/agents/builder.md:38` and the recorded reading of W-571PGG say only added lines meet the estimate; the diff of the case gives 65 by one text and 48 by the other
CLOUD.md line: fit_with_fixes -- agrees with COORDINATOR except that "never its own drafts" is wider than Acceptance, and it is silent on the host refusal that caused its own case
rule-origins case: fit -- the first words still find the rule; 72, 54 and 45 are as the retro states them
detector text (sibling): blocker, same cause (finding 1) -- "the builder's report line" is the line builder.md:38 defines as added lines only
factory/RULES.md (sibling): fit -- it does not speak of `estimate`

Overall: **blocker**, one blocking finding. failure_class: spec (the ruling was given without the older rule beside it; the text follows the ruling).

## Findings

**1. Blocks. `forge/COORDINATOR.md:149` against `.claude/agents/builder.md:38`: two rules, two numbers.** Surface: a rule restated in a second rule file.
- The clause: "the branch's head minus its cut point", so removed lines are subtracted.
- builder.md:38: "nonblank code lines added and removed ... (only added lines meet the estimate: W-571PGG)".
- `forge/owner-words.yaml`, W-571PGG, field `open`: "a report is compared with the estimate by the nonblank code lines it adds". The owner's own words are "удалённый код никак не может делать что-то больше". They do not forbid subtraction; the recorded reading does.
- Measured on the diff of the case, commit d89848e7, in the files of the `factory_code` row: 65 added, 17 removed, net 48. A builder following builder.md reports 65; a critic following the clause gets 48.
- It can flip the 2x threshold. Estimate 45, 130 added, 100 removed: 130 is audited, 30 is not.

This is a conflict between two rules, so the choice is the Architect's (COORDINATOR, Escalation). Both ways are ready below; either one edits both files in this branch. I propose B: it keeps the recorded reading and errs toward the audit. For A speaks that the estimate of the case was built from net parts (code review t-11021GJT, "The size, point 9"). A also needs a decision record that replaces the reading in W-571PGG.

**2. Fix before merge. `forge/COORDINATOR.md:149`: the named command does not give the number by itself.**
- It prints `factory_code: 18877 nonblank_lines (no ceiling: measured only)`, a total for one tree. `--base HEAD~1` prints the same total, so the "before" number needs a second checkout at the cut point, which the clause does not say how to get.
- "Cut point" is open once the branch has merged main, as `forge/CLOUD.md:10` tells a cloud session to do: from the original cut commit, the count includes other people's lines. A three-dot diff takes the merge base and does not.
- One git command gives added and removed. Its difference equals the row's own difference on both heads tried (48 on d89848e7, 39 on f8f677a6). The texts below put it in builder.md, where the `rules_worker` ceiling has room.

What the row counts, for the reader: nonblank lines of `.go` files under `factory/tools`, `factory/hooks` and `factory/cmd`, comments included, `_test.go` excluded, data and `.md` files excluded. With one cut point these leave no room for two numbers. The critic's 54 was 48 plus 6 data lines.

Replacement for 1 and 2, `forge/COORDINATOR.md:149`, from "the lines written are" to "before accept":
- B: "the lines written are the nonblank ones the branch adds in the files the `factory_code` row of `forge/budgets.json` counts, removed lines not subtracted (W-571PGG; command: builder.md); over 2x the estimate, before accept" (-17 bytes)
- A: "the lines written are the nonblank ones the branch adds less those it removes in the files the `factory_code` row of `forge/budgets.json` counts (command: builder.md); over 2x the estimate, before accept" (-35 bytes)

Replacement for `.claude/agents/builder.md:38`, from "writes in its report" to "W-571PGG), and" (B +206 bytes, A +199; `rules_worker` is 47293 of 50000):

```
writes in its report the card's nonblank code lines added and removed, counted by `git diff -U0 <the branch it was cut from>...HEAD -- 'factory/tools/*.go' 'factory/hooks/*.go' 'factory/cmd/*.go' ':!*_test.go' | grep -vE '^(\+\+\+|---) ' | grep -cE '^\+.*[^[:space:]]'` (`'^-.*[^[:space:]]'` for the removed; only added lines meet the estimate: W-571PGG), and
```

For A the last bracket ends "for the removed; added less removed meets the estimate), and".

**3. Fix before merge. `forge/CLOUD.md:13`: "never its own drafts" is wider than the rule it cites.** COORDINATOR:7: "Acceptance comes only from a tier above or with critic input". An Architect's draft that a critic has read can therefore be accepted. Read literally, the line leaves it pending for good, since no tier stands above. The bracket "those need critic input" points the other way. Likewise "accepts its workers' returns itself" does not say that critic input is still owed where Acceptance asks for it.

**4. Fix before merge. `forge/CLOUD.md:13`: the cause of the cited case is missing.** Retro e4563ded, Q3 (a), says the host's permission check refused `journal.py --event accept --by architect`, and that is why five tasks stayed RESULT PENDING. A session that follows the new line can meet the same refusal and finds no door. The line must not read as a reason to work around it.

**5. Fix before merge. `forge/CLOUD.md:13`: the case is not fully carried.** The retro is not in this tree; it stands on `origin/claude/tender-brown-izhd57`. "Three cloud sessions read this three ways" has no carrier in the text. I found the refusal in e4563ded and 22 accepts `--by architect` in retro a97e646a; I did not find a third reading. Name the third retro or use the text below.

Replacement for 3, 4 and 5, the whole line:

"- The session reads its role from its actual model, never from its task (COORDINATOR, Tiers and roles): on the Architect's model it is the Architect, on a Lead's track too. It accepts its workers' returns itself, `journal.py --event accept --by architect`, with critic input where COORDINATOR, Acceptance owes it, and never its own drafts without critic input. If the host's permission check refuses the call, do not work around it: the tasks stay pending and the pull request's text names them. (case: retro e4563ded, on branch `claude/tender-brown-izhd57`: the call was refused and five tasks stayed RESULT PENDING)"

The ruling's words are "never its own drafts"; "without critic input" is my reading of COORDINATOR:7, for the Architect to confirm.

**6. Fix before merge, small. `forge/CLOUD.md:17`, neighbour of the new line.** "a question to it is a work-list record `--for architect`" is now read by a session that the new line calls the Architect, and COORDINATOR:27 has that session take such records itself. Replace "and a question to it is" with "and a Lead's question to it is".

## Seam and class notes
- class completeness: axis "same rule in a second file" walked over COORDINATOR, CLAUDE.md, `.claude/agents`, `.claude/skills`, `forge/*.md`, `factory/RULES.md` and the owner's words: builder.md:38 is the only second text on what meets the estimate. Input axes walked: comments, blanks, data, tests, deletions, a merged base.
- W-573PGG (net smaller: accept without asking) agrees with both variants: builder.md keeps both numbers in the report. W-625LOQ says nothing on net or gross.
- COORDINATOR, Escalation: no conflict with the CLOUD.md line. Tiers and roles: "an Architect session doing a Lead's track" agrees with "never from its task".
- A changed builder.md is a role text: COORDINATOR, Acceptance asks for a live run before the item counts as verified.

Standing lines:
- tests: n/a, no code and no test in the diff
- probe: none -- docs only, no new behaviour
- DUPLICATION AND CONSISTENCY: finding 1. The CLOUD.md line repeats COORDINATOR by reference, which is acceptable for a start page.
- CODE QUALITY: none found: the diff has no code; no CR in the three files
- one road: fit -- no language, project or case enters a factory mechanism
- factory node: n/a, nothing under `factory/` changes
- otherwise: estimate `none` keeps its meaning; a removal-heavy diff is finding 1; a session on the Lead's or a lower model falls to COORDINATOR, Tiers and roles; a refused accept is finding 4
- VARIETY: finding 4 only; nothing else blocks or hands work to a person
- architecture: no AR-n invariant touched; none named in the commit
- ratchet: no row raised; `rules_coordinator` 63062 of 63187

replacement texts: 1, 2, 3-5, 6 re-read; not re-read: none

## Spot-checks
- 63062 of 63187 bytes: reproduced.
- The command prints a `factory_code` line: yes, 18877.
- rule_cuts: 0 fragments, 0 ids gone. refs: green.
- `factory/RULES.md` has no `estimate`: grep empty; control, the same grep for `universality` in that file, hits.
- rule-origins finds the rule by "A dispatch writing `factory/` code": those words are unchanged at COORDINATOR:149.
- Not checked: CI of the branch (no pull request yet).

## Trail
Read in /home/user/wt-r4/rule-texts: `git show af2974db`; forge/CLOUD.md whole; COORDINATOR Acceptance, Tiers and roles, Critic gate, Escalation, Package changes; size_ratchet.py whole; ratchets.py `files_of`, `base_of`; budgets.json; builder.md 30-45; owner-words W-571PGG, W-573PGG, W-625LOQ; retro 428b2ba2; retro e4563ded from its branch; "The size, point 9" of reviews/20261225-ceiling-words-code-review.md.

```
$ python -B forge/tools/size_ratchet.py            (exit 0)
rules_worker: 47293 bytes (ceiling 50000)
rules_coordinator: 63062 bytes (ceiling 63187)
factory_code: 18877 nonblank_lines (no ceiling: measured only)
$ python -B forge/tools/size_ratchet.py --base HEAD~1 | grep factory_code
factory_code: 18877 nonblank_lines (no ceiling: measured only)
$ the row's files counted at each commit (script over git show)
d89848e7^ d89848e7 row before 18838 after 18886 net 48
d89848e7^ f8f677a6 row before 18838 after 18877 net 39
$ the builder.md command over d89848e7^...d89848e7
65   (added)
17   (removed)
$ python -B forge/tools/rule_cuts.py --base origin/main
cuts: 0 fragments, 0 ids gone, 0 covered
$ python -B forge/tools/refs.py check
refs: green
```
