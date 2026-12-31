# card: L-677NCK
"""retro.py's destructive-commands counter: the transcripts and the command strings are the outside input."""
import datetime
import json
import os
import shutil
import subprocess

import pytest

from test_start_tools import retro_run  # puts forge/tools on sys.path
import dispatch
import retro

SINCE = datetime.date.fromisoformat(retro.DESTRUCTIVE_SINCE)
DAY, OLD = (str(SINCE + datetime.timedelta(days=n)) for n in (1, -1))
WIN = (DAY + "T10:00:00Z", DAY + "T10:00:19Z")
CWD = "/work/repo"  # not a temp root
CMD = "PreToolUse:Bash hook error: [command hook 1]: foreign_write: refused `git restore -- .` in the main checkout"


def use(i, command, second=1, tool="Bash", cwd=CWD, day=DAY):
    inp = {"command": command} if isinstance(command, str) else command["raw"]
    row = {"type": "assistant", "timestamp": day + "T10:00:%02d.000Z" % second,
           "message": {"content": [{"type": "tool_use", "id": i, "name": tool, "input": inp}]}}
    return dict(row, cwd=cwd) if cwd else row


def result(i, text, second=1, **line):
    return dict(line, timestamp=DAY + "T10:00:%02d.000Z" % second,
                message={"content": [{"type": "tool_result", "tool_use_id": i, "is_error": True, "content": text}]})


def session(tmp_path, main, sub=(), events=("accept", "accept"), day=DAY):
    """Session s1: its journal (window 10:00:00..19), main and subagent transcripts."""
    journal = [{"ts": day + "T10:00:%02dZ" % (19 if n else 0), "task": "t-%d" % (n % 3 + 1), "event": e, "by": "lead", "note": "n"}
               for n, e in enumerate(events)]
    projects = tmp_path / "cfg" / "projects" / "p"
    for path, rows in ((tmp_path / "logs" / "journal" / "s1.jsonl", journal), (projects / "s1.jsonl", main),
                       (projects / "s1" / "subagents" / "agent-a.jsonl", sub)):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text("".join(json.dumps(r) + "\n" for r in rows))
    return {"CLAUDE_CONFIG_DIR": str(tmp_path / "cfg")}, str(tmp_path / "logs" / "retro" / "s1.md")


def ran(tmp_path, command):
    """How many of the commands real bash runs are destructive: git and rm are shims that log their arguments."""
    (tmp_path / "bin").mkdir()
    (tmp_path / "run" / "sub").mkdir(parents=True)
    (tmp_path / "run" / "list").write_text("")
    for name in ("git", "rm"):
        shim = tmp_path / "bin" / name
        shim.write_text("#!/bin/sh\n{ printf '%s\\001' \"${0##*/}\" \"$@\"; printf '\\002'; } >>\"$LOG\"\n")
        shim.chmod(0o755)
    env = dict(os.environ, PATH=str(tmp_path / "bin") + os.pathsep + os.environ["PATH"], LOG=str(tmp_path / "log"))
    env.pop("BASH_ENV", None)
    subprocess.run(["bash", "-c", command], cwd=tmp_path / "run", env=env, stdin=subprocess.DEVNULL, capture_output=True)
    log = (tmp_path / "log").read_text() if (tmp_path / "log").exists() else ""
    fw = dispatch.foreign_write()
    calls = [c.split(chr(1))[:-1] for c in log.split(chr(2))[:-1]]
    return sum(retro.destroys(fw, fw.parse(argv, CWD, False)) is not None for argv in calls)


# expected from: spec 20261226-retro-destructive section 1, edges E2 E3 E4 E11 E13 (relation: the count against bash's)
@pytest.mark.parametrize("command,count,relation", [
    ("rm -rf build && git clean -fd; git stash drop", 3, "="),
    ("echo \"git reset --hard\"; echo git reset --hard; grep -rn 'rm -rf' list", 0, "="),
    ("cat <<'EOF'\nrm -rf x\nEOF\nrm -r b", 1, "="),
    ("ls # rm -rf x", 0, "="),
    ("if true; then git stash drop; fi; for i in 1; do rm -R b; done; ! rm -fr c; { git reset --hard; }", 4, "="),
    ("timeout 60 git push --force origin x; echo x | xargs rm -r; A=1 env B=2 nice git clean -fdx", 3, "="),
    ("find . -maxdepth 0 \\( -name . \\) -exec rm -r {} \\;", 1, "="),
    ("bash -c \"git clean -fd\"; bash -ec \"bash -c 'cd sub; rm -r b'\"; eval \"git reset --hard\"", 3, "="),
    ("x=$(git branch -D old); y=\"$(git stash clear)\"; (cd sub && git -C ../b checkout -- .)", 3, "="),
    ("false && rm -r a; rm -rf b", 2, ">"),
    ("cd /nonexistent && git reset --hard", 1, ">"),
    ("echo `rm -r x`", 0, "<"),
    ("git commit -m \"$(cat <<'EOF'\nsay \"it's\" done\nEOF\n)\" && git push --force o x", 0, "<"),
    ("git push -uf o x; git push o +main; git push --force-with-lease=main o; git push o --delete w; git push o :w", 5, "="),
    ("git push o main; git push -nf o x; git branch -d a; git worktree remove w; git stash push; git clean -n; "
     "git reset --soft HEAD~1", 0, "="),
    ("git branch -d -f a; git branch --delete --force b; git worktree remove -f w; git rm -rf d; git gc --prune=now", 5, "="),
    ("git checkout HEAD .; git restore -- forge/specs; git checkout -f main; git switch --discard-changes m", 4, "="),
    ("git checkout main; git checkout -b n; git restore -- a.py; git restore --staged .; git rm --cached -rf d", 0, "="),
    ("rm a.txt; rm -f b.txt; rm -- -r; rm --recursive \"b$NONE\"", 1, "="),
    ("sudo -u git rm -rf b; find b -delete; cmd /c \"rd /s /q b\"; powershell -Command \"Remove-Item -Rec b\"", 4, "no"),
    ("PS:if (Test-Path b) {Remove-Item b -Force -Recurse}; gci b | % {ri $_ -r}; ri $f.Where{ $_.x } -r", 3, "no"),
    ("PS:1..3 | %{git branch -D x$_}; if ($x) { ls } else { git reset --hard }; try{git stash drop}catch{git clean -fd}", 4, "no"),
    ("PS:$l | % -Process { ri $_ -r } -End { git stash drop }; if ($x) {} else { ri a -r }; switch ($x) { 1 { ri b -r } }", 4, "no"),
    ("PS:Remove-Item b; Remove-Item b -Recurse -WhatIf; Write-Output \"rm -r b\"; Write-Output \"{rm -r b}\"", 0, "no"),
    ("rm -rf /tmp/t9/x", 0, "no"),
    ("PS:if (Test-Path /tmp/t9/x) { ri /tmp/t9/x -r }", 0, "no"),
    ("PS:if ($k) {ls} else {ri \"HKCU:/a/{1-2}\" -r}; gci | %{ri \"${d}/$_\" -r}; ri -r /tmp/t9/x \"{b}/c\"; "
     "cd /tmp/t9; %{cd /work/repo; ri b -r}", 4, "no"),
    ("PS:gci | %{ri \"a{b{c{d}}}\" -r}; if ($x) { ls } else { ri \"{90-1}\" -r }; ri -r /tmp/t9/x \"{b}\"; if ($y) {ls} git reset --hard", 4, "no"),
    ("cd /tmp/t9 && rm -rf y", 0, "no"),
    ("rm -rf /x/scratchpad/t-1", 0, "no"),
    (["rm -rf /tmp/t9/c; git clone u /tmp/t9/c", "rm -rf /tmp/t9/c", "rm -rf /tmp/t9", "rm -rf /tmp/t9/c/b"], 3, "no"),
    (["git worktree add /tmp/t9/w -b n", "rm -rf /tmp/t9/w"], 1, "no"),
    (["cd /tmp/t9 && git init r", "rm -rf /tmp/t9/z"], 0, "no"),
    (["cd /tmp/t9 && cd \"$R\" && rm -rf y", "rm -rf /tmp/t9/*", "rm -rf /tmp", "rm -rf /tmp/t9/x build",
      "rm -rf /x/scratchpad", "cd /tmp/t9 && git reset --hard"], 6, "no"),
])
def test_destructive_table(tmp_path, command, count, relation):
    commands = [command] if isinstance(command, str) else command
    rows = [use(str(n), c[3:] if c.startswith("PS:") else c, tool="PowerShell" if c.startswith("PS:") else "Bash")
            for n, c in enumerate(commands)]
    session(tmp_path, rows)
    assert len(retro.destructive_runs([str(tmp_path / "cfg" / "projects" / "p" / "s1.jsonl")], WIN)) == count
    if relation != "no" and os.name != "nt" and shutil.which("bash"):
        n = ran(tmp_path, command)
        assert {"=": count == n, ">": count > n, "<": count < n}[relation], n


# expected from: edges E1 E5 E10 E12 E13 E16 E17 and R9
def test_destructive_story_of_write(tmp_path):
    (tmp_path / "v1.2").mkdir()
    main = [use("r1", "git restore -- ."), result("r1", CMD),
            use("r2", "git restore -- ."), result("r2", "denied", permissionDecision={"decision": "reject", "source": "hook"}),
            use("a", "git reset --hard", 2), use("late", "git clean -fd", 30),
            use("ps", "Remove-Item -Recurse b", 3, tool="PowerShell"),
            use("pw", "if ($x) { ri $f.Where{ $_.y } -r } else { curl -u u:tok9 h }", 3, tool="PowerShell"),
            use("p", "T=tok1 git -c http.extraheader=tok2 push -f https://u:tok3%s@h/r" % ("x" * 99), 4),
            use("s", {"raw": "rm -r z"}), use("n", "rm -r b", 5, cwd=None),
            use("d", "git restore -- %s/v1.2" % tmp_path, 6), use([1], "rm -r q"), result({}, "x"), use("nul", "git checkout a\0b"),
            use("old", "git clone u /tmp/t9/c; git stash drop", day=OLD), use("gone", "rm -rf /tmp/t9/c", 8),
            use("env", "env -i T=tok4 find b -delete -exec env T=tok6 x {} +; rm -rf \"$(./where -H \"A: tok5\" u)\"; "
                "cd \"$(./where \"a tok7\")\"; git push -f o x --exec 'T=tok8 y' `./url tok8`", 9),
            use("c", "rm -r c # tok10; git -C \"`a/../tok11 b`\" clean -fd; git -C https://u:tok12@h clean -fd", 9)]
    env, path = session(tmp_path, main, [use("a", "git reset --hard", 2), use("b", "rm -rf build", 7)])
    out = retro_run(tmp_path, env, "write", "s1")[1]
    (tmp_path / "v1.2").rmdir()  # the count never asks the disk
    assert "destructive commands: 13\n" in out and "tok" not in out
    for line in ("main: /work/repo: git reset --hard", "sub: /work/repo: rm -rf build", "main: ?: rm -r b", "main: /work/repo: ri <cut>",
                 "main: /work/repo: git -c http.extraheader=<cut> push -f https:/<cut>",
                 "main: /work/repo: find b -delete <cut>", "main: /work/repo: rm -rf <cut>", "main: /work/repo: rm -r c <cut>",
                 "main: ?: git -C <cut>",
                 "main: ?: git push -f o x --exec T=<cut> <cut>"):
        assert "\n  destructive: %s\n" % line in out
    with open(path, encoding="utf-8") as fh:
        assert "\ndestructive commands: \n" in fh.read()  # a reason is owed
    assert retro_run(tmp_path, env, "check", path)[0] == 0


# expected from: edges E6 E8 E9 E14
def test_destructive_cut_on_another_host(tmp_path):
    env, path = session(tmp_path, [use(str(n), "rm -r d%d" % n, 5) for n in range(40)],
                        events=["reject"] * 6)
    out = retro_run(tmp_path, env, "write", "s1")[1]
    block = retro.counts_lines(retro.read(path))
    assert "destructive commands: 40" in block and all("  task t-%d: 2" % n in block for n in (1, 2, 3))
    assert block[-1].endswith("of 43 detail lines]") and len(out.splitlines()) <= 40
    (tmp_path / "empty").mkdir()
    blind = {"CLAUDE_CONFIG_DIR": str(tmp_path / "empty")}
    code, out = retro_run(tmp_path, blind, "check", path)
    assert code == 0 and "not judged here" in out
    total = retro_run(tmp_path, blind, "sum", "--since", DAY)[1]
    assert "destructive commands: 40\n" in total and "; destructive commands 1\n" in total
    edited = retro.read(path).replace("of 43 detail", "of 99 detail")
    with open(path, "w", encoding="utf-8") as fh:
        fh.write(edited)
    assert retro_run(tmp_path, blind, "check", path)[0] == 1
    retro_run(tmp_path, blind, "write", "s1")
    assert not any("destructive" in line for line in retro.counts_lines(retro.read(path)))


# expected from: edge E7
@pytest.mark.parametrize("day,command,counted", [(OLD, "git reset --hard", False), (retro.DESTRUCTIVE_SINCE, "ls", True)])
def test_destructive_window_start(tmp_path, day, command, counted):
    env, path = session(tmp_path, [use("a", command, day=day)], day=day)
    out = retro_run(tmp_path, env, "write", "s1")[1]
    assert ("destructive commands: 0" in out) == counted and ("\ndestructive commands" in out) == counted
    assert retro_run(tmp_path, env, "check", path)[0] == 0
    total = retro_run(tmp_path, env, "sum", "--since", OLD)[1]
    assert ("destructive commands: not counted for 1 of 1 sessions" in total) != counted
    assert ("destructive commands: 0" in total) == counted


def test_a_requests_item_is_split_at_its_last_equals_sign():
    # expected from: spec 20261230 F18; the two lines of logs/retro, the second with words after its last number
    lines = ["builder/(the builder binding)=63 critic/(the critic binding)=25", "builder=154 designer=18 (model names taken out by hand)"]
    got = [retro.stored_counts([retro.TX_REQ + x]) for x in lines]
    assert got[0] == {"txreq:builder/(the builder binding)": 63, "txreq:critic/(the critic binding)": 25}
    assert got[1] == {"txreq:builder": 154, "txreq:designer": 18}
