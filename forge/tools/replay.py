# card: L-677NVY
"""Replay a trace of the writers model on the real dispatch.py, journal.py, worklist.py and git (L-677NVY).

replay.py [--tree D] [--off lock|tag] [--jobs N] [trace.json ...]   replay (default: every file of forge/models/writers/traces)
replay.py --joint                                                   check forge/models/writers/joint.json against the model and code
replay.py --child SPEC                                              internal: one call of a tool, held or timed

--tree D: the checkout whose forge/tools, forge/board, forge/hooks, .gitattributes and .gitignore are driven
(default: this one). --off: the protection is patched out in every call; red is then the expected sight. A trace runs in
throwaway clones of one template and is judged from exit codes and raw files, never through a reader of the tools.
Exit: 0 all as expected, 1 a trace is red or the joint file has a problem, 2 cannot judge (a refused trace, a tree without
the tools, no git, a tool that lacks a held name, a call over its cap, calls that never landed in one second, a temporary
folder inside a repository). Red beats not judged.
A trace not judged in the parallel pass is replayed once more, alone, and that second result stands.
Residuals: no accept step (the real one runs the task's DoD command and the secret gate, absent here); a counterexample of
TLC is written into a trace by hand; no third root or base; on Windows run by hand on the owner's computer (27.12.2026), never by CI.
"""
import argparse
import ast
import collections
import concurrent.futures
import glob
import importlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time

SELF = os.path.abspath(__file__)
ROOT = os.path.dirname(os.path.dirname(os.path.dirname(SELF)))
MODELS = os.path.join("forge", "models", "writers")
CALL_S, HOLD_S, HOLD_OFF_S, TRIES, EDGE_S = 60, 1.0, 20.0, 5, 0.05
NEEDED = ("journal", "dispatch", "worklist", "words")
GIT = ["-c", "user.name=replay", "-c", "user.email=replay@example.invalid", "-c", "commit.gpgsign=false",
       "-c", "core.editor=true", "-c", "gc.auto=0", "-c", "maintenance.auto=false"]
INFO = ("import json, sys; sys.path[0] = sys.argv[1]; import words, worklist; "
        "keys = words.driver_keys() if hasattr(words, 'driver_keys') else [['merge.forge-store.driver', words.driver_want()]]; "
        "print(json.dumps([words.REG, words.render([]), worklist.ROWS, keys]))")
ROWS = {"schema": "worklist-rows/1", "kinds": [{"id": "task", "label": "t", "color": "#000000"}],  # no project's words
        "topics": [{"id": "replay", "label": "t"}],
        "sources": [{"id": "session", "check": "stem", "form": "a journal file stem"}],
        "epics": [{"area": "replay", "id": "replay", "label": "t", "title": "t", "goal": "t",
                   "features": [{"id": "steps", "title": "t"}]}]}
SEED = ('{"ts": "2026-11-25T10:00:00Z", "task": "t-8", "event": "prepare", "issued": true}\n'
        '{"ts": "2026-11-25T10:00:01Z", "task": "t-8", "event": "accept"}\n')

EXTRA = ("as", "says", "lacks")  # what every call may carry
STEPS = {  # do: (required keys, optional keys); a call outside `together` requires `exit` too
    "prepare": (("root", "session", "path"), ("task",) + EXTRA),
    "dispatch": (("root", "session", "task"), EXTRA),
    "reject": (("root", "session", "task", "text"), EXTRA),
    "open": (("root",), EXTRA),
    "take": (("root", "session"), ("text", "id") + EXTRA),
    "release": (("root", "session", "text"), ("id",) + EXTRA),
    "note": (("root", "session", "text"), ("id",) + EXTRA),
    "take_over": (("root", "session", "text"), ("id",) + EXTRA),
    "add": (("root", "session", "text"), EXTRA),
    "merge": (("root", "from", "bases", "exit"), ("says", "lacks")),
    "together": (("how", "calls"), ("ok", "ok_min", "refused", "as")),
    "distinct": (("of",), ()),
    "record": (("root", "holds"), ("id",)),
    "entries": (("root", "match", "count"), ("id",)),
    "kept": (("root", "from"), ()),
    "read_order": (("root", "task"), ()),
}
CALLS = ("prepare", "dispatch", "reject", "open", "take", "release", "note", "take_over", "add")
JOURNAL_CALLS = ("prepare", "dispatch", "reject")
TYPES = {"do": str, "root": str, "session": str, "path": str, "task": str, "text": str, "id": str, "from": str, "how": str,
         "as": str, "exit": int, "bases": int, "ok": int, "ok_min": int, "count": int, "says": list, "lacks": list,
         "of": list, "calls": list, "refused": dict, "holds": dict, "match": dict, ("kept", "from"): list}
TOP = ("schema", "name", "says", "off", "roots", "steps")
OFFS, HOWS = ("lock", "tag", "tools", "none"), ("at_once", "same_second")
REF = re.compile(r"\$(\w+\.\w+)")


class CannotJudge(Exception):
    pass


class NotLanded(Exception):
    pass


class Red(Exception):
    def __init__(self, what, out=""):
        super().__init__(what)
        self.out = out


# ---- load: pure but for load_trace ----
def strings(value):
    if isinstance(value, str):
        yield value
    elif isinstance(value, (list, dict)):
        for x in value.values() if isinstance(value, dict) else value:
            yield from strings(x)


def key_problems(obj, required, optional, at):
    out = ["%s: missing key `%s`" % (at, k) for k in required if k not in obj]
    return out + ["%s: unknown key `%s`" % (at, k) for k in obj if k not in required + optional]


def type_problems(obj, do, at):
    out = []
    for k, v in obj.items():
        want = TYPES.get((do, k), TYPES.get(k))
        if want and (type(v) is not want or (want is list and k != "calls" and any(type(x) is not str for x in v))):
            out.append("%s: `%s` %s has the wrong type" % (at, k, json.dumps(v)))
    return out


def ref_problems(values, stored, at):
    return ["%s: $%s: no earlier step stores it" % (at, ref) for text in strings(values) for ref in REF.findall(text)
            if ref.split(".")[1] not in stored.get(ref.split(".")[0], ())]


def store(stored, name, at):
    if name is None:
        return []
    if not isinstance(name, str) or name in stored:
        return ["%s: `as` %s is used twice or is `rec`" % (at, json.dumps(name))]
    stored[name] = ("id", "session", "commit")
    return []


def place_problems(step, do, at, roots, sessions):
    """The roots a step names, and assumption A3 of the plan: a session writes in one root."""
    out = []
    names = [step["root"]] if "root" in step else []
    if do == "kept" and isinstance(step.get("from"), list):
        names += step["from"]
    elif do == "merge" and isinstance(step.get("from"), str) and not (REF.fullmatch(step["from"]) and step["from"].endswith(".commit")):
        names.append(step["from"])
    out += ["%s: root %s is not in `roots`" % (at, json.dumps(n)) for n in names if n not in roots]
    session = step.get("session")
    if isinstance(session, str):
        if session == "s0":
            out.append("%s: session s0 is the template's" % at)
        if REF.search(session):
            out.append("%s: session %s is a reference: a session is written out" % (at, session))
        if sessions.setdefault(session, step.get("root")) != step.get("root"):
            out.append("%s: session %s stands in two roots" % (at, session))
    return out


def idle_problems(step, do, at):
    """A step that would be green whatever the tools did."""
    of, least = step.get("of"), step.get("ok_min")
    rows = [(do == "distinct" and isinstance(of, list) and len(of) < 2, "`of` holds fewer than two texts"),
            (do == "record" and step.get("holds") == {}, "`holds` is empty"),
            (do == "entries" and step.get("match") == {}, "`match` is empty"),
            (do == "together" and type(least) is int and least < 1, "`ok_min` is below 1"),
            (do == "merge" and step.get("exit") == 1 and not step.get("says"), "`exit` 1 needs `says`: the words of the refusal")]
    return ["%s: %s" % (at, text) for hit, text in rows if hit]


def kept_problems(steps):
    """`kept` finds a write by its text: a text that is absent, or inside another write's text, would hide a loss."""
    if not any(step["do"] == "kept" for step in steps):
        return []
    calls = {(c["do"], c.get("text") or "") for s in steps for c in s.get("calls", [s]) if c["do"] in ("take", "release", "note", "take_over")}
    return ["top: with `kept`, the text %s of %s is empty or stands inside another write's text" % (json.dumps(text), do)
            for do, text in sorted(calls) if not text or any((do, text) != other and text in other[1] for other in calls)]


def step_problems(step, at, roots, stored, sessions, inside=False):
    do = step.get("do") if isinstance(step, dict) else None
    if not isinstance(do, str) or do not in STEPS:
        return ["%s: unknown `do` %s (known: %s)" % (at, json.dumps(do), ", ".join(STEPS))]
    if inside and do not in CALLS:
        return ["%s: %s is no call, only a call stands in `together`" % (at, do)]
    required, optional = STEPS[do]
    if do in CALLS and not inside:
        required += ("exit",)
    out = key_problems({k: v for k, v in step.items() if k != "do"}, required, optional, at)
    out += type_problems(step, do, at) + place_problems(step, do, at, roots, sessions)
    out += ref_problems({k: v for k, v in step.items() if k not in ("calls", "refused")}, stored, at)
    out += idle_problems(step, do, at)
    if do == "merge":
        out += ["%s: `%s` %s is not %d or %d" % (at, k, json.dumps(step[k]), *ok)
                for k, ok in (("bases", (1, 2)), ("exit", (0, 1))) if k in step and step[k] not in ok]
    if do == "together":
        return out + together_problems(step, at, roots, stored, sessions)
    return out + (store(stored, step.get("as"), at) if not inside else [])


def together_problems(step, at, roots, stored, sessions):
    out = []
    if "how" in step and step["how"] not in HOWS:
        out.append("%s: unknown `how` %s (known: %s)" % (at, json.dumps(step["how"]), ", ".join(HOWS)))
    calls = step["calls"] if isinstance(step.get("calls"), list) else []
    if not 2 <= len(calls) <= 8:
        out.append("%s: `calls` holds 2 to 8 calls, not %d" % (at, len(calls)))
    if ("ok" in step) == ("ok_min" in step):
        out.append("%s: exactly one of `ok` and `ok_min`" % at)
    if type(step.get("ok")) is int and step["ok"] < len(calls) and "refused" not in step:
        out.append("%s: missing key `refused`, `ok` is below the number of calls" % at)
    if "as" in step and step.get("ok") != 1:
        out.append("%s: `as` is legal only with `ok` 1" % at)
    for k, call in enumerate(calls, 1):
        out += step_problems(call, "%s.%d" % (at, k), roots, stored, sessions, inside=True)
    for k, call in enumerate(calls, 1):
        out += store(stored, call.get("as") if isinstance(call, dict) else None, "%s.%d" % (at, k))
    out += store(stored, step.get("as"), at)
    refused = step.get("refused")
    if isinstance(refused, dict):
        out += key_problems(refused, ("exit",), ("says",), at + " refused") + type_problems(refused, "refused", at)
        out += ref_problems(refused, stored, at)
    return out


def trace_problems(trace, name):
    """The problems of a parsed trace; reads no file, clock or process."""
    if not isinstance(trace, dict):
        return ["top: the trace is not a JSON object"]
    out = key_problems(trace, TOP, (), "top")
    if out:
        return out
    if trace["schema"] != "trace/1":
        out.append("top: `schema` %s is not trace/1" % json.dumps(trace["schema"]))
    if trace["name"] != name:
        out.append("top: `name` %s is not the file's name %s" % (json.dumps(trace["name"]), name))
    if not isinstance(trace["says"], str):
        out.append("top: `says` is no text")
    if trace["off"] not in OFFS:
        out.append("top: unknown `off` %s (known: %s)" % (json.dumps(trace["off"]), ", ".join(OFFS)))
    roots, steps = trace["roots"], trace["steps"]
    if roots not in (["a"], ["a", "b"]):
        return out + ["top: `roots` %s is not [a] or [a, b]" % json.dumps(roots)]
    if not isinstance(steps, list) or not steps:
        return out + ["top: `steps` is no list of steps"]
    stored, sessions = {"rec": ("id",)}, {}
    for n, step in enumerate(steps, 1):
        out += step_problems(step, "step %d" % n, roots, stored, sessions)
    return out or kept_problems(steps)


def load_trace(path):
    """(trace, problems), each problem with its file."""
    try:
        with open(path, "rb") as fh:
            trace = json.loads(fh.read().decode("utf-8"))
    except (OSError, ValueError) as e:
        return None, ["%s: not JSON or not UTF-8: %s" % (path, e)]
    name = os.path.basename(path)
    name = name[:-5] if name.endswith(".json") else name
    return trace, ["%s: %s" % (path, p) for p in trace_problems(trace, name)]


# ---- the child: one call of a tool ----
def mark(path, kind):
    with open(path, "a", encoding="ascii") as fh:
        fh.write("%s %.6f\n" % (kind, time.time()))


def wait_for(done, cap):
    """Whether done() came true within cap seconds."""
    end = time.time() + cap
    while not done():
        if time.time() > end:
            return False
        time.sleep(0.005)
    return True


def hold(spec):
    """The first write of a call held together with others: wait until two calls stand at the write, or the cap passes."""
    gate = spec["gate"]
    open(os.path.join(gate, "at-%d" % spec["k"]), "w").close()
    wait_for(lambda: len(glob.glob(os.path.join(glob.escape(gate), "at-*"))) >= 2, HOLD_OFF_S if spec["off"] == "lock" else HOLD_S)


def wrap(module, name, spec, kind):
    real, held = getattr(module, name), []

    def wrapped(*a, **k):
        mark(spec["marks"], kind)
        if kind == "write" and spec.get("how") == "at_once" and not held:
            held.append(1)
            hold(spec)
        result = real(*a, **k)
        if kind == "write":
            mark(spec["marks"], "done")  # inside the lock: the order in which the calls wrote
        return result
    setattr(module, name, wrapped)


def child(path):
    with open(path, encoding="utf-8") as fh:
        spec = json.load(fh)
    sys.path[0] = spec["tools"]  # before any import of a tool, else the tools beside this file are loaded
    tool, journal = importlib.import_module(spec["tool"]), importlib.import_module("journal")
    reach, write = ((tool, "now_ts"), (tool, "save")) if spec["tool"] == "worklist" else ((journal, "judge"), (journal, "append_bytes"))
    off = {"lock": (journal, "take_lock"), "tag": (journal, "tag_of")}.get(spec["off"])
    for module, name in [reach, write] + ([off] if off else []):
        if not hasattr(module, name):
            print("replay: %s has no %s" % (module.__name__, name))
            return 70
    if spec["off"] == "lock":
        journal.take_lock = lambda p, wait_s=None: os.open(p, os.O_CREAT | os.O_RDWR)
    if spec["off"] == "tag":
        journal.tag_of = lambda session: ""
    wrap(*reach, spec, "reach")
    wrap(*write, spec, "write")
    sys.stdout.reconfigure(encoding="utf-8")
    if spec.get("gate"):
        go = os.path.join(spec["gate"], "go-%d" % spec["k"])
        open(os.path.join(spec["gate"], "ready-%d" % spec["k"]), "w").close()
        if not wait_for(lambda: os.path.exists(go), CALL_S):
            print("replay: no go in %d s" % CALL_S)
            return 70
    return tool.main(spec["args"])


# ---- the worlds ----
Bench = collections.namedtuple("Bench", "tmp tools env template keys rec")


def git(env, repo, *args, ok=(0,)):
    try:
        p = subprocess.run(["git", "-C", repo] + GIT + list(args), capture_output=True, text=True, encoding="utf-8",
                           errors="replace", env=env, timeout=CALL_S)
    except (OSError, subprocess.TimeoutExpired) as e:
        raise CannotJudge("git %s: %s" % (args[0], e))
    if ok is not None and p.returncode not in ok:
        raise CannotJudge("git %s: exit %d %s" % (args[0], p.returncode, p.stderr.strip()[-300:]))
    return p


def start(env, folder, spec):
    """(process, marks file) of one child."""
    handle, path = tempfile.mkstemp(suffix=".json", dir=folder)
    spec["marks"] = path + ".marks"
    with open(handle, "w", encoding="utf-8") as fh:
        json.dump(spec, fh)
    return subprocess.Popen([sys.executable, "-B", SELF, "--child", path], stdout=subprocess.PIPE,
                            stderr=subprocess.STDOUT, env=env), spec["marks"]


def finish(proc):
    try:
        out = proc.communicate(timeout=CALL_S)[0].decode("utf-8", "replace")
    except subprocess.TimeoutExpired:
        proc.kill()
        proc.communicate()
        raise CannotJudge("a call ran over %d s" % CALL_S)
    if proc.returncode == 70:
        raise CannotJudge(out.strip())
    return proc.returncode, out


def marks_of(path):
    """{kind: first time} of a call's marks file."""
    out = {}
    if os.path.exists(path):
        with open(path, encoding="ascii") as fh:
            for line in fh:
                kind, at = line.split()
                out.setdefault(kind, float(at))
    return out


def landed(marks):
    """The first `reach` of every call exists, all in one whole second, none in its last EDGE_S."""
    return all(m is not None for m in marks) and len({int(m) for m in marks}) == 1 and all(m % 1 < 1 - EDGE_S for m in marks)


def add_args(root, session, text):
    return ["--root", root, "--session", session, "add", "--kind", "task", "--topic", "replay", "--text", text, "--source",
            "session:replay", "--new", "--priority", "P2", "--title-ru", text, "--feature", "steps"]


def call_args(c, root, rec):
    """(tool, arguments) of one call step, its references resolved."""
    do, session, text = c["do"], c.get("session"), c.get("text")
    base = ["--root", root, "--session", session]
    record = base + ["set", c.get("id", rec)]
    if do == "add":
        return "worklist", add_args(root, session, text)
    if do == "take":
        return "worklist", record + ["--state", "in_work"] + (["--note", text] if text else [])
    if do == "release":
        return "worklist", record + ["--state", "open", "--note", text]
    if do == "note":
        return "worklist", record + ["--note", text]
    if do == "take_over":
        return "worklist", record + ["--take-over", "--reason", text]
    if do == "open":
        return "journal", ["--root", root, "open"]
    if do == "dispatch":
        return "journal", base + ["--event", "dispatch", "--task", c["task"], "--note", "role:builder replay"]
    if do == "reject":
        return "journal", base + ["--event", "reject", "--task", c["task"], "--cause", "tooling", "--note", "failure_class: tooling; " + text]
    args = ["--root", root, "new", "--role", "builder", "--session", session, "--given", "a.md", "--non-goals", "n",
            "--handoff", "h", "--edges", "e", "--dod", "python -B x.py", "--siblings", "none -- replay", "--card", "A1",
            "--carry-skip", "replay", "--otherwise", "none -- replay", "--test", "none -- replay", "--work", "none -- replay",
            "--owns", "%s/%s (new)" % (root, c["path"])]
    return "dispatch", args + (["--task", c["task"]] if "task" in c else [])


def template(tree, tmp, env):
    """The first repository every clone is made from, and what the tools under test say about themselves."""
    tools = os.path.join(tree, "forge", "tools")
    lacking = [n for n in NEEDED if not os.path.isfile(os.path.join(tools, n + ".py"))]
    if lacking:
        raise CannotJudge("%s has no forge/tools/%s.py" % (tree, lacking[0]))
    top = os.path.join(tmp, "template")
    os.makedirs(os.path.join(top, "logs", "journal"))
    git(env, top, "init", "-q", "-b", "main")
    info = subprocess.run([sys.executable, "-B", "-c", INFO, tools], capture_output=True, text=True, env=env, timeout=CALL_S)
    if info.returncode:
        raise CannotJudge("the tools of %s did not load: %s" % (tree, info.stderr.strip()[-300:]))
    registry, empty, rows, keys = json.loads(info.stdout)
    own = ["project"] if os.path.isdir(os.path.join(tree, "forge", "project")) else []  # dispatch.py reads its keys there
    for part in ["tools", "board", "hooks"] + own:
        shutil.copytree(os.path.join(tree, "forge", part), os.path.join(top, "forge", part), ignore=shutil.ignore_patterns("__pycache__"))
    for name in (".gitattributes", ".gitignore"):
        shutil.copy(os.path.join(tree, name), os.path.join(top, name))
    for name, text in ((registry, empty), (rows, json.dumps(ROWS)), ("logs/journal/seed.jsonl", SEED)):
        with open(os.path.join(top, name), "w", encoding="utf-8", newline="\n") as fh:
            fh.write(text)
    code, out = finish(start(env, tmp, {"tool": "worklist", "args": add_args(top, "s0", "base"), "tools": tools, "off": "none"})[0])
    if code:
        raise CannotJudge("the template's record was not added: %s" % out.strip()[-300:])
    git(env, top, "add", "-A")
    git(env, top, "commit", "-q", "-m", "template")
    return Bench(tmp, tools, env, top, keys, out.strip().splitlines()[-1])


class Play:
    """One try of one trace in its own clones."""

    def __init__(self, bench, roots, off):
        self.bench, self.off, self.log = bench, off, []
        self.folder = tempfile.mkdtemp(dir=bench.tmp)
        self.refs = {"rec.id": bench.rec}
        self.roots = {}
        config = [x for k, v in list(bench.keys) + [("gc.auto", "0"), ("maintenance.auto", "false")] for x in ("-c", "%s=%s" % (k, v))]
        for name in roots:
            self.roots[name] = os.path.join(self.folder, name)
            git(bench.env, self.folder, "clone", "-q", *config, bench.template, self.roots[name])

    def git(self, root, *args, ok=(0,)):
        return git(self.bench.env, self.roots[root], *args, ok=ok)

    def resolve(self, value):
        if isinstance(value, list):
            return [self.resolve(x) for x in value]
        if isinstance(value, dict):
            return {k: self.resolve(v) for k, v in value.items()}
        if not isinstance(value, str):
            return value
        lost = [ref for ref in REF.findall(value) if ref not in self.refs]
        if lost:
            raise Red("$%s was never stored: the call that stores it did not exit 0" % lost[0])
        return REF.sub(lambda m: self.refs[m.group(1)], value)

    def records(self, root):
        with open(os.path.join(self.roots[root], "forge", "worklist.yaml"), encoding="utf-8") as fh:
            return json.load(fh)["records"]

    def record(self, root, rid):
        found = [r for r in self.records(root) if r["id"] == rid]
        if not found:
            raise Red("root %s has no record %s" % (root, rid))
        return found[0]

    def journal(self, root, name):
        with open(os.path.join(self.roots[root], "logs", "journal", name), encoding="utf-8") as fh:
            return fh.read().split("\n")

    def spawn(self, call, **extra):
        call = self.resolve({k: v for k, v in call.items() if k != "says"})
        tool, args = call_args(call, self.roots[call["root"]], self.bench.rec)
        return start(self.bench.env, self.folder, dict(extra, tool=tool, args=args, tools=self.bench.tools, off=self.off))

    def written(self, call, out):
        """What a call that exited 0 wrote, as a log row; its `as` names are stored."""
        row = {"do": call["do"], "root": call["root"], "session": call.get("session"), "text": self.resolve(call.get("text")),
               "id": self.resolve(call.get("id", "$rec.id"))}
        if call["do"] in JOURNAL_CALLS:
            lines = [x for x in out.splitlines() if x.startswith('{"ts"')]
            if not lines:
                raise Red("exit 0 and no journal line printed", out)
            row["line"], row["id"] = lines[-1], json.loads(lines[-1])["task"]
        elif call["do"] == "add":
            row["id"] = out.strip().splitlines()[-1]
        self.name(call.get("as"), row)
        return row

    def name(self, name, row):
        if name:
            self.refs[name + ".id"] = row["id"]
            if row["session"]:
                self.refs[name + ".session"] = row["session"]

    def commit(self, root, names):
        self.git(root, "add", "-A")
        self.git(root, "commit", "-q", "--allow-empty", "-m", "step")
        head = self.git(root, "rev-parse", "HEAD").stdout.strip()
        for name in names:
            if name:
                self.refs[name + ".commit"] = head

    def says(self, step, out):
        for text in self.resolve(step.get("says", [])):
            if text not in out:
                raise Red("the output lacks %r" % text, out)
        for text in self.resolve(step.get("lacks", [])):
            if text in out:
                raise Red("the output holds %r" % text, out)

    def judge_exit(self, step, code, out):
        if code != step["exit"]:
            raise Red("exit %d, expected %d" % (code, step["exit"]), out)
        self.says(step, out)

    def do_call(self, step):
        code, out = finish(self.spawn(step)[0])
        no_traceback(out)
        self.judge_exit(step, code, out)
        if code == 0 and step["do"] != "open":
            self.log.append(self.written(step, out))
            self.commit(step["root"], [step.get("as")])

    def hold_group(self, step):
        """[(exit, output, marks)] of the calls of a group, held together as `how` says."""
        gate = tempfile.mkdtemp(dir=self.folder)
        running = []
        try:
            for k, call in enumerate(step["calls"], 1):
                running.append(self.spawn(call, gate=gate, how=step["how"], k=k))
            if not wait_for(lambda: all(os.path.exists(os.path.join(gate, "ready-%d" % k)) or p.poll() is not None
                                        for k, (p, _) in enumerate(running, 1)), CALL_S):
                raise CannotJudge("a call was not ready in %d s" % CALL_S)
            go = [os.path.join(gate, "go-%d" % k) for k in range(1, len(running) + 1)]
            if step["how"] == "at_once":
                for path in go:
                    open(path, "w").close()
                ended = [finish(p) for p, _ in running]
            else:
                time.sleep(1 - time.time() % 1)
                ended = []
                for path, (p, _) in zip(go, running):
                    open(path, "w").close()
                    ended.append(finish(p))
        finally:
            for p, _ in running:
                if p.poll() is None:
                    p.kill()
                    p.communicate()
        return [(code, out, marks_of(path)) for (code, out), (_, path) in zip(ended, running)]

    def do_together(self, step):
        ended = self.hold_group(step)
        if step["how"] == "same_second" and not landed([m.get("reach") for _, _, m in ended]):
            raise NotLanded()
        calls, passed = step["calls"], []
        for k, (call, (code, out, marks)) in enumerate(zip(calls, ended), 1):
            with at_call(k, call):
                no_traceback(out)
                if code == 0:
                    passed.append((marks.get("done", 0), k, call, self.written(call, out)))
        count = sum(code == 0 for code, _, _ in ended)
        if "ok" in step and count != step["ok"]:
            raise Red("%d calls exited 0, %d expected" % (count, step["ok"]), ended_text(ended))
        if count < step.get("ok_min", 0):
            raise Red("%d calls exited 0, at least %d expected" % (count, step["ok_min"]), ended_text(ended))
        if "as" in step:
            self.name(step["as"], passed[0][3])
        for k, (call, (code, out, _)) in enumerate(zip(calls, ended), 1):
            if code and "refused" in step:
                with at_call(k, call):
                    self.judge_exit(step["refused"], code, out)
        self.log += [row for _, _, _, row in sorted(passed, key=lambda x: x[:2]) if row["do"] != "open"]
        for root in sorted({c["root"] for c in calls}):
            names = [c.get("as") for c in calls if c["root"] == root]
            self.commit(root, names + [step.get("as") for _, _, c, _ in passed[:1] if c["root"] == root])

    def do_merge(self, step):
        root, source = step["root"], step["from"]
        if source in self.roots:
            self.git(root, "fetch", "-q", self.roots[source], "main")
            commit = self.git(root, "rev-parse", "FETCH_HEAD").stdout.strip()
        else:
            for other in set(self.roots) - {root}:
                self.git(root, "fetch", "-q", self.roots[other], "main")
            commit = self.resolve(source)
        bases = len(self.git(root, "merge-base", "--all", "HEAD", commit, ok=(0, 1)).stdout.split())
        if bases != step["bases"]:
            raise Red("%d merge bases, expected %d" % (bases, step["bases"]))
        if self.git(root, "merge-base", "--is-ancestor", commit, "HEAD", ok=(0, 1)).returncode == 0:
            raise Red("%s holds the commit already: nothing to merge" % root)
        before = self.records(root)
        p = self.git(root, "merge", "-q", "--no-edit", commit, ok=None)
        out = p.stdout + p.stderr
        no_traceback(out)  # a crashed driver is a conflict to git too
        self.judge_exit(step, p.returncode, out)
        if p.returncode:
            if self.records(root) != before:
                raise Red("the refused merge changed the list", out)
            self.git(root, "merge", "--abort")

    def do_distinct(self, step):
        of = self.resolve(step["of"])
        if len(set(of)) != len(of):
            raise Red("not all different: %s" % ", ".join(of))

    def do_record(self, step):
        rec = self.record(step["root"], self.resolve(step.get("id", "$rec.id")))
        for field, want in self.resolve(step["holds"]).items():
            if rec.get(field) != want or (want is None and field in rec):
                raise Red("`%s` is %s, expected %s" % (field, json.dumps(rec.get(field)), json.dumps(want)))

    def do_entries(self, step):
        rec = self.record(step["root"], self.resolve(step.get("id", "$rec.id")))
        match = self.resolve(step["match"])
        count = sum(all(h.get(k) == v for k, v in match.items()) for h in rec.get("history", []))
        if count != step["count"]:
            raise Red("%d entries hold %s, expected %d" % (count, json.dumps(match), step["count"]))

    def places(self, root, row):
        """The places in the raw files of a root that can be what a call wrote: a set."""
        if "line" in row:
            name = row["session"] + ".jsonl"
            lines = self.journal(root, name) if os.path.exists(os.path.join(self.roots[root], "logs", "journal", name)) else []
            return {(name, n) for n, line in enumerate(lines) if line == row["line"]}
        found = [r for r in self.records(root) if r["id"] == row["id"]]
        if row["do"] == "add":
            by = "number by " + row["session"]  # worklist.py numbers every added record in its session's name
            return {(row["id"], "record") for r in found if r["text"] == row["text"]
                    and any(h.get("field") == "number" and h.get("note") == by for h in r.get("history", []))}
        to = {"take": "in_work", "release": "open"}.get(row["do"])
        begins = "take-over: %s (" % row["text"]  # worklist.py writes `take-over: <reason> (<from> -> <to>)`
        return {(row["id"], n) for r in found for n, h in enumerate(r.get("history", []))
                if h.get("session") == row["session"] and "field" not in h and (to is None or h.get("to") == to)
                and (h.get("note", "").startswith(begins) if row["do"] == "take_over" else h.get("note") == row["text"])}

    def do_kept(self, step):
        rows = [r for r in self.log if r["root"] in step["from"]]
        if not rows:
            raise Red("no call wrote in %s: nothing to keep" % ", ".join(step["from"]))
        at = [self.places(step["root"], r) for r in rows]
        # one place is one write: the writes that can stand only within the places of a write need as many places
        lost = ["%s %s %r of root %s" % (r["do"], r["id"], r["text"], r["root"])
                for r, mine in zip(rows, at) if not mine or len(mine) < sum(bool(x) and x <= mine for x in at)]
        if lost:
            raise Red("root %s lost: %s" % (step["root"], "; ".join(lost)))

    def do_read_order(self, step):
        root, task = step["root"], self.resolve(step["task"])
        wrote = [r["line"] for r in self.log if r["root"] == root and r.get("line") and r["id"] == task]
        folder = os.path.join(self.roots[root], "logs", "journal")
        read = sorted((json.loads(line)["ts"], name, n, line) for name in os.listdir(folder) if name.endswith(".jsonl")
                      for n, line in enumerate(self.journal(root, name)) if line in wrote)
        if not wrote or [r[3] for r in read] != wrote:
            raise Red("the lines of %s are not read in the order written" % task, "\n".join(r[3] for r in read))

    def run(self, steps):
        # named one by one: the CI job vulture reads a method reached only by a built name as dead
        others = {"distinct": self.do_distinct, "entries": self.do_entries, "kept": self.do_kept, "merge": self.do_merge,
                  "read_order": self.do_read_order, "record": self.do_record, "together": self.do_together}
        for n, step in enumerate(steps, 1):
            where = "step %d (%s)" % (n, step["do"])
            try:
                if step["do"] in CALLS:
                    self.do_call(step)
                else:
                    others[step["do"]](step)
            except Red as e:
                sub = getattr(e, "call", None)
                raise Red("%s: %s" % ("step %d.%d (%s)" % (n, *sub) if sub else where, e), e.out)
            except (OSError, ValueError, KeyError, IndexError, TypeError) as e:  # a file the tools left unreadable is never green
                raise Red("%s: %s: %s" % (where, type(e).__name__, e))
            except NotLanded:
                raise NotLanded(where)
            except CannotJudge as e:
                raise CannotJudge("%s: %s" % (where, e))


class at_call:
    """A red raised inside is named by the call of the group."""

    def __init__(self, k, call):
        self.call = (k, call["do"])

    def __enter__(self):
        return self

    def __exit__(self, kind, value, trail):
        if isinstance(value, Red):
            value.call = self.call


def no_traceback(out):
    if "Traceback (most recent call last)" in out:
        raise Red("a traceback: %s" % out.strip().splitlines()[-1], out)


def ended_text(ended):
    return "\n".join("exit %d: %s" % (code, out.strip()) for code, out, _ in ended)


def replay_one(bench, trace, off):
    """(name, verdict, text) of one trace; a group that did not land restarts it in new clones."""
    name, began = trace["name"], time.time()
    where = ""
    for _ in range(TRIES):
        try:
            Play(bench, trace["roots"], off).run(trace["steps"])
            return name, "ok", "%.1f s" % (time.time() - began)
        except NotLanded as e:
            where = str(e)
        except Red as e:
            tail = "".join("\n    " + x for x in e.out.strip().splitlines()[-15:])
            return name, "RED", str(e) + tail
        except CannotJudge as e:
            return name, "not judged", str(e)
    return name, "not judged", "%s: the calls did not land in one second in %d tries" % (where, TRIES)


def inside_repository(path, trees):
    folder, tops = os.path.realpath(path), {os.path.realpath(t) for t in trees}
    while folder not in tops and not os.path.exists(os.path.join(folder, ".git")):
        if os.path.dirname(folder) == folder:
            return False
        folder = os.path.dirname(folder)
    return True


def replay_all(jobs_of, jobs, tree=ROOT):
    """[(name, verdict, text)] of [(trace, off)], in the order given; every clone is removed at the end."""
    if inside_repository(tempfile.gettempdir(), (tree, ROOT)):
        raise CannotJudge("the temporary folder %s is inside a repository" % tempfile.gettempdir())
    with tempfile.TemporaryDirectory(prefix="replay-") as tmp:
        env = {k: v for k, v in os.environ.items()
               if not k.startswith("GIT_") and k not in ("FORGE_SESSION", "WORKLIST_TODAY")}
        env.update(TMPDIR=tmp, TEMP=tmp, TMP=tmp)
        try:
            bench = template(os.path.abspath(tree), tmp, env)
        except (OSError, ValueError, subprocess.SubprocessError) as e:  # a tree that lacks a part, a tool that hangs
            raise CannotJudge("no template of %s: %s" % (tree, e))
        with concurrent.futures.ThreadPoolExecutor(max(1, jobs)) as pool:
            first = list(pool.map(lambda job: replay_one(bench, *job), jobs_of))
        # under a parallel load on Windows a call landed late or a clone failed: such a trace is tried once more, alone
        return [replay_one(bench, *job) if result[1] == "not judged" else result for job, result in zip(jobs_of, first)]


# ---- the joint file ----
JOINT_KEYS = ("schema", "modules", "actions", "invariants", "controls", "traces")
ROW_KEYS = {"actions": (("module", "action", "code", "says"), ()),
            "invariants": (("module", "invariant", "properties", "controls", "tests"), ()),
            "controls": (("run",), ("trace", "test")),
            "traces": (("file", "properties", "test"), ())}
ROW_ID = {"actions": ("module", "action"), "invariants": ("module", "invariant"), "controls": ("run",), "traces": ("file",)}
ROW_TYPES = {"module": str, "action": str, "code": list, "says": str, "invariant": str, "properties": list,
             "tests": list, "run": str, "trace": str, "test": str, "file": str}
CFG_WORDS = ("SPECIFICATION INIT NEXT CONSTANT CONSTANTS CONSTRAINT CONSTRAINTS ACTION_CONSTRAINT ACTION_CONSTRAINTS "
             "PROPERTY PROPERTIES SYMMETRY VIEW ALIAS POSTCONDITION CHECK_DEADLOCK INVARIANT INVARIANTS").split()


def joint_shape(joint):
    if not isinstance(joint, dict):
        return ["joint: not a JSON object"]
    out = key_problems(joint, JOINT_KEYS, (), "joint")
    if out:
        return out
    if joint["schema"] != "joint/1":
        out.append("joint: `schema` is not joint/1")
    modules = joint["modules"]
    if not isinstance(modules, dict) or not all(isinstance(v, list) and all(isinstance(x, str) for x in v) for v in modules.values()):
        out.append("joint: `modules` maps a module to a list of runs")
    for table, (required, optional) in ROW_KEYS.items():
        if not isinstance(joint[table], list):
            out.append("%s: not a list" % table)
            continue
        seen = set()
        for n, row in enumerate(joint[table], 1):
            out += row_problems(table, row, "%s row %d" % (table, n), required, optional, seen)
    return out


def row_problems(table, row, at, required, optional, seen):
    if not isinstance(row, dict):
        return [at + ": not an object"]
    out = key_problems(row, required, optional, at)
    for k, v in row.items():
        if k in ROW_TYPES and (type(v) is not ROW_TYPES[k] or (type(v) is list and any(type(x) is not str for x in v))):
            out.append("%s: `%s` has the wrong type" % (at, k))
    held = row.get("controls", "")
    if table == "invariants" and not isinstance(held, str) and not (isinstance(held, list) and all(isinstance(x, str) for x in held)):
        out.append("%s: `controls` has the wrong type" % at)
    if table == "controls" and ("trace" in row) == ("test" in row):
        out.append("%s: exactly one of `trace` and `test` (%s)" % (at, row.get("run")))
    name = tuple(str(row.get(k)) for k in ROW_ID[table])
    if name in seen:
        out.append("%s: repeated %s" % (at, " ".join(name)))
    seen.add(name)
    return out


def read_text(path, out):
    try:
        with open(path, encoding="utf-8") as fh:
            return fh.read()
    except (OSError, ValueError) as e:
        out.append("%s: %s" % (path, e))
        return ""


def defined(root, path, out):
    """The names a Python file defines at its top level; parsed, never imported."""
    text = read_text(os.path.join(root, path), out)
    try:
        body = ast.parse(text).body
    except (SyntaxError, ValueError) as e:
        out.append("%s: %s" % (path, e))
        return set()
    names = {n.name for n in body if isinstance(n, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef))}
    for node in body:
        targets = node.targets if isinstance(node, ast.Assign) else [node.target] if isinstance(node, ast.AnnAssign) else []
        names |= {x.id for t in targets for x in ast.walk(t) if isinstance(x, ast.Name)}
    return names


def joint_symbols(joint, root):
    out, cache, wanted = [], {}, []
    for row in joint["actions"]:
        at = "action %s.%s" % (row["module"], row["action"])
        if not row["code"] and not row["says"].startswith("git alone: "):
            out.append("%s: empty `code` and `says` does not begin `git alone: `" % at)
        wanted += [(at, s) for s in row["code"]]
    for row in joint["invariants"]:
        wanted += [("invariant " + row["invariant"], s) for s in row["tests"]]
    wanted += [("control " + r["run"], r["test"]) for r in joint["controls"] if "test" in r]
    wanted += [("trace " + r["file"], r["test"]) for r in joint["traces"]]
    for at, symbol in wanted:
        path, _, name = symbol.partition("::")
        if path not in cache:
            cache[path] = defined(root, path, out)
        if name not in cache[path]:
            out.append("%s: %s is not defined in %s" % (at, name or symbol, path))
    return out


def cfg_invariants(text):
    words = " ".join(line.split("\\*")[0] for line in text.splitlines()).split()
    out, taking = [], False
    for word in words:
        if word in CFG_WORDS:
            taking = word.startswith("INVARIANT")
        elif taking:
            out.append(word)
    return out


def joint_model(joint, root):
    """Actions, invariants, controls and modules against runs.json, the .tla and the .cfg files."""
    out = []
    folder = os.path.join(root, MODELS)
    text = read_text(os.path.join(folder, "runs.json"), out)
    try:
        runs = {r["run"]: r for r in json.loads(text)["runs"]}
    except (ValueError, KeyError, TypeError) as e:
        return out + ["runs.json: unreadable: %s" % e]
    cfg = {name: cfg_invariants(read_text(os.path.join(folder, str(r.get("config"))), out)) for name, r in runs.items()}
    mains = {n for n, r in runs.items() if r.get("kind") == "main"}
    named = {n for v in joint["modules"].values() for n in v}
    out += ["modules: %s is a main run of runs.json or of `modules`, not of both" % n for n in sorted(mains ^ named)]
    actions = {(r["module"], r["action"]) for r in joint["actions"]}
    out += ["%s: a row's module is not in `modules`" % m
            for m in sorted({r["module"] for r in joint["actions"] + joint["invariants"]} - set(joint["modules"]))]
    for module, action in sorted(actions):
        tla = read_text(os.path.join(folder, module + ".tla"), out)
        if not re.search(r"(?m)^\s*%s\s*(\([^)]*\))?\s*==" % re.escape(action), tla):
            out.append("action %s: not defined in %s.tla" % (action, module))
    for module, names in joint["modules"].items():
        rows = {r["invariant"] for r in joint["invariants"] if r["module"] == module}
        for name in sorted(mains.intersection(names)):
            out += ["%s: no action row for %s, which %s fires" % (module, a, name)
                    for a in runs[name].get("fires", []) if (module, a) not in actions]
            out += ["%s: invariant %s stands in %s.cfg or in the rows, not in both" % (module, i, name)
                    for i in sorted(rows ^ set(cfg[name]))]
    return out + joint_controls(joint, runs, cfg)


def joint_controls(joint, runs, cfg):
    out = []
    controls = {n for n, r in runs.items() if r.get("kind") == "control"}
    rows = {r["run"] for r in joint["controls"]}
    out += ["control %s: stands in runs.json or in `controls`, not in both" % n for n in sorted(controls ^ rows)]
    for row in joint["invariants"]:
        held, name = row["controls"], row["invariant"]
        if not (isinstance(held, list) and held) and not str(held).startswith("none -- "):
            out.append("invariant %s: `controls` is a non-empty list or `none -- <reason>`" % name)
        if row["properties"] and not row["tests"]:
            out.append("invariant %s: `tests` is empty" % name)
        if not row["properties"] and isinstance(held, list):
            out.append("invariant %s: with no property `controls` is `none -- <reason>`" % name)
        out += ["invariant %s: %s is no control run" % (name, x) for x in (held if isinstance(held, list) else []) if x not in controls]
    for run in sorted(controls):
        holders = [r["invariant"] for r in joint["invariants"] if isinstance(r["controls"], list) and run in r["controls"]]
        want = runs[run].get("invariant")
        if holders != [want] or cfg[run] != [want]:
            out.append("control %s: runs.json names %s, its .cfg lists %s, the rows that hold it are %s" % (run, want, cfg[run], holders))
    return out


def joint_traces(joint, root):
    folder = os.path.join(root, MODELS, "traces")
    files = {os.path.basename(p) for p in glob.glob(os.path.join(glob.escape(folder), "*.json"))}
    rows = {r["file"] for r in joint["traces"]}
    out = ["trace %s: stands in traces/ or in `traces`, not in both" % n for n in sorted(files ^ rows)]
    out += ["control %s: trace %s has no row in `traces`" % (r["run"], r["trace"])
            for r in joint["controls"] if "trace" in r and r["trace"] not in rows]
    for name in sorted(files):
        out += load_trace(os.path.join(folder, name))[1]
    return out


def joint_problems(joint, root):
    """Texts, empty when the joint file, the model, the code and the traces agree on every name."""
    out = joint_shape(joint)
    if out:
        return out
    return joint_symbols(joint, root) + joint_model(joint, root) + joint_traces(joint, root)


# ---- the command line ----
def check_joint(root):
    out = []
    text = read_text(os.path.join(root, MODELS, "joint.json"), out)
    try:
        out = out or joint_problems(json.loads(text), root)
    except ValueError as e:
        out.append("joint.json: not JSON: %s" % e)
    for line in out:
        print(line)
    return 1 if out else 0


def main(argv=None):
    argv = sys.argv[1:] if argv is None else argv
    if argv[:1] == ["--child"]:
        return child(argv[1])
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--tree", default=ROOT)
    p.add_argument("--off", choices=("lock", "tag"))
    p.add_argument("--jobs", type=int, default=min(4, os.cpu_count() or 1))
    p.add_argument("--joint", action="store_true")
    p.add_argument("traces", nargs="*")
    a = p.parse_args(argv)
    if a.joint:
        return check_joint(a.tree)
    paths = a.traces or sorted(glob.glob(os.path.join(glob.escape(os.path.join(ROOT, MODELS, "traces")), "*.json")))
    loaded = [load_trace(path) for path in paths]
    problems = [x for _, bad in loaded for x in bad]
    if problems or not loaded:
        print("\n".join(problems) or "no trace to replay")
        return 2
    try:
        results = replay_all([(trace, a.off or "none") for trace, _ in loaded], a.jobs, a.tree)
    except CannotJudge as e:
        print("not judged  %s" % e)
        return 2
    for name, verdict, text in results:
        print("%-12s%s  %s" % (verdict, name, text))
    verdicts = {v for _, v, _ in results}
    return 1 if "RED" in verdicts else 2 if "not judged" in verdicts else 0


if __name__ == "__main__":
    sys.exit(main())
