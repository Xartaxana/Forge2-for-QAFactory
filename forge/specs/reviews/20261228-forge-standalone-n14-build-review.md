# Build review of N14 and the reminder fix (t-11356ZSB, critic)

Reviewed: c1de4af6b against 60961c0cf (bb79ef0e5, 2292f2a3e, 189ff7f76), 16 files.

n14-build: fit_with_fixes -- the plan's tables hold on every row run; three findings, none blocks the merge
reminder-fix: fit_with_fixes -- F2
failure_class: none (no blocker)

## Findings

Blocking: none. One patch, run, holds all three: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11356ZSB-2/fixes.patch` (applies to c1de4af6b, 5 files).

**F1, does not block the merge; owed before a release. `forge/tools/refs.py:498`, `scan_findings`: silent on a page of the project, and one of three key kinds only.** Outside the home:

| Input | Base | Head |
| --- | --- | --- |
| the project's own `.claude/skills/own/SKILL.md` (or `forge/own.md`, or its line in `CLAUDE.md`) cites `B99`, no such card | red | `refs: green`, nothing said |
| `forge/COORDINATOR.md` gets `see plan 3.2` at home (green there); the project has its own `plan_page` | no such key | red in a page the project does not write |
| the same page gets `see L-705ZSB` (green at home) | red | red |

Rows 2 and 3 are the class of the plan review's F2. They are latent: no shipped page holds such a key today. Row 1 is live: a page is the forge's until `project_files` names it. Replacement:

```python
        hits = key_findings(ctx, rel, ratchets.text_file(ctx.root, rel))
        if shipped(own, rel) and any(h[0] != "line" for h in hits):
            hits = [h for h in hits if h[0] == "line"]
            ctx.notes.append("%s: keys not judged: a file of the forge (a page of your own: name it in project_files)" % rel)
```

Docstring of `shipped`: `Outside the home, a file of the forge: a card id, a plan key and an L id there are another project's history.` The widened test row is red without the fix. Cost: an absent `L-9` in the project's copy of a shipped page is a note, no longer a red. Section 3 of the spec then says: `drops every finding but line references there, and names the file in a note`.

**F2, does not block. `forge/hooks/budget.py:101`, `COORD`: other files still count as the general page.** Read of `forge/specs/recon/20261228-L-705ZSB-n9-coordinator.md` (a tracked file; the match ignores case), then a shell call: no reminder in the whole session. The same for `forge/project//COORDINATOR.md`. Replacement, the positive form:

```python
COORD = re.compile(r"(?:^|[\\/])forge[\\/]+COORDINATOR\.md$", re.I)  # the general page alone, not the project's
```

The test's list of pages gains `x/forge/specs/n9-coordinator.md`; red without the fix.

**F3, does not block. `forge/tools/words.py:742`, `held_back`: the door of a superseded record sends it to be shipped.** `W-1` (superseded by W-104) cited in `.claude/skills/evidence/SKILL.md`: red with `words.py promote W-1`. Following it ships a dead record, and `check` is then green with the dead citation, since skills are not walked by the superseded rule. Replacement:

```python
    newer = superseded(joined(halves))
    move_door = "in the main checkout words.py promote %s, commit both registries, merge that commit into this branch"
    doors = {rid: "cite the newer record %s" % newer[rid] if rid in newer else move_door % rid for _, _, rid in held}
    return ["%s:%d: %s stands in the project's registry (door: %s)" % (c + (doors[c[2]],)) for c in held], []
```

## Edges, each run

- **`plan_page`, section 3**: null, a good path, an absent file, a folder, `../x.md`, `C:/x.md`, `5`, `""`, the key missing, a plan key not in the plan; `words.py` and `refs.py`, at home and in a new project. Every cell as the table says; null at home leaves `refs.py` red by the stale row `plan 0.37`.
- **shipped(), lost findings**: F1. Control: `B99` in `forge/project/ROLES.md`, or in the own skill named in `project_files`: red.
- **At home nothing changes**: base and head, `refs.py check` output identical; `words.py check` differs in one line, 2732 to 2726 citations. The six are the D-162ZSB of the six deleted rows.
- **ties.py**, base = head commit, one tie recorded and committed: exit 1 `none is born again`; the same uncommitted, by `FORGE_BASE`, and with an empty row list. `--update --record`: 0, then red. `--update`: 0. `--basis` and `--list` on such a file: 1, the same line. No base at all: 0, `raises not judged: no base`. Base still holding the file, tie added: red, asks for the `ratchet-raise` line. A branch from the old base with its own tool against the new main: 0. The old file kept under the new tool: 2, `scanner found nothing (6 rows)`.
- **STRICT**: a project record cited in an agent page, a skill and a `.py`, and P33 in the agent page: base 2 listed lines, head 4 red record lines and 1 red principle line; no other line differs.
- **The door**: in a linked worktree `promote` refuses and names the main checkout; promote there, commit, merge into the branch: 0 reds. In a release copy the line never prints (`no such record` does), and `promote` refuses with its own door.
- **Reminder**: first of Bash, PowerShell, Agent or Task: once. Read, Grep: none. Reset by compact and clear, not by resume (test read and run). A worker: never (the test's row). The general page by `/`, `\` or mixed: read. The project's page by the same: not read.

## Verdict lines

- Q1 fit: fit -- sections 3 to 7 reproduced.
- Q2 silent points: fit_with_fixes -- F1, the note.
- Q3 seams: fit -- additive.
- Q4 class completeness: fit_with_fixes -- F1. Baseline twins `suppress`, `vulture`, `crap` keep their files: no change owed. Other readers of card ids (`carry.py`, `card_states`) read headings, not citations.
- Q5 tests: fit -- 37 lines added, 28 removed, against 52 and 45 of code.
- Q6 DUPLICATION AND CONSISTENCY: none found: `clone_ratchet` 0; grep of `plan_key_ok`, `shipped`, `COORD`.
- Q7 CODE QUALITY: none found; `size`, `vulture` 0.
- Q8 CRLF: n/a. Q9 ratchets: `ties.json clear` and `basis`, D-162ZSB, both in bb79ef0e5; no raise.
- Q10 architecture: fit_with_fixes -- AR-20 (a list only shrinks) and AR-27 (unread is never clean) are touched, and the commits name neither; name them in the acceptance. VARIETY: F1's silence; no stage stops.
- Q11 role judgment: fit. Q12 one road: fit -- a nullable key; no project name in a general file (`ties.py` 0).
- A factory node: n/a.
- otherwise: a page outside `project_files` (F1), a second coordinator file (F2), a superseded record (F3), no base (above).

replacement texts: F1, F2, F3 run together; the spec sentence re-read; not re-read: none. Inputs: own, shipped and project page; 13 paths; live and superseded record.

## Probes

`mutate_once.py`, clean clone, control green (326 passed):
- `refs.py::shipped`, `words.general(...)` dropped: `outcome: killed` (test_refs_states)
- `ties.py::run`, `is None` to `is not None`: `outcome: killed`
- `words.py::boot_findings`, `and page is None` dropped: `outcome: killed` (test_check)

## Trail

Section 9 at c1de4af6b, exit 0: `words.py check`, `refs.py check --base`, `ties.py --home --base`, `project.py check`, `size_ratchet.py --base`, `vulture_ratchet.py`. The scratch project gave 165 general files, not 175 (`ties.GENERAL` less `project_files`); `project`, `words`, `refs`, `worklist`, `ties` 0, `refs` 0 with one card.
With the patch, last run: `words`, `refs`, `ties`, `size`, `clone`, `vulture` 0; 327 passed. Whole `test_hooks.py` with F1, F2: only the known `REP.md` row red.
Not run: `ci.py --local`, the full set, a live Codex session.
