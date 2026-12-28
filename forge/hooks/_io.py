# card: C1-5
"""The ONE reader of a hook's input, the guard around a hook body and the ONE journal helper (cards C1-5, B9, B17).

The file name is B17's, but `_io` is also a CPython built-in module: `import _io` never finds this file, so every hook
loads it by path through hio.py. B17 adds write_output, run_steps and the policy table here.
"""
import importlib
import json
import os
import posixpath
import re
import subprocess
import sys
import threading


def genv(keep=()):
    """The environment of a subprocess: no GIT_* variable except the names in keep (an inherited GIT_DIR or GIT_INDEX_FILE
    would aim a fixture or ci.py at the wrong repository). Only secret_scan's reads of the repository git is committing keep
    GIT_INDEX_FILE, GIT_DIR, GIT_WORK_TREE: `git commit -a` and `git commit <path>` point the first at a temporary index
    (t-1983 F1). GIT_NO_REPLACE_OBJECTS=1 always: `git push` and a clone send the real object, never a `git replace`
    stand-in, so a guard that read the stand-in passed the secret it hid (t-11383ZSB)."""
    return dict({k: v for k, v in os.environ.items() if not k.startswith("GIT_") or k in keep}, GIT_NO_REPLACE_OBJECTS="1")


def tool_module(name):
    """The ONE lazy import of a forge/tools module beside this file (t-2140 N5: three copies of these lines): the folder goes on
    sys.path once, then importlib. It raises; each caller keeps its own except (is_main_checkout none: G1)."""
    tools = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools")
    if tools not in sys.path:
        sys.path.insert(0, tools)
    return importlib.import_module(name)


def project_keys(root, keys):
    """The ONE road of a hook to the project data file: (values, faults, note). values: the sound keys of `keys`; faults:
    {key: text} of the others, every key when the file as a whole cannot be read; note: one line for the faults of keys this
    hook does not read, else "". It raises when project.py itself does; each caller, or its guard, judges that."""
    data, problems = tool_module("project").load(root)
    faults = {k: p.text for p in problems for k in keys if p.key in (None, k)}
    rest = [p.text for p in problems if p.key is not None and p.key not in keys]
    note = ""
    if rest:
        more = " (and %d more)" % (len(rest) - 1) if len(rest) > 1 else ""
        note = "project data: %s%s; all of them: python -B forge/tools/project.py check" % (clip(rest[0], 200), more)
    return {k: data[k] for k in keys if k not in faults}, faults, note


def key_door(key):
    """The door of a fault of one key, said before the fault: accept keeps only the first 300 characters. An old branch takes
    the one file first and commits: git refuses the merge itself while the refused commit's files are staged."""
    return ("repair the key %s in forge/project/project.json, or restore that file from git (a branch older than the file: "
            "git checkout main -- forge/project/project.json, commit, then git merge main)" % key)


def is_main_checkout(tree):
    """B14 rule 3 (t-2134 F4): (main, why) by journal.linked_worktree, the one rule (L-50); main is False only for `linked`, an
    unknown is judged as the main checkout with why naming it (the card: errs toward refusing). Imported lazily: a broken
    journal.py raises into the hook's guard, which keeps its own error behaviour (G1)."""
    kind, why = tool_module("journal").linked_worktree(tree)
    return kind != "linked", why


def dirty_paths(git, tree):
    """The count of `git status` paths, untracked included, ignored excluded. The two flags fix the answer against
    status.showUntrackedFiles and submodule ignore config, which would hide an irreversible loss (t-2134 F1)."""
    out = git(tree, "status", "--porcelain", "--untracked-files=normal", "--ignore-submodules=none")
    return len(out.decode("utf-8", "replace").splitlines())


DEFAULTS = {"old_process_s": 7200, "rows_max": 5, "process_list_timeout_s": 5, "stdin_max_bytes": 16777216, "start_budget_s": 30,
            "git_timeout_s": 5, "hung_after_s": 3600, "hung_check_period_s": 420}
CUT = 64  # one cut for every outside value (journal fields, command heads, paths)
CMD_MAX = 65536  # a longer command line is cut before it is read
NT_DATE = re.compile(r"/Date\((-?\d+)\)/")
PS_NT = ("[Console]::OutputEncoding=[Text.Encoding]::UTF8; Get-CimInstance Win32_Process | "
         "Select-Object ProcessId,ParentProcessId,CreationDate,CommandLine | ConvertTo-Json -Compress")


def path_form(p, cwd=""):
    """Unify slashes, drop a leading //?/ or //./ (//?/UNC/ -> //), drop trailing dots and spaces of each component (Win32
    does), MSYS /c/x -> c:/x, collapse ..; a relative path resolves against cwd. Case is kept: a base that reaches a git
    call must still name the directory on a case-sensitive disk (t-2134 F5)."""
    p = re.sub(r"^//[?.]/(UNC/)?", lambda m: "//" if m.group(1) else "", p.replace("\\", "/"), flags=re.I)
    p = "/".join(c if c in (".", "..") else c.rstrip(". ") for c in p.split("/"))
    p = re.sub(r"^/([A-Za-z])(?=/|$)", r"\1:", p)
    if cwd and not re.match(r"[A-Za-z]:/|/", p):
        p = path_form(cwd) + "/" + p
    return posixpath.normpath(p)


def clip(value, cut=CUT):
    """An outside value on one line: control characters as \\uXXXX, cut at `cut` characters."""
    return "".join(c if c.isprintable() else "\\u%04x" % ord(c) for c in str(value))[:cut]


def age(seconds):
    m = max(0, int(seconds)) // 60
    return "%dm" % m if m < 60 else "%dh%02dm" % divmod(m, 60) if m < 1440 else "%dd%02dh" % (m // 1440, m % 1440 // 60)


def head(command):
    """The executable's basename plus its arguments, cut like every outside value (t-1973 F7 (c))."""
    c = command.strip()
    exe, rest = c[1:].partition('"')[::2] if c.startswith('"') else c.partition(" ")[::2]
    return clip((re.split(r"[/\\]", exe)[-1] + " " + rest.strip()).strip())


def parse_nt(text):
    data = json.loads(text)
    data = [data] if isinstance(data, dict) else data
    if not isinstance(data, list):
        raise ValueError("not a list")
    out = []
    for d in data:
        d = d if isinstance(d, dict) else {}
        m, pid, ppid = NT_DATE.match(str(d.get("CreationDate") or "")), d.get("ProcessId"), d.get("ParentProcessId")
        ok = m and isinstance(pid, int) and isinstance(ppid, int)
        out.append((pid, ppid, int(m.group(1)) / 1000.0, d.get("CommandLine") or "") if ok else None)
    return out


def parse_ps(text, now_s):
    out = []
    for line in (x for x in text.splitlines() if x.strip()):
        parts = line.split(None, 3)
        ok = len(parts) >= 3 and all(p.isdigit() for p in parts[:3])
        out.append((int(parts[0]), int(parts[1]), now_s - int(parts[2]), parts[3] if len(parts) > 3 else "") if ok else None)
    return out


def process_list(now_s, timeout_s):
    """(rows, unreadable, why): rows [(pid, ppid, created_s, command)] from ONE OS call, or None with why. The ONE
    listing (B17 (d) start line, B17 (f) hung check; the start budget is the caller's)."""
    if os.name == "nt":
        argv, kw = ["powershell", "-NoProfile", "-NonInteractive", "-Command", PS_NT], {"creationflags": 0x08000000}
    else:
        argv, kw = ["ps", "-eo", "pid=,ppid=,etimes=,args="], {}
    try:
        r = subprocess.run(argv, capture_output=True, timeout=timeout_s, **kw)
        text = r.stdout.decode("utf-8")
        raw = (parse_nt(text) if os.name == "nt" else parse_ps(text, now_s)) if text.strip() and not r.returncode else None
    except subprocess.TimeoutExpired:
        return None, 0, "process list slower than %d s" % timeout_s
    except (OSError, ValueError) as exc:
        return None, 0, "process list unreadable: %s" % clip(exc)
    if raw is None:
        return None, 0, "process list exit %d, %d bytes" % (r.returncode, len(r.stdout))
    rows = [x for x in raw if x]
    return (rows or None), len(raw) - len(rows), ("" if rows else "all rows unreadable")


def valid_parent(by, row):
    """The parent row of `row` when it is listed and created at or before the child, else None (a reused pid is no parent).
    The ONE parent-link predicate."""
    p = by.get(row[1])
    return p if p and p[2] <= row[2] else None


def ancestors(by):
    """The ONE chain walk: the hook's pid and its ancestors by valid_parent, a list, the hook first."""
    out, pid = [], os.getpid()
    while pid in by and pid not in out:
        out.append(pid)
        p = valid_parent(by, by[pid])
        pid = p[0] if p else None
    return out


def limits(path=None):
    """(values, note): the eight keys of limits.json (B17); an absent or unreadable file, a missing key, a value that is not an
    integer >= 1 -> the default for it and the note `limits.json missing: defaults` (the line is printed by the caller)."""
    got, bad = {}, False
    try:
        with open(path or os.path.join(os.path.dirname(os.path.abspath(__file__)), "limits.json"), encoding="utf-8") as fh:
            got = json.load(fh)
    except (OSError, ValueError):
        bad = True
    got = got if isinstance(got, dict) else {}
    out = {k: got[k] if type(got.get(k)) is int and got[k] >= 1 else d for k, d in DEFAULTS.items()}
    return out, "limits.json missing: defaults" if bad or out != {k: got.get(k) for k in DEFAULTS} else ""


def write_output(text, deadline_s=5, stream=None):
    """B17 (a): the final stdout write runs on a daemon thread with a deadline; a stuck pipe ends the hook at once
    with no further write. Bytes go to `.buffer` when there is one (Windows' text layer would turn \n into \r\n). True when written."""
    out, done = stream or sys.stdout, []

    def put():
        try:
            out.flush()
            data = text.encode("utf-8", "replace")
            if hasattr(out, "buffer"):
                out.buffer.write(data)
                out.buffer.flush()
            else:
                out.write(text)
                out.flush()
            done.append(1)
        except (OSError, ValueError):
            pass

    t = threading.Thread(target=put, daemon=True)
    t.start()
    t.join(deadline_s)
    return bool(done)


# The door of a refusal the hook did not judge (own error, crash, timeout, a silent exit): card B19's door form, AR-9 (review
# t-9123 F1 analog); CLAUDE.md: a hook that cannot find its script -> stop and tell the owner.
HOOK_DOOR = "the hook itself failed, not your change -- stop and tell the owner"


def refused_lines(name, text, code):
    """The lines of a refuse step that refused, ending with exactly one door line (AR-9, structural): its own text when its last
    non-empty line starts with `door:` (refuse_git), else the text (or the fallback for a silent exit) and the HOOK_DOOR line --
    an unguarded traceback or a `door:` line in the middle included (the Lead's call, t-9123)."""
    own = text.rstrip() or "%s refused (exit %s)" % (name, code)
    return [own] if own.splitlines()[-1].startswith("door:") else [own, "door: " + HOOK_DOOR]  # no strip: `  door:` (t-9123 N5)


def one_step(run, name, argv, stdin_text, timeout_s, keep):
    """(stdout + stderr, exit code) of one step; (`<name> did not run: <why>`, None) for a crash or a timeout. Split from run_steps
    to keep it under complexity 15 (t-9123 follow-up)."""
    try:
        r = run(argv, input=stdin_text, capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=timeout_s,
                env=genv(keep))
    except (OSError, subprocess.SubprocessError) as exc:
        return "%s did not run: %s" % (name, exc), None
    return (r.stdout or "") + (r.stderr or ""), r.returncode


def run_steps(steps, stdin_text, hook_argv, run=subprocess.run, keep=()):
    """B17 (b): steps (name, argv, kind refuse|warn, timeout_s) run in the written order, each with the hook's stdin text and
    its argv after its own; the FIRST refusal stops (its own exit code; a crash or timeout of a refuse step is code 1). A warn
    step never changes the code: its text shows when a line starts with WARN, a crashed one shows in full, is not counted and is
    named in the closing line; a warn step that exits non-zero without a WARN line is read as crashed too (an unknown never reads as
    pass, AR-27). keep: GIT_* names a step still needs (a hook of the repository git is committing). Returns (code, text lines)."""
    lines, ran, missed = [], 0, []
    for name, argv, kind, timeout_s in steps:
        text, code = one_step(run, name, list(argv) + list(hook_argv), stdin_text, timeout_s, keep)
        # fail closed: every kind but exactly `warn` refuses, so a mistyped kind never passes a push as checked (t-2127 N1)
        if kind != "warn" and code != 0:
            return (code or 1), lines + refused_lines(name, text, code)
        warned = any(x.startswith("WARN") and x.strip() != "WARN: ok" for x in text.splitlines())
        if kind == "warn" and (code is None or (code != 0 and not warned)):
            lines.append(text.rstrip() or "%s exited %s" % (name, code))
            missed.append(name)
            continue
        ran += 1
        lines += [text.rstrip()] if warned else []
    tail = ", %s did not run" % ", ".join(missed) if missed else ""
    return 0, lines + ["gates: ok (%d checks%s)" % (ran, tail)]


def _pull(fd, deadline_s, limit):
    """Return (bytes or None, note): at most limit bytes are accepted, one more is refused."""
    buf, err = [], []

    def pump():
        n = 0
        try:
            while n <= limit:
                b = os.read(fd, 65536)
                if not b:
                    return
                buf.append(b)
                n += len(b)
        except OSError as exc:
            err.append(exc)

    t = threading.Thread(target=pump, daemon=True)
    t.start()
    t.join(deadline_s)
    if t.is_alive():
        return None, "no end of input within %s s" % deadline_s
    data = b"".join(buf)
    if err:
        return None, "unreadable input: %s" % err[0]
    return (None, "input over %d bytes" % limit) if len(data) > limit else (data, "")


def read_input(form, deadline_s=10, max_bytes=None, fd=None):
    """Return (value, note). Form json: an object, else None + why. Form lines: a list of str (None for a line that is not
    UTF-8), [] for an empty input, None + why when the input cannot be read. Form none: nothing is read."""
    if form == "none":
        return None, ""
    try:
        fd = sys.stdin.fileno() if fd is None else fd
        if os.isatty(fd):
            return None, "input is a terminal"
    except (ValueError, OSError, AttributeError) as exc:
        return None, "no input: %s" % exc
    data, note = _pull(fd, deadline_s, max_bytes or limits()[0]["stdin_max_bytes"])
    if data is None:
        return None, note
    if form == "lines":
        rows = data.split(b"\n")
        rows = rows[:-1] if rows[-1] == b"" else rows
        out = []
        for r in rows:
            try:
                out.append(r.decode("utf-8").rstrip("\r"))
            except UnicodeDecodeError:
                out.append(None)
        return out, ""
    if not data.strip():
        return None, "empty input"
    try:
        obj = json.loads(data.decode("utf-8"))
    except UnicodeDecodeError:
        return None, "input is not UTF-8"
    except ValueError:
        return None, "input is not JSON"
    return (obj, "") if isinstance(obj, dict) else (None, "input is not a JSON object")


def guard(body, policy, form, root=None, code=1):
    """Read the input, run body(value, note) -> exit code. A raise: policy `warn` gives one visible line, exit 0 and, with a
    root and a known session id, one `hook_failed` journal line (B5's event; B17 (a)); policy `refuse` (git hooks: irreversible
    acts fail closed) gives the line `refused` and exit `code`."""
    name = os.path.splitext(os.path.basename(sys.argv[0]))[0]
    for s in (sys.stdout, sys.stderr):
        s.reconfigure(encoding="utf-8", errors="replace")
    value = None
    try:
        value, note = read_input(form)
        return body(value, note)
    except Exception as exc:  # noqa: BLE001 -- the whole point of the guard
        # fail closed: only the policy `warn` passes on an own error, so a mistyped policy never lets a push through (t-2127 F1)
        print("%s %s: own error: %r" % (name, "not checked" if policy == "warn" else "refused", exc), file=sys.stderr)
        if policy != "warn":
            print("door: " + HOOK_DOOR, file=sys.stderr)  # a refusal names its door (AR-9); warn refuses nothing
            return code
        if root and isinstance(value, dict):
            journal(root, "hook_failed", name, value.get("session_id"), ("%s: own error: %r" % (name, exc))[:250])
        return 0


def refuse_git(root, hook, text, door):
    """A git hook's refusal: the text on stderr, then always one last line `door: <door>` (AR-9: the door reached only the
    journal, review t-9123 F1; a caller naming none prints `?`, never silence, AR-27), and one `refuse` line in the session's
    own journal (FORGE_SESSION; L-650BVV; no root known: no line; no session id: no line, said on stderr). The door line is printed after the journal call, so a `journal not written` line never ends it."""
    print("%s: refused: %s" % (hook, text), file=sys.stderr)
    if root:
        journal(root, "refuse", hook, os.environ.get("FORGE_SESSION"), "%s: %s" % (hook, door))
    print("door: %s" % ((door or "").strip() or "? (none named)"), file=sys.stderr)
    return 1


def path_given(root):
    """A str (a PathLike through os.fspath) non-empty, no NUL: `git -C ""` judges the process cwd's checkout (t-2140 F-e), None
    or 5 cannot be judged (F6); a NUL raised ValueError in subprocess, a bytes fspath TypeError in os.path.join (t-2141 N1)."""
    try:
        p = os.fspath(root)
    except TypeError:  # None, numbers, a PathLike whose __fspath__ gives neither str nor bytes
        return False
    return isinstance(p, str) and bool(p) and "\x00" not in p


def checkout_of(root, wait=None):
    """(kind, path, why), the core of main_checkout and journal_root (t-2140 F1 (b): one git judgment). kind is
    journal.linked_worktree's (L-50), None before it is asked. The path is proven, never guessed (AR-27; review-2 N1: dirname
    of the common dir named a folder in no repository, or another forge checkout, AR-14): one rev-parse on the candidate, judged
    by its exit code (a bare repo still prints its git dir on exit 128, F-b); a linked root's candidate must have the common dir
    as its own git dir. The answer is git's --show-toplevel, so a subdirectory root answers its top. wait: per git call."""
    if not path_given(root):
        return None, None, "no root"
    try:
        jr = tool_module("journal")
    except Exception as exc:  # noqa: BLE001 -- a broken journal.py is a why here, not a raise (G1)
        return None, None, "main checkout not judged: %r" % exc
    wait = wait or DEFAULTS["git_timeout_s"]
    kind, why = jr.linked_worktree(root, wait)
    if kind == "unknown":
        return kind, None, why
    cand, common = root, None
    if kind == "linked":
        common, why = jr.git_text(root, ["rev-parse", "--path-format=absolute", "--git-common-dir"], wait)
        if common is None:
            return kind, None, why
        common = common.strip()
        cand = os.path.dirname(os.path.normpath(common))
    out, why = jr.git_text(cand, ["rev-parse", "--path-format=absolute", "--git-dir", "--show-toplevel"], wait)
    if out is None:
        return kind, None, why if common is None else "main checkout not found: %s: %s" % (common, why)
    lines = out.splitlines()
    if len(lines) != 2:
        return kind, None, "git answered %d lines, not 2" % len(lines)
    if common is not None and os.path.normcase(os.path.realpath(lines[0])) != os.path.normcase(os.path.realpath(common)):
        return kind, None, "main checkout not found: %s is not under a checkout" % common
    return kind, os.path.normpath(lines[1]), ""


def main_checkout(root, wait=None):
    """(path, '') of the main checkout of `root`, or (None, why): checkout_of's last two. Never raises; on any doubt None and
    why (AR-27, AR-28: git_hooks_text prints `? (why)`, never `unset` or a zero)."""
    return checkout_of(root, wait)[1:]


def journal_root(root):
    """The checkout the journal line belongs to (B14: the journal lives in the main checkout; t-2140 F1 (b)): the main checkout
    when it holds a journal.py and root holds none or is linked; else root, and journal.py's own door decides and tells (a
    folder with its own forge tree inside another checkout keeps its line, AR-14)."""
    kind, main, _ = checkout_of(root)
    holds = lambda p: os.path.isfile(os.path.join(p, "forge", "tools", "journal.py"))  # noqa: E731
    return main if main and holds(main) and (kind == "linked" or not holds(root)) else root


def journal(root, event, by, session, note, task=None, said=None):
    """Append one line through journal.py's CLI, the one writer. Never raises and never guesses a session (journal.py itself
    refuses an invalid id): a failure is one stderr line, cut at 200 characters of journal.py's answer, and the caller's
    verdict stays as it was. task: passed as --task when given (cap_warning and cut need one). Returns None when the line is
    written, else the why (t-2133 F3: dispatch_line tells the Lead journal.py's own refusal; the other callers ignore it).
    said: a list that takes journal.py's `repeat dispatch:` line, for a caller that shows it to the model (L-634EVD).
    journal.py's `worktree not judged:` line (git could not judge the tree, the line is written on; AR-27) is relayed on stderr."""
    root = journal_root(root) if path_given(root) else None
    why, r = None, None
    if root is None:
        why = "no root"
    elif not isinstance(session, str) or not session:
        why = "no session id"
    elif not os.path.isfile(jp := os.path.join(root, "forge", "tools", "journal.py")):
        why = "%s absent" % jp
    else:
        try:
            r = subprocess.run([sys.executable, "-B", jp, "--root", root, "--event", event, "--by", by, "--session", session,
                                "--note=" + note] + (["--task", task] if task else []), capture_output=True, env=genv(), timeout=30)
        except (OSError, subprocess.SubprocessError, ValueError) as exc:  # ValueError: a NUL in the session id (t-11083RIL F5)
            r, why = None, str(exc)
    if r is not None and r.returncode:
        why = (r.stdout + r.stderr).decode("utf-8", "replace").strip()[:200] or "exit %d" % r.returncode
    for x in (r.stdout if r is not None else b"").decode("utf-8", "replace").splitlines():
        if x.startswith("worktree not judged:"):
            print("journal: " + x[:200], file=sys.stderr)
        elif said is not None and x.startswith("repeat dispatch:"):
            said.append(x)
    if why:
        print("journal not written: " + why, file=sys.stderr)
    return why


def arg_root(default_root, argv):
    """The `--root D` of a hook's argv, else default_root: the guard's journal root must be the body's (t-2127 F2). A bad
    argument gives the default, quietly; the body reports it once (t-2127 N3: argparse's text printed twice)."""
    import argparse
    ap = argparse.ArgumentParser(add_help=False)
    ap.add_argument("--root", default=default_root)
    ap.error = lambda message: sys.exit(2)
    try:
        return ap.parse_known_args(argv)[0].root
    except SystemExit:
        return default_root


def run_root(name, doc, default_root, argv, with_root):
    """The guarded body of a hook that takes `--root D`: a bad argument exits 0 with the visible line (exit 2 would block EVERY
    tool call); else with_root(D) is the exit code. The ONE copy of this block (hooks budget, foreign_write)."""
    import argparse
    ap = argparse.ArgumentParser(description=doc)
    ap.add_argument("--root", default=default_root)
    try:
        a = ap.parse_args(argv)
    except SystemExit as exc:
        if exc.code:
            print("%s not checked: bad arguments (usage: --root D)" % name, file=sys.stderr)
        return 0
    return with_root(a.root)
