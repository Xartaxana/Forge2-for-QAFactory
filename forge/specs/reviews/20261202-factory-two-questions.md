# Review t-9215: the two factory questions, forms as defaults (commit 5635ba7, w/t-9215)

RULES defaults line: blocker -- it sends the person's word to "project knowledge", a store factory/RULES.md does not define, beside the answer registry the next line gives one writer, and it says "no change of the package" where "Closed variety lives in data" makes a new project's value a row of the package table (F1); it is also silent on a form the project already keeps but the person never named (F2)
RULES two-questions line: blocker -- two of its three node kinds (a card, a dispatch that writes `factory/`) are written by readers who never meet factory/RULES.md (F3); asking for answers per path "it names", the free-agent one included, makes nodes carry boilerplate (F4); "names what it buys" goes past W-315 (F5)
RULES start-load line: fit -- W-307 stated: a project's own texts are outside the sum and never cut, and the factory's own texts are still capped and still pay as before
critic verdict line: fit_with_fixes -- it holds the two answers on both gates, but "Factory work" does not name the RULES term "factory node", and it copies the per-path granularity of F4 (F6)
critic One road clause: fit -- W-317 stated; the earlier blocking text is kept word for word, and only a scope clause is added at the end
designer line: fit_with_fixes -- it copies the per-path granularity of F4; the fork exit is right (F6)
commit message: fit_with_fixes -- a new duty for future sessions with none of the lines from COORDINATOR "Cost of a mechanism" (F7)
class completeness: axis 1 (one road for one action) walked: the rule's home is factory/RULES.md and the critic and designer lines cite it, but both copy the five-noun list, so the F4 fix has to land in all three; a second store for the person's word (F1) is an axis-1 defect of the text; the neighbours walked were the three bullets before it in the same section, the start-load bullet, P2/P13/P16/P19/P31 and COORDINATOR Package changes and Dispatch form
probe: none -- rule text only, no new behaviour in code
failure_class: spec (F3: COORDINATOR.md was not in the change's files) and capability (F1, F2, F4, F5)

## Findings

F1 (blocks). factory/RULES.md, the defaults bullet: "is stored in project knowledge with its source and followed ... with no change of the package". Grep for `project knowledge|answer registry` over factory/RULES.md finds "project knowledge" only on this new line. The positive control "answer registry" hits the next bullet up ("a fact only a person's answer can give lives in the answer registry, which has one writer"). The person's word about a form is exactly that kind of fact. So a builder who amends C3-5 (L-114) can read this as a second store and a second writer. "Closed variety lives in data" says "a new project's value becomes a row" (of the package's one table), and that contradicts "no change of the package". Failure: a weaker builder adds a bug-format row to the package table for one project, or writes a new store.

F2 (blocks, the decision is the tier above's). The owner said "keep them until the user said otherwise". The two-questions line lists "the performer finds it" as a road. The defaults line names only the person's word. Example: the repo has a bug template and the person never mentioned it. One model sticks to the factory default against the project's visible way, which is worse than a free agent. Another asks for confirmation of every adopted practice, which means too many questions (Q-e). The open-variety bullet ("asks the person only for what it cannot find") points to adopting it. Recommendation: a form the project already keeps counts as its way and is followed, and only a contradiction with testing logic is asked. This adds to W-314, so it is a fork for the Lead or the owner.

F3 (blocks). Readers. COORDINATOR Package changes: "Edits to plans, specs and other forge documents pass without it". Cards and spec edits are forge documents, so their authors never pass factory/RULES.md. The `given` rule names only builder and critic tasks, and a designer is not given factory/RULES.md. The designer line restates the content, so designers are covered. The Lead and the Architect, who write cards and dispatches, are not: the five-point checklist, the Dispatch form header and dispatch.py `NAMES` (task..duties) hold no field for the answers. builder.md reads RULES.md, but nothing says the builder returns a dispatch that lacks the answers. The critic catches a missing answer after the work, never at dispatch time.

F4 (blocks). Granularity and boilerplate. W-315: "надо добавить этот вопрос как обязательный для каждого узла новой фабрики. И вопрос «а не хуже ли справится фабрика чем свободный агент?»" -- both questions are asked per node. The line asks for both "for each path, format, list, order and limit it names". A card names dozens of the package's own paths (its scripts, its tests), the project cannot differ on them, and asking the free-agent question per path is dead text. Nothing allows `n/a`, and the critic line blocks "a missing answer".

F5 (fix before merge). Over-reach. The owner's words have no clause like "a mechanism the free agent does not need names what it buys". "A yes is not accepted" is a fair reading of W-314 ("наша фабрика получится не сможет" names it as the defect), so it is kept.

F6 (fix before merge). critic.md "Factory work" and the designer line: one term, and the granularity follows F4 (axis 1).

F7 (fix before merge). The commit adds a duty for future sessions, which COORDINATOR "Recognition" treats as a mechanism, yet it names no outcome, no run where the absence hurt (`none -- prediction` would do), no cost per use, no registered detector and nothing that stops it from being skipped.

## fixes
- factory/RULES.md, defaults bullet, replace "is stored in project knowledge with its source" with "is stored where a person's answers live (the answer registry, Every config key has a default) with its source, read over the package's default row" (blocks; F1).
- factory/RULES.md, defaults bullet, after "with no change of the package." add, if the tier above accepts F2: "A form the project already keeps, found by the performer, is its way and is followed; only a way that contradicts testing logic is asked." (blocks; F2)
- forge/COORDINATOR.md, Package changes, the `given` bullet: append "; a designer task drafting a factory node carries `factory/RULES.md`, and a card or a dispatch writing `factory/` carries its `project differs:` and `free agent:` answers (factory/RULES.md, Universality across projects)" (blocks; F3; about 200 bytes, and rules_coordinator has 374 bytes of headroom).
- factory/RULES.md, two-questions bullet: "answers two questions in its own text, for each path, format, list, order and limit it names: `project differs:`" becomes "answers two questions in its own text: `project differs:` for each path, format, list, order and limit it fixes or changes that a project can hold another way (`n/a -- package-internal` for the package's own paths)"; and "`free agent:` would the factory" becomes "`free agent:` once per node: would the factory" (blocks; F4).
- factory/RULES.md, two-questions bullet: delete ", and a mechanism the free agent does not need names what it buys" (F5).
- .claude/agents/critic.md, Factory work line: "every path, format, list, order and limit the node names carries its `project differs:` and `free agent:` answers" becomes "a factory node carries its `project differs:` and `free agent:` answers as factory/RULES.md (Universality across projects) asks"; .claude/agents/designer.md, the same replacement of "for each path, format, list, order and limit it names" with "as factory/RULES.md (Universality across projects) asks" (F6; this shrinks rules_worker, which has 620 bytes of headroom).
- the commit message: add the cost-of-a-mechanism lines: outcome (forms stay the project's to set); absence: `none -- prediction` (L-114 inventory); cost: two lines per node, paid by the designer and the critic; detector and skip-stopper: the critic verdict line, on discipline, detector: none yet (F7).

## Answers
Q-a: contradictions: F1 against "Every config key has a default" and "Closed variety lives in data"; F2 against the open-variety bullet. The new bullets cite W-314 but not W-317, so a RULES reader still has to square them with P31's "no exceptions for projects"; adding W-317 to the defaults bullet's case would close that. P2 agrees. P13 agrees (the person's word passes). P16/P19: adapting after "no e2e" skips rung 2; W-314 is a later and specific word of the owner and P13 lets it pass, so this is not a conflict. The One road clause narrows the line by W-317, and its blocking text is unchanged.
Q-b: met by the critic (critic.md, plus RULES given on factory/), the designer (designer.md) and the builder (builder.md reads RULES whole). Not met by the Lead or the Architect writing cards and dispatches (COORDINATOR Package changes exempts specs; no checklist item; no dispatch.py field). See F3.
Q-c: vague: "testing logic" (fair enough, with the e2e example); "returns the node" (to whom, by whom: say it is returned to its author and the critic blocks it); "each ... it names" (F4); "Factory work" (F6). The road list for `project differs:` is concrete enough to act on.
Q-d: over-reach, F5. Granularity over-reach, F4 (W-315 "для каждого узла" against "for each path ... it names"). Dropped: nothing from W-314 (default, the word kept, question with reason, adapt after confirmation, all present). The W-307 clause "проект вообще ничего про это знать не должен" is carried by the generalised "never binds a project's own texts or work".
Q-e: both risks are open: too many questions (F2: practice the person did not name) and boilerplate (F4). The guard that is present: only a contradiction with testing logic is asked.
D1: met in content; F1/F2 must be fixed first.
D2: met (contents and the absent answer named); F3 and F4.
D3: met.
D4: met; F6.
D5: met; F6.
D6: met -- Cyrillic 0 in factory/RULES.md; words check rc 0; refs green rc 0; size_ratchet rc 0; CRLF kept (101 CRLF of 101 LF).

## Trail
- `git diff 5635ba7~1 5635ba7 -- factory/RULES.md .claude/agents/critic.md .claude/agents/designer.md` (3 files, +6 -2); `git log -1 --format=%B 5635ba7`.
- `words.py show` W-307, W-314, W-315, W-316, W-317, W-318.
- Read: forge/COORDINATOR.md Package changes and Dispatch form; Cost of a mechanism; forge/siblings.md; grep of PRINCIPLES P2/P13/P16/P19/P31; dispatch.py NAMES; builder.md line on RULES; architect.md.
- D6: `python -B forge/tools/words.py --root C:/QAFactory/forge2-wt/t-9215 check` -> "299 citations / 9 principle citations / listed: .claude/agents/critic.md:14: W-315 scope mismatch (record scope: factory), named by the lead: for the owner / listed: .claude/agents/designer.md:19: (same)", rc=0.
- `python -B forge/tools/refs.py --root ... check` -> "... legacy rows not judged against a base / refs: green", rc=0.
- `python -B forge/tools/size_ratchet.py --root ...` -> "rules_worker: 44436 bytes (ceiling 45056) / rules_coordinator: 56970 bytes (ceiling 57344) / ... raises not judged: no base", rc=0.
- Cyrillic count `[\u0400-\u04FF]` in factory/RULES.md: 0; bytes: 101 CRLF, 101 LF.
