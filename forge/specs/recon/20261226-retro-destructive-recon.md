# Recon: retro.py's transcript road, for a destructive-commands counter (scout t-11116NCK, 26.12.2026)

The scout's final message (its hand-back report), verbatim. Dispatch: session b5dfe9e5-10f5-5228-afae-1c6ef24140ab, task t-11116NCK.

## q1. Transcript road and time window

- Module docstring, `forge/tools/retro.py` (lines 15-19):
  > "Every counter reads journal lines, through journal.load, except the store-tool refusals (L-88) and the reads of the evidence page ... both are read from the session's transcripts (band.py's road: $CLAUDE_CONFIG_DIR or ~/.claude, projects/*/<session>.jsonl and its subagents/), by the transcript line's own time inside the window."
- Finders are in `forge/tools/band.py`: `config_base()` (`CLAUDE_CONFIG_DIR`, else `~/.claude`), `find(projects, sid)` (glob `projects/*/<sid>.jsonl`), and `transcripts(sid, base=None)`. `transcripts` returns `[main] + sorted(glob(<dir of main>/<sid>/subagents/*.jsonl))`, or `[]` when there is no main file. retro never passes `base`, so it always uses the env or home default.
- Called once per recount in `forge/tools/retro.py::counts_block`: `tx = band.transcripts(session)`, then `c["no_tx"] = int(not tx)`.
- Line time is read in `forge/tools/retro.py::transcript_rows`:
  > `stamp = o["timestamp"][:19] + "Z"  # the journal's second, not the transcript's milliseconds`
- Comparison is a string compare against the journal-derived window, for example `win[0] <= stamp <= win[1]` in `store_refusals` and `evidence_reads`. An empty window (`("", "")`) makes every transcript count zero.
- No transcript on the host: `tx == []`, so `c["no_tx"] = 1`, `c["ev_counted"] = 0`, and `tx_line(...)` appends `NO_TX`. Absent, not zero.

## q2. Store-tool refusal counters

- Producers: `retro.py::store_refusals(paths, win)` is the entry, called from `counts_block`. It uses `bash_results`, `store_tools`, `refusal_count`, `refusal_owner`. Constants: `STORE_REFUSAL = re.compile(r"^refus", re.M | re.I)`, `STORE_REFUSAL_LINE`, `OWN_TEXT`, `SHARED = re.compile(r"session id|linked worktree", re.I)`.
- Line shape read: `transcript_rows` requires `o["message"]["content"]` and `o["timestamp"]`, and keeps dict blocks. Block types used: `tool_use` (`name == "Bash"`, `id`, `input.command`) and `tool_result` (`tool_use_id`, `content` as a string or a list of `{"text"}` blocks, via `result_text`). The top-level `type` key is not checked here; `role_messages` checks `message.role` instead.
- Pairing, `bash_results`:
  > `runs[b.get("id")] = str((b.get("input") or {}).get("command", ""))` ... `elif b.get("type") == "tool_result" and b.get("tool_use_id") in runs:`
- A refusal is `refusal_count(text)`: the number of lines starting "refus" (case-insensitive), or 1 for a bare `Exit code 2` at the start (`re.match(r"Exit code 2(\n|\Z)", text)`).
- The tool key comes from `store_tools(command)`, which uses `dispatch.foreign_write().events` and `dispatch.python_run`, matching `(worklist|journal|words|dispatch)\.py`. One tool in the command books all refusals to it. Several tools: `refusal_owner` books the single tool whose `OWN_TEXT` is in that line, otherwise `compound`.
- Label text, from `NAMES`: `refuse (worklist.py)`, `refuse (journal.py)`, `refuse (words.py)`, `refuse (dispatch.py)`, `refuse (store tools, compound)`. The absence line is `NO_TX = "refuse (store tools): no transcript on this host"`.
- Test fixture: `forge/tests/test_start_tools.py::retro_store_fixture` writes `"Exit code 2\nusage: worklist.py"` as a Bash tool_result.

## q3. Counts block

- Renderer: `retro.py::render(c, retried, bad, git_none, status, no_tx=None)`. `write` calls it through `counts_block`, and `sum` calls it directly.
- Order of lines: `counts: <status>`, then `NAMES` in order (dispatch, accept, reject, return, retried tasks, cut, cap_warning, hook_failed, refuse, refuse (git hooks), ask_owner, ask_owner repeats, refuse (worklist.py), refuse (journal.py), refuse (words.py), refuse (dispatch.py), refuse (store tools, compound), evidence page read). Then `tx_count_lines(c)` (four labels: "requests by role and model: ", "one-call turns: ", "dispatch prose lines after the header: median ", "Agent calls with no header: "). Then the no-transcript line. Then detail lines.
- Zero handling: a key in `TX_KEYS` with total 0 is skipped (the evidence key also shows when `ev_counted`).
- Detail lines: `DETAIL + b` for each bad-line problem, and `DETAIL + "task %s: %d"` for retried tasks. Cut:
  > `details = details[:room - 1] + [CUT_FMT % (len(details) - room + 1, len(details))]`
  with `CUT_FMT = DETAIL + "[cut: %d of %d detail lines]"` (DETAIL is two spaces). `room = BLOCK_MAX - len(out)` and `BLOCK_MAX = OUT_MAX - 2` (38). Totals are rendered before details, so they are never cut.
- Attaching: a `by` breakdown uses keys `key:sub`, printed as `label: sub=n ...`, e.g. `refuse: budget=1 foreign_write=2`. Git lines get a `GIT_SHARED` tail through `shared_part`.

## q4. `retro.py check`

- `cmd_check`: reads the block, `recorded_window(text)` (no window line is red, exit 1), `own_tx = any(label in TX_LABELS)`, recounts with `counts_block(loaded, session, win, own_tx, split)`, then `gaps(text, names)`. It prints `reasons missing: ...` and `answers missing: ...`, applies `judged_here`, and returns 1 only when `actual != block`.
- Reasons are not red in `check`. A reason is owed when the REASONS section has no `<label>: <answered text>` line (`gaps`; `answered` rejects `<why>` and blanks).
- Registration needed for a new counter:
  1. `NAMES` (line 62): the only registration that makes `check` (and `sum`) demand a reason, through `counts_block`'s `[label for label, key in NAMES if total(c, key) > 0]`.
  2. For a transcript-read counter, also `TX_KEYS` (line 73), which feeds `TX_LINE`, `TX_KEY` and `render`'s skip.
  3. `HOST_LOCAL` (line 649): the host-absent label list. Without it, `check` on a host with no transcript goes red for the new label.
  4. `stored_tx` (line 403) and `tx_from_file` (line 425), so `sum` can read the counter from a file on a host with no transcript.
- `SKILL.md` lists no counter by name (full read): "A reason per non-zero counter". Nothing there to add.

## q5. `retro.py sum`

- `cmd_sum(root, since)`: checks `--since` against `\d{4}-\d{2}-\d{2}`. Loops over every session stem. Skips a session whose file's window starts before `since` (`win[0][:10] < since`). Recounts with `session_counts(loaded, s, text, win, git_none)`, which calls `counts_block(loaded, s, win)` and then `tx_from_file`. Sums `total_c.update(...)`, drops `gitshared:` keys, and calls `gaps(text, names)` per session.
- Constants:
  - `STORE_SINCE = "2026-12-08"`: guards the store keys (`got["store"] = int(start >= STORE_SINCE)`). An earlier window never held them, so absence is not zero.
  - `EVIDENCE_SINCE = "2026-12-15"`: guards the evidence line (`c["ev_counted"] = int(bool(tx) and win[0][:10] >= EVIDENCE_SINCE)`).
  - Absence is told by the marker lines: `store` and `ev_counted` in `stored_tx`, `no_tx` and `tx_counted` in `counts_block`, and `NO_TX`.
- Path for a new counter: `counts_block` adds it to `c`, `total_c` sums it, and `render(total_c, ...)` prints it if it is in `NAMES`. For a file-only host, add the key to `TX_KEYS` and `stored_tx`. Otherwise `tx_line` keeps it absent.

## q6. `session_counts_tx`

- Defined: `forge/tools/retro.py::session_counts_tx(paths, win, handles)`. It returns a Counter with keys `txreq:<role>/<model>`, `txturn:<role>`, `txone:<role>`, `txprose:<n>`, `txbare:calls`.
- Written: `counts_block` (`own = session_counts_tx(tx, win, handles)`, then `c.update(own)`) and rendered by `tx_count_lines`.
- Read back: `stored_counts(block)` (same file) and `tx_from_file`.
- Other reader: `measure/tools/calibration.py` imports `retro` (`retro.session_counts_tx` at about line 224, `retro.stored_counts` at about line 228), so the calibration reads the same block.
- Cloud path: the retro file is committed with the session's last journal commit (`SKILL.md` section 6). The counts block reaches the owner's computer through that commit. The `retro.py` docstring says "a cloud session's transcript never reaches the owner's computer". I found no other transfer mechanism.

## q7. Hook refusals, and shell parsers

- retro's main-checkout counting: `retro.py::own_event`. The journal `refuse` event with note `foreign_write: ...` becomes `refuse:foreign_write`, shown as `refuse: foreign_write=n`. Git hooks: `journal.py::git_refusal` (event `refuse`, `by` in `GIT_HOOKS`).
- Main-checkout refusal, `forge/hooks/foreign_write.py::body`. Stderr, from `refuse(...)`:
  > `foreign_write: refused `<cmd>` in the main checkout, rule (<letter>): <door>; git: <err>; caller: main`
  The journal note (`refuse` event, `by` = `foreign_write`): `"foreign_write: main checkout (" + letter + "): " + door + caller`. The note carries the letter (a, b or c), not the command. The command is on stderr only.
- Letter (a) door text: `MAIN_DOORS["a"]` = "make a byte copy or commit first; or name your files: git restore -- <file>". Letter (a) reads dirt only (`foreign_write.py` module docstring, lines 31 and 679-680).
- Git-hook refusals, `forge/hooks/_io.py::refuse_git`: stderr `"%s: refused: %s"`, then `door: <door>`. Journal note `"<hook>: <door>"`, `by` = hook name, into the session's own journal.
- Shell parsers, all in `forge/hooks/foreign_write.py` unless noted:
  - `tokens(cmd, ps=False, plain=False)` (l.168): words and operators, quotes removed, heredocs and comments skipped.
  - `events(cmd, ps=False, plain=False)` (l.225): ordered `("(",)`, `(")",)`, `("seg", words, redirect targets, op)`.
  - `positional(args, takes=())` (l.259): non-option words, all after `--`.
  - `parse(words, cwd, ps, env=None)` (l.420): one segment to a Cmd (`head`, `args`), with VAR= stripping and `.exe`/case handling.
  - `readings(cmd)` (l.219): `(False, True)` if a `#` is present, else `(False,)`.
  - `walk(cmd, cwd, ps, plain=False)` (l.521) and `tracks(cmd, cwd, ps, plain=False)` (l.526): segments with cd tracking, subshell scope, `export` env.
  - `targets(cmd, cwd, ps)` (l.550): all write targets. `judge_cmd(c)` (l.449).
  - `git_target(args, cwd, env=None)` (l.355), `git_writes(args, cwd, env=None)` (l.364).
  - `main_refusal(sub, rest, tree, root=None)` (l.677), `refusal_at(c, place, root)` (l.716), `main_rule(payload, root=None)` (l.728). `main_rule` returns `(command, letter, door, error, tree)`.
  - Helpers: `norm` (l.92), `eol` (l.105), `escaped` (l.110), `skip_heredocs` (l.119), `in_quote` (l.131), `op_at` (l.142), `comment_end` (l.150).
  - `forge/tools/dispatch.py::foreign_write()` (l.601) is the loader. `python_run(fw, words)` (l.727) finds a python run. `script_args(span, name)` (l.738). `runs_new(command)` (l.750).
  - Not parsers: `forge/hooks/budget.py::shell_door` (l.288) and `forge/tools/ci.py::shell` (l.317) were not read. `forge/hooks/_io.py::parse_nt` and `parse_ps` (l.87, l.101) and `forge/tools/dispatch.py::parse` (l.165) were not read. `crap_ratchet.py` uses `shlex.split` (l.206).

## q8. band.py and retro

- band.py functions reading transcripts: `config_base`, `find`, `transcripts`, `scan` (l.94), `read_line` (l.80), `fold` (l.59), `report` (l.191), `money` (l.170), `main` (l.233).
- Shared with retro: `band.transcripts` (and through it `find` and `config_base`), called in `retro.py::counts_block`. `session_counts_tx` receives the same list.
- Duplicated: line reading. `band.read_line` reads only lines containing `b'"usage"'` and folds them with `forge/hooks/usage_line.py::message_use`. retro's `transcript_rows`, `bash_results`, `evidence_reads` and `role_messages` parse the message content and timestamp themselves.

## q9. Tests and registration

**(a) Tests that exercise retro.py**
- `forge/tests/test_start_tools.py`: `retro_store_fixture(tmp_path, extra=(), uses=(), day=DAY)` (l.175) writes `cfg/projects/p/s1.jsonl` and returns `{"CLAUDE_CONFIG_DIR": ...}`. `retro_run(tmp_path, env, *args)` (l.202) runs the script in a subprocess. Tests: l.211, 224, 231, 289, 415, 446, 461, 468, 490 (parametrised), 503, 519, 528, 548, 561, 568, 572, 628.
- `forge/tests/test_token_tools.py`: `run(tool, args, root, ...)` (l.20), `put` (l.59), `jl(**kw)` (l.407), `retro_fixture(root, git=True)` (l.411, with `s1` window 10:00:00..19 and `git-hooks.jsonl`), `block_of` (l.438). Tests: l.447 to 677. `HAND` expected block at l.432. These set `CLAUDE_CONFIG_DIR` to an empty tmp dir.
- `forge/tests/test_calibration.py` (l.110-150): fake `cfg/projects/p/here/subagents/*.jsonl` with `CLAUDE_CONFIG_DIR`; it exercises `retro.session_counts_tx` via calibration.
- `forge/tests/test_band.py`: `put(tmp_path, lines, sub=None)` (l.34), `run` (l.42); `test_transcripts_is_main_then_subagents` (l.241). It is band's test, shared road only.
- `forge/tests/test_hooks.py::test_foreign_write_shell` (l.527) and `forge/tests/test_irreversible.py` (l.148, `git clean -fd`): hook tests, not retro.

**(b) Local command and ci rows**
- `forge/TESTING.md` prescribes no narrow command for `forge/tools` changes (grep for narrow/pytest/-k/local: 3 hits, none a command). Its rule 7 says the `tests` row is `"local": false` and not run before a push.
- `forge/ci-jobs.json` row 2: `"id": "tests", "command": "python -B -m pytest forge/tests -q -p no:cacheprovider -n auto --dist loadfile", ..., "local": false, "group": "suite"`. This is the only row that runs the retro tests (the whole `forge/tests`). No row names a retro file.

**(c) Mechanism row and "new" rule**
- Row shape (`forge/mechanisms.json`): keys `id`, `protects`, `origin`, `cost`, `pays`, `detector`, `skip`. The six answers are the keys in `size_ratchet.py` line 24 (`KEYS = ("protects", "origin", "cost", "pays", "detector", "skip")`).
- retro row at line 50, `"id": "forge/tools/retro.py"`. Its detector: `"calibration check B9: the weekly \`retro.py sum --since <last reading>\` with the reasons read and \`retro.py missing\` counted"`. A K17 note follows for the evidence count.
- Items: `forge/tools/size_ratchet.py::items` (l.74) takes every `MECH` glob match (`forge/tools/*.py` at MECH l.19). `size_ratchet.py::owed` (l.131) counts a new item as one missing from the base, with every key in `KEYS` (`was = g_was or ({i: list(KEYS) ...})`). A new counter inside retro.py adds no item, because the path already has a row.

**(d) Calibration registration**
- Checks reading retro counters: row B9 (`forge/calibration.md`, line 60): "weekly: `retro.py sum --since <last reading>`; reasons read; ... `retro.py missing` count written". Row K17 (line 79) reads `evidence page read`.
- `measure/tools/calibration.py` docstring (l.8): "transcripts rows 4, 5, 18(e), 34 per session: this host's transcript, else the line its retro file holds (retro.py)".
- Discrepancy: `retro.py::session_counts_tx` docstring names "calibration rows 4, 5, 18(e), 34, K5". The `calibration.py` docstring does not list K5. Not resolved.

**(e) siblings.md axes**
- One axis: "1 one road for one action (old SIBLING_MAP axis 34)". Caught case: `dev1.jsonl:4721`.

**(f) SKILL.md**
- No counter named by list. Section 1 says the counts block is by code. Section 2 says "A reason per non-zero counter". Nothing needs an addition.

**Negative claim: no destructive-command counter exists**
- Positive control: Grep `refus` in `forge/tools/retro.py`, output_mode count: 48 hits.
- Negative: Grep `reset|--hard|clean|stash|rm -r|force|destruct|git_refusal|irreversib` in the same file, output_mode content: 8 hits, all `clean()` (l.94 and its uses) or `git_refusal` (l.42, l.129, l.554). No reset, stash, rm or force counter.
- Repo-wide `--hard|git clean|stash|push --force|rm -r|irreversible` in `*.py`: 49 hits across 8 files, all in hooks or tests, none in retro.py.

## Trail

**Files read**
- `forge/tools/retro.py`: whole file.
- `.claude/skills/session-retro/SKILL.md`: whole file.
- `forge/tools/band.py`: whole file.
- `forge/tools/dispatch.py`: l.47-108, l.598-610, l.726-760.
- `forge/tools/journal.py`: l.140-152 (`git_refusal`).
- `forge/hooks/foreign_write.py`: l.1-60, l.160-284, l.515-560, l.726-748 (`main_rule`), l.818-867 (`caller`, `refuse`, `body`).
- `forge/hooks/_io.py`: l.316-327 (`refuse_git`).
- `forge/TESTING.md`: whole file.
- `forge/siblings.md`: whole file.
- `forge/calibration.md`: l.58, l.79, l.90-95.
- `forge/mechanisms.json`: l.1-2, l.39-52.
- `forge/tools/size_ratchet.py`: l.74-83, l.104-113, l.131-148.
- `forge/tests/test_token_tools.py`: l.20-25, l.405-445.
- `forge/tests/test_start_tools.py`: l.176-247.
- `forge/tests/test_band.py`: l.26-45.
- `forge/tests/test_hooks.py`: l.520-531.

**Greps (pattern, path, mode, hit count)**
- `retro` over the repo, files_with_matches: 730 files (too broad, not used).
- `^def |^[A-Z_]+ = |EVIDENCE|NAMES` on `forge/tools/dispatch.py`, content: output seen, count not tallied.
- `def git_refusal|^ROLE_NOTE|^SESSION_RE|^def load|^def ` on `forge/tools/journal.py`, content: output seen, count not tallied.
- `Exit code|refus|def foreign_write|def positional|def parse|def events|PY_ENDS|def python_run` on `forge/hooks`, content: output seen, count not tallied.
- `git reset|reset --hard|git_refusal|clean -f|stash` on `forge`, files_with_matches: 67 files.
- `reset|clean|stash|checkout|restore|DOOR|LETTER|letter` on `forge/hooks/foreign_write.py`, content: output seen, count not tallied.
- `^def (tokens|split|walk|...)|shlex|def .*(cmd|command|shell)\w*\(` on `forge` `*.py`, content: output seen, count not tallied.
- `retro` on `forge/tests`, content: about 19.9 KB output, count not tallied.
- `band\.transcripts|band\.|CLAUDE_CONFIG_DIR|subagents|projects` on `forge/tests`, content: output seen, count not tallied.
- `retro|band\.py|session_counts_tx|transcripts` on `forge/calibration.md`, content: 10 hits.
- `\{"id": "[^"]*(retro|band|journal|worklist|dispatch|size)[^"]*"` on `forge/mechanisms.json`, content, -o: 13 hits.
- `retro|session_counts|...` on `measure/tools/calibration.py`, content: 6 hits.
- `retro\.py|forge/tools/retro|tools/retro` on `forge/tests`, content: 9 hits.
- `SINCE|since` on `forge/tools/retro.py`, count: 15.
- `reset|--hard|clean|stash|...` on `forge/tools/retro.py`, count: 8 (negative), content shown (8 lines).
- `refus` on `forge/tools/retro.py`, count: 48 (positive control).
- `--hard|git clean|stash|push --force|rm -r|irreversible` on `forge`, `*.py`, count: 49 across 8 files.
- `EVENTS|"refuse"|CLOSED|EVENT` on `forge/tools/journal.py`, content: 3 hits shown.
- `"id": "tests".{0,420}` and command grep on `forge/ci-jobs.json`: 1 row each.
- `narrow|pytest|-k |local` on `forge/TESTING.md`: 3 hits.
- `^KEYS|^def answered|...` on `forge/tools` and `forge/hooks` (glob-limited): 14 hits.
- Title grep on `forge/siblings.md`: 1 hit.
- Retro-file grep on `forge/calibration.md`: 10 hits.

**Verification run:** not required. No edits were made, and journal.py was not run.

## Not done
- No transcript sample was checked, so whether a refused hook's stderr reaches the Bash `tool_result` text is not verified. It matters for any destructive-command counter that reads refusals from transcripts.
- `forge/hooks/budget.py::shell_door`, `forge/tools/ci.py::shell`, `forge/hooks/_io.py::parse_nt`/`parse_ps`, and `forge/tools/dispatch.py::parse` were not read.
- `forge/hooks/foreign_write.py::main_refusal` and `git_writes` bodies were not read, so the exact condition under which letter (a) fires for `reset --hard` was not traced beyond the docstring.
- Not checked: the body of `forge/tests/test_irreversible.py` beyond the `git clean -fd` parametrize row, and the individual `test_retro_*` assertions beyond their names and the quoted lines.
- The `K5` discrepancy in `session_counts_tx`'s docstring was not resolved.
- Memory: not used. Nothing in memory bore on this recon.
