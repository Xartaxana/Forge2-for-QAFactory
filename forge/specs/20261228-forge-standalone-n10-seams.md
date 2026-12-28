# N10 in two drafts: seams ruled before they start (L-705ZSB)

Ruled by the Lead, 28.12.2026, until the owner's word. N10 is cut in two because its files are 117 KB of rules.

| | N10a, roles | N10b, skills |
| --- | --- | --- |
| Files | `CLAUDE.md`, `AGENTS.md`, `.claude/agents/*.md`, `.codex/agents/*`, `forge/project/ROLES.md` (whole) | `.claude/skills/*/SKILL.md` |
| Draft | `...-n10a-roles-spec.md`, `...-n10a-roles-texts.md` | `...-n10b-skills-spec.md`, `...-n10b-skills-texts.md` |
| Sections of `forge/rule-origins.md` | the headings of its own files | the headings of its own files |
| A line that exists only for the product (R1) | `forge/project/ROLES.md`, one heading per role; a worker line of `CLAUDE.md` under the heading `Worker duties` | `forge/project/PAGES.md` (N9), under `## <skill>, <its heading>`; the skill sends there in a few words, "where it exists" |

1. Landing: N9, then N10a, then N10b, each one commit of its own by its own script. A script stops when the page it adds to is absent.
2. The classes are applied as N9 applies them (its spec, sections 2 and 8, and its texts file): R1 to R11, ids of retros, tasks and pull requests as R11 (N9's F3), `W-` and `D-` ids stay. The same line in two files gets the same words: line 4 of `forge/COORDINATOR.md` and its twin in `CLAUDE.md`.
3. The script is N9's, with its own lists; its page blocks keep N9's marks. No second form.
4. A path a new project lacks stands without backticks in a general page, as in N9 (`refs.py::path_findings`).
5. Bytes. `rules_worker` (50,000) counts `CLAUDE.md`, `.claude/agents/*.md` and, after N8, `forge/project/ROLES.md`: 49,954 on 28.12.2026. The sum after N10a stays under the ceiling at home, and the general files alone leave room for N7's starter of `ROLES.md`. `AGENTS.md`: 1,024. Skills have no row; 40 lines of them are over 200 characters today, and N10b adds none.
6. Skills are not walked by `words.py`. `rule_cuts.py` does walk them (`forge/rule-cuts.json`, `files`; corrected 28.12.2026, N10b's designer found the first text of this line false), so N10b's commit owes its `rule-reworded:` lines.
7. "The frame" as a word for this project's frame spec becomes "where the project has a frame spec", in idea-goal, `designer.md` and `critic.md` alike (N10b's F3).
8. Forks go back as questions, never decided in a draft. A new page is not born in N10.
