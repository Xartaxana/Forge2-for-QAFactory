# Verdict: build of row F32, branch w/t-11750QAK at 614840dd0 (t-11753QAK)

Diff `3f4aab960..614840dd0`, judged against 20261230-notes-into-rules-spec.md (r2). Ruled texts and forks are not reopened.

build (whole): fit_with_fixes -- two fixes, none blocks; one measurement of the Lead's stands before the landing (R1)
(a) `forge/hooks/budget.py`: fit -- code and text equal the spec's; the registered entry prints the line in the host's form
(b) `forge/hooks/git/pre-commit`: fit -- shown on real commits through `core.hooksPath`
(c), (d) texts: fit -- byte for byte; (c2) is not in the tree
tests: fit_with_fixes -- N1: one row is missing, one goes
records: fit_with_fixes -- N2: one wrong number
docs `forge/docs/checks.md`: fit -- its new sentence is true to the code

## Findings

**N1. Codex's silence is held by no row. Blocks: no; fix before the merge.** `forge/tests/test_hooks.py`, `test_a_foreground_wait_is_told`. With ` or not host_row(payload).get("wakes")` taken out of `wait_line`, all ten rows stay green (probe 1). A Codex session would then be told "its end wakes you", which is not measured there. The behaviour itself is right today (Spot-checks, 3).

Rows judged one by one: nine show something of their own (a loop over several lines; a worker; `gh --watch`; a background call; the PowerShell form; 60 s and 59 s, the two sides of one threshold; the dispatch form; text after `<<`). The tenth, 4,000 blanks and `sleep 90`, pins a silence the spec names as a harmless limit, not as wanted behaviour: cut it, and let the Codex row take its place. Replace from `@pytest.mark.parametrize("tool,cmd,agent,back,told", [` to the end of that test; the `expected from:` line above it stays:

```python
@pytest.mark.parametrize("tool,cmd,more,told", [  # `more`: payload keys; they stand in tool_input too, where only run_in_background is read
    ("Bash", "while true\ndo sleep 30\ndone", {}, True), ("Bash", "while true\ndo sleep 30\ndone", {"agent_id": "a1"}, False),
    ("Bash", "gh pr checks 4 --watch", {}, True), ("Bash", "gh pr checks 4 --watch", {"run_in_background": True}, False),
    ("PowerShell", "Start-Sleep -Seconds 120", {}, True), ("Bash", "sleep 60", {}, True), ("Bash", "sleep 59", {}, False),
    ("Bash", "sleep 90", {"forge_host": "codex"}, False), ("Bash", NEW_CMD + "; sleep 90", {}, False),
    ("Bash", "cat > n <<E\nsleep 90\nE", {}, False)])
def test_a_foreground_wait_is_told(tmp_path, tool, cmd, more, told):
    root, tp = fx(tmp_path)
    p = {"session_id": "s1", "transcript_path": tp, "cwd": root, "tool_name": tool, "tool_input": {"command": cmd, **more}, **more}
    out = hook("budget.py", ["--root", root], root, json.dumps(p).encode())[1]
    assert ("foreground wait: the owner cannot talk to you" in out) == told
```

**N2. A wrong count in the record. Blocks: no; fix before the merge.** `forge/mechanisms.json`, row `forge/hooks/git/pre-commit`, `cost`: "46 nonblank lines of code". The file has 47 at e0e1ec695 and at the head (`grep -c '[^[:space:]]'`; the same count gives 842 for budget.py, as its row says). Replace `46 nonblank lines of code; one scan` by:
> 47 nonblank lines of code; one scan

## Requests to the Lead
- **R1.** The spec's section 7 asks for the key `run_in_background` in a real hook input before the accept; "with no key there, (a) is not landed". I found no witness of it in the journal lines of t-11750QAK or in the Lead's scratch folder. My payload carries the key because I wrote it there: it proves the code, not the host.
- **R2.** The branch is not on origin, so the ratchets and the full set have no CI run yet. The builder's `ci.py --local` exit 0 is known to me only from the journal's return line.

## Seam and class notes
- Q1 fit to spec: fit -- every edge of sections 2 and 3 that a commit or a payload can show was run.
- Q2 silent decisions: fit -- `sleep 5` of the spec's table became the pair 60 and 59: stronger. The `noqa` mark of the spec's block was dropped for the suppress ratchet; code unchanged.
- Q3 seams: fit -- additive; `remind` keeps its order; the displaced two-line comment stands beside its own test again.
- Q4 class: fit -- `shape_of` reads the widened `WAIT_LOOP`; its rows and the `hung` rows are green.
- Q5 tests: N1. 37 test lines against 37 code lines added on the branch (22 in budget.py, 15 in pre-commit): inside TESTING item 5, at its edge; the replacement keeps 37. The estimate of 30 is no limit. The commit test's six states each differ; nothing to cut there. The two tests ran in 5.4 s.
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `WAIT_LOOP`, `wait-loop`, `foreground wait`, `gates: ok` outside specs and archive; one loop pattern, two readers. `.git/HEAD` beside `journal.linked_worktree` is ruled (F2).
- Q7 CODE QUALITY: none found: both functions are under 12 lines, one nesting level, no unread result.
- Q8 hygiene: fit -- no CRLF came in, mode 100755 kept, `git diff --check` silent.
- Q9 ratchets: no row raised in the diff; the run itself is R2.
- Q10 architecture: n/a -- the forge has no frame spec. VARIETY: fit -- an unknown host is read as the default and gets advice only; an unreadable HEAD gives silence; nothing stops a stage.
- Q11: fit -- two hints, no refusal, no judgment moved.
- Q12 one road: fit -- the host's difference is the data row `wakes`, absent means silent.
- Factory node: n/a -- nothing under `factory/`.
- otherwise: a host with no `wakes` -> silent; a loose HEAD -> silent; a cherry-pick on main -> no pre-commit runs, no line, and pre-push still judges it (the spec names only the clean merge; the same harmless silence).
- Commit lines: `docs:` true in all three commits; the sentence of `checks.md` was read against the diff.

class completeness: walked -- host (default, Codex), caller (main, worker), wait (loop, sleep, watch, background, heredoc, dispatch form), checkout (main, linked on main, linked on another branch, loose HEAD), commit (passed, refused, `-a` from a subfolder, merge finished by commit, cherry-pick), hooks path (absolute, relative).

replacement texts: N1, N2 re-read; not re-read: none. N1 was run in the clone: 10 rows and the commit test green, 37 lines added in all. With `wakes` given to the Codex row in memory, `wait_line` speaks on N1's Codex input, so that row can fail.

## Spot-checks
1. **A commit through `core.hooksPath`.** Scratch clone at the head, the path set by the repository's own `session_start.set_hooks_path` (answer: `set`, absolute path).
   - on `main`: `gates: ok (1 checks)`, then the NOTE whole; exit 0; 0.78 s for the whole commit
   - on `main` with a staged value shaped like a cloud access key id: refused, exit 1, no NOTE
   - on `side`: `gates: ok (1 checks)` alone; exit 0
   - in a linked worktree, once on `main` and once on `w/x`: `gates: ok (1 checks)` alone; exit 0
   - with the relative path `forge/hooks/git`, as the owner's checkout has it: the NOTE again
   - time added: `after_commit()` takes 0.07 ms (mean of 200)
2. **The advice as the host receives it.** The PreToolUse command of `.claude/settings.json`, run through bash with `CLAUDE_PROJECT_DIR` set and a payload in the host's form. `sleep 120`: exit 0, nothing on stderr, one JSON object, `hookSpecificOutput.additionalContext` ends with the ruled text whole; no permission decision in it. Told too: a PowerShell loop, `gh run watch 1`. Not told: the same `sleep 120` in the background, by a worker, `ls`, `sleep 5`.
3. **Codex.** Its registered Windows command, four waits (`sleep 120`, a loop under `exec_command`, `Start-Sleep -Seconds 120`, `gh pr checks 4 --watch`): exit 0, its other lines printed, the wait line in none.
4. **Texts.** Compared by code with the spec's quotes: (a) 369 bytes, (c) 200, (d) 336, each equal; both code blocks equal but for the `noqa` mark.

## Probes
Runner `forge/tools/mutate_once.py --root <clone>`, clean tree before and after; control for 1 and 2: 10 passed.
1. budget.py, the `wakes` test dropped: `outcome: survived` -> N1.
2. budget.py, the cut at `READ_MAX` dropped: `outcome: killed`, by the 4,000-blank row alone. The cut bounds the pattern's time; that a long command goes untold is no behaviour anyone needs, so the row still goes.
3. pre-commit, the NOTE told after a refusal: `outcome: invalid`: the runner takes only `.py` targets. No fourth run. The refused commit above shows the silence, and the plan review saw this mutant turn the planned test red.

snag: `mutate_once.py` refuses `forge/hooks/git/*` -> new behaviour of a git hook cannot be probed by the one road -> let its target rule take the tracked files of that folder.

## Trail
- Read: the dispatch header, spec, plan review, TESTING.md; the whole diff and three commit messages; `budget.py` (HOSTS, patterns, `host_row`, `shape_of`, `evaluate`'s line), `pre-commit`, `codex_hook.py`, `session_start.set_hooks_path`, `.claude/settings.json`, `.codex/hooks.json`, `checks.md` (hooks part), `session.md` (part), the fixtures of `test_hooks.py`.
- Narrow run in the clone, on `main` of a main checkout: `60 passed, 406 deselected in 20.73s`.
- `refs: green`; `words.py check` exit 0, no red line; W-995EIN stands in the branch's `owner-words.yaml`.
- origin/main at 91931a33 changed none of the diff's files since the base.
- Not measured: the live hook input (R1), CI (R2).
