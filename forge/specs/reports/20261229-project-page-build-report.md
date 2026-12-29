# Build report: the page on making the forge follow a project's ways (t-11514ZSB)

## Result

- DONE: the new page `forge/docs/project.md` (130 lines, about 97 not blank; the dispatch asked about 90).
- DONE: one link to it at the end of `forge/docs/README.md`.
- Branch `w/t-11514ZSB`, two commits, not pushed. Mechanism paths touched: none.

## dispatch check

1. Claims. "checks.md and roles.md hold some answers": holds (checks.md "In CI", "The price of a mechanism"; roles.md
   "Your project's own lines for a role"). "Branch cut at fc50d3d4b": holds (`git log`). "An update neither loses the
   change nor hides the release's new text": holds, with a limit: for a file not joined by lines the new text is not put
   into the project; the plan shows up to 40 lines of difference and a command for all of it.
2. Parts. fit, with two silent edges. (a) No rule line found on which wins when a project line contradicts a forge line
   (grep "overrid|wins|precedence" over CLAUDE.md, forge/COORDINATOR.md, .claude/agents, forge/BOOT.md of the installed
   project; control: it hits "the repository's content overrides chat history"). Settled as: the page says to change the
   forge's line, and claims no winner. (b) "Keys likely to be touched" is my choice of eight.
3. Outside owns: none needed for the page. One sibling sentence, see "Needed from integration".
4. Mechanism: not printed; none touched.

## claim -> source -> its words

"run" means a command in a project made by the installer from a release built at the branch base.

| Claim on the page | Source | Its words |
|---|---|---|
| four files under forge/project/ | run: `ls forge/project` | `COORDINATOR.md PRINCIPLES.md ROLES.md project.json` |
| an update leaves them and BOOT.md | install.md "What stays yours"; run: update diff | "Your own files, `forge/project/`, `forge/BOOT.md`"; 5 files changed, none of them |
| BOOT.md shown at session start | run: session_start.py | printed `# BOOT: what this project builds, how and why` |
| angle brackets, board_areas texts | run: the delivered files | `<One heading per duty, one line per rule>`; `Goal: write it in forge/project/project.json` |
| principles numbered from 101 | delivered PRINCIPLES.md | "The project numbers its own from 101" |
| role section goes into the launch text | run: dispatch.py new | `role rules: forge/project/ROLES.md, "## builder"` and the line |
| Worker duties and coordinator page are read by rule | roles.md; delivered COORDINATOR.md | "not printed; the worker rules send agents to read them" |
| new session after a change | run: installer's closing line | "an open session keeps the rules it has read" |
| rule-cuts red, push refused | run: rule_cuts.py, git push | `new: CLAUDE.md::Worker%20duties cut "critic review about 1800 words;"`; `pre-push: refused` |
| the rule-cut line passes | run: words.py add, amend, push | push succeeded |
| the session records the words | rule; the command words.py add was run by hand | "words.py ... add <file> the ONE writer" |
| code does not judge a rewording | run: 500 -> 300 passed `rule-reworded` | `cuts: 1 fragments, 0 ids gone, 1 covered`, exit 0 |
| update keeps a changed line, others come in | run: update to a made-up newer release | `by lines: CLAUDE.md: 1 lines come, 0 are yours` |
| same line stops, shows three | run | `waits: CLAUDE.md, line 12` / yours / delivered / the release's |
| does not come, delivered holds the page | run: --keep-mine --write | `does not come: CLAUDE.md: ...`; delivered copy holds 700 words |
| other file stays, difference shown | run | `yours, the new version is not in: .claude/skills/evidence/SKILL.md` |
| which pages are by lines | run: forge/manifest.json | CLAUDE.md, the five role pages, COORDINATOR.md, 2 of 8 skills, others |
| null and [] | run; project.py `_fault` | "null is not legal: ...; write [] for none" |
| meanings of the keys | project.py `KEYS`; product-docs skill; road.md | "folders outside the repository no agent writes to"; "While `docs_data` is `null` the tool judges nothing" |
| twin file rows come after | project.py docstring of `rows` | "The general table with the project's rows after its own" |
| own check and mechanism row | run: ci-jobs.json without and with mechanisms.json | `new: mechanism::ci:my-check no complete row`; gone with the row |
| own limit, higher ceiling, commit line | run: budgets.json twin | `rules_worker ceiling 50000 -> 70000 needs ratchet-raise`; exit 0 with the line |
| principle refusals | run: words.py check | `P101 stands twice`; `P102 no such principle` |
| each row of "See your mistake" | run, one break each | quoted lines; `## Builder`: 0 `role rules:` lines (with `## builder`: printed) |
| start line, commit, push | run | `project data: ... first_task`; `pre-commit: refused` (broken JSON); `WARN` then `FAIL project` at push |
| GitHub job `project` | checks.md "In CI"; forge/ci-jobs.json | `project.py check`; not run on GitHub |
| a lost path stays green | run; project.py `check` | "a lost path is red at the forge's home only" |

## Not established

- protected_roots, docs_data, product_design, board_areas, journal_tokens, spend: their effect was not run here.
- No agent session was run: that a session records the words and writes the commit line is a rule.
- Nothing was run on GitHub or under Codex.

## Findings

- A fresh project prints five `not there:` lines from `project.py check` (baselines, specs, archive, logs, remote.json).
- A line removed from ROLES.md was not a cut for `rule_cuts.py`: it was paired with a line of forge/calibration.md.
- `rule-reworded` passed a changed number (500 words to 300).
- A mistyped role heading is dropped with no message from `dispatch.py new`.

## Needed from integration

`forge/docs/checks.md`, "In CI": the line "- `project`: a wrong key or path in `forge/project/project.json`." is wider
than the code for a project: a lost path is printed and stays green. Proposed:
"- `project`: a wrong key or value in `forge/project/project.json`."

## Deviations and hygiene

- 130 lines against "about 90": the tables and the code blocks that edges 2 to 6 ask for.
- `similar: n/a -- no code`. Related texts: grep `forge/project|project\.json` over forge/docs: checks.md, roles.md,
  install.md, road.md, spend.md, board.md and others; the page links them and does not repeat them.
- `friction: n/a -- no tool a role calls`. `carry: skipped -- no ledger row`.
- Breaks of the scratch project's JSON were made with `sed` expressions that hold backslashes; no repository file.
- Needed beyond the given files: checks.md, roles.md, dispatch.py, size_ratchet.py, rule_cuts.py, page_merge.py,
  install_joins.py, release_manifest.py, words.py.
- No record id of this repository is on the page. Ids printed by the trial are written `W-<n>`.

## Verification after the last commit

- `git diff --quiet HEAD -- forge/docs/project.md && git rev-parse HEAD:forge/docs/project.md`:
  `004906f6f10f5050dd64f99a0707415b1a347f56`, exit 0.
- `python -B forge/tools/product_docs.py blocks`: `blocks: 5 compared, 0 different`, exit 0.
- `python -B forge/tools/ci.py --local --head HEAD`: exit 0, 15 `ok` lines, no `FAIL`. Jobs marked local false not run.
- A release built at the first of the two commits holds `forge/docs/project.md`, and the page's anchor links resolve
  in a project installed from it.
