# Critic t-9576: merge-1208c (t-9572, t-9573, t-9574), diff 5542ac6..9a69ce5

t-9572 words.py (L-38, L-85, L-119): fit_with_fixes -- edges (1)-(3) hold; two non-blocking fixes (F1, F2)
t-9573 dispatch.py (L-101, L-100): blocker -- failure_class: capability; code_owns re-states the crap scope and misses factory/ and measure/tools/ (F3); ENVPFX re-parses shell and warns inside quotes against its own edge (F4)
t-9574 retro.py (L-88): blocker -- failure_class: capability; a compound command books a refusal on the wrong tool on real data (F5); a host without transcripts reds check under a false message, absent = zero (F6); second transcript reader (F7); nesting 5 (F8)
tests (Q5): fit_with_fixes -- expected values sourced from the records; each blocking fix owes its row (F9); subprocess per row (F10, drop-ok)
duplication and consistency: blocker -- F3 (ratchets.ROOTS), F4 (foreign_write.events/parse, journal.dod_command), F7 (band.find + config base)
code quality: blocker -- F8 retro.py::store_refusals nesting 5; complexity of touched functions, all <= crap_limit 20: store_refusals 18, dispatch.py::prepared 19, header 16, render 12, the rest <= 8
one road: blocker -- the same as F3: a builder owning factory/*.py or measure/tools/*.py (crap-judged) gets no complexity clause
variety: fit_with_fixes -- F2 (factory design absent judged silently green), F6 (no transcript reads as zero); no stage stopped
factory node: n/a -- forge tools, not a factory node
architecture: fit_with_fixes -- no commit names an AR-n; retro.py adds a second transcript reader beside band.py (AR-13 shape), closed by F7
class completeness: walked the closed-item axis (worklist, history notes, registry, forge/board/plan.json), the cross-host axis (git-hooks.jsonl, transcripts), shell-parse readers (foreign_write, journal.dod_command), crap scope (ratchets.ROOTS); analogs in F2, F6 and Seam notes
probe: none -- no mutation runner that takes --root exists in forge 2 (tool: none yet); killing power read by hand in Spot-checks

## Findings

F1 (t-9572, non-blocking) forge/tools/words.py::registry_findings: a record whose own text cites its own id, or the id it supersedes, is listed. Measured: `words.py check` prints `listed: W-247: open: W-247 superseded by W-248` (W-247's `open` field names itself). Fix: in the REC_FIELDS loop skip any rid equal to `r.get("id")` or `r.get("supersedes")` (one filter on exist_findings' ids, or a `skip` argument). Add the row (F9).

F2 (t-9572, non-blocking) forge/tools/words.py::factory_design_findings: when FACTORY_DESIGN cannot be read, `text_lines` returns None and the check stays green with nothing judged. Also, FACTORY_DESIGN is a second copy of BOOT's link (forge/BOOT.md, "For factory work ... specs/reports/factory-design.md"). Fix: when the file is absent, return a listed line `factory design absent: not judged` (the same shape as boot_findings' `BOOT not written yet`). Optional: derive the path from BOOT's markdown links into forge/specs/.

F3 (t-9573, blocking) forge/tools/dispatch.py::code_owns. Its docstring says "the crap_ratchet scope", but crap_ratchet judges `ratchets.ROOTS = ("factory", "forge/tools", "forge/hooks", "measure/tools")` minus `ratchets.is_test`. Measured: `code_owns('measure/tools/x.py')` -> False. So a builder owning factory/*.py gets no clause, and the factory build is next (W-275 timing in L-88). Fix: match against `ratchets.ROOTS` (a path segment `/<root>/` or a leading `<root>/`) and exclude `ratchets.is_test`. Load ratchets the way dispatch already loads budget.py, or by a plain import (both live in forge/tools).

F4 (t-9573, blocking) forge/tools/dispatch.py ENVPFX/envs. Builder edge: "= inside quotes or arguments does not warn". Measured: `` `python -B -c "import sys; x=1 if sys else 0"` `` -> warns, and `` `pytest a.py -k "a; b=1 c"` `` -> warns. The regex re-implements the repo's shell reader: forge/hooks/foreign_write.py::events splits segments with quotes respected, and ::parse strips `VAR=` prefixes into `Cmd.env`. envs also scans every backticked span, while accept --run runs only the first (journal.py::dod_command). Fix: take `journal.dod_command(dod)`, split it with foreign_write.events, and warn when any segment's leading word matches `[A-Za-z_]\w*=` (parse's own test). Load foreign_write by spec_from_file_location, as BUDGET is loaded. Rows: the quoted -c case does not warn (F9).

F5 (t-9574, blocking) forge/tools/retro.py::store_refusals: `STORE_RUN.search` books a refusal on the FIRST store tool named in a command. Real data (this host's session 339087cb): `journal.py --event reject ... 2>&1 | tail -3; python -B forge/tools/worklist.py add --source "Lead session ..."`. journal.py succeeded and worklist.py printed `refused: source kind ... unknown`. The result was counted as `journal`. Recount: journal=1 worklist=1 words=1; true: journal=0 worklist=2 words=1. One result holding two refusals also counts as one. Fix: split the command into segments (foreign_write.events, as in F4). With one store tool, book each `^refus` line, or the exit 2, on it. With several, book on the one whose own refusal text matches (each tool's prefix is distinct only for worklist and journal), else on a key `refuse (store tools, compound)`. Never on the first. Row: the compound command above (F9).

F6 (t-9574, blocking) forge/tools/retro.py::render/cmd_check (the dispatch's edge question). Yes, it is a red on another host. Witness `/tmp/claude-0/s/162320899550/scratchpad/t-9576-1/xhost.py`: write with a transcript, then check with an empty CLAUDE_CONFIG_DIR -> exit 1, `check red: ... differs from a recount of the journal`. The message is false (the journal is identical). `reasons missing` loses `refuse (worklist.py)`, and `sum` silently drops the counter. The docstring promises "absent, not zero", but render omits both alike. Claude Code also prunes old transcripts, so the same host goes red later. The class already existed: both tracked logs/retro files are red here under the OLD code too, because logs/journal/git-hooks.jsonl is absent (`refuse (git hooks): none journaled` vs `pre-push=4`). Fix: (a) when `transcript_files(session)` is empty, render one line `refuse (store tools): no transcript on this host`, as git_word's `none journaled` does. (b) in cmd_check, compare only the non-host-local lines when the recount carries a host-absent marker for a counter the file holds, and print `not judged here: <label> (no transcript|no git-hooks journal on this host)`. Keep exit 0 for that part. (c) the red message says "a recount", not "of the journal". (b) covers the git-hooks line in the same round.

F7 (t-9574, blocking) forge/tools/retro.py::transcript_files re-implements band.py's road instead of reusing it. It copies band.main's base expression verbatim, plus band.find's glob and report's subagents glob. It also diverges: band takes the first project hit and its subagents, while retro takes every project directory. Fix: one helper in forge/tools/band.py (`transcripts(sid)` -> [main] + subagents, base included), used by band.report/main and retro. Name AR-13 in the commit.

F8 (t-9574, blocking) forge/tools/retro.py::store_refusals: nesting 5 (for path > with > for line > for b > if/elif > if). Fix: a generator `bash_results(path)` yielding (stamp, command, result text), with store_refusals counting over it. This also lowers complexity 18 below the limit's edge.

F9 (tests, blocking with their fixes) Rows owed: test_words REC_ROWS, a superseded record citing itself is not listed (F1). test_dispatch_paths, crap_clause `("builder", "factory/x.py", True)` and `measure/tools/x.py` (F3); env_prefix, the quoted `-c "...; x=1 ..."` case False (F4). test_start_tools, a compound journal+worklist command books worklist (F5), and check with an empty CLAUDE_CONFIG_DIR is not red (F6).

F10 (tests, drop-ok) test_env_prefix_warning and test_crap_clause start one subprocess per row. The neighbouring test_raise_in_check_keeps_buffer calls dispatch.main in-process. drop-ok: the whole DoD runs in 6.5 s, which is inside budget.

## Seam and class notes
- Closed-item axis: forge/board/plan.json done tasks are still judged live (task B4 cites W-181, D-3). drop-ok: no tool writes plan.json or forbids rewording it, so a red is fixable in the same commit.
- Builder-reported sibling, worklist.py check reading closed records as live: not a defect. source_problem and field_problems call `words.resolve_id`, which returns a tuple for a superseded id (measured: `resolve_id('.', 'W-247')` -> `('word', 'W-248')`), so only a missing id reds. That is the same existence rule, for every record. `worklist.py check` -> exit 0.
- L-38's refs.py part, kept red by the Lead for a draft-branch card id: consistent with "missing stays red". The decision is the Lead's. L-38 stays open until the Lead closes it with that reason; that close is part of this round, not a new record.
- CLOSED duplicates worklist.py's five literal `("done", "dropped")` sites (worklist.py::passed_tag, cmd_repeat, visible_records, view_counts, cmd_list). Non-blocking: worklist.py already imports words, so its literals can read `words.CLOSED`. Fix in the same round, or drop-ok as a pre-existing sprawl.
- L-88's own example, words.py check reds, exits 1 and prints `red:`, so it is not counted under t-9574's definition. drop-ok: it is a check red, not a refusal, and L-85's fix removes that case.

## Spot-checks
- t-9572 edges (1)-(3): the EDGES rows match them. `words.py check` -> exit 0, 691 citations (old 680), and one new listed line (F1).
- Killing power by reading: dropping `closed` in worklist_record_findings fails EDGES row 1 (exit 1 vs 0). `super_red` False in factory_design fails row 6. Dropping the window test fails retro row e (worklist=2). Dropping the STORE_KEYS skip fails `"words.py" not in out`.
- The transcript format assumption was verified on a real transcript: `"content":"Exit code 1\n..."`.
- Positive control for the F5 count: the same scan on the same session finds worklist and words refusals (true positives).

## Trail
- `git diff 5542ac6..9a69ce5` (6 files, +271 -4); words.py::text_lines, rule_files, cite_findings, line_findings, judged_texts, registry_findings, boot_findings; retro.py::cmd_check, cmd_sum; band.py::find, report, main; worklist.py::source_problem, field_problems, record_problems, cmd_check; foreign_write.py::events, parse, pane_road; journal.py::dod_command; ratchets.py ROOTS, is_test; crap_ratchet.py::own.
- DoD control: `247 passed in 6.53s`.
- `retro.py check` on both tracked logs/retro files: old code exit 1, new code exit 1 (git-hooks journal absent here).
- Complexity: crap_ratchet.own over the touched functions (numbers above).
- xhost witness: `check host A: 0 ... check ok`; `check host B: 1 ... check red`; `sum host B: ['refuse: 0', 'refuse (git hooks): none journaled']`.
