# Re-review t-9216: the fix round of t-9215 (5635ba7..b771c48, w/t-9215)

F1: fixed -- factory/RULES.md defaults bullet: "stored in project knowledge with its source" is now "stored where a person's answers live (the answer registry, Every config key has a default) with its source, read over the package's default row", word for word as prescribed; "project knowledge" no longer appears in the file (the road list changed too, see point 3); "with no change of the package" now agrees with "Closed variety lives in data", because the word lives in the registry, not in a package row
F2: fixed -- factory/RULES.md defaults bullet, after "with no change of the package.": the prescribed sentence with one addition, "without a question" (see point 3); the fork is closed by W-308, cited in the case
F3: fixed -- forge/COORDINATOR.md Package changes, the `given` bullet: the prescribed append, verbatim; the case gains "; W-315" (see point 3)
F4: fixed -- factory/RULES.md two-questions bullet: `project differs:` is now scoped to "each path, format, list, order and limit it fixes or changes that a project can hold another way (`n/a -- package-internal` for the package's own paths)"; `free agent:` is now "once per node", verbatim
F5: fixed -- factory/RULES.md two-questions bullet: ", and a mechanism the free agent does not need names what it buys" is deleted; "a yes is not accepted" stays
F6: fixed -- .claude/agents/critic.md: the line opens "A factory node" and cites "as factory/RULES.md (Universality across projects) asks"; .claude/agents/designer.md: the same replacement; the five-noun list is gone from both, so the rule lives only in RULES (axis 1)
F7: fixed -- d186a97 message, "F7 the cost of the mechanism": protects, origin `none -- prediction` (L-114), cost (two answers per node, paid by the author and the critic), detector (the critic's verdict line, none yet in code), skip (on discipline, with the gap named: a node that never reaches a critic)

fix round: fit -- every `fixes` entry is applied as written; the four additions are in the verdict's spirit or carry an owner's word; no line contradicts its section; the mechanical checks are green
class completeness: axis 1 (the rule has one home) walked: factory/RULES.md holds the content, and critic.md, designer.md and COORDINATOR Package changes cite it without copying; neighbours walked: the open-variety, closed-variety and config-default bullets of "Universality across projects", the first bullet of COORDINATOR Package changes
probe: none -- rule text only, no new behaviour in code

## Point 2: W-308 and the added sentence
Yes, with one reading. W-308 (scope factory; asked: "'at most ten questions' against 'ask about every found instruction'"): "не про каждую, а про те что противоречат нашим." ("not about every one, only about those that contradict ours"). The sentence: "A form the project already keeps, found by the performer, is its way and is followed without a question; only a way that contradicts testing logic is asked." "Not about every one" carries "followed without a question". "Those that contradict ours" carries "only a way that contradicts testing logic is asked". The rule narrows "ours" to testing logic. That narrowing is right, because by W-314 the factory's forms are defaults, so a project's other template does not contradict "ours". W-308 was given about instructions found at adoption (L-113), and the sentence applies it to forms in general, which is the same act (something found in the project, asked about or not). Its `open` field still names the adoption amendment as its executor, so citing it here does not close that.

## Point 3: clauses no fixes entry asked for
- "without a question" in the F2 sentence -- source W-308 ("не про каждую"); in the verdict's spirit (F2 named "too many questions" as the risk).
- defaults bullet case now "W-314, W-308, W-317" -- W-308 closes F2; W-317 was the verdict's Q-a suggestion; in the verdict's spirit. Side effect: words check now lists "factory/RULES.md:78: W-317 scope mismatch (record scope: forge)". It is listed, rc 0, "named by the lead: for the owner", so it is not a finding of this round.
- "returns the node to its author" -- the verdict's Q-c; in the verdict's spirit.
- road list "the person's answer in the registry" instead of "a project-knowledge row" -- follows F1 (one store); in the verdict's spirit. With "the person's word" beside it, the list now names an onboarding answer and a later word as two roads into the one store. That is consistent, not a second store.
- critic.md One road: "(one example of many: project knowledge reaches ...)" -- W-321 ("это пример. мест где однообразное действие можно имплементировать по разному куча"), carried word for word in meaning; new wording, but owner's; not new logic. Its case line still ends "W-317" and does not add W-321. The verdict owes nothing here, because W-321 is a correction of the W-317 clause, not a new rule; the Lead may add it as a citation.
- COORDINATOR case "; W-315" -- the source of the two answers; in the verdict's spirit (words check lists it as a scope mismatch, rc 0, for the owner).
None is new logic.

## Point 4: contradictions inside the files
None found. RULES "Universality across projects": the open-variety bullet ("asks the person only for what it cannot find") now agrees with the F2 sentence, and "Every config key has a default" (one registry, one writer, config first, registry second) agrees with the F1 store and "read over the package's default row". "Closed variety lives in data" covers closed value sets, and a person's form word is not one. "Never a silent adoption" binds only a way that contradicts testing logic, so it does not clash with "followed without a question". The F2 sentence's tail "only a way that contradicts testing logic is asked" says again what the next sentence spells out. That is a redundancy, not a contradiction. COORDINATOR Package changes: the first bullet ("Edits to plans, specs and other forge documents pass without it") exempts forge documents from the heading-by-heading pass, and the new clause asks only for the two answers on a card or a dispatch. That is a narrower, explicit duty, not a contradiction.

## Point 5: mechanical
- words check -> "302 citations / 9 principle citations / listed: critic.md:14 W-315 ..., designer.md:19 W-315 ..., COORDINATOR.md:156 W-315 ..., RULES.md:78 W-317 scope mismatch (record scope: forge), named by the lead: for the owner"; rc=0.
- refs check -> "COORDINATOR.md:130: not judged: outside the repository: /F / legacy rows not judged against a base / refs: green"; rc=0.
- size_ratchet -> "rules_worker: 44363 bytes (ceiling 45056) / rules_coordinator: 57196 bytes (ceiling 57344) / ... raises not judged: no base / tests: 6319 lines, product: 10344 lines (ratio 0.61)"; rc=0. rules_coordinator headroom is now 148 bytes.
- factory/RULES.md: Cyrillic `[\u0400-\u04FF]` 0; 101 CRLF of 101 LF (kept).

## Trail
- Read: forge/specs/reviews/20261202-factory-two-questions.md (whole); worktree factory/RULES.md, the "Universality across projects" section.
- `git -C C:/QAFactory/forge2-wt/t-9215 log --format=%B 5635ba7..b771c48`; `git diff 5635ba7 b771c48 -- factory/RULES.md .claude/agents/critic.md .claude/agents/designer.md forge/COORDINATOR.md` (4 files, 5 lines changed).
- `words.py --root C:/QAFactory/forge2-repo show W-308`, `show W-321` (both rc 0).
- The commands of point 5, and a python byte count for Cyrillic and CRLF.
