# Critic: the `docs:` line in the rules (t-11181ZSW, 27.12.2026)

Under review: `git diff b94ef4f4 5b4e3fec -- forge/COORDINATOR.md .claude/agents forge/rule-origins.md`. These files are unchanged up to HEAD 47f359c3.

## Verdict

- forge/COORDINATOR.md, Dispatch form line: fit_with_fixes -- narrower than the builder's and the critic's line; does not put the page in `owns:`; no answer for code with no map row; the Lead's own commits are missing (F1-F4)
- .claude/agents/builder.md line: fit_with_fixes -- can be followed on several commits, but a dispatch line with two pages, carried as ordered, is a miss (F5)
- .claude/agents/critic.md line: fit_with_fixes -- calls a correct second commit of a branch a finding (F6)
- forge/rule-origins.md, the nine moved cases: fit -- each under its rule's heading, each rule reads whole
- .claude/agents/designer.md, nothing added: fit -- a designer launches nobody; the Lead writes the header and, with F2, adds the page to `owns:`
- forge/CLOUD.md, nothing added: fit -- it holds only what differs on the cloud host, and this rule does not

Blocking: 0. All seven fixes belong to this round; the texts below hold them.

| edge | answer |
|---|---|
| E1 one form | holds for both forms against `DOCS`, `NONE`, `miss_of` and `dispatch.py` (`--docs` is printed as `docs: <text>`); the trigger differs (F1) |
| E2 many commits | builder: yes, one page; two pages fail (F5). Critic: contradicts the builder (F6) |
| E3 no map row | the tool and `dispatch.py` print it; the rule gives no answer (F3) |
| E4 no line | builder: a question before work, clear, shown live. A Lead who follows his own line can cause it (F1) |
| E5 moved cases | holds |

## Findings

**F1. forge/COORDINATOR.md:161 -- three texts, two triggers. Fix before merge, not blocking.**
The Lead owes the line when the dispatch "changes the product's behaviour". The builder and the critic ask for it on any product code, and `dispatch.py` prints its fact line on the same wide test. Input: a refactor of `factory/tools/free/entry.go`, no behaviour change. The Lead writes no line, by his rule; the builder returns a question before work, by his. A round is lost with everyone obeying. Fix: the Lead's trigger becomes product code; `docs: none -- <why>` serves the refactor.

**F2. forge/COORDINATOR.md:161 -- the page is not required in `owns:`. Fix before merge, not blocking.**
A builder writes only its `owns` (CLAUDE.md). Input: `docs: factory/docs/free-request.md -- ...` with owns `factory/tools/free/` only. The builder must ask, or edit beyond its owns. `docs_lines` does not check it. Both live prompts had the page in owns, so the runs could not show this. With the page in owns, `dispatch.py` also sees two tasks on one page.

**F3. forge/COORDINATOR.md:161 -- product code with no map row. Fix before merge, not blocking.**
"pages: `code.map`" is the only source named, and the map has two rows. `changes --since 2026-12-20` prints `factory/tools/host_adapter/ (38 commits)`, `journal/ (31)` and others as `not in the map`. A cold Lead finds no page and writes `none`; `changes` never counts that commit, so a new capability gets no page and no number shows it. The plan has the first card of a capability start its page by its `docs:` line.

**F4. forge/COORDINATOR.md:161 -- the Lead's and the Architect's own commits. Fix before merge, not blocking.**
The plan (section on upkeep) says a Lead or an Architect who commits a product change writes the line the same way. No rule file says it, and `changes` counts those commits too.

**F5. .claude/agents/builder.md:16 -- the dispatch's line carried whole. Fix before merge, not blocking.**
The message line "begins with that line". Input: a dispatch naming two pages, commit 1 edits the first, commit 2 the second. `miss_of` on commit 1: `docs: names factory/README.md, not edited`. A line naming only the page this commit edits passes. The sentence also opens with "a commit ... also edits the page" and takes it back at its end with "when it edits no page"; saying which commit edits the page removes the doubt.

**F6. .claude/agents/critic.md:22 -- `docs: none` judged per commit. Fix before merge, not blocking.**
Input: commit 1 changes the code and the page; commit 2 finishes the visible change and says `docs: none -- the page tells it since the first commit`. The builder's line orders that and `changes` counts it good. The critic's line makes it a finding, since a person sees a change. The ruling's sense is a visible change that no page tells. "Its `docs:` line" also does not say where the critic finds the line: in the commit messages.

**F7. forge/COORDINATOR.md:161 -- two claims of the closing brackets. Fix before merge, not blocking.**
(a) "`product_docs.py changes` counts the misses" claims more than the body checks. The seeded branch `live/docs-critic-none` leaves a false page sentence behind a false `docs: none`, and `changes` prints `good 1 of 1`. It is a detector, not a count of all misses. (b) "16 files changed and no page" did not reproduce: no commit or branch of t-11169JHC is on origin; specs and one journal question only name it. Its carrier here is the Architect's ruling, so the text says whose count it is.

## Replacement texts

Applied together: rules_worker 49984 -> 49927 (ceiling 50000), rules_coordinator 63150 -> 63184 (ceiling 63187).

R1, forge/COORDINATOR.md:161, 333 -> 472 bytes (F1-F4, F7):

```text
- A builder dispatch on product code (`code` of `forge/product-docs.json`) carries `docs: <page path> -- <what changes on it>`, the page also in `owns:`, or `docs: none -- <why no page changes>` (`dispatch.py new --docs`; pages: `code.map`; no row: the page that tells of it or a new one, else `none`). Your own commit on it edits the page and carries the line too. (discipline; detector: `product_docs.py changes`) (case: t-11169JHC, Architect's count: 16 files, no page)
```

R2, .claude/agents/builder.md:16, 343 -> 382 bytes (F5):

```text
- Product code (`code` of `forge/product-docs.json`): the commit that changes what the dispatch's `docs:` page should say edits that page (no false sentence, say less). Every commit on it has a message line `docs: <pages it edits> -- <what changes>` or `docs: none -- <why it edits none>`. A dispatch on it with no `docs:` line has a silent edge, answer (2): a question before work.
```

R3, .claude/agents/critic.md:22, 180 -> 221 bytes (F6):

```text
- A diff on product code: the pages its commits' `docs:` lines name are read against the whole diff; a sentence now false, a commit with no line, or `docs: none` over a change a person sees and no page tells is a finding.
```

R4, the bytes for R1 (-105): cut from the end of the first line of Dispatch form (forge/COORDINATOR.md:160) the case below, and add this line to forge/rule-origins.md as the first note under `## forge/COORDINATOR.md::Dispatch form`:

```text
- "A dispatch carries header lines" (case: dev1.jsonl:1855, a builder dispatch the old manifest gate refused for a missing `designer:` line)
```

R5, the bytes for R2 and R3 (-137): cut the case from .claude/agents/critic.md:24 (`(Q9)` stays), and add this line to forge/rule-origins.md under `## .claude/agents/critic.md::Critic`, after "A new function over about":

```text
- "A diff adding or raising" (case: review t-836 at 4d761605d, in the title of the old SIBLING_MAP axis 18: a raise in the diff that adds the site was green in-tree)
```

replacement texts: R1-R5 re-read; not re-read: none. Traced: one page in one commit; one page, second commit `none`; two pages in two commits; a refactor; a dispatch saying `none`; a dispatch with no line; code with no map row. Applied in a scratch clone: `size_ratchet.py` exit 0, `rule_cuts.py` 0 fragments cut and 0 ids gone, `refs.py check` green.

## Standing questions

- Spec fit (Q1): fit_with_fixes -- the ruling's form, same-branch edit, question and finding are there; F1, F6.
- Silent points (Q2): fit_with_fixes -- F2, F3. The Lead's one difference, the page edited in the commit, is right: `changes` reads commit by commit.
- Seams (Q3): fit -- lines are added and local, nothing reordered.
- class completeness: surface = who writes or reads the line: dispatch, builder commit, coordinator commit (F4), critic, tool. Neighbour: `.claude/skills/product-docs/SKILL.md` on `w/product-docs-part2`, procedure C, has F1's trigger ("a dispatch that changes the product") and F5's "copies the line"; its owner is this Lead, in the second pull request, with the words of R1 and R2. `forge/budgets.json` still globs `factory/hooks`; it matches no file, no change needed.
- Tests (Q5): fit -- rule text, no test owed.
- DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- the form stands in three role files because each role reads its own; no fourth rule home (grep `docs:` over forge/*.md, .claude, CLAUDE.md, factory/RULES.md: those three lines). The inconsistency is F1.
- CODE QUALITY (Q7): none found: the diff holds no code. The shortened count command in builder.md gives the same number: `git ls-files 'factory/hooks/*'` is empty, control `factory/tools/free` 35 Go files.
- Hygiene (Q8): fit -- no package file in the diff. Ratchets (Q9): fit -- no row added or raised.
- Architecture (Q10): fit -- no AR-n touched. VARIETY: fit_with_fixes -- F1 and F3 are the values that stop a stage or fall to a silent default.
- Judgment and code (Q11): fit -- the roles judge a page's truth, code only counts; no gate, no hook, as ruled.
- One road (Q12): fit -- product paths come from the data file; no project or language is named.
- Factory node: n/a -- no factory file in the diff.
- otherwise: fit_with_fixes -- page or `none`: tried code with no row (F3), a page outside owns (F2), two pages (F5); line or no line: tried a refactor (F1). A page another open task holds: `dispatch.py` refuses the owns and "a shared file has one writer" settles it. Data file unreadable: `dispatch.py` prints `not judged` and goes on.

## Spot-checks

- Live runs: `changes --since 5b4e3fec --ref live/docs-given` prints `good 1 of 1`; commit a97fe825 holds page, code and line as the README says. Not covered by any run: several commits, two pages, no map row.
- `miss_of` on 13 messages: the page form and the `none` form pass; `none` with no reason, a line in a bullet, a line in backticks and a named page not edited are misses. "A message line" in R2 keeps the line start; the live builder wrote it so.
- Nine moved cases: a script matched each rule's opening words to its heading in the rule file and in rule-origins.md, 9 of 9; no note is doubled.

probe: none -- rule text, no new behaviour in code

## Trail

Read: the `given:` files (the plan by its upkeep and `docs:` passages), forge/tools/dispatch.py (`docs_map`, `docs_lines`, `header`), the dispatch spec of the line, designer.md, forge/CLOUD.md, the product-docs skill on `w/product-docs-part2`.
Run: the DoD diff; `rule_cuts.py --base b94ef4f4` -> `cuts: 0 fragments, 0 ids gone, 0 covered`; `refs.py check` -> `refs: green`; `product_docs.py changes` on three ranges; the byte count, `size_ratchet.py`, `rule_cuts.py` and `refs.py check` on the scratch clone with R1-R5.
