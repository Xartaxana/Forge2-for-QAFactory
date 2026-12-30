# Scout digest t-11692EIN, verbatim (retro sweep of 30.12.2026)

# Digest: t-11692EIN, nine questions on the code as it stands (main checkout, read 2026-12-30)

Scope: read-only. No files were edited, so no verification run was needed. journal.py was not run and no accept or reject was written. Keys are path::symbol; quotes are exact.

## Q1. Soft token limit (cap_warning): where it is set, the numbers, and the printer

Setting: `C:\QAFactory\forge2-repo\forge\caps.json`, one row per role, keys `tokens_warn`, `tokens_stop`, `wall_warn_s`, `wall_stop_s`:
- designer, critic, builder, scout: `{"role": "builder", "tokens_warn": 250000, "tokens_stop": 400000, "wall_warn_s": 2880, "wall_stop_s": 3600, "raised": []}` (same numbers in the scout, critic and designer rows).
- main: `{"role": "main", "tokens_warn": 300000, "tokens_stop": null, "wall_warn_s": null, "wall_stop_s": null, "raised": [], "spend_step": 10000000, "read_chain": 3}`.
- Soft (warn) values are the `*_warn*` keys. `tokens_stop` and `wall_stop_s` are the cut (hard) values, not soft.
- main repeats its warn every further step: `forge\hooks\budget.py::new_warn` with `STEP = 50000` (budget.py constant). The module docstring says: "`main` is warned at tokens_warn and every further 50000 (per measure), never cut".

Printer of the `cap_warning` line: `forge\hooks\budget.py::tell`.
- Text: `warns.append(note + ("; " + MAIN_WARN % (...) if is_main else "; write what is done, hand back the rest"))`
- Journal: `HIO.journal(root, "cap_warning", "budget", session, journal_note(root, note), st["task"] or "unknown")`
- Note format: `"role:%s %s %d of %d%s spend %s"`.
- Decision: `forge\hooks\budget.py::judge` (`elif warn is not None and use >= warn and new_warn(...)`).
- The lines reach the agent via `forge\hooks\budget.py::evaluate` (`return 0, "", info + warns + remind + hung_tail(...)`).
- The per-worker limits line is `forge\hooks\budget.py::caps_text`: `"limits: tokens %s/%s, wall %s/%s s (used now: tokens %s, wall %d s) -- at a limit: hand back done and not done"`. The dispatch header uses the same text through `budget.py::caps_line`.

## Q2. words.py add, decision record

Required fields (derived from source, not run): `forge\tools\words.py` constants `FIELDS`, `NOT_ALWAYS`, `KINDS`, `WHO`. `FIELDS["decision"] = COMMON + ("text", "decided_by", "rests_on", "basis")`. `NOT_ALWAYS = ("id", "supersedes", "open", "basis")`. `WHO = ("owner", "lead", "architect")`. The help line `"%s, required: %s" % (k, ...)` in `words.py::add_help` therefore lists for decision: kind, date, scope, scope_by, asked, carrier, executed_in, text, decided_by, rests_on. `basis` is required only when `rests_on` is `[]`. `open` is required only when `executed_in` is `[]`.

Refusal strings (each problem is named; nothing else is printed):
- `"%s is missing or empty"` (`text_problem`, used for text, asked, carrier, open, words)
- `"decided_by %r is not one of %s"`
- `"rests_on must be a list of existing W-ids"`
- `"rests_on is empty and " + "%s is missing or empty"` (basis)
- `"executed_in must be a list of non-empty strings"`
- `"unknown field %r for kind %s"`
- `"date %r is not YYYY-MM-DD, optionally ~HH:MM"`
- Several problems: `FORM_HEAD = "%d problems in one call, each named below:"` then lines `"  - " + p`.
- Printed by `words.py::append`: `print("refused: " + refusal_text(probs))`.

Answer: the refusal names only the field(s) at fault. It does not name the full decision form. The full form is `add_help`, which is the `add` subparser's `epilog` (`build_parser`: `ap = sub.add_parser("add", epilog=add_help(), ...)`), shown only on `add --help`.

## Q3. worklist.py add, text length

- Limit: `forge\tools\worklist.py` module constant: `FOR, PRIO, TEXT_MAX, MAX_AHEAD = ("lead", "architect", "owner"), ("P1", "P2", "P3"), 500, 366`.
- Check point: `worklist.py::add_checks`: `text = attempt(bad, text_check, a.text)`. `text_check` calls `text_problems`.
- Refusal prints actual length and limit: `worklist.py::text_problems`: `"%s is %d characters, over %d: write the detail in the source and cite it, it is never cut" % (what, len(text), limit)`.
- Help of `add`, from `worklist.py::option_help`: `--text` gets `"required; at most 500 characters, refused over it, never cut"` (base text `"at most %d characters, %s"` with `cut = "refused over it, never cut"`). The 500 is named in the help.
- Topic list: the module docstring (`worklist.py` top) lists flags but not the limit or the topic list. `worklist.py::help_lists` prints `kinds: ..., topics: ..., sources: ...` after argparse help. `main` calls it: `print(help_lists(seen.root, seen.cmd))` when `--help` exits 0 for `add` or `set`. The lists are live ids from forge/worklist-rows.yaml.
- Unknown topic refusal: `"unknown %s %r; known: %s%s"` (`worklist.py::check_kind_topic`).

## Q4. dispatch.py new, builder lines on complexity, CRAP limit, file mode

Printed line for a builder: `forge\tools\dispatch.py::duties`:
`return ("duties: " + DUTIES + (CRAP_CLAUSE if a.role == "builder" and any(code_owns(q, a.project["code"]) for q in owns) else "")`
It appears only when a builder's owns include code.
- `CRAP_CLAUSE`: `"; report the complexity of every function you touched from python -B forge/tools/crap_ratchet.py --local --list, " "none above crap_limit"`.
- The line names "complexity" and "crap_limit". It does not print the number 20.
- Grep of dispatch.py for `crap|complex|executable|file.?mode|st_mode|\bmode\b` gave hits only for the CRAP text, a docstring and carry/env rows. None for executable or file mode.

CRAP limit definition:
- `forge\budgets.json`: `"crap_limit": {"unit": "limit", "ceiling": 20}`.
- `forge\tools\crap_ratchet.py`, docstring: "judged always, against the `crap_limit` row of forge/budgets.json". Reader docstring: "The one data row `crap_limit` (F242)".
- CI row `forge\ci-jobs.json::crap`: `{"id": "crap", "command": "python -B forge/tools/crap_ratchet.py --list", "card": "C1-3", "state": "built", "group": "suite", ...}`.
- Absent in `forge\TESTING.md` and `forge\project\budgets.json` (Grep for crap: no matches). Controls: TESTING.md with `(?i)pytest|ratchet|ci\.py|budget` gave 5 hits; project budgets.json with `(?i)ceiling|\d` gave hits.

File-mode check on CI (not printed by dispatch):
- `forge\tools\forge_build.py::differs`: `if mode != ("100755" if executable else "100644"): return "M mode " + path`. It is called by `forge_build.py::against` inside `build` (`said += against(files, checkout) if checkout else ["versions of the release checkout not judged: no --against"]`). Whether `prove` passes a checkout was not read.
- `forge\tools\factory_build.py::compare`: `if target.get("exec_bit", True) and mode != "100755": problems.append("wrong mode; git update-index --chmod=+x " + path)`. Windows targets have `"exec_bit": false` in `forge\factory-build.json`. The function that calls `compare` (line 232) was not read for its name.
- CI rows in `forge\project\ci-jobs.json`: `factory-build` (`python -B forge/tools/factory_build.py check`, `"local": false`) and `release-tree` (`python -B forge/tools/forge_build.py prove`, `"local": false`).
- `forge\hooks\session_start.py` prints `hooksPath ..., <t> of <m> tracked executable` at session start. This is a start-time print, not CI.

## Q5. `named by` red line

- Printer: `forge\tools\worklist.py::named_and_left`: `found = ["%s: named by %s of this change" % (rid, w) for w, ids in said if rid in ids]`, with `said = [(w.get("id"), named_by(head, w)) for w in new_words]`. So `w` is the id of the new owner-words record (a W-id).
- Path to the terminal: `worklist.py::base_check` calls `left_behind` (which calls `named_and_left`). `worklist.py::cmd_check` prints `print("\n".join(["red: " + p for p in red] + info) or "green")`.
- `LEFT_DOOR`: `'door: python -B forge/tools/worklist.py set <card> --note "<what you checked>" (or its new state), ' "commit the store, run again"`.
- CI path: `forge\ci-jobs.json::worklist` row: `"command": "python -B forge/tools/worklist.py check --base {base}"`. It has no `local` key, so it runs locally.
- Search of ci.py for `(?i)named by|named_by|W-927|L-707ZSB`: no matches. Control, same file with `(?i)local|worklist`: matches found. The phrase exists only in worklist.py.
- Session: the line names the card id and the W-id. It does not name a session. `REQUIRED = ("id", "kind", "topic", "text", "source", "created", "state")` has no session field. The id is said to carry a session tag, per the comment in `add_checks`: `session = attempt(bad, need_session, a)  # N1: the id carries the session's tag; no session, no id`.

## Q6. session_start `old processes:` row and budget `hung?:` row

`forge\hooks\session_start.py::old_text`:
- Lead: `"old processes: %d started from this tree, older than %d s" % (len(old), OLD_PROCESS_S)`.
- Items: `"%d %s %s %s" % (r[0], age(...), parent(r), head(r[3]))`, where parent is `"parent %d"` or `"parent gone"`.
- Full line: `lead + ": " + "; ".join(items[:ROWS_MAX]) + more + tail`, with `" and %d more"`.
- Cut form: `"%s [cut: %d rows; ps -eo pid,ppid,etime,args]%s"`.
- Values from `forge\hooks\limits.json`: `old_process_s` 7200, `rows_max` 5.
- Per-process detail is inside the one line, not separate lines. The full line carries no instruction; the only instruction is the cut form's `ps -eo ...`. The docstring says "advice: code stops nothing".
- Count zero: `lead + tail` only.

`forge\hooks\budget.py::own_line` (called by `hung_lines`):
`"hung?: %d tool calls of %s %d older than %d s: %s%s -- check pid, start and command, then stop by pid " "or leave it (the Lead); a run started on purpose ends its command with '# %s' and shows as long run: until %d s"`.
- Printed by `budget.py::hung_tail`, after the save in `evaluate`, only on a due check.
- Due: `budget.py::claim_due`: `return lim, claimed, not worker and claim(st, time.time(), lim["hung_check_period_s"])`. Main only, once per `hung_check_period_s` = 420 s.
- Threshold: `hung_after_s` = 3600 (`limits.json`, `_io.py` DEFAULTS).
- Other lines from the same check: `orphan calls (parent gone, not this session): ...` and `hung check: ? (why)`. The docstring says it "stops nothing and never changes the exit code".

## Q7. Hooks in settings, and post-compaction

`C:\QAFactory\forge2-repo\.claude\settings.json`, all hooks:
1. PreToolUse, matcher `Write|Edit|MultiEdit|NotebookEdit|Bash|PowerShell`: `python "$CLAUDE_PROJECT_DIR/forge/hooks/foreign_write.py"`
2. PreToolUse, no matcher: `python "$CLAUDE_PROJECT_DIR/forge/hooks/budget.py"`
3. PostToolUse, matcher `Agent|Task`: `python "$CLAUDE_PROJECT_DIR/forge/hooks/dispatch_line.py"`
4. SessionStart, no matcher: `python "$CLAUDE_PROJECT_DIR/forge/hooks/session_start.py"`
5. PreCompact, no matcher: `python "$CLAUDE_PROJECT_DIR/forge/hooks/pre_compact.py"`

After a compaction: SessionStart with source `compact` runs `forge\hooks\session_start.py::compose`. The re-read line:
`now_read = "re-read now, whole, before the first dispatch, accept or commit: forge/BOOT.md"`, then `field = now_read + rules if present else ...`. `rules` ends with `", forge/COORDINATOR.md (Lead, Architect)"`. The checklist is added on compact: `"check": checklist(root) if source == "compact" else ""`. `reset_coordinator_mark` clears budget marks on compact and clear.
- `forge\hooks\budget.py` REMIND (the COORDINATOR reminder): `"reminder: forge/COORDINATOR.md was not read in this session (or since the last compaction or clear); read it before a dispatch, accept or reject. This is a reminder, not a refusal"`.
- PreCompact runs `forge\hooks\pre_compact.py`, which "writes only and NEVER refuses" (snapshot).

Detection search: `(?i)compact|re-?read` over `forge\tools` (6 files: memory.py, spend.py, spend.html, spend-texts.json, spend_counts.py, snapshot.py) and `forge\hooks` (hits in budget.py, pre_compact.py, session_start.py). Positive control: the same pattern found hits. Result: no code detects or counts a dispatch, accept or commit made before the rule files are re-read after a compaction. The only counter is `forge\tools\spend.py` (the transcript reader): `if line.get("isCompactSummary"):` followed by `self.facts["compactions"] += 1`. That counts compactions, not dispatches, accepts or commits.

## Q8. Which hook refuses a command naming logs/budget/

Hook: `forge\hooks\budget.py` (PreToolUse, all tools).
- Pattern: `TAMPER = re.compile(r"logs[\\/]+budget\b", re.I)`. `SHELLS = ("Bash", "PowerShell")`.
- `budget.py::tampers`: `return "shell" if tool in SHELLS and isinstance(cmd, str) and TAMPER.search(cmd) else None`.
- `budget.py::shell_door`: `if not worker or tampers(payload) != "shell": return None`. Otherwise it journals `refuse` with `"role:%s a shell command names logs/budget/; refused for this call"` (once) and returns `SHELL_TEXT`.
- `SHELL_TEXT`: `"budget: refused for this call: logs/budget/ holds the hook's state, not a worker's to touch; to read it use the Grep tool. The next call is judged as usual"`.
- `evaluate`: `if door: return 2, ...`.

Condition: any shell command for a worker whose text matches the pattern is refused for that call. The code has no read-only exemption. Main is exempt (`not worker`). Test `forge\tests\test_hooks.py` (the test with `command="grep x logs/budget/a1.json"`) asserts exit 2 on both calls, so a read-only grep is refused. Search control: `logs/budget` appears in forge/hooks only in budget.py; `foreign_write.py` has no match.

## Q9. Evidence skill, changed requirement, running builder

`C:\QAFactory\forge2-repo\.claude\skills\evidence\SKILL.md`, section `## A requirement changed mid-work`:
"Write the delta, not the whole spec again: what is new, what corrects an old requirement, which invariant must stay." ... "Only the changed part is agreed again." It also asks for the stale checks to be named and the explicit links walked before review. It says nothing on whether a running builder is stopped or waited for. Its "Stop." item (section on spikes) concerns a spike, not a builder.

`forge\tools\dispatch.py::REQUIREMENTS` (a tuple), the line:
`"split by owns or seams first; send no new edge to a running builder",`
It is in the builder-header bullet: "a builder header: at most 18 edges, advice `new` does not count (19 to 21 cut two builders at their cap, retro 01ef0c08)". I did not check whether `new` prints the whole tuple.

`forge\COORDINATOR.md`: the phrase `send no new edge to a running builder` is absent. Search `(?i)send no new edge|no new edge|running builder|new edge` over forge (glob including COORDINATOR.md) found only dispatch.py. Control: the same file with `(?i)running` matched lines, including: "A new owner decision opens a new node of the graph and is not poured into a running task." That is the nearest COORDINATOR text.

## Not done
- Did not run any tool; all `--help` text is read from source (words.py add_help, worklist.py option_help and help_lists).
- The derived required-field list in Q2 was built from constants, not from a printed help.
- `words.py` parse_record error strings, and where refuse_all prints, were not read.
- Name of the function in factory_build.py that calls compare (line 232) was not read; whether forge_build.py prove passes a checkout to against() was not read.
- Stdout emission path of budget.py (additionalContext) and the body of session_start checklist() were not read.
- Did not check forge/project/budgets.json's role or whether dispatch_line.py matters for Q7.
- Did not check the test suite; test references are cited as evidence of behaviour only.

Trail:
- Grep: `cap_warning` (repo, then forge/hooks/_io.py, budget.py); `named by` (forge, forge/tools, forge/tools/ci.py); `logs/budget` (forge, forge/hooks, forge/tests); `(?i)crap|executable|file.?mode` (forge); `(?i)warn|hung|...` (forge/caps.json, forge/hooks/budget.py); `(?i)old processes|hung|re-?read|compact` (session_start.py); `(?i)compact|re-?read` (forge/tools, forge/tools with glob {memory,spend,spend_counts,snapshot}.py, forge/hooks); `(?i)decided_by|rests_on|executed_in|refus|must|required|missing` (words.py); `(?i)limit|500|len\(|topic|named by` (worklist.py); `(?i)crap|complex|executable|file.?mode|st_mode|\bmode\b` (dispatch.py); `(?i)crap|executable|mode` (ci-jobs.json, project/ci-jobs.json, TESTING.md, docs/checks.md); `(?i)executable|file mode|filemode|100755|ls-files` (forge/tools, session_start.py); `(?i)ratchet|crap_limit` (forge/*.json, crap_ratchet.py, dispatch.py); `^[A-Z_]+ = \(` (dispatch.py); `(?i)new edge|running builder` (forge/COORDINATOR.md, dispatch.py); `(?i)mid-work|changed|new edge|running|stop|wait|requirement` (SKILL.md); `^STEP\s*=` and LEFT_DOOR (budget.py, worklist.py); `against\(|compare\(` (forge_build.py, factory_build.py); `help_lists\(|epilog=` (worklist.py).
- Read: forge/caps.json; forge/hooks/budget.py (header, judge/tell/caps_text, own_line/hung_lines, evaluate, tampers/shell_door); forge/hooks/session_start.py (header, old_text, compose); forge/hooks/limits.json (via grep); .claude/settings.json; forge/tools/words.py (decision and validator section, add_help, add); forge/tools/worklist.py (header, text_problems, add_checks, cmd_add, option_help, build_parser, help_lists, main, named_and_left, left_behind, base_check, cmd_check); forge/tools/dispatch.py (duties, REQUIREMENTS region); forge/tools/forge_build.py (differs); forge/tools/factory_build.py (compare); forge/tools/crap_ratchet.py (grep); forge/ci-jobs.json (first 12 lines); forge/project/ci-jobs.json (grep); forge/tools/words.py lines near add_scopes/append/add; .claude/skills/evidence/SKILL.md (section lines); forge/COORDINATOR.md (grep only); forge/tests/test_hooks.py (lines 1200-1236).

Verification run: none, no edits made. Journal verdict: not applicable to a scout; journal.py not run.
