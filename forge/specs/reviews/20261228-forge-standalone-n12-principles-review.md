# Plan review of N12, general principles and the project's own (L-705ZSB, t-11291ZSB)

critic, on d03dbba4854c. "Spec" and "pages" are the two files of the draft.

verdict: fit_with_fixes -- built whole as written, every command of the DoD is green; no finding blocks, five texts change before the build

Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11291ZSB-1`, branch `main`. 606ecfd57 is commit 1 and 4f78ac99e commit 2, both as the draft has them. 6b6f6c391 holds fixes 1, 3 and 4. The builder may start from there.

## Findings (none blocks; all fixed before the build)

**1. The Russian original that "decides" stands in no file (pages, page 1, "How this file is read").** The page sends a doubt to "the text the owner approved". W-886ZSB holds only "Утверждаю девять", the table only the English. Seven of the nine lines name no other words, so a reader in doubt finds nothing. The Russian is in the chat message W-886ZSB answers (session 3ddd721b, 2026-12-27T20:33:33Z). The table gets a last section, no approved text changes: `## The nine in Russian, as the owner approved them`, copied by script; exact text: `git show 6b6f6c391 -- forge/specs/20261227-forge-standalone-principles-table.md`. Card, `owns`, add: "`forge/specs/20261227-forge-standalone-principles-table.md` (the last section, copied from the review's commit)".

**2. "Nothing else" is false (spec 3, last paragraph; the DoD line on `words.py check`).** Measured: about 30 lines of the output differ, and a builder would stop on them. Replace the paragraph:

> Output here, before and after both commits: `principle citations` 14, then 31 (23 after commit 1); one new line, `listed: general files cite principles that do not ship ...`, which names two places of `designer.md`, P13 and P31; the count in `general files cite <n> records` falls from 131 to 124; the `scope mismatch` rows of the old page move with their lines: 15 there before, 2 there and 14 on the project's page after (P34 names W-421HOU once more). No red line; `citations` stays 2852.

DoD line: "exit 0, no red line, and the differences section 3 names".

**3. T4 is green on the old code (spec 7).** It guards nothing this node adds. Replace:

> test: T4 `{OWN: "# own\nfrom 101\n", "forge/project/ROLES.md": "P20"}` -> 0, `1 principle citations`

It is red on the old code (0 citations) and green on the new.

**4. The date in the project page's head is wrong for texts of these days (pages, page 2, third point).** Texts of 28.12.2026 written before the landing cite P27 and P22 whole, yet fall after "the split of 27.12.2026". Replace the sentence:

> A text written before this page existed that cites P27 or P22 means both of its lines together.

**5. The card writes into `factory/` without what forge/COORDINATOR.md (Package changes) asks (spec 7, `given`).** Add to `given`: "`factory/RULES.md` whole (the report carries the pass by its headings; one pointer sentence in its head changes)". No `docs:` line is owed: `RULES.md` is outside `code.roots` of `product-docs.json`. Replace the estimate about the digest: "`RULES.md` is not in the package (`forge/factory-build.json`, `package`)".

replacement texts: 1 to 5 re-read; not re-read: none. 1, 3 and 4 were run in 6b6f6c391: all DoD commands green again.

## Verdict lines

- edges, the copy: fit -- script P: `general True own True 9 25`, `differ: [] P12 equal: True`; the nine equal the table word for word, the tails of P1 and P22 equal the old ones.
- edges, clauses of P22 and P27: fit -- compared by four-word runs: only words the table replaced have no home. In both homes stand "consequences of each option for the", "does not decide whether", "not the answer to one" and P22's tail, each with a different object; no clause twice.
- edges, heads: fit_with_fixes -- nothing of the old head lost; finding 4.
- premises: fit_with_fixes -- `rule_cuts.py` gives `cuts: 1 fragments, 0 ids gone, 1 covered`, no `unused:`, lowest share 0.74 (the draft said 0.7); finding 2.
- readers: fit -- own search below, no reader missed.
- forks: fit -- built as ruled.
- landing: fit -- commit 1 alone and commit 2 are green on every DoD command. After N8, simulated by its scan row in `refs.json`: the new page is scanned, `refs: green`.
- owns: fit -- the eleven changed files are the eleven of the card; fix 1 adds one.
- tests (Q5): fit_with_fixes -- on the old code T1, T2, T3 and T5 red, T4 green (finding 3); with the fix five red. The other 173 cases unchanged and green, 178 in all. Test lines 21 against 47 code lines added (the draft: 24 against 45); the branch adds none yet.
- class completeness (Q4): fit -- axis 1 walked: one reader of keys, one walk. General pages not walked (skills, `TESTING.md`, `CLOUD.md`, `AGENTS.md`, `siblings.md`) hold one citation, `session-retro` P18, which N10 drops.
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `principle_`, `P_FILES`, `P_CITE_RE`, `P_LINE_RE` over tools, hooks, board, mods, measure; clone ratchet ok.
- CODE QUALITY (Q7): none found: longest function 13 lines; lint, size, vulture ok.
- one road (Q12): fit -- the split is by file, no project name in code; universality ok.
- architecture and VARIETY (Q10): fit -- an unknown key is red with a door; an absent or empty project page is lawful.
- factory node: fit -- no behaviour of the package changes; `project differs:` and `free agent:` are answered, on any harness.
- ratchets (Q9): none raised; `ties.json` loses two rows.
- otherwise: fit -- tried: another project citing P2 (red, door); an empty page and N7's starter (green); a UTF-16 page (read); `P95` for a percentile (red, the door fits); `- **P102**:` (its own key red); general page absent while the project's holds the key (exit 1).

## Seam and class notes

- With the real general page and `forge_home` false, `words.py check` is red on W-431HOU, W-421HOU and W-886ZSB until N14 promotes them; the spec's "For later nodes" says so.

## Spot-checks

- Readers: `git grep PRINCIPLES` outside history gives the files of spec 5 and no other. Control: it finds the known `test_worklist.py`. `git grep -i "principle|принцип"` adds only prose that stays true.
- "`check` is the one caller": holds.
- Russian texts absent: `git grep "Код владеет данными"` finds two older plans, neither with the nine.

probe: none -- three calls of `mutate_once.py` were refused as `invalid` (I named the test file without `::name`), no mutant ran, and the cap counts invalid calls. In its place: the new rows run against the old `words.py` in a second clone, with only the constant `OWN_PRINCIPLES` added so that the file loads.

## Trail

- Read whole: both files of the draft, the table, the facts, `rule_cuts.py`, `rule-cuts.json`, `project.json`. In part: `words.py`, `test_words.py`, `carry.py`, `TESTING.md`, `rule-origins.md`, `COORDINATOR.md`, the frame's N rows, N7's starter, records W-884ZSB to W-887ZSB, W-421HOU, W-431HOU, W-859TFE, W-860TFE; the session's transcript for the Russian texts.
- Run on 4f78ac99e and 6b6f6c391: script P; `pytest forge/tests/test_words.py` (178 passed); `words.py check`; `rule_cuts.py`, `refs.py check`, `ties.py --home` with `--base d03dbba4854c`; `carry.py check`; `ci.py --only size,lint,suppress,product-docs`: exit 0 each. On 4f78ac99e also `rule_cuts.py --base 3ee54cb8d` and `ci.py --only universality,vulture,clone,worklist`: green.
- Not run: the full set, CI, crap, Go tests. `secrets` and `landing` print "not judged here".
