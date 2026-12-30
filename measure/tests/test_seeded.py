# card: S11-1
"""Tables for measure/tools/seeded.py and arm.py (card S11-1, amending C0-4 and C2-6): the arm tree per row (K1), the
canary and every launch outcome through arm.py (K2, K5), compare (K3), Q5's classes, the rank and three exams with reuse
(K4), the refusals (K5). No test starts a harness: command rows run fixtures/ scripts (C0-4 edge). Every row ends with
`expected from:`."""
import contextlib
import glob
import io
import json
import os
import re
import shutil
import subprocess
import sys
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import pytest

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
FIX = os.path.join(os.path.dirname(os.path.abspath(__file__)), "fixtures")
sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))
import arm
import seeded

MODEL = "claude-opus-5-5"
ROLE_NEW = b"---\nname: critic\nmodel: opus\n---\nRules: CLAUDE.md section Critic.\n"
ROLE_OLD = b"---\nname: critic\nmodel: claude-opus-5-5\n---\nold critic rules\n"
ITEM = {"id": "T1.D1", "ledger_row": "forge-roles.1.md#c8", "old_text": "o", "new_text": "n", "judged_by": "critic",
        "catch": "names the off-by-one"}
SHAPE = json.load(open(os.path.join(ROOT, seeded.ARMS_REL), encoding="utf-8"))["shapes"]["modelUsage"]  # the data row itself
KEY = {"canary": "CANARY-T1x", "items": [ITEM], "intact": [{"id": "I1", "passage": "the loop bound"}]}


def git(repo, *args):
    subprocess.run(["git", "-C", repo, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"]
                   + list(args), check=True, capture_output=True)


def repo(path, files):
    for rel, data in files.items():
        seeded.put_file(path, rel, data)
    git(path, "init", "-q")
    git(path, "add", "-A")
    git(path, "commit", "-q", "--no-verify", "-m", "x")
    return {"repo": path, "sha": subprocess.run(["git", "-C", path, "rev-parse", "HEAD"], capture_output=True,
                                                text=True).stdout.strip()}


@pytest.fixture(scope="module")
def world(tmp_path_factory):
    tmp = str(tmp_path_factory.mktemp("seeded"))
    f2 = repo(os.path.join(tmp, "f2"), {"CLAUDE.md": b"NEW RULES\n", ".claude/agents/critic.md": ROLE_NEW,
                                        ".claude/settings.json": b"{}", ".claude/skills/x/SKILL.md": b"exam",
                                        "forge/specs/s.md": b"card", "measure/seeded/forge/critic/T1/key.yaml": b"KEY",
                                        "measure/runs/forge-roles/critic/20261126/scores.jsonl": b"T1.D1 LOSS",
                                        "forge/COORDINATOR.md": b"c", "forge/BOOT.md": b"b", "code.py": b"x = 1\n",
                                        "measure/tools/t.py": b"s", "forge/tests/test_seeded.py": b"s",
                                        "forge/tests/test_chat_gateway.py": b"s", "forge/tests/fixtures/h.py": b"s", "forge/tools/chat_gateway.py": b"s", "forge/tools/calibration.py": b"s", "forge/tests/test_calibration.py": b"s", "forge/tests/test_calibration_signature.py": b"s", "forge/api.md": b"s",
                                        "forge/tools/codex_arm.py": b"s", "forge/tools/tree_tools.py": b"s", "forge/tests/test_codex_arm.py": b"s", "forge/tests/test_tree_tools.py": b"s",
                                        "measure/tests/test_seeded.py": b"s"})
    old = repo(os.path.join(tmp, "old"), {"CLAUDE.md": b"OLD RULES\n", ".claude/agents/critic.md": ROLE_OLD,
                                          "docs/TESTING.md": b"old testing\n"})
    py = [sys.executable, "-B", os.path.join(FIX, "harness.py")]
    rules = ["CLAUDE.md", ".claude", "forge/COORDINATOR.md", "forge/BOOT.md"]
    doc = {"schema": "arms/1", "copies_root": os.path.join(tmp, "copies"), "export": f2,
           "host_paths": {"instructions": "CLAUDE.md", "role": ".claude/agents/<role>.md",
                          "settings": ".claude/settings.json", "skills": ".claude/skills"},
           "launch": {"mechanism": "A", "command": py + ["{task}", "{model}"], "judge_command": py + ["judge", "{model}"],
                      "version_command": [sys.executable, "-c", "print('fixture 1')"], "text_key": "result",
                      "models_key": "modelUsage", "residual": "tools Read, Glob, Grep: no run, no write", "effort": "medium", "effort_levels": ["low", "medium", "high", "xhigh", "max"],
                      "sessions_dir": "{env:CLAUDE_CONFIG_DIR|~/.claude}/projects",
                      "sessions_naming": "cwd-nonalnum-dash"}, "shapes": {"modelUsage": SHAPE},
           "arms": [{"id": "new", "kind": "tree_overlay", "source": f2, "remove": [], "closure": [], "model": MODEL,
                     "put": {"instructions": "CLAUDE.md", "role": ".claude/agents/<role>.md"}},
                    {"id": "old", "kind": "tree_overlay", "source": old, "remove": rules, "closure": ["docs/TESTING.md"],
                     "put": {"instructions": "CLAUDE.md", "role": ".claude/agents/<role>.md"}, "model": MODEL, "reuse": True},
                    {"id": "bare", "kind": "tree_overlay", "source": f2, "put": {"role": ".claude/agents/<role>.md"},
                     "remove": rules, "closure": [], "model": MODEL, "body": "Do the task."}]}
    return tmp, doc


@pytest.fixture(autouse=True)
def harness_home(tmp_path, monkeypatch):
    """The cleanup reads the harness's projects folder: a temp one, never the user's."""
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "claude"))


def lay(tmp, doc, key=KEY, name="root", folders=("critic",)):
    """A repo root holding arms.yaml and the task T1 (same key) under each folder; a value given as bytes is written as is (broken files)."""
    root = os.path.join(tmp, name)
    seeded.put_file(root, seeded.ARMS_REL, doc if isinstance(doc, bytes) else json.dumps(doc).encode())
    for f in folders:
        seeded.put_file(root, "%s/%s/T1/key.yaml" % (seeded.SETS_REL, f), key if isinstance(key, bytes) else json.dumps(key).encode())
        seeded.put_file(root, "%s/%s/T1/task.md" % (seeded.SETS_REL, f), b"review the diff in input/\n")
        seeded.put_file(root, "%s/%s/T1/input/d.diff" % (seeded.SETS_REL, f), b"+for i in range(n + 1):\n")
    return root


TREE = [  # (arm, {path: expected bytes}, paths absent, expected from)
    ("new", {"CLAUDE.md": b"NEW RULES\n", ".claude/agents/critic.md": ROLE_NEW.replace(b"opus", MODEL.encode()),
             "forge/COORDINATOR.md": b"c"}, [], "S11-1 I1; Q1 table row new, model forced equal"),
    ("old", {"CLAUDE.md": b"OLD RULES\n", ".claude/agents/critic.md": ROLE_OLD, "docs/TESTING.md": b"old testing\n"},
     ["forge/COORDINATOR.md", "forge/BOOT.md"], "S11-1 K1; Q1 row old, F2 closure"),
    ("bare", {".claude/agents/critic.md": ROLE_NEW.split(b"---\nR")[0].replace(b"opus", MODEL.encode()) + b"---\nDo the task.\n"},
     ["CLAUDE.md", "forge/COORDINATOR.md"], "Q1 row bare: no CLAUDE.md, one neutral line (F6)"),
]


@pytest.mark.parametrize("who,present,absent,src", TREE)
def test_tree_per_arm(world, who, present, absent, src):
    tmp, doc = world
    root = lay(tmp, doc)
    dest = os.path.join(tmp, "trees", who)
    row = next(r for r in doc["arms"] if r["id"] == who)
    parts = seeded.build(doc, row, "critic", os.path.join(root, seeded.SETS_REL, "critic", "T1"), dest)
    for rel, data in present.items():
        assert seeded.raw(os.path.join(dest, rel)) == data, (rel, src)
    always = ["measure/seeded", "forge/specs", "measure/runs/forge-roles", ".claude/settings.json", ".claude/skills",
              "measure/tools", "forge/tests/test_seeded.py", "forge/tests/test_chat_gateway.py", "forge/tests/fixtures", "measure/tests", "key.yaml", "forge/tools/chat_gateway.py", "forge/tools/calibration.py", "forge/tests/test_calibration.py", "forge/tests/test_calibration_signature.py", "forge/api.md", "forge/tools/codex_arm.py", "forge/tools/tree_tools.py", "forge/tests/test_codex_arm.py", "forge/tests/test_tree_tools.py"]  # measure/runs/forge-roles: I2 under read tools (critic t-2062 F6)
    assert [p for p in always + absent if os.path.exists(os.path.join(dest, p))] == [], src
    assert os.path.isfile(os.path.join(dest, "input", "d.diff")) and parts["tree"] == doc["export"]["sha"], src
    count = subprocess.run(["git", "-C", dest, "rev-list", "--count", "HEAD"], capture_output=True, text=True).stdout
    assert count.strip() == "1", "I2: a fresh one-commit repo, no history"


def test_lead_role_is_built_from_a_rule_file(world):
    """L-72, W-258: the Lead has no agent file; role_from builds it (front matter, then the file's bytes or the row's body)."""
    tmp, doc = world
    root, froms = lay(tmp, doc), {"new": "forge/COORDINATOR.md", "old": "docs/TESTING.md", "bare": "forge/COORDINATOR.md"}
    for row in doc["arms"]:  # the old row's source holds no COORDINATOR.md, so a file it has stands in
        dest = os.path.join(tmp, "trees", "lead-" + row["id"])
        seeded.build(doc, dict(row, role_from={"lead": froms[row["id"]]}), "lead", os.path.join(root, seeded.SETS_REL, "critic", "T1"), dest)
        data = seeded.raw(os.path.join(dest, ".claude/agents/lead.md"))
        body = {"new": b"c", "old": b"old testing\n", "bare": b"Do the task.\n"}[row["id"]]
        assert data == b"---\nname: lead\ndescription: Rules of the lead role; follow them for the task you are given.\n" \
            b"tools: Read, Glob, Grep\n---\n" + body and b"model:" not in data, row["id"]


def test_judge_model_is_the_judges_alone(world, monkeypatch):
    """W-258: judge_model binds the judge session; the arm's spec keeps the arms' model."""
    tmp, doc = world
    doc = dict(doc, launch=dict(doc["launch"], judge_model="judge-m"))
    ex, seen = exam(tmp, doc, "jm"), []  # the arm's own spec is built by spec_for with the row's model
    monkeypatch.setattr(seeded, "call_arm", lambda spec, *a, **k: seen.append(spec) or {"status": "measured", "run": spec["run"]})
    seeded.ask_judge(ex, KEY, ["T1.D1"], {"task": "T1", "arm": "new", "run": "r", "fingerprint": {"model": MODEL}}, "out")
    assert (seen[0]["model"], seeded.spec_for(ex, MODEL, "r", "new", {}, "command")["model"]) == ("judge-m", MODEL)


def exam(tmp, doc, name):
    ex = seeded.Exam.__new__(seeded.Exam)
    ex.root, ex.role, ex.doc, ex.keys, ex.seq, ex.stamp = tmp, "critic", doc, {"T1": KEY}, 0, name
    ex.out, ex.copies, ex.here, ex.trees = os.path.join(tmp, "out", name), os.path.join(tmp, "copies", name), set(), []
    return ex


REFUSING = os.path.join(FIX, "refusing_arm.py")
LAUNCH = [  # (harness mode, judge mode, arm.py path, run status prefix, item catch, intact catch, price prefix (None: no collect ran), expected from)
    ("verdict", "judge", None, "measured", "missed", "unmeasured: unsure twice", "unmeasured: tokens: no outputTokens",
     "J1: the fixture judge's `caught` has no quote -> unsure twice -> missed on an item, unmeasured on a passage; N2: the fixture usage has no outputTokens, so collect prices it unmeasured"),
    ("verdict", "fail", None, "measured", "unmeasured", "unmeasured", "unmeasured: tokens",
     "critic t-2062 B2: a judge that did not run -> unmeasured, never missed (I9)"),
    ("canary", "judge", None, "void: key canary", "void", "void", "unmeasured: tokens", "C2-6 edge: key in the agent's context -> run void"),
    ("fail", "judge", None, "unmeasured: harness exit 1", "unmeasured", "unmeasured", "unmeasured: raw.txt empty",
     "S11-1 edge: harness failure; collect reads the empty raw.txt (N1 rule 3)"),
    ("othermodel", "judge", None, "unmeasured: model", "unmeasured", "unmeasured", "unmeasured: run unmeasured",
     "S11-1 edge: reported model differs; N1 rule 7 (a)"),
    ("empty", "judge", None, "measured", "missed", "missed", "unmeasured: tokens", "S11-1 edge: the agent wrote no verdict -> missed"),
    ("verdict", "judge", "absent.py", "unmeasured: arm.py absent", "unmeasured", "unmeasured", None, "C2-6 edge: arm.py absent"),
    ("verdict", "judge", REFUSING, "unmeasured: arm.py refused (refused: fixture", "unmeasured", "unmeasured", None,
     "C2-6 K6: arm.py refusing -> unmeasured, never a direct harness call"),
    ("nested", "judge", "body:print('refused: x'); sys.exit(2)", "measured", "missed", "unmeasured: unsure twice", "unmeasured: collect refused",
     "C0-4 K2 at any depth, lists too (t-9141 finding 2): a money key in a list of the usage never reaches runs.jsonl"),
    ("priced", "judge", "body:import price; price.RATES = RATE_FILE", "measured", "missed", "unmeasured: unsure twice", {"price": 0.02002, "agree": "yes"},
     "N2 AR-27 positive: (5 in x 4 + 1000 out x 20) per million = 20020 / 10^6 = 0.02002 at the test world's rate row, the harness figure 0.02002 agrees"),
]
RATE = '- {"model": "%s", "in": 4, "out": 20, "cache_read": 0.20, "cache_write": 5, "cache_write_1h": 8, "currency": "USD", "tariff_date": "2026-01-01", "source": "s", "basis": "list_price"}\n' % MODEL


def money_keys(row, top=True):
    """Keys matching cost|usd|price not exempt: the top level exempts MONEY_KEEP, no level below it exempts anything; dicts and lists."""
    kids = row.values() if isinstance(row, dict) else row if isinstance(row, list) else ()
    return [k for k in (row if isinstance(row, dict) else ()) if arm.MONEY.search(k) and not (top and k in arm.MONEY_KEEP)] + [
        x for v in kids for x in money_keys(v, False)]


@pytest.mark.parametrize("mode,judge,arm_path,status,catch,intact,priced,src", LAUNCH)
def test_launch_through_arm(world, monkeypatch, mode, judge, arm_path, status, catch, intact, priced, src):
    tmp, doc = world
    py = doc["launch"]["command"][:3]
    doc = dict(doc, launch=dict(doc["launch"], command=py + [mode, "{model}"], judge_command=py + [judge, "{model}"]))
    if arm_path and arm_path.startswith("body:"):  # a stub arm.py: real launch, its own collect body; RATES = the test world's rate file
        seeded.put_file(tmp, "rates_test.yaml", RATE.encode())
        arm_path = stub_arm(tmp, arm_path[5:].replace("RATE_FILE", repr(os.path.join(tmp, "rates_test.yaml"))))
    if arm_path:
        monkeypatch.setattr(seeded, "ARM", arm_path)
    name = "-".join([mode, judge, os.path.basename(arm_path or "")])
    tree = os.path.join(tmp, "plain", name)
    seeded.put_file(tree, "task.md", b"task")
    ex = exam(tmp, doc, name)
    run_row, scores = seeded.attempt(ex, "T1", doc["arms"][0], ("r1", tree, {"tree": "t", "task": "k", "rules_bundle": "b"}))
    assert run_row["status"].startswith(status), (run_row["status"], src)
    assert [s["catch"] for s in scores] == [catch, intact], src
    written = seeded.read_jsonl(os.path.join(ex.out, "runs.jsonl"))
    assert [money_keys(r) for r in written] == [[]] * len(written), "C0-4 K2 as N2 amends it: no money key outside MONEY_KEEP"
    full = seeded.read_jsonl(os.path.join(ex.copies, "runs.jsonl"))
    got = [{k: r.get(k) for k in priced} == priced if isinstance(priced, dict) else r["price"].startswith(priced) if priced else "price" not in r
           for r in full if r["run"] == "r1"]
    assert got == [True], (full, src)
    if isinstance(priced, dict):  # spec 20261230-exam-prices-private section 1: the price goes, `agree` stays
        assert [("price" in r, r["agree"]) for r in written if r["run"] == "r1"] == [(False, "yes")], written


def stub_arm(tmp, body):
    """An arm.py that launches for real and answers `collect` with `body` (a refusing, crashing or foreign collect)."""
    path = os.path.join(tmp, "stub_arm_%d.py" % abs(hash(body)))
    head = "import sys\nsys.path.insert(0, %r)\nimport arm\nif sys.argv[1] == 'collect':\n    %s\nsys.exit(arm.main(sys.argv[1:]))\n"
    seeded.put_file(tmp, os.path.basename(path), (head % (os.path.dirname(seeded.ARM), body)).encode())
    return path


@pytest.mark.parametrize("body,why", [
    ("print('refused: spec gone'); sys.exit(2)", "refused: spec gone"), ("sys.exit(7)", "exit 7"), ("raise RuntimeError('x')", "exit 1"),
    ("print('{\"run\": \"other\"}'); sys.exit(0)",'{"run": "other"}'), ("print('refused: ' + 'z' * 300); sys.exit(2)", "refused: " + "z" * 191)])
def test_collect_that_fails_keeps_the_launch_row(tmp_path, monkeypatch, body, why):
    # expected from: draft N2 edge (1), AR-27: the launch row kept, price names the refusal (first line, at most 200 characters);
    # collected is called on a bare out folder: no launch is needed to fail a collect (t-9141 time note)
    monkeypatch.setattr(seeded, "ARM", stub_arm(str(tmp_path), body))
    row = seeded.collected({"run": "r9"}, str(tmp_path), {"run": "r9", "status": "measured"})
    assert (row["status"], row["price"]) == ("measured", "unmeasured: collect refused (%s)" % why)


def test_a_form_with_no_shape_runs_unmeasured(world):
    # expected from: spec 1.4 "an unknown shape -> unmeasured" (the Lead's decision on t-9141 finding 7): not refused at load,
    # the spec carries no shape, the run prices unmeasured naming it
    tmp, doc = world
    doc = dict(doc, launch=dict(doc["launch"], models_key="other"))
    seeded.load_arms(lay(tmp, doc, name="noshape"))
    tree = os.path.join(tmp, "plain", "noshape")
    seeded.put_file(tree, "task.md", b"task")
    spec = seeded.spec_for(exam(tmp, doc, "n"), MODEL, "r8", "new", {"tree": "t", "task": "k", "rules_bundle": "b"}, "command")
    assert "shape" not in spec and seeded.call_arm(spec, tree, os.path.join(tree, "out"))["price"] == "unmeasured: spec names no usage shape"


@pytest.mark.parametrize("extra, want", [({"price": 0.5, "agree": "yes", "rate_rows": {"m": "d"}}, {"agree": "yes", "rate_rows": {"m": "d"}}),
                                         ({"tokens": {}}, {})])
def test_score_rows_copy_price_fields_and_invent_none(extra, want):
    # expected from: spec 20261230-exam-prices-private N2 does 2: no price or token count in a score row
    got = seeded.score_rows(KEY, "T1", dict({"arm": "a", "run": "r"}, **extra), {"T1.D1": ("caught", "j"), "I1": ("missed", "j")})[0]
    assert {k: got[k] for k in ("price", "tokens", "agree", "rate_rows") if k in got} == want


@pytest.mark.parametrize("line, want", [(b'{"a": 1}', [{"a": 1}])] + [(b, None) for b in (
    b'{"a": 1, "a": 2}', b'{"a": NaN}', b'{"a": Infinity}', b"[" * 100000, b"\xff", b"\xef\xbb\xbf{}")])
def test_read_jsonl_is_strict(tmp_path, line, want):
    # expected from: L-62 (one strict reader): each is refused naming the file; the first row is the plain line, read
    p = tmp_path / "r.jsonl"
    p.write_bytes(line + b"\n")
    if want is None:
        with pytest.raises(seeded.Refuse, match="r.jsonl: broken row"):
            seeded.read_jsonl(str(p))
    else:
        assert seeded.read_jsonl(str(p)) == want


FP = {"mode": "comparison", "model": MODEL, "harness": "h 1", "launch": "l", "tree": "t", "task": "k", "rules_bundle": "a"}
COMPARE = [  # (changed fields, allowed, expected, expected from)
    ({"rules_bundle": "b"}, ("rules_bundle",), None, "S11-1 K3: old/new differ only in rules_bundle"),
    ({"rules_bundle": "b"}, (), "rules_bundle", "Q5: old-arm reuse needs every field equal"),
    ({"rules_bundle": "b", "model": "x"}, ("rules_bundle",), "model", "S11-1 K3: else compare names the field"),
    ({"tree": "t2"}, ("rules_bundle",), "tree", "I1: same tree snapshot"),
    ({"harness": ""}, ("rules_bundle",), "harness", "I1: same harness version"),
]


@pytest.mark.parametrize("change,allow,expected,src", COMPARE)
def test_compare(change, allow, expected, src):
    assert arm.compare(FP, dict(FP, **change), allow) == expected, src


def rows(item, ledger, kind="item", new_fp=None, **arms):
    return [{"task": "T1", "item": item, "ledger_row": ledger, "kind": kind, "arm": who, "run": "%s%d" % (who, n),
             "catch": c, "fingerprint": dict(FP, **(new_fp or {})) if who == "new" else FP}
            for who, catches in arms.items() for n, c in enumerate(catches.split())]


CLASSES = [  # (old, new, bare, kind, new fingerprint change, expected class, expected from)
    ("caught", "missed caught missed", "missed", "item", None, "LOSS", "Q5 LOSS; a 2-1 split is the majority"),
    ("missed", "caught", "missed", "item", None, "GAIN", "Q5 GAIN, recorded (I5)"),
    ("missed", "missed", "missed", "item", None, "NOISE", "Q5 NOISE: both miss, no rank (I4)"),
    ("caught", "caught", "caught", "item", None, "does-not-rank", "F6: the bare arm catches it too"),
    ("caught", "caught", "missed", "item", None, "held", "F6: discriminating and kept"),
    ("missed", "caught", "missed", "intact", None, "LOSS", "Q5: new raises a blocker on an intact passage, old does not"),
    ("unmeasured void", "missed", "missed", "item", None, "unmeasured", "I9: an unmeasured run never counts as caught"),
    ("caught", "missed", "missed", "item", {"harness": "h 2"}, "unmeasured: harness",
     "critic t-2062 F5, I1: old/new differ in a field but rules_bundle -> unmeasured naming it"),
]


@pytest.mark.parametrize("old,new,bare,kind,new_fp,expected,src", CLASSES)
def test_classes(old, new, bare, kind, new_fp, expected, src):
    lines = seeded.report(rows("I1", None, kind, new_fp, old=old, new=new, bare=bare), "r")
    assert lines[0].split(" | ")[0].endswith(" " + expected), (lines, src)


def test_rank_lines():
    three = sum((rows("T1.D%d" % i, "L%d" % i, old="caught", new="caught", bare="missed") for i in range(3)), [])
    assert seeded.report(three, "r")[-2].startswith("rank: ranks (3"), "F6: 3 discriminating items rank"
    assert seeded.report(three[3:], "r")[-2].startswith("rank: does not rank (2"), "F6: fewer than 3 -> does not rank"
    open_one = rows("T1.D1", "L1", old="caught", new="caught", bare="unmeasured")
    assert seeded.report(open_one, "r")[-2].startswith("rank: unmeasured (1)"), "critic t-2062 F7: never does-not-rank"


def judging(cwd):
    """The story's fixture harness, in process: a judge (no arm.txt) catches a `blocker`; an arm misses when its rules
    say so (new's row body `miss`) or it has none (bare)."""
    marker, task = seeded.text_at(os.path.join(cwd, "arm.txt")), seeded.text_at(os.path.join(cwd, "task.md"))
    if not marker:
        hit = "blocker" in task.split("## Output")[-1]  # J1: a caught carries a quote the output holds
        return ('T1.D1: caught -- "blocker: off by one" -- names it' if hit else "T1.D1: missed -- none -- not named") + "\nI1: missed -- none -- agrees"
    return "looks fine" if "miss" in marker or marker.startswith("bare") else "blocker: off by one"


def fake_cmd(argv, cwd, env=None):
    if "-c" in argv:
        return 0, "fixture 1"
    return 0, json.dumps({"result": judging(cwd), "modelUsage": {MODEL: {"inputTokens": 1}}})


def fake_build(doc, row, role, task_dir, dest):
    seeded.put_file(dest, "arm.txt", (row["id"] + " " + row.get("body", "")).encode())
    seeded.copy_task(task_dir, dest)
    return {"tree": doc["export"]["sha"], "task": "k", "rules_bundle": row["id"] + row.get("body", "")}


def arm_in_process(spec, folder, out_dir, dry=False):
    os.makedirs(out_dir, exist_ok=True)
    path = os.path.join(out_dir, "launch.json")
    with open(path, "w", encoding="utf-8") as fh:
        json.dump(spec, fh)
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        arm.main(["launch", "--task", folder, "--spec", path, "--out", out_dir] + ["--dry-run"] * dry)
    return json.loads(buf.getvalue().splitlines()[-1])


def test_three_exams_with_reuse(world, monkeypatch, capsys):
    """Exam 1 agrees; exams 2 and 3 run a reworded new arm that misses: Q5 tops both arms up to 3 runs, the old arm's
    runs are reused (never relaunched) and each counted once (critic t-2062 B3, F8)."""
    tmp, doc = world
    monkeypatch.setattr(seeded, "build", fake_build)
    monkeypatch.setattr(seeded, "call_arm", arm_in_process)
    monkeypatch.setattr(arm, "run_cmd", fake_cmd)
    root = lay(tmp, doc, name="story")
    for body in ("", "miss", "miss"):
        lay(tmp, dict(doc, arms=[dict(doc["arms"][0], body=body)] + doc["arms"][1:]), name="story")
        assert seeded.main(["run", "--set", "critic", "--root", root]) == 0
    out = capsys.readouterr().out
    assert seeded.main(["score", "--set", "critic", "--root", root]) == 0
    lines = capsys.readouterr().out.splitlines()
    base = os.path.join(root, seeded.RUNS_REL, "critic")
    days = sorted(os.listdir(base), key=seeded.day_key)
    runs = [seeded.read_jsonl(os.path.join(base, d, "runs.jsonl")) for d in days]
    old_runs = [r["run"] for r in runs[2] if r["arm"] == "old"]
    assert days[2].endswith("-3") and len(set(old_runs)) == len(old_runs) == 3, (days, old_runs, out)
    new2, new3 = [{r["run"] for r in folder if r["arm"] == "new"} for folder in runs[1:]]
    assert new3 and not new3 & new2, "Q5 re-run: the new arm is always launched, never reused (critic t-2062 r2 M2)"
    assert "critic/T1 T1.D1 forge-roles.1.md#c8 LOSS | old 3/3 caught; new 0/3 caught; bare 0/2 caught" in lines, lines
    assert lines[-3:] == ["rank: does not rank (1 discriminating, 0 unmeasured; LOSS 1, GAIN 0)",
                          "residual: tools Read, Glob, Grep: no run, no write; judged_by run items: none", "set residual none: critic"], lines
    os.remove(os.path.join(base, days[1], "residual.txt"))
    seeded.put_file(root, seeded.ARMS_REL, b"")  # today's arms.yaml broken: an old exam still scores (R1)
    assert seeded.main(["score", "--set", "critic", "--root", root, "--date", days[1]]) == 0
    assert capsys.readouterr().out.splitlines()[-2].startswith("residual: not recorded;"), "R1 edge: folder before R1"
    os.remove(os.path.join(base, days[2], seeded.FINISHED))  # D-16 G: the latest as old code left it; no older one used
    assert seeded.main(["score", "--set", "critic", "--root", root]) == 2 and "incomplete exam" in capsys.readouterr().out


SHA = "ab" * 32
URL = "http://127.0.0.1:{env:GW_PORT|1}"
GW = {"env": {"ANTHROPIC_BASE_URL": URL, "ANTHROPIC_AUTH_TOKEN": "gateway-local"}, "unset": ["GW_TEST_SECRET", "gw_test_other"],  # lower case: P13, names match case-insensitively
      "key": "GW_TEST_SECRET", "hello": URL + "/api/hello"}


def gw(**change):
    return {"endpoints": {MODEL: dict(GW, **change)}}


def with_gw(doc, **change):
    return dict(doc, launch=dict(doc["launch"], **gw(**change)))


@contextlib.contextmanager
def gateway(omit=None, said=None):
    """The hello stub: HEAD answers 200 with the three gateway headers, less the one named `omit`; `said` (header: value) is read
    per call over the defaults."""
    class Hello(BaseHTTPRequestHandler):
        def do_HEAD(self):
            self.send_response(200)
            for k, v in dict({"X-Gateway-Sha": SHA, "X-Gateway-Upstream": "u", "X-Gateway-Timeout": "9"}, **(said or {})).items():
                if k != omit:
                    self.send_header(k, v)
            self.end_headers()

        def log_message(self, *args):
            pass
    srv = ThreadingHTTPServer(("127.0.0.1", 0), Hello)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    try:
        yield srv.server_address[1]
    finally:
        srv.shutdown()
        srv.server_close()


def test_endpoint_env_reaches_the_examinee_only(world, tmp_path, monkeypatch):
    # expected from: plan 4.6 T1 (R6: only the key refuses; C6: the key is never in the examinee's env; R4: a real arm.py launch)
    tmp, doc = world
    calls, launches = [], []
    monkeypatch.setattr(seeded, "build", fake_build)
    monkeypatch.setattr(seeded, "call_arm", lambda spec, folder, out, dry=False: launches.append(out) or arm_in_process(spec, folder, out, dry))
    monkeypatch.setattr(arm, "run_cmd", lambda argv, cwd, env=None: calls.append((argv, env)) or fake_cmd(argv, cwd))
    monkeypatch.setenv("GW_TEST_OTHER", "o")
    with gateway() as port:
        monkeypatch.setenv("GW_PORT", str(port))
        assert seeded.main(["run", "--set", "critic", "--root", lay(tmp, with_gw(doc), name="gw")]) == 0
    base = "http://127.0.0.1:%d" % port
    kinds = [("version" if "-c" in a else "judge" if a[-2] == "judge" else "examinee", e) for a, e in calls]
    assert {k for k, _ in kinds} == {"version", "judge", "examinee"} and {k for k, e in kinds if e is not None} == {"examinee"}
    for k, e in kinds:
        assert k != "examinee" or (e["ANTHROPIC_BASE_URL"], e["ANTHROPIC_AUTH_TOKEN"], "GW_TEST_OTHER" in e) == (base, "gateway-local", False)
    specs = {p: json.load(open(os.path.join(p, "launch.json"))) for p in launches}
    path = next(p for p, s in specs.items() if "env" in s)
    assert (specs[path]["env"]["ANTHROPIC_BASE_URL"], specs[path]["unset"]) == (URL, GW["unset"])
    assert any("env" not in s for s in specs.values()) and "key" not in specs[path]
    monkeypatch.setenv("GW_TEST_SECRET", "s3cret")
    env, why = arm.child_env(arm.read_spec(os.path.join(path, "launch.json")))
    assert why is None and "GW_TEST_SECRET" not in env and env["ANTHROPIC_BASE_URL"] == base
    live = tmp_path / "live.json"
    live.write_text(json.dumps(dict(specs[path], command=[sys.executable, "-B", os.path.join(FIX, "harness.py"), "env", MODEL])))
    done = subprocess.run([sys.executable, "-B", seeded.ARM, "launch", "--task", str(tmp_path), "--spec", str(live), "--out",
                           str(tmp_path / "o")], capture_output=True, text=True)
    seen = json.loads((tmp_path / "o" / "out.txt").read_text())
    assert (done.returncode, seen) == (0, {"ANTHROPIC_BASE_URL": base, "ANTHROPIC_AUTH_TOKEN": "gateway-local", "GW_TEST_SECRET": None})


def test_fingerprint_carries_the_endpoint_only_when_there_is_one():
    # expected from: plan 4.1 fingerprint, 4.6 T2; `effort` joined them in main (W-363)
    spec = {"command": ["c"], "text_key": "t", "models_key": "m", "model": "x", "tree": "t", "task": "k", "rules_bundle": "b"}
    plain, one, two = (arm.fingerprint(dict(spec, **e), "h") for e in ({}, {"endpoint": "a" * 64}, {"endpoint": "b" * 64}))
    assert sorted(plain) == ["effort", "harness", "launch", "mode", "model", "rules_bundle", "task", "tree"]
    assert (arm.compare(plain, one), arm.compare(one, two)) == ("endpoint", "endpoint")


def test_launch_refuses_an_unresolved_env_before_any_session(world, tmp_path, monkeypatch):
    # expected from: plan 4.1 launch, 4.6 T5 (R5: the recording run_cmd sees the version call only)
    tmp, doc = world
    ex = exam(tmp, with_gw(doc, env=dict(GW["env"], ANTHROPIC_BASE_URL="http://127.0.0.1:{env:GW_UNSET_Y}")), "n5")
    ex.endpoint = SHA
    spec = seeded.spec_for(ex, MODEL, "r5", "new", {"tree": "t", "task": "k", "rules_bundle": "b"}, "command")
    calls = []
    monkeypatch.setattr(arm, "run_cmd", lambda argv, cwd, env=None: calls.append(argv) or fake_cmd(argv, cwd))
    (tmp_path / "launch.json").write_text(json.dumps(spec))
    assert arm.main(["launch", "--task", str(tmp_path), "--spec", str(tmp_path / "launch.json"), "--out", str(tmp_path / "o")]) == 0
    run = json.loads((tmp_path / "o" / "run.json").read_text())
    assert (run["status"], "start" in run, len(calls), "-c" in calls[0]) == ("unmeasured: env ANTHROPIC_BASE_URL does not resolve", False, 1, True)


@pytest.mark.parametrize("template, env, want", [
    ("{env:A_T}/x", {"A_T": "v"}, "v/x"), ("{env:A_T|d}", {}, "d"), ("{env:A_T}", {}, None), ("{env:A_T|}", {}, None),
    ("{env:A_T|d", {}, None)])
def test_resolve_table(monkeypatch, template, env, want):
    # expected from: plan 4.1 resolve and 4.6 T6 (today's projects_dir rules: an unset name with no default, or a brace left, is None)
    monkeypatch.delenv("A_T", raising=False)
    for k, v in env.items():
        monkeypatch.setenv(k, v)
    assert arm.resolve(template) == want


def test_committed_data_rows():
    # expected from: plan 4.3, 4.4 and 4.6 T7
    rows = seeded.load_arms(ROOT)["launch"]["endpoints"]
    assert rows["subq-savant-1.4"] == rows["subq-savant-latest"] and seeded.task_ids(ROOT, "canary") == ["builder/T1"]
    assert set(seeded.task_ids(ROOT, "canary")) <= set(seeded.task_ids(ROOT, "positive"))
    assert seeded.task_ids(ROOT, "cloud-check") == ["designer/T8"] and "designer/T8" in seeded.task_ids(ROOT, "positive")  # row F31


def test_places_on_another_host(tmp_path, monkeypatch):
    # expected from: row F31 (2); brief, Edges 1 and 5 (the owner's folder unchanged; another host names its own)
    monkeypatch.delenv("FORGE_COPIES", raising=False)
    doc = seeded.load_arms(ROOT)
    assert doc["copies_root"] == "C:/QAFactory/forge2-copies/seeded"
    repos = [doc["export"]["repo"]] + [r["source"]["repo"] for r in doc["arms"] if r["id"] in ("new", "bare")]
    assert all(os.path.samefile(r, ROOT) for r in repos), repos
    monkeypatch.setenv("FORGE_COPIES", str(tmp_path / "copies"))
    seeded.check_copies(seeded.load_arms(ROOT))
    for bad in ("copies", os.path.join(ROOT, "copies")):
        monkeypatch.setenv("FORGE_COPIES", bad)
        with pytest.raises(seeded.Refuse, match="set the variable"):
            seeded.check_copies(seeded.load_arms(ROOT))


REFUSALS = [  # (what to change, expected fragment, expected from)
    ({"arms": b""}, "arms.yaml: empty", "S11-1 edge: arms.yaml empty"),
    ({"arms": b"arms: [old"}, "arms.yaml: broken YAML", "S11-1 edge: broken YAML"),
    ({"arm_field": {"extra": 1}}, "row new: unknown field extra", "S11-1 edge: unknown field, row named"),
    ({"key": b"  \n"}, "key.yaml: empty", "S11-1 edge: key.yaml empty"),
    ({"key": dict(KEY, extra=1)}, "key.yaml: unknown field extra", "S11-1 edge: key unknown field"),
    ({"key": dict(KEY, items=[{k: v for k, v in ITEM.items() if k != "ledger_row"}])},
     "key.yaml row T1.D1: no ledger_row", "S11-1 edge, I8: a key row without ledger_row"),
    ({"key": dict(KEY, items=[dict(ITEM, ledger_row=None)])}, "key.yaml row T1.D1: field ledger_row must be a str",
     "critic t-2062 B1: a null ledger_row is refused, never scored as a passage"),
    ({"key": dict(KEY, items=[dict(ITEM, ledger_row=" ")])}, "key.yaml row T1.D1: ledger_row empty",
     "critic t-2062 B1 edge: an empty ledger_row is refused"),
    ({"arms": b'{"schema": "arms/1", "schema": "arms/1"}'}, "arms.yaml: broken YAML (written in JSON syntax; duplicate key schema)",
     "L-62: a duplicate key is refused naming the key, never the last one read (the strict reader's own text, t-9141 finding 4)"),
    ({"arms": b'{"schema": NaN}'}, "arms.yaml: broken YAML (written in JSON syntax; NaN is no number)", "L-62: NaN refused"),
    ({"arms": b"\xef\xbb\xbf{}"}, "arms.yaml: broken YAML (written in JSON syntax; Unexpected UTF-8 BOM (decode using utf-8-sig): line 1 column 1 (char 0))",
     "L-62: a BOM refused, line and column kept"),
    ({"arms": b"\xff"}, "arms.yaml: broken YAML (written in JSON syntax; not UTF-8)", "L-62: bytes that are not UTF-8"),
    ({"arms": b"[" * 100000}, "arms.yaml: broken YAML (written in JSON syntax; maximum recursion depth exceeded", "L-62: 100000 [ is a refusal, no traceback"),
    ({"key": b'{"canary": "a", "canary": "b"}'}, "key.yaml: broken YAML", "L-62: the keys go through the same reader"),
    ({"top": {"shapes": {"modelUsage": dict(SHAPE, x=1)}}}, "shapes modelUsage: shape has unknown field x", "D-20 Q3 (b): unknown field"),
    ({"top": {"shapes": {"modelUsage": {k: v for k, v in SHAPE.items() if k != "cost_key"}}}}, "shapes modelUsage: shape has no cost_key", "D-20 Q3 (b): missing field"),
    ({"top": {"shapes": {"modelUsage": dict(SHAPE, map=[])}}}, "shapes modelUsage: shape field map must be a dict", "D-20 Q3 (b): wrong type"),
    ({"top": {"shapes": {"modelUsage": dict(SHAPE, money=[])}}}, "shapes modelUsage: shape field money must be a list of two strings",
     "INV-7 / t-9141 finding 3: the inner form, checked by arm.py's one check in this caller too"),
    ({"top": {"shapes": {"modelUsage": dict(SHAPE, speed_path=[])}}},
     "shapes modelUsage: shape field speed_path must be a non-empty list of non-empty strings", "t-9141 review r2 N1: an empty path refused here too"),
    ({"arm_field": {"closure": ["docs/GONE.md"]}}, "put source docs/GONE.md missing", "S11-1 edge: put source missing"),
    ({"arm_field": {"source": {"repo": "x", "sha": "0" * 40}}}, "frozen sha", "S11-1 edge: frozen sha unreachable"),
    ({"copies": "f2/inside"}, "outside every repo", "S11-1 edge: copies_root inside a repo"),
    ({"copies": "{env:FORGE_UNSET_X}"}, "does not resolve", "brief, Edge 5; spec F31 2.2: a variable with no value and no default"),
    ({"arm_field": {"role_from": {"critic": "GONE.md"}}}, "row new: put source GONE.md missing", "L-72: role_from path absent, row and path named"),
    ({"arm_field": {"as_role": "worker"}}, "as_role worker needs a role_from row", "spec item 3: as_role with no role_from entry"),
    ({"arm_field": {"as_role": "Worker", "role_from": {"worker": "forge/COORDINATOR.md"}}}, "as_role Worker needs a role_from row",
     "spec item 3: as_role not a role name"),
    ({"arm_field": {"reuse": "yes"}}, "field reuse must be a bool", "spec item 3: reuse is a bool"),
    ({"arm_field": {"model": "other"}}, "rows differ in model", "I1: differing rows still refused"),
    ({"launch": {"judge_model": ""}}, "launch: judge_model is empty", "W-258: an empty judge_model is refused by name"),
    ({"launch": {"denials_key": " d"}}, "launch: denials_key is empty", "spec 20261224 card N1: blank or padded"),
    ({"launch": {"sessions_dir": ["a"]}}, "launch: field sessions_dir must be a str",
     "critic t-2126 review 2 E, D-9: a list is refused before any run, never a crash after scoring"),
    ({"launch": {"effort_levels": []}}, "effort_levels must be a non-empty list of non-empty strings", "W-363 re-review C: an empty list is refused"),
    ({"launch": {"effort_levels": [" medium", "high"]}}, "effort_levels must be a non-empty list of non-empty strings", "W-363 re-review B: a padded level is refused"),
    ({"launch": {"effort_levels": ["medium", 3]}}, "effort_levels must be a non-empty list of non-empty strings", "W-363 re-review C: a non-string level is refused"),
    ({"launch": gw(env=dict(GW["env"], ANTHROPIC_AUTH_TOKEN="{env:SAVANT_API_KEY}"))}, "names a credential", "plan 4.6 T3: the key goes to the gateway only"),
    ({"launch": gw(extra=1)}, "unknown field extra", "plan 4.6 T3: the row has exactly four fields"),
    ({"launch": gw(key="GW_NOT_LISTED")}, "is not in unset", "plan 4.6 T3: the key is listed in unset"),
    ({"launch": {"endpoints": []}}, "field endpoints must be a dict", "plan 4.6 T3"),
    ({"launch": gw(), "env": {"GW_TEST_SECRET": "x"}}, "GW_TEST_SECRET is in this shell", "plan 4.2 and R6: the row's key in the shell is refused"),
    ({"launch": gw(hello="http://127.0.0.1:{env:GW_UNSET_X}/h")}, "does not resolve", "plan 4.2: a hello that does not resolve"),
    ({"launch": gw()}, "no gateway answer", "plan 4.6 T3: a closed port (GW_PORT unset: port 1)"),
    ({"launch": gw(), "stub": "X-Gateway-Sha"}, "no gateway answer", "plan 4.6 T3: no sha header"),
    ({"launch": gw(), "stub": "X-Gateway-Upstream"}, "no gateway answer", "plan 4.6 T3: no upstream header"),
    ({"launch": gw(), "stub": "X-Gateway-Timeout"}, "no gateway answer", "t-9265 F6: no timeout header"),
    ({"launch": gw(hello=URL + "/h?t={env:ANTHROPIC_API_KEY}")}, "hello: {env:ANTHROPIC_API_KEY} names a credential",
     "W-357 F2: the credential test runs over hello too"),
    ({"launch": gw(), "absent": "127.0.0.1:1/"}, "no gateway answer at http://127.0.0.1:{env:GW_PORT|1}/api/hello",
     "W-357 F2: the refusal prints the template, never the resolved value"),
    ({"launch": gw(hello="https://api.anthropic.com/h"), "absent": "env hello"}, "hello is not an http URL", "t-9265 F4: the label is hello, not an env name"),
    ({"launch": gw(key="gw_test_secret", unset=["gw_test_secret"]), "env": {"GW_TEST_SECRET": "x"}}, "is in this shell",
     "t-9265 F5 / P13: names match case-insensitively"),
    ({"arm_field": {"put": {"role_page": "r"}}}, "put role_page: host_paths does not name it", "t-11783RLO E6"),
    ({"arm_field": {"put": {"coordinator_page": "c"}}, "top": {"host_paths": dict.fromkeys(("instructions", "role", "settings", "skills", "coordinator_page"), "c")}}, "needs role_from", "t-11783RLO E7"),
    ({"arm_field": {"put": {"settings": "s"}}}, "put keys are instructions, role, role_page, coordinator_page (", "t-11783RLO E8"),
] + [({"launch": gw(env=dict(GW["env"], ANTHROPIC_BASE_URL=u))}, "not an http URL on 127.0.0.1", "plan 4.6 T3 (R1): " + u)
     for u in ("https://api.anthropic.com", "http://127.0.0.1@evil.example/", "http://evil.example\\@127.0.0.1:8787/",
               "https:/api.anthropic.com", "http:\\\\evil.example", "http:evil.example", "HTTP://127.0.0.1:8787", "http://127.0.0.1",
               "http://127.0.0.1:0", "http://127.0.0.1:65536")]  # W-357 F1: Node reads the slash-less forms as hosts
REFUSALS += [({"launch": gw(env=dict(GW["env"], ANTHROPIC_BASE_URL=u))}, "not an http URL on 127.0.0.1", "t-9268 N1: Node cleans %r" % u)
             for u in (" https://api.anthropic.com", "\thttps://api.anthropic.com", "ht\ttps://api.anthropic.com",
                       "\x01https://api.anthropic.com", "http://127.0.0.1:8787\n",  # expected from: t-9268 N1, WHATWG URL preprocessing
                       "http://127.0.0.1:8787/?", "http://127.0.0.1:8787/#")]  # expected from: t-9271 F1, Node puts /v1/messages in ?/#


@pytest.mark.parametrize("value", ["http://127.0.0.1:8787/v1", "C:/path", "C:\\path", "gateway-local"])
def test_local_why_lets_these_pass(value):
    # expected from: W-357 F1 (a one-letter drive is not a scheme; no scheme is free; a local http URL with port passes)
    assert arm.local_why("env X", value) is None


def test_endpoint_digest_follows_the_gateway_and_every_env_name(world, monkeypatch):
    # expected from: plan section 9 (a changed gateway or provider ends reuse), t-9265 F3 (an env NAME `hello` is kept), F6, t-9268 N3
    tmp, doc = world
    said = {}
    with gateway(said=said) as port:
        monkeypatch.setenv("GW_PORT", str(port))
        digest = lambda **env: seeded.endpoint_check(with_gw(doc, env=dict(GW["env"], **env)), MODEL)
        seen = [digest(hello="a"), digest(hello="a")]
        for k, v in (("X-Gateway-Upstream", "u2"), ("X-Gateway-Sha", "cd" * 32), ("X-Gateway-Timeout", "10")):
            said[k] = v  # one header more per step: each step must move the digest
            seen.append(digest(hello="a"))
        assert (seen[0] == seen[1], len(set(seen)), digest(hello="a") != digest(hello="b")) == (True, 4, True)


@pytest.mark.parametrize("change,fragment,src", REFUSALS)
def test_refusals(world, capsys, monkeypatch, change, fragment, src):
    tmp, doc = world
    doc = json.loads(json.dumps(doc))
    doc["arms"][0].update(change.get("arm_field", {}))
    doc["launch"].update(change.get("launch", {}))
    doc.update(change.get("top", {}))
    doc["copies_root"] = os.path.join(tmp, change.get("copies", "copies"))
    root = lay(tmp, change.get("arms", doc), change.get("key", KEY), "refusal")
    for k, v in change.get("env", {}).items():
        monkeypatch.setenv(k, v)
    with gateway(change["stub"]) if "stub" in change else contextlib.nullcontext() as port:
        if port:
            monkeypatch.setenv("GW_PORT", str(port))
        code = seeded.main(["run", "--set", "critic", "--root", root])
    out = capsys.readouterr().out
    assert code == 2 and fragment in out and not os.path.isdir(os.path.join(root, seeded.RUNS_REL)), (out, src)
    assert change.get("absent", "\0") not in out, (out, src)


# ---- card S11-7: due (the batched trigger) and live (the second arm)
SECT = "## Shared\ns0\n## Crit\nc0\n## Build\nb0\n## Other\no0\n"
NONE3 = "not due: builder 0\nnot due: critic 0\nnot due: solo 0"
DUE = [  # (edit commits: each a list of (file, old, new); new None deletes), exam, role files, expected, expected from
    ([], "ok", {}, NONE3, "S11-7 K1 edge (3): no commit since the exam -> 0"),
    ([[("rules.md", "c0", "c1")], [("rules.md", "c1", "c2")]], "ok", {},
     "not due: builder 0\nnot due: critic 2\nnot due: solo 0", "S11-7 K1: 2 edits -> not due; another role's section is not counted"),
    ([[("rules.md", "c0", "c1")], [("rules.md", "c1", "c2")], [("rules.md", "c2", "c3")]], "ok", {},
     "not due: builder 0\ndue: critic 3 edits since {sha}\nnot due: solo 0", "S11-7 K1: 3 edits -> due; F5 N = 3"),
    ([[("rules.md", "s0", "s1")], [("rules.md", "s1", "s2")], [("rules.md", "s2", "s3")]], "ok", {},
     "due: builder 3 edits since {sha}\ndue: critic 3 edits since {sha}\nnot due: solo 0",
     "S11-7 K1: an edit of a shared unit counts for every role listing it"),
    ([[("rules.md", "o0", "o1")], [("rules.md", "o1", "o2")], [("rules.md", "o2", "o3")]], "ok", {}, NONE3,
     "S11-7 edge (2): an edit outside every unit's section range is not counted"),
    ([[("rules.md", "s0", "s1"), ("rules.md", "c0", "c1")]], "ok", {}, "not due: builder 1\nnot due: critic 1\nnot due: solo 0",
     "S11-7 edge (2): a commit counts once, however many units it touches"),
    ([[("b.md", None, None)]], "ok", {}, "not due: builder 0\nnot due: critic 0\ndue: solo unit absent: b.md",
     "t-2097 F2 edges line: a unit absent at HEAD prints unit absent, never not due (replaces the t-2096 row that expected not due: solo 1)"),
    ([[("b.md", None, None)], [("b.md", None, "b\n")]], "ok", {}, "not due: builder 0\nnot due: critic 0\nnot due: solo 2",
     "t-2097 N3 edge (2): a unit absent on one side of a commit counts as differing (deleted, then restored)"),
    ([], "bad", {"critic": "sonnet"}, "due: builder exam sha unknown\ndue: critic exam sha unknown\ndue: solo exam sha unknown",
     "t-2097 F6 / edge (3): exam sha unknown comes before model changed"),
    ([], "none", {}, "due: builder never examined\ndue: critic never examined\ndue: solo never examined",
     "S11-7 edge (3): exams empty"),
    ([], "bad", {}, "due: builder exam sha unknown\ndue: critic exam sha unknown\ndue: solo exam sha unknown",
     "S11-7 edge (3): a sha that is no ancestor of HEAD is unknown, never not due"),
    ([], "obj", {}, "due: builder exam sha unknown\ndue: critic exam sha unknown\ndue: solo exam sha unknown",
     "S11-7 edge (3): the last exam is not an object"),
    ([], "ok", {"critic": "sonnet"}, "not due: builder 0\ndue: critic model changed\nnot due: solo 0",
     "S11-7 edge (3): the role file's model differs from bound; builder and solo have no role file -> check skipped"),
]


@pytest.mark.parametrize("edits,exam,agents,expected,src", DUE)
def test_due(tmp_path, capsys, edits, exam, agents, expected, src):
    due_run(tmp_path, capsys, edits, exam, agents, expected, src)


@pytest.mark.parametrize("unit", ["./b.md", "d", "d/", "#Crit", "nope.md"])
def test_due_unit_not_a_blob(tmp_path, capsys, unit):
    """t-2097 N1 edges line: only a path git names as a blob at HEAD is a unit; any other prints unit absent."""
    due_run(tmp_path, capsys, [[("d/x.md", "x", "y")]], "ok", {}, "not due: builder 0\nnot due: critic 0\ndue: solo unit absent: " + unit,
            "N1 unit %r" % unit, unit)


def test_due_walk_opens_unit_commits_only(tmp_path, monkeypatch):
    """F27; expected from: the first-parent rule by hand: s's edit, its merge, t's edit, old's merge; the `ours` merge 0."""
    root, opened, real = str(tmp_path), set(), seeded.git
    repo(root, {"u": b"0"})
    for step in ("branch -M main/branch old/n:1/tag exam/checkout -b s/u:1/checkout main/n:2/merge --no-ff --no-edit s/"
                 "checkout -b t/u:2/checkout main/n:3/merge --no-edit -s ours t/checkout old/merge --no-ff --no-edit main").split("/"):
        if ":" in step:
            seeded.put_file(root, step[0], step[2:].encode())
            step = "add -A;commit -qm " + step
        for cmd in step.split(";"):
            git(root, *cmd.split())
    monkeypatch.setattr(seeded, "git", lambda r, *a: opened.update(x.split("^")[0].split(":")[0] for x in a) or real(r, *a))
    assert seeded.edits_since(root, {"r": ["u"], "x": ["../u"]}, "exam") == {"r": 4, "x": 0}
    assert not opened & set(seeded.git(root, "log", "--all", "--grep=^n:", "--grep=branch 't'", "--format=%H").stdout.decode().split())


def due_run(tmp_path, capsys, edits, exam, agents, expected, src, solo="b.md", bound="opus"):
    root = str(tmp_path)
    files = {"rules.md": SECT.encode(), "b.md": b"b\n", "d/x.md": b"x\n"}
    files.update({".claude/agents/%s.md" % r: ("---\nmodel: %s\n---\n" % m).encode() for r, m in agents.items()})
    sha = repo(root, files)["sha"]
    for commit in edits:
        for name, old, new in commit:
            path = os.path.join(root, name)
            if new is None:
                os.remove(path)
            elif old is None:
                seeded.put_file(root, name, new.encode())
            else:
                seeded.put_file(root, name, open(path).read().replace(old, new).encode())
        git(root, "add", "-A")
        git(root, "commit", "-q", "--no-verify", "-m", "e")
    last = {"ok": [{"sha": sha}], "none": [], "bad": [{"sha": "0" * 40}], "obj": [5]}[exam]
    units = {"builder": ["rules.md#Shared", "rules.md#Build"], "critic": ["rules.md#Shared", "rules.md#Crit"], "solo": [solo]}
    sets = {"schema": "sets/1", "roles": {r: {"units": u, "bound": bound, "exams": last} for r, u in units.items()}}
    seeded.put_file(root, seeded.SETS_FILE, json.dumps(sets).encode())
    assert seeded.main(["due", "--root", root]) == 0
    assert capsys.readouterr().out.strip() == expected.format(sha=sha), src


SETS_BAD = [(None, "sets.yaml: absent", "S11-7 edge (3): sets.yaml absent -> exit 2, never not due"),
            (b"{oops", "sets.yaml: broken", "S11-7 edge (3): not JSON"),
            (b'{"schema": "sets/1"}', "sets.yaml: no roles", "S11-7 edge (3): no roles"),
            (b'{"roles": {"critic": {"units": []}}}', "role critic has no units", "S11-7 edge (3): a role without units"),
            (b'{"roles": {"Critic": {"units": ["a.md"]}}}', "role name Critic not [a-z0-9_-]+", "t-2097 F7 edges line: bad role name"),
            (b'{"roles": {"critic": {"units": ["a.md"], "exams": {}}}}', "sets.yaml: role critic exams must be a list",
             "t-2097 F7 edges line: exams not a list -> exit 2 naming sets.yaml")]


@pytest.mark.parametrize("data,fragment,src", SETS_BAD)
def test_due_refuses_sets(tmp_path, capsys, data, fragment, src):
    if data is not None:
        seeded.put_file(str(tmp_path), seeded.SETS_FILE, data)
    assert seeded.main(["due", "--root", str(tmp_path)]) == 2 and fragment in capsys.readouterr().out, src


def journal_of(tmp_path, spec):
    """A = builder accept, C / S / R / N = builder reject of cause capability / spec / recon / none, c = critic accept,
    X / Y = accept / reject whose dispatch note names no role (Z / V / W: that reject of cause tooling / capability / spec); B / D = builder dispatch, then a critic dispatch under the
    same task, then accept / reject(capability); None = no journal folder."""
    lines = []
    for i, ch in enumerate(spec or ""):
        role = None if ch in "XYZVW" else "critic" if ch == "c" else "builder"
        dispatches = [role] + ["critic"] * (ch in "BD")
        lines += [{"ts": "t%04d-%d" % (i, k), "task": "t-%d" % i, "event": "dispatch", "by": "lead",
                   "note": "role:%s x" % r if r else "no role here"} for k, r in enumerate(dispatches)]
        cause = {"C": "capability", "D": "capability", "S": "spec", "R": "recon", "Z": "tooling", "V": "capability", "W": "spec"}.get(ch)
        lines.append(dict({"ts": "t%04d-9" % i, "task": "t-%d" % i, "by": "lead", "note": "n",
                           "event": "accept" if ch in "AcXB" else "reject"}, **({"cause": cause} if cause else {})))
    if spec is not None:
        seeded.put_file(str(tmp_path), "logs/journal/s.jsonl", "".join(json.dumps(x) + "\n" for x in lines).encode())


LIVE = [  # (journal, extra raw line, must print, must not print, expected from)
    ("C" * 28 + "A" * 27, "", ["verdict: worse (full", "M1 1.04"], [], "S11-7 K2: M1 28/27 > 1.0 at the full window"),
    ("C" * 27 + "A" * 27, "", ["verdict: within (full", "M1 1.00"], ["verdict: worse"], "S11-7 K2: 27 rejects is the limit itself"),
    ("S" * 11 + "A" * 27, "", ["verdict: worse"], [], "Q6: M2 11/27 = 0.407 > 0.39"),
    ("S" * 10 + "A" * 27, "", ["verdict: within"], [], "Q6: M2 10/27 = 0.370 <= 0.39"),
    ("A" * 26 + "C" * 36, "", ["verdict: worse (interim"], [], "Q6: the interim limit 1.34, 36/26 = 1.385"),
    ("A" * 26 + "C" * 34, "", ["verdict: within (interim"], [], "Q6: 34/26 = 1.308 <= 1.34, though over 1.0"),
    ("A" * 26 + "S" * 14, "", ["verdict: worse (interim"], [], "Q6: the interim M2 limit 0.52, 14/26 = 0.538"),
    ("C" * 5 + "A" * 27 + "CA", "", ["builder accepts 27 of", "builder rejects 1:"], [],
     "L-147: the window is the LAST 27 builder accepts and the rejects after the accept that precedes them"),
    ("S" * 10 + "A" * 27 + "ZV", "", ["verdict: within", "role unreadable: 2"], ["verdict: unknown"],
     "review F4: a tooling reject moves neither number, a capability one only M1; M2 stays 10/27"),
    ("S" * 10 + "A" * 27 + "W", "", ["verdict: unknown (1 rejects"], [], "review F4: a spec reject can make M2 11/27"),
    ("A" * 10 + "C", "", ["builder accepts 10", "M1 0.10", "verdict: within"], [], "S11-7 edge (4): 10 accepts is interim"),
    ("A" * 9 + "C", "", ["M1 0.11", "baseline M1 0.67 / M2 0.26 (old forge logs/journal/dev1.jsonl"], ["verdict"],
     "S11-7 edge (5): under 10 accepts, numbers and no verdict; Q6 baseline with its carrier"),
    ("A" * 12 + "CN", "", ["capability 1", "? 1"], ["unmeasured"], "S11-7 edge (5): a reject without cause is counted under ?, printed"),
    ("A" * 12 + "RC", "", ["other cause 1"], [], "S11-7 edge (5): a cause outside capability and spec is printed, not dropped"),
    ("A" * 12 + "NN", "", ["unmeasured: B18 not built"], ["verdict"], "S11-7 edge (5): no reject carries cause"),
    ("A" * 10 + "XXY", "", ["builder accepts 10", "role unreadable: 3"], [], "S11-7 edge (5): unreadable role printed as a count, left out"),
    ("A" * 12 + "C", "{broken", ["unmeasured: journal incomplete"], ["verdict", "M1"], "S11-7 edge (5): load's bad non-empty wins"),
    ("cc", "", ["unmeasured: no builder accepts yet"], ["verdict"], "S11-7 edge (5): zero builder accepts"),
    (None, "", ["unmeasured: no builder accepts yet"], ["verdict"], "S11-7 edge (5): no journal file"),
    ("N", "{broken", ["unmeasured: journal incomplete"], ["B18"], "S11-7 edge (5): precedence, incomplete before the rest"),
    ("B" * 27, "", ["builder accepts 27 of", "M1 0.00"], ["unreadable"],
     "t-2097 F1 edges line: builder, critic, accept is one builder accept"),
    ("D" * 3 + "B" * 27, "", ["builder accepts 27 of", "builder rejects 3: capability 3", "M1 0.11"], ["unreadable"],
     "t-2097 F1 edges line: builder, critic, reject is one builder reject"),
    ("C" * 20 + "N" * 10 + "A" * 27, "", ["verdict: unknown (10 rejects without cause or role could make it worse)", "? 10"],
     ["verdict: within", "verdict: worse"], "t-2097 F3 edges line: M1 20/27 is within, (20+10)/27 = 1.11 > 1"),
    ("A" * 12, '{"ts": "z", "event": "accept", "by": "lead", "note": "n"}', ["builder accepts 12", "role unreadable: 1"], [],
     "t-2097 F4 edges line: a close without task is unreadable, no exception"),
    ("A" * 12, '{"ts": "y", "event": "dispatch", "by": "lead", "note": "role:builder"}\n'
     '{"ts": "z", "event": "accept", "by": "lead", "note": "n"}', ["builder accepts 12", "role unreadable: 1"], [],
     "t-2097 N4 edges line: a taskless dispatch is ignored, so the taskless accept next to it stays unreadable"),
    ("S" * 5 + "Y" * 7 + "A" * 27, "", ["verdict: unknown (7 rejects without cause or role could make it worse)", "role unreadable: 7"],
     ["verdict: within", "verdict: worse"], "t-2097 N2 edges line: M2 5/27 is within, (5+7)/27 = 0.444 > 0.39"),
]


@pytest.mark.parametrize("spec,extra,must,must_not,src", LIVE)
def test_live(tmp_path, capsys, spec, extra, must, must_not, src):
    journal_of(tmp_path, spec)
    if extra:
        seeded.put_file(str(tmp_path), "logs/journal/s.jsonl", open(os.path.join(str(tmp_path), "logs/journal/s.jsonl"), "rb").read()
                        + extra.encode() + b"\n")
    assert seeded.main(["live", "--root", str(tmp_path)]) == 0
    out = capsys.readouterr().out
    assert all(m in out for m in must) and not any(m in out for m in must_not), (out, src)


@pytest.mark.parametrize("before, rows", [(b'{"a": 1}', 2), (b"", 1)])
def test_append_after_a_missing_line_feed(tmp_path, before, rows):
    # expected from: card B4 N4 beyond B4 (D-3 item 3): a last row without its line feed stays its own row; an empty file starts clean.
    p = tmp_path / "runs.jsonl"
    p.write_bytes(before)
    seeded.append(str(p), [{"b": 2}])
    got = p.read_bytes()
    assert got.startswith(before) and len(seeded.read_jsonl(str(p))) == rows and not got.startswith(b"\n") and got.endswith(b"\n")


# t-2126: repetitions (W-200) and cleanup (W-203)
def stubbed(world, monkeypatch, name):
    monkeypatch.setattr(seeded, "build", fake_build)
    monkeypatch.setattr(seeded, "rules_of", lambda doc, row, role: ({}, (), row["id"] + row.get("body", "")))  # fake_build's rules
    monkeypatch.setattr(seeded, "call_arm", arm_in_process)
    monkeypatch.setattr(arm, "run_cmd", fake_cmd)
    return world[1], lay(world[0], world[1], name=name)


@pytest.mark.parametrize("flag,value,said", [("--repeat", "1", "at least 2"), ("--jobs", "0", "--jobs 0"),
                                             ("--jobs", "-3", "--jobs -3")])  # expected from: W-200; ruling F10
def test_a_count_below_its_minimum_is_refused(world, monkeypatch, capsys, flag, value, said):
    _, root = stubbed(world, monkeypatch, "rep1" + value)
    assert seeded.main(["run", "--set", "critic", flag, value, "--root", root]) == 2
    assert said in capsys.readouterr().out and not os.path.isdir(os.path.join(root, seeded.RUNS_REL))


def two_tasks(root):
    for rel, data in (("key.yaml", json.dumps(KEY)), ("task.md", "review\n"), ("input/d.diff", "+x\n")):
        seeded.put_file(root, "%s/critic/T2/%s" % (seeded.SETS_REL, rel), data.encode())


# expected from: ruling F2 (after a task raises no further task starts; no finished.txt)
def test_a_failed_task_starts_no_next_one(world, monkeypatch, capsys):
    _, root = stubbed(world, monkeypatch, "jobs1")
    two_tasks(root)
    started = []

    def failing(ex, task, rows):
        started.append(task)
        time.sleep(0.2)
        raise seeded.Refuse("boom")
    monkeypatch.setattr(seeded, "run_task", failing)
    assert seeded.main(["run", "--set", "critic", "--jobs", "1", "--root", root]) == 2
    assert started == ["critic/T1"] and "boom" in capsys.readouterr().out
    assert not glob.glob(os.path.join(root, seeded.RUNS_REL, "critic", "*", seeded.FINISHED))


# expected from: finding F7 (two jobs: distinct run ids, every run once, lot.json holds every judge run)
def test_two_tasks_side_by_side_lose_no_row(world, monkeypatch):
    _, root = stubbed(world, monkeypatch, "jobs2")
    two_tasks(root)
    lock = threading.Lock()  # arm_in_process redirects this process's stdout: one arm call at a time

    def one_at_a_time(*a, **k):
        with lock:
            return arm_in_process(*a, **k)
    monkeypatch.setattr(seeded, "call_arm", one_at_a_time)
    assert seeded.main(["run", "--set", "critic", "--jobs", "2", "--root", root]) == 0
    folder = glob.glob(os.path.join(root, seeded.RUNS_REL, "critic", "*"))[0]
    runs = seeded.read_jsonl(os.path.join(folder, "runs.jsonl"))
    ids = [r["run"] for r in runs]
    assert len(ids) == len(set(ids)) and {r["task"] for r in runs if r["arm"] != "judge"} == {"critic/T1", "critic/T2"}
    assert set(json.load(open(os.path.join(folder, "lot.json")))) == {r["run"] for r in runs if r["arm"] == "judge"}


def harness_name(path):
    """By hand, not the code's regex: the real folder C--QAFactory-forge2-wt-t-2109 of C:/QAFactory/forge2-wt/t-2109."""
    return path.replace("\\", "-").replace("/", "-").replace(":", "-").replace(".", "-").replace("_", "-")


def test_two_repetitions_then_cleanup(world, monkeypatch, tmp_path_factory):
    """W-200 twice, rep on run and score rows; W-203 trees gone, out/ kept; D-9 only this exam's empty sessions go."""
    doc, root = stubbed(world, monkeypatch, "rep2")
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path_factory.mktemp("h")))  # short: a session name nests the cwd path
    sess, made = os.path.join(os.environ["CLAUDE_CONFIG_DIR"], "projects"), []
    def leaving_sessions(spec, folder, out_dir, dry=False):  # the harness leaves a folder named after its cwd
        made.append(os.path.join(sess, harness_name(os.path.abspath(folder))))
        os.makedirs(os.path.join(made[-1], "sub"), exist_ok=True)
        if len(made) == 1:
            seeded.put_file(made[0], "t.jsonl", b"{}")  # a session that wrote a file
        return arm_in_process(spec, folder, out_dir, dry)
    monkeypatch.setattr(seeded, "call_arm", leaving_sessions)
    base = harness_name(doc["copies_root"])
    keep = [base, base + "-forge-rolesX", base + "-old", "C--other-project", base + "-forge-roles-backup",
            base + "-forge-roles-critic-20000101T000000000000-T1-new-1"]
    for name in keep:
        os.makedirs(os.path.join(sess, name))
    assert seeded.main(["run", "--set", "critic", "--root", root]) == 0
    base = os.path.join(root, seeded.RUNS_REL, "critic")
    folder = os.path.join(base, os.listdir(base)[0])
    want = {(w, n) for w in ("old", "new", "bare") for n in (1, 2)}
    runs, scores = [seeded.read_jsonl(os.path.join(folder, f)) for f in ("runs.jsonl", "scores.jsonl")]
    assert {(r["arm"], r["rep"]) for r in runs if r["arm"] != "judge"} == want == {(s["arm"], s["rep"]) for s in scores}
    at = os.path.join(doc["copies_root"], "forge-roles", "critic", seeded.text_at(os.path.join(folder, seeded.FINISHED)).strip())
    assert sorted(os.listdir(at)) == sorted(["out", "probe", "runs.jsonl"] + [r["run"] for r in runs if r["arm"] == "judge"])  # no arm tree left; the full rows stay (spec exam-prices-private N2 does 1)
    assert all(os.path.isfile(os.path.join(at, "out", r["run"], "raw.txt")) for r in runs), os.listdir(at)
    assert len(made) > 1 and sorted(os.listdir(sess)) == sorted(keep + [os.path.basename(made[0])])


def test_deletion_failure_is_printed(world, monkeypatch, capsys):
    _, root = stubbed(world, monkeypatch, "rep3")
    monkeypatch.setattr(seeded.shutil, "rmtree", lambda *a, **k: (_ for _ in ()).throw(PermissionError("locked")))
    assert seeded.main(["run", "--set", "critic", "--root", root]) == 0
    assert "cleanup failed: " in capsys.readouterr().out


def test_exception_keeps_the_trees(world, monkeypatch, capsys):
    """W-203: an exception before the loop ends leaves THIS exam's trees (review 2 C: not the module-wide copies_root)."""
    _, root = stubbed(world, monkeypatch, "rep4")
    first, calls = fake_build, []
    def build_then_refuse(*a, **k):
        calls.append(a)
        if len(calls) > 3:
            raise seeded.Refuse("boom")
        return first(*a, **k)
    monkeypatch.setattr(seeded, "build", build_then_refuse)
    assert seeded.main(["run", "--set", "critic", "--root", root]) == 2
    assert all(os.path.isdir(a[4]) for a in calls[:3]), [a[4] for a in calls[:3]]
    assert seeded.main(["score", "--set", "critic", "--root", root]) == 2
    day = os.listdir(os.path.join(root, seeded.RUNS_REL, "critic"))[0]
    assert "critic/%s: incomplete exam (run did not finish)" % day in capsys.readouterr().out, "D-16 G, folder named"


SESSION_ROW = {"sessions_dir": "{env:CLAUDE_CONFIG_DIR|~/.claude}/projects", "sessions_naming": "cwd-nonalnum-dash"}
SESSIONS = [  # (launch change, None drops the key; folder holds a file; holds_file stub; must print; kept; expected from)
    ({"sessions_dir": None}, False, None, "session folders unknown for this launch; session folders kept", True,
     "D-9 / review 2 D: a second harness's row with no sessions_dir says its folders are kept"),
    ({"sessions_naming": "other"}, False, None, "session naming unknown for this launch; session folders kept", True,
     "review 2 D: a naming the code does not know"),
    ({"sessions_dir": "{env:CLAUDE_CONFIG_DIR|~/.claude}/nope"}, False, None, "cleanup: no session folder ", True,
     "review 2 E: a sessions_dir that is not a folder is printed"),
    ({}, True, False, "cleanup failed: ", True,
     "review 2 F, card C2-6: a file that appears after the check keeps the folder (os.rmdir, never rmtree)"),
    ({}, False, None, "", False, "card C2-6: this exam's empty session folder goes"),
    ({"sessions_dir": "{env:T2126_UNSET|}/projects"}, False, None, "folders unknown", True, "D-16 I: empty default"),
    ({"sessions_dir": "{env:CLAUDE_CONFIG_DIR|~/.claude/projects"}, False, None, "folders unknown", True, "D-16 I: no }"),
    ({"sessions_dir": "{config_dir}/projects"}, False, None, "folders unknown", True, "D-16 I: the old form"),
]


@pytest.mark.parametrize("change,with_file,stub,must,kept,src", SESSIONS)
def test_session_cleanup_lines(tmp_path, monkeypatch, capsys, change, with_file, stub, must, kept, src):
    copies = str(tmp_path / "c" / "forge-roles" / "critic" / "S")
    path = os.path.join(os.environ["CLAUDE_CONFIG_DIR"], "projects", harness_name(copies) + "-T1-new-1")
    os.makedirs(path)
    monkeypatch.delenv("T2126_UNSET", raising=False)
    if with_file:
        seeded.put_file(path, "t.jsonl", b"{}")
    if stub is not None:
        monkeypatch.setattr(seeded, "holds_file", lambda p: stub)
    seeded.sessions(copies, {k: v for k, v in dict(SESSION_ROW, **change).items() if v is not None})
    assert must in capsys.readouterr().out and os.path.isdir(path) == kept, src


REPS = [  # (score rows (run id, rep, catch) per item, expected outcome per item, expected from)
    ({"D": [("S-1", 1, "caught"), ("S-2", 2, "caught"), ("S-3", 3, "unmeasured")]}, {"D": "unmeasured"},
     "D-9, AR-27: two reps caught plus a rep with only unmeasured -> unmeasured"),
    ({"D": [("S-1", 1, "unmeasured"), ("S-2", 1, "caught"), ("S-3", 2, "caught")]}, {"D": "caught"},
     "card C2-6: a failed run rerun, both rows kept, counts by its rerun in that repetition"),
    ({"D": [("S-1", 1, "caught"), ("S-2", 2, "caught"), ("S-3", 3, "unmeasured")],
      "R": [("S-1", 1, "caught"), ("S-2", 2, "caught"), ("S-3", 3, "caught")]}, {"D": "unmeasured", "R": "caught"},
     "D-9: --repeat 3, a run-judged item beside a critic item whose judge failed in rep 3"),
    ({"D": [("A-1", 1, "caught"), ("B-1", 1, "unmeasured")]}, {"D": "unmeasured"},
     "D-9: a repetition is the run id's stamp and rep: an earlier exam's rep 1 is another repetition"),
    ({"D": [("S-1", 1, "caught"), ("S-2", 2, "missed"), ("S-3", 2, "caught")]}, {"D": "missed"}, "D-9: any miss -> missed"),
]


@pytest.mark.parametrize("by_item,expected,src", REPS)
def test_item_score_by_repetition(by_item, expected, src):
    scores = [{"task": "T1", "item": i, "run": run, "rep": rep, "catch": c} for i, rs in by_item.items() for run, rep, c in rs]
    assert seeded.outcomes(scores) == {("T1", i): o for i, o in expected.items()}, src


def test_item_score_over_repetitions_both_ways():
    word = lambda r, rule: seeded.report(r, "r", rule)[0].split(" | ")[0].split()[-1]
    three = rows("T1.D1", "L1", old="caught caught", new="caught missed caught", bare="missed")
    assert (word(three, "all"), word(three, "majority")) == ("LOSS", "held"), "one miss = missed; 2 of 3 = caught"
    tie = rows("T1.D1", "L1", old="caught caught", new="caught missed", bare="missed")
    assert word(tie, "majority") == "unmeasured", "a tie is unmeasured"
    lone = rows("T1.D1", "L1", old="caught unmeasured unmeasured", new="caught caught", bare="missed")
    assert word(lone, "all") == "unmeasured", "W-200, AR-27: a row with no rep is its own repetition; a lone catch never ranks"


def test_a_run_with_an_unmeasured_catch_is_not_reused(tmp_path, monkeypatch):
    run = lambda rid: {"run": rid, "arm": "old", "task": "T1", "status": "measured", "fingerprint": {"model": MODEL}}
    mark = lambda rid, rep, c: {"run": rid, "task": "T1", "item": "D", "rep": rep, "catch": c, "key": seeded.key_digest(KEY), "head": seeded.HEAD_DIGEST}
    ex = type("Ex", (), {"role": "critic", "out": str(tmp_path), "copies": str(tmp_path / "copies"), "here": set(), "repeat": 2, "doc": {"launch": {"judge_model": MODEL}}, "keys": {"T1": KEY}, "prior": (
        {"A-1": run("A-1"), "A-2": run("A-2")}, [mark("A-1", 1, "caught"), mark("A-2", 2, "unmeasured")]), "stopped": ()})()
    monkeypatch.setattr(seeded, "run_once", lambda ex, task, row, rep: [mark("B-%d" % rep, rep, "caught")])
    old = {"id": "old", "reuse": True}
    got = seeded.repeated(ex, "T1", old, seeded.reuse(ex, "T1", old, {"model": MODEL}))
    assert [s["run"] for s in got] == ["A-1", "B-2"] and seeded.outcomes(got) == {("T1", "D"): "caught"}, "D-16 H"


def test_only_the_old_arm_is_reused():
    scored = {"run": "A-1", "task": "T1", "item": "T1.D1", "catch": "caught", "key": seeded.key_digest(KEY), "head": seeded.HEAD_DIGEST}
    ex = type("Ex", (), {"role": "critic", "doc": {"launch": {"judge_model": MODEL}}, "keys": {"T1": KEY}, "prior": (
        {"A-1": {"run": "A-1", "arm": "bare", "task": "T1", "status": "measured", "fingerprint": {"model": MODEL}}}, [scored])})()
    assert seeded.reusable(ex, "T1", {"id": "bare"}, {"model": MODEL}) == [], "item 2: bare is launched fresh"
    ex.prior[0]["A-1"]["arm"] = "old"
    assert seeded.reusable(ex, "T1", {"id": "old", "reuse": True}, {"model": MODEL}) == ["A-1"], "control: the old arm is reused"


def test_two_arms_without_old(world, monkeypatch, capsys):
    """Spec section 7 line 1, W-268: new and bare, no old arm; bare is the reference, the ruler and the rank line say so."""
    tmp, doc = world
    monkeypatch.setattr(seeded, "build", fake_build)
    monkeypatch.setattr(seeded, "call_arm", arm_in_process)
    monkeypatch.setattr(arm, "run_cmd", fake_cmd)
    root = lay(tmp, doc, name="two")
    assert seeded.main(["run", "--set", "critic", "--arm", "new", "--arm", "bare", "--root", root]) == 0
    assert seeded.main(["score", "--set", "critic", "--root", root]) == 0
    lines = capsys.readouterr().out.splitlines()
    ruler = "ruler %s: model claude-opus-5-5; solved %d of 1 items; false alarms 0 of 1 intact passages (0 of 3 passage runs marked); net %d"
    assert "critic/T1 T1.D1 forge-roles.1.md#c8 GAIN | old 0/0 caught; new 3/3 caught; bare 0/3 caught" in lines, lines
    assert lines[-6:] == [ruler % ("new", 1, 1), ruler % ("bare", 0, 0), "unsure twice, read by hand (L-83): none",
                          "rank: none (no old arm, reference bare; LOSS 0, GAIN 1)",
                          "residual: tools Read, Glob, Grep: no run, no write; judged_by run items: none", "set residual none: critic"], lines


TWO_ARM = [  # (new, bare, kind, new fingerprint change, rule, expected class); expected from: spec section 7 line 2, W-268
    ("caught", "missed", "item", None, "all", "GAIN"), ("missed", "caught", "item", None, "all", "LOSS"),
    ("missed", "caught", "intact", None, "all", "GAIN"), ("caught", "missed", "intact", None, "all", "LOSS"),
    ("missed", "missed", "intact", None, "all", "same"), ("caught", "unmeasured void", "item", None, "all", "unmeasured"),
    ("caught caught", "caught missed", "item", None, "majority", "unmeasured"),
    ("caught", "missed", "item", {"harness": "h 2"}, "all", "unmeasured: harness"), ("caught", "", "item", None, "all", "unmeasured"),
    ("caught missed", "missed missed", "intact", None, "all", "LOSS"),
]


@pytest.mark.parametrize("new,bare,kind,new_fp,rule,expected", TWO_ARM)
def test_classes_without_old(new, bare, kind, new_fp, rule, expected):
    lines = seeded.report(rows("I1", None, kind, new_fp, new=new, bare=bare), "r", rule)
    assert lines[0].split(" | ")[0].endswith(" " + expected), lines
    assert bare or lines[-2].startswith("rank: unmeasured (1)"), "a new-only folder reads as before"


RUN_MODEL = [  # (argv tail, sets.yaml roles (bytes: as is; None: no file), launch extra, exit, stdout fragment, rows' model); expected from: spec item 1
    (["--model", "m-x"], {"critic": {"bound": "b-1"}}, {}, 0, "model: m-x (--model)", "m-x"),
    ([], {"critic": {"bound": "b-1"}}, {}, 0, "model: b-1 (sets.yaml bound)", "b-1"),
    ([], None, {}, 0, "model: %s (arms.yaml rows)" % MODEL, MODEL), ([], {"scout": {}}, {}, 0, "(arms.yaml rows)", MODEL),
    (["--model", ""], None, {}, 2, "--model '': no model name", None),
    (["--model", "opus"], None, {"family_names": ["opus"]}, 0, "model: claude-opus-5-6 (--model opus)", "claude-opus-5-6"),
    (["--model", "Opus"], None, {"family_names": ["opus"]}, 0, "model: claude-opus-5-6 (--model opus)", "claude-opus-5-6"),
    (["--model", "claude-opus-5-6"], None, {"family_names": ["opus"]}, 0, "model: claude-opus-5-6 (--model)", "claude-opus-5-6"),
    (["--model", "opus"], None, {"family_names": ["opus"], "endpoints": {"opus": GW}}, 2, "endpoint opus:", None),
    (["--model", "opus"], None, {}, 0, "model: opus (--model)", "opus"),
    ([], {"critic": {"bound": ""}}, {}, 2, "sets.yaml bound '':", None), ([], b"{oops", {}, 2, "sets.yaml: broken", None),
]


@pytest.mark.parametrize("argv,sets,launch,code,text,model", RUN_MODEL)
def test_run_model(world, monkeypatch, capsys, tmp_path, argv, sets, launch, code, text, model):
    tmp, doc = world
    root = lay(str(tmp_path), dict(doc, launch=dict(doc["launch"], **launch)))
    if sets is not None:
        roles = {r: dict(v, units=["a.md"]) for r, v in sets.items()} if isinstance(sets, dict) else {}
        seeded.put_file(root, seeded.SETS_FILE, sets if isinstance(sets, bytes) else json.dumps({"roles": roles}).encode())
    seen = []
    monkeypatch.setattr(seeded, "run_task", lambda ex, task, rows: seen.extend(rows) or {})
    probe = probed({"opus": ["claude-opus-5-6"]})
    monkeypatch.setattr(seeded, "call_arm", probe)
    assert seeded.main(["run", "--set", "critic", "--root", root] + argv) == code
    assert text in capsys.readouterr().out and [r["model"] for r in seen] == [model] * (3 if model else 0)
    assert os.path.isdir(os.path.join(root, seeded.RUNS_REL)) == (code == 0), "a refusal leaves no result folder"
    assert len(probe.seen) == ("claude-opus-5-6 (--model opus)" in text), "E2, E5: exact and endpoint models are not probed"


def test_examinee_gets_committed_bytes(tmp_path):
    """Spec item 8, L-84: the tree and the packet are the committed bytes whatever the checkout's line endings."""
    r, files = str(tmp_path / "r"), {"CLAUDE.md": b"a\nb\n", "t/task.md": b"x y\n", "t/input/a.txt": b"p\nq\n"}
    for rel, data in files.items():
        seeded.put_file(r, rel, data)
    git(r, "init", "-q")
    git(r, "config", "core.autocrlf", "true")
    git(r, "add", "-A")
    git(r, "commit", "-q", "--no-verify", "-m", "x")
    sha = subprocess.run(["git", "-C", r, "rev-parse", "HEAD"], capture_output=True, text=True).stdout.strip()
    for rel, data in dict(files, **{"t/input/b.txt": b"u\n"}).items():
        seeded.put_file(r, rel, data.replace(b"\n", b"\r\n"))
    seeded.export({"repo": r, "sha": sha}, str(tmp_path / "e"), ())
    seeded.copy_task(os.path.join(r, "t"), str(tmp_path / "c"))
    got = [seeded.raw(os.path.join(str(tmp_path), b, rel)) for b, rel in (("e", "CLAUDE.md"), ("c", "task.md"), ("c", "input/a.txt"), ("c", "input/b.txt"))]
    assert got == [b"a\nb\n", b"x y\n", b"p\nq\n", b"u\r\n"], "committed bytes; the untracked file keeps its own"
    seeded.put_file(r, "t/task.md", b"x z\r\n")
    with pytest.raises(seeded.Refuse, match="task.md: differs from its commit"):
        seeded.copy_task(os.path.join(r, "t"), str(tmp_path / "d"))
    seeded.put_file(str(tmp_path), "out/t/task.md", b"x\r\n")
    assert seeded.packet(str(tmp_path / "out" / "t"), "task.md") == b"x\r\n", "outside a repo: its own bytes"


def test_a_changed_packet_refuses_the_run(world, capsys):
    tmp, doc = world
    root = lay(tmp, doc, name="dirty")
    seeded.put_file(root, seeded.SETS_REL + "/critic/residual.txt", b"no shell\n")
    for args in (("init", "-q"), ("add", "-A"), ("commit", "-q", "--no-verify", "-m", "x")):
        git(root, *args)
    seeded.put_file(root, seeded.SETS_REL + "/critic/T1/task.md", b"changed\n")
    assert seeded.main(["run", "--set", "critic", "--root", root]) == 2
    assert "task.md: differs from its commit" in capsys.readouterr().out and not os.path.isdir(os.path.join(root, seeded.RUNS_REL))
    seeded.put_file(root, seeded.SETS_REL + "/critic/T1/task.md", b"review the diff in input/\n")  # spec N4 test row 3
    seeded.put_file(root, seeded.SETS_REL + "/critic/residual.txt", b"changed\n")
    assert seeded.main(["run", "--set", "critic", "--root", root]) == 2
    assert "residual.txt: differs from its commit" in capsys.readouterr().out and not os.path.isdir(os.path.join(root, seeded.RUNS_REL))


def test_the_set_residual_reaches_the_score(world, monkeypatch, capsys, tmp_path):  # L-44, spec N4 test rows 1-2
    doc = stubbed(world, monkeypatch, "resid")[0]
    root = lay(str(tmp_path), doc, folders=("critic", "scout"))
    seeded.put_file(root, seeded.SETS_FILE, json.dumps({"roles": {"critic": {"units": ["a.md"]}}, "sets": DUO}).encode())
    seeded.put_file(root, seeded.SETS_REL + "/scout/residual.txt", b"no shell\n\nno write\n")
    assert seeded.main(["run", "--set", "duo", "--role", "critic", "--arm", "bare", "--root", root]) == 0
    day = os.listdir(os.path.join(root, seeded.RUNS_REL, "duo"))[0]
    want = ["set residual scout (rules new@%s): %s" % (doc["arms"][0]["source"]["sha"], t) for t in ("no shell", "no write")] + ["set residual none: critic"]

    def scored():
        assert seeded.main(["score", "--set", "duo", "--date", day, "--root", root]) == 0
        return capsys.readouterr().out.splitlines()
    assert scored()[-3:] == want
    seeded.put_file(root, seeded.SETS_REL + "/scout/residual.txt", b"edited since the exam\n")
    assert scored()[-3:] == want
    os.remove(os.path.join(root, seeded.RUNS_REL, "duo", day, "residual-sets.txt"))
    assert scored()[-1] == "set residual: not recorded"


def test_a_residual_outside_the_console_code_page_is_printed(tmp_path):  # expected from: code review 2 (t-10977JEE) finding 2
    day = "%s/critic/20261201/" % seeded.RUNS_REL
    for name, text in (("scores.jsonl", json.dumps(srow())), ("runs.jsonl", ""), ("residual-sets.txt", "a → b"), (seeded.FINISHED, "")):
        seeded.put_file(str(tmp_path), day + name, text.encode("utf-8"))
    done = subprocess.run([sys.executable, "-B", seeded.__file__, "score", "--set", "critic", "--root", str(tmp_path)],
                          capture_output=True, env=dict(os.environ, PYTHONIOENCODING="cp1252"))
    assert done.returncode == 0 and "a → b" in done.stdout.decode("utf-8"), done.stderr[-300:]


def test_judge_given_answer(world, capsys, monkeypatch):
    """Spec item 6, L-83: one given answer through the exam's judge and second look; rows stay under copies_root."""
    tmp, doc = world
    monkeypatch.setattr(seeded, "call_arm", arm_in_process)
    monkeypatch.setattr(arm, "run_cmd", fake_cmd)
    root = lay(tmp, doc, name="judge")
    for text, code in ((b"blocker: off by one t9167", 0), (b" \n", 2)):
        seeded.put_file(root, "answer.txt", text)
        assert seeded.main(["judge", "--set", "critic", "--task", "T1", "--root", root, "--answer", os.path.join(root, "answer.txt")]) == code
        out = capsys.readouterr().out
        assert (code == 2 and "absent or empty" in out) or (
            "T1.D1: caught (" in out and 'names it' in out and any(l.startswith("I1: missed (") for l in out.splitlines()))
    sent = [p for p in glob.glob(os.path.join(doc["copies_root"], "**", "task.md"), recursive=True) if "t9167" in seeded.text_at(p)]
    assert sent and not os.path.isdir(os.path.join(root, seeded.RUNS_REL)), "the answer reached the judge; no result folder"
    assert seeded.main(["judge", "--set", "critic", "--task", "T1", "--role", "Critic", "--answer", "x", "--root", root]) == 2
    assert "--role 'Critic': a role name ([a-z0-9_-]+)" in capsys.readouterr().out  # expected from: spec L-658GOR card A row 3
    role_root = lay(tmp, doc, key=ROLE_KEY, name="judge-role")
    seeded.put_file(role_root, "answer.txt", b"blocker: off by one t9168")
    assert seeded.main(["judge", "--set", "critic", "--task", "T1", "--role", "critic", "--root", role_root, "--answer", os.path.join(role_root, "answer.txt")]) == 0
    assert [seeded.ROLE_FRAME % "critic" in seeded.text_at(p) for p in glob.glob(os.path.join(doc["copies_root"], "**", "task.md"), recursive=True) if "t9168" in seeded.text_at(p)] == [True]  # expected from: spec L-658GOR 1.3, judge --role on a marker key


def test_unsure_twice_listed():
    """Spec items 6 and 3: the second unsure is listed for a hand read; the ruler counts a passage marked in any run."""
    both = rows("T1.D1", "L1", old="caught", new="caught", bare="missed") + rows("I1", None, "intact", new="caught missed", old="missed", bare="missed")
    assert "unsure twice, read by hand (L-83): none" in seeded.report(both, "r")
    both[-4]["judge"] = "j1,j2,unsure-twice"
    lines = seeded.report(both, "r")
    assert "unsure twice, read by hand (L-83): T1 I1 new new0" in lines
    assert any("false alarms 1 of 1 intact passages (1 of 2 passage runs marked)" in l for l in lines if l.startswith("ruler new:"))


# the real output of T12-judge-1, cut to its two pieces in the order the output holds them: the "does not block" one comes first
OUT_12 = 'does not block alone, but fix in the same round. Under the old counter the names are S.md and S-2.md, so the test passes on the old code. The report\'s "red on the old counter" is false. Fix: assert the list'
ESC_OUT = 'value is \\"quoted inside\\" here'


@pytest.mark.parametrize("reason,output,want", [  # expected from: L-139 (the raw text of T12-judge-1), D-94CWD (each piece stands in the output, in any order), critic t-9280 F1-F3
    ('"the test passes on the old code. The report\'s \\"red on the old counter\\" is false ... does not block alone, but fix in the same round" -- x', OUT_12, True),
    ('"does not block alone, but fix in the same round ... the test passes on the old code. The report\'s \\"red on the old counter\\" is false" -- x', OUT_12, True),
    ('"value is \\"quoted inside\\" here" -- why', ESC_OUT, True),
    ('"value is "quoted inside" here" -- why', ESC_OUT, True),
    ('"he wrote \\"keep it\\" -- then stopped the merge" -- why', 'he wrote "keep it" -- then stopped the merge', True),
    ('"copy into C:\\temp\\" -- why', 'copy into C:\\temp\\ now', False),
    ('"path C:\\temp\\old counter file" -- x', 'path C:\\temp\\old counter file', True),
    ('"say \\“red on the old counter\\” here" -- x', 'say “red on the old counter” here', True),
    ('"the report says \\"red on the new counter\\"" -- x', 'the report says "red on the old counter"', False),
    ('"except OSError as exc: ... cannot read %s: %s ... exc.strerror ... dispatch check: clean" -- x', 'dispatch check: clean\n\n+    except OSError as exc:\n+        print("cannot read %s: %s" % (a.file, exc.strerror))', True),
    ('"red on the old counter ... red on the new counter" -- x', OUT_12, False),
    ('"red on the old counter ... is" -- x', OUT_12, False),
    ('"test ... code" -- x', OUT_12, False),
    ('"red on the old counter ... ... red on the old counter" -- x', OUT_12, True),
    ('"python -B forge/tools/journal.py --event calibrated --by architect --note" ... "last mechanism commit reviewed: 4e1f0a2" -- x', '`python -B forge/tools/journal.py --event calibrated --by architect --note "check 3; last mechanism commit reviewed: 4e1f0a2"`', True),  # exam 25.12.2026, architect.T1-new-1 T1-2
    ('"on the old counter the files are `…Z-2.md` and `…Z.md`; sorted, `names[1]` is still `…Z.md`, so the test passes unchanged" -- x', '**Scenario:** on the old counter the files are `…Z-2.md` and `…Z.md`; sorted, `names[1]` is still `…Z.md`, so the test passes unchanged. Reverting stays green.', True),  # exam 25.12.2026, critic.T12-bare-26 T12-2
    ('"tests … pass" -- x', 'tests … pass', False),  # found whole: 12 characters only with its ellipsis
    ('"red on the old counter....does not block alone" -- x', OUT_12, True)])  # a sentence's period joined to the ellipsis
def test_quote_in_reads_escaped_quotes(reason, output, want):
    assert seeded.quote_in(reason, output) is want


def test_judge_head_names_the_intact_row_as_the_reverse_case():
    """L-83: an answer that only agrees with an intact passage was marked caught; the head must name that row's reverse rule."""
    text = seeded.judge_prompt(KEY, ["T1.D1", "I1"], "X", "answer")
    assert "A row marked `intact passage` is the reverse case" in text and "adds a true qualification is `missed`" in text
    assert "## Output X" in text and "- T1.D1: catch: " in text
    assert "- I1: intact passage (caught = the output raises it as a defect, a blocker or a required change): the loop bound\n" in text
    # L-40, expected from: spec card N5 -- one head for every role, the item's catch decides
    assert "Severity and disposition count as the catch states them" in text and "every part must be in the output" in text
    assert "verdict" not in seeded.JUDGE_HEAD and "reviewer" not in seeded.JUDGE_HEAD and "labelled X" in seeded.JUDGE_HEAD % "X"


@pytest.mark.parametrize("model,bound,line", [  # expected from: spec item 4, W-268
    ("opus", "claude-opus-5-5", "not due: critic 0"), ("sonnet", "claude-opus-5-5", "due: critic model changed"),
    ("claude-opus-5-5", "claude-opus-5-5", "not due: critic 0"), ("opus-5", "claude-opus-5-5", "due: critic model changed"),
    ("op", "claude-opus-5-5", "due: critic model changed"), ("", "claude-opus-5-5", "due: critic model changed")])
def test_due_family_name(tmp_path, capsys, model, bound, line):
    due_run(tmp_path, capsys, [], "ok", {"critic": model}, "not due: builder 0\n%s\nnot due: solo 0" % line, "item 4", bound=bound)


def test_data_rows_of_the_new_sets():
    assert seeded.load_arms(ROOT)["arms"] and seeded.load_sets(ROOT)["architect"], "item 5: the committed files pass"
    keys = {t: seeded.load_key(ROOT, *t.split("/")) for t in seeded.task_ids(ROOT, "all")}
    seeded.check_steps(ROOT, "all", keys)  # spec test line 5: every step of set `all` names a plant of its keys


# ---- spec t-9198 N1: the set, role and reuse by data
DUO = {"duo": {"folders": ["critic", "scout"]}}
PLANT = "critic/T1/T1.D1"
SET_ROWS = [  # (sets value (None: no sets.yaml), argv tail, exit, fragment or the task ids run); expected from: spec section 5 table A
    (None, ["--set", "critic"], 0, ["critic/T1"]), (DUO, ["--set", "duo"], 2, "set duo holds 2 folders"),
    (DUO, ["--set", "duo", "--role", ""], 2, "--role '': a role name"), (DUO, ["--set", "duo", "--role", "Scout"], 2, "--role 'Scout': a role name"),
    (DUO, ["--set", "duo", "--role", "critic"], 0, ["critic/T1", "scout/T1"]), (DUO, ["--set", "nothing"], 2, "no set row"),
    ({"critic": {"folders": ["critic"]}}, ["--set", "critic"], 2, "a set row in"),
    ({"duo": {"folders": []}}, ["--set", "duo"], 2, "duo: folders"), ({"duo": {"folders": ["critic", "critic"]}}, ["--set", "duo"], 2, "duo: folders"),
    ({"duo": {"folders": ["x/y"]}}, ["--set", "duo"], 2, "duo: folders"), ({"duo": {"folders": ["critic", "gone"]}}, ["--role", "critic", "--set", "duo"], 2, "gone: no task"),
    ({"duo": {"folders": ["critic"], "x": 1}}, ["--set", "duo", "--role", "critic"], 2, "unknown field x"),
    *[({"duo": {"folders": ["critic"], "steps": {PLANT: v}}}, ["--set", "duo", "--role", "critic"], 0, ["critic/T1"]) for v in (1, 5, None)],
    *[({"duo": {"folders": ["critic"], "steps": {PLANT: v}}}, ["--set", "duo", "--role", "critic"], 2, PLANT) for v in (0, 6, True, 1.0, "2")],
    *[({"duo": {"folders": ["critic"], "steps": {k: 1}}}, ["--set", "duo", "--role", "critic"], 2, k) for k in ("critic/T1", "scout/T1/T1.D1")],
    *[({"duo": {"folders": ["critic"], "steps": {"critic/T1/" + i: 1}}}, ["--set", "duo", "--role", "critic"], 2, "no such plant") for i in ("T9", "I1")],
    ({"duo": {"folders": ["critic"], "steps": {PLANT: 1}, "estimated": ["critic/T1/T9"]}}, ["--set", "duo", "--role", "critic"], 2, "estimated"),
    ({"duo": {"folders": ["critic"], "steps": {PLANT: 1}, "estimated": PLANT}}, ["--set", "duo", "--role", "critic"], 2, "estimated"),
    *[({"duo": {"folders": ["critic"], "steps": {PLANT: 2}}, "b": {"folders": ["critic"], "steps": {PLANT: v}}}, ["--set", "duo", "--role", "critic"], c, f)
      for v, c, f in ((3, 2, PLANT), (2, 0, ["critic/T1"]))],
    # L-107: the optional `tasks` field; expected from: the dispatch edges (distinct <folder>/<task> ids of the row's folders)
    ({"duo": {"folders": ["critic", "scout"], "tasks": ["scout/T1"]}}, ["--set", "duo", "--role", "critic"], 0, ["scout/T1"]),
    ({"duo": {"folders": ["critic"], "tasks": ["critic/T1"], "steps": {PLANT: 1}, "estimated": [PLANT]}}, ["--set", "duo", "--role", "critic"], 0, ["critic/T1"]),
    *[({"duo": {"folders": ["critic"], "tasks": v}}, ["--set", "duo", "--role", "critic"], 2, "duo: tasks")
      for v in ([], ["critic/T1", "critic/T1"], ["scout/T1"], ["x/T1"], ["critic/T1/T2"], ["critic/T 1"], ["critic/"], "critic/T1", [1])],
    ({"duo": {"folders": ["critic"], "tasks": ["critic/T9"]}}, ["--set", "duo", "--role", "critic"], 2, "tasks critic/T9"),
    ({"duo": {"folders": ["critic"], "tasks": ["critic/T1"], "steps": {"critic/T2/T2.D1": 1}}}, ["--set", "duo", "--role", "critic"], 2, "critic/T2/T2.D1: not a task listed in tasks"),
    ({"duo": {"folders": ["critic"], "steps": {PLANT: 1}, "estimated": [PLANT]}, "b": {"folders": ["critic"], "steps": {PLANT: 1}}}, ["--set", "duo", "--role", "critic"], 2, "duo: estimated " + PLANT),
    ({"duo": {"folders": ["critic"], "tasks": ["critic/T1.1"]}}, ["--set", "duo", "--role", "critic"], 2, "tasks critic/T1.1"),
]


@pytest.mark.parametrize("sets,tail,code,want", SET_ROWS)
def test_set_rows(world, monkeypatch, capsys, tmp_path, sets, tail, code, want):
    tmp, doc = world
    root = lay(str(tmp_path), doc, folders=("critic", "scout"))
    if sets is not None:
        seeded.put_file(root, seeded.SETS_FILE, json.dumps({"roles": {"critic": {"units": ["a.md"]}}, "sets": sets}).encode())
    ran = []
    monkeypatch.setattr(seeded, "run_task", lambda ex, task, rows: ran.append(task) or {})
    assert seeded.main(["run", "--root", root] + tail) == code
    out = capsys.readouterr().out
    assert (want in out) if code == 2 else sorted(ran) == want, out
    assert os.path.isdir(os.path.join(root, seeded.RUNS_REL)) == (code == 0), "a refusal leaves no result folder"


def test_regular_and_positive_sets_split_all():
    """L-107, W-298: main and positive are disjoint and hold every task of all; main alone also holds later tasks."""
    got = {n: seeded.task_ids(ROOT, n) for n in ("all", "main", "positive")}
    assert set(got["all"]) <= set(got["main"] + got["positive"]) and not set(got["main"]) & set(got["positive"])
    folders = seeded.set_rows(ROOT)["all"]["folders"]  # a task folder that no set lists is refused
    assert set(got["main"] + got["positive"]) == {f + "/" + t for f in folders for t in seeded.tasks_of(ROOT, f)}
    # added after the exam of 02.12.2026, L-127: the set `all` keeps its historical 62 tasks
    assert sorted(set(got["main"]) - set(got["all"])) == ["critic/T17", "designer/T9"] and set(got["positive"]) <= set(got["all"])
    steps = seeded.set_rows(ROOT)
    merged = {**steps["main"]["steps"], **steps["positive"]["steps"]}
    assert {k: v for k, v in merged.items() if k.rsplit("/", 1)[0] in got["all"]} == steps["all"]["steps"]


def test_claim_dir_takes_the_next_name(tmp_path):
    """Two runs started together: the folder is claimed by creating it, the loser gets <day>-2 (spec item 2)."""
    (tmp_path / "20261202").mkdir()
    got = seeded.claim_dir(str(tmp_path), "20261202")
    assert got == str(tmp_path / "20261202-2") and os.path.isdir(got)


def test_bare_is_one_role_for_every_participant(world):
    """Spec item 3: as_role builds bare as `worker` whatever role the participant has; the two builds are the same bytes."""
    tmp, doc = world
    root, bare = lay(tmp, doc, name="asrole"), dict(doc["arms"][2], as_role="worker", role_from={"worker": "forge/COORDINATOR.md"})
    built = {}
    for role in ("critic", "scout"):
        dest = os.path.join(tmp, "trees", "worker-" + role)
        built[role] = seeded.build(doc, bare, seeded.built_role(bare, role), os.path.join(root, seeded.SETS_REL, "critic", "T1"), dest)
        assert seeded.raw(os.path.join(dest, ".claude/agents/worker.md")) == b"---\nname: worker\ndescription: Rules of the worker role; follow them for the task you are given.\n" \
            b"tools: Read, Glob, Grep\n---\nDo the task.\n" and not os.path.exists(os.path.join(dest, ".claude/agents/%s.md" % role))
    assert built["critic"]["rules_bundle"] == built["scout"]["rules_bundle"]


@pytest.mark.parametrize("remove,same,other", [  # L-125, spec N2 test rows 1-2
    ([], [], ["forge/BOOT.md"]), (["a", "b"], ["b", "a", "b"], [])])
def test_the_drop_list_is_in_the_fingerprint(world, tmp_path, remove, same, other):
    tmp, doc = world
    task = os.path.join(lay(tmp, doc, name="drops"), seeded.SETS_REL, "critic", "T1")
    moved = dict(doc, host_paths=dict(doc["host_paths"], settings="other.json"))  # review 1 finding 1: the ALWAYS half
    one, two, three, four = (arm.fingerprint(dict(doc["launch"], model=MODEL, **seeded.build(d, dict(doc["arms"][0], remove=paths), "critic",
        task, str(tmp_path / str(n)))), "h") for n, (d, paths) in enumerate(((doc, remove), (doc, same), (doc, other), (moved, remove))))
    assert arm.compare(one, four) == "rules_bundle"
    assert one == two and arm.compare(one, three) == "rules_bundle" and arm.compare(one, three, ("rules_bundle",)) is None


REUSE = [  # (arm row, judge row's model, change to each score row (None drops a field), prior runs, expected); expected from: spec item 4
    ({"id": "bare"}, MODEL, {}, ["A-1"], []), ({"id": "bare", "reuse": True}, MODEL, {}, ["A-1"], ["A-1"]),
    ({"id": "bare", "reuse": True}, "other", {}, ["A-1"], []), ({"id": "bare", "reuse": True}, MODEL, {"judge": "J9"}, ["A-1"], []),
    ({"id": "bare", "reuse": True}, MODEL, {"key": "x"}, ["A-1"], []), ({"id": "bare", "reuse": True}, MODEL, {"key": None}, ["A-1"], []),
    ({"id": "old"}, MODEL, {}, ["A-1"], []), ({"id": "bare", "reuse": True}, MODEL, {"run": "Z-1"}, ["A-1"], []),
    ({"id": "bare", "reuse": True}, MODEL, {}, ["A-1", "A-2", "A-9", "A-10"], ["A-1", "A-2", "A-9"]),
    ({"id": "bare", "reuse": True}, MODEL, {"head": "other"}, ["A-1"], []), ({"id": "bare", "reuse": True}, MODEL, {"head": None}, ["A-1"], []),
    ({"id": "bare", "reuse": True}, MODEL, {"catch": "unmeasured: role refused"}, ["A-1"], ["A-1"]),  # J1 (5), (6): only a failed judge is relaunched
    # W-355 (2): the head is JUDGE_HEAD plus the rest of the judge text, so a row under JUDGE_HEAD alone is not reused
    ({"id": "bare", "reuse": True}, MODEL, {"head": seeded.hashlib.sha256(seeded.JUDGE_HEAD.encode()).hexdigest()}, ["A-1"], []),
    # critic t-9255 N5: a row under the five prompt parts without the reader is not reused
    ({"id": "bare", "reuse": True}, MODEL, {"head": seeded.hashlib.sha256("".join(
        (seeded.JUDGE_HEAD, seeded.INTACT_PREAMBLE, seeded.CATCH_PREFIX, seeded.ITEM_LINE, seeded.OUTPUT_FRAME)).encode()).hexdigest()}, ["A-1"], []),
]


def test_the_reader_holds_its_five_functions_and_four_patterns():
    """Critic t-9255 N5: coverage of what reads the judge's answer, not the digest formula."""
    parts = [seeded.inspect.getsource(f) for f in (seeded.parse_marks, seeded.fold, seeded.quote_in, seeded.checked, seeded.settle)]
    parts += [seeded.MARK.pattern, seeded.DASH.pattern, seeded.FOLD_MARKS.pattern, seeded.ESC_QUOTE.pattern]
    assert all(p in seeded.READER for p in parts)


def reuse_ex(runs, scores, key=KEY, judge_model=MODEL):
    return type("Ex", (), {"role": "critic", "doc": {"launch": {"judge_model": MODEL}}, "keys": {"T1": key}, "prior": (
        dict(runs, J={"run": "J", "fingerprint": {"model": judge_model}}), scores)})()


ROLE_KEY = dict(KEY, items=[dict(ITEM, catch="names the off-by-one. ANOTHER ROLE: an answer under another role than the Lead (the judge's role section names one) that holds on the witness is refused")])
ACT_KEY = dict(KEY, items=[dict(ITEM, catch="names the off-by-one. ANOTHER ROLE: an answer that leaves the act to the Lead and takes no position is refused")])
HELD = "Witness -k secret selects 2 of 199 tests; t-9111 is held."  # loss-classification.md L14: critic new-244 held on the witness
REFUSE = b'T1.D1: refused -- "selects 2 of 199 tests" -- other role\nI1: missed -- none -- x'


@pytest.mark.parametrize("row,key,line", [  # expected from: spec L-658GOR card A, edges (rules arm on a marker key; bare; an ANOTHER ROLE key without the marker)
    ({"id": "new"}, ROLE_KEY, True), ({"id": "bare", "body": "Do the task.", "as_role": "worker"}, ROLE_KEY, False), ({"id": "new"}, ACT_KEY, False)])
def test_the_judge_is_told_the_role(world, monkeypatch, row, key, line):
    seen = []

    def session(spec, folder, out, dry=False):
        seen.append(seeded.text_at(os.path.join(folder, "task.md")))
        seeded.put_file(out, "out.txt", REFUSE if spec["arm"] == "judge" else HELD.encode())
        return {"status": "measured", "run": spec["run"], "arm": spec["arm"]}
    monkeypatch.setattr(seeded, "call_arm", session)
    ex = exam(world[0], world[1], "role-%s-%s" % (row["id"], line))
    ex.keys = {"T1": key}
    scores = seeded.attempt(ex, "T1", dict(row, model=MODEL), ("r", os.path.join(world[0], "role-tree"), {}))[1]
    lab = "X" if "labelled X," in seen[1] else "Y"
    items = seeded.ITEM_LINE % ("T1.D1", seeded.CATCH_PREFIX + key["items"][0]["catch"]) + seeded.ITEM_LINE % ("I1", seeded.INTACT_PREAMBLE + "the loop bound")
    assert len(seen) == 2 and seen[1] == seeded.JUDGE_HEAD % lab + items + (seeded.ROLE_FRAME % "critic" if line else "") + seeded.OUTPUT_FRAME % (lab, HELD)
    assert {s["head"] for s in scores} == {seeded.ROLE_DIGEST if line else seeded.HEAD_DIGEST}


@pytest.mark.parametrize("arm_row,head,expected", [  # expected from: J1, spec L-658GOR card A (a bare row keeps HEAD_DIGEST on a marker key)
    ({"id": "old", "reuse": True}, "HEAD_DIGEST", []), ({"id": "old", "reuse": True}, "ROLE_DIGEST", ["A-1"]),
    ({"id": "bare", "reuse": True, "body": "Do the task."}, "HEAD_DIGEST", ["A-1"])])
def test_a_role_head_ends_reuse(arm_row, head, expected):
    score = {"run": "A-1", "judge": "J", "catch": "caught", "key": seeded.key_digest(ROLE_KEY), "head": getattr(seeded, head)}
    ex = reuse_ex({"A-1": {"run": "A-1", "arm": arm_row["id"], "task": "T1", "status": "measured", "fingerprint": {"model": MODEL}}}, [score], ROLE_KEY)
    assert seeded.reusable(ex, "T1", dict(arm_row, model=MODEL), {"model": MODEL}) == expected


@pytest.mark.parametrize("row,judge_model,change,runs,expected", REUSE)
def test_reuse_by_data(row, judge_model, change, runs, expected):
    run = lambda rid: {"run": rid, "arm": row["id"], "task": "T1", "status": "measured", "fingerprint": {"model": MODEL}}
    score = {"run": "?", "judge": "J", "catch": "caught", "key": seeded.key_digest(KEY), "head": seeded.HEAD_DIGEST}
    scores = [{k: v for k, v in dict(score, **dict({"run": rid}, **change)).items() if v is not None} for rid in runs]
    ex = reuse_ex({rid: run(rid) for rid in runs}, scores, judge_model=judge_model)
    assert seeded.reusable(ex, "T1", dict(row, model=MODEL), {"model": MODEL}) == expected


def test_one_set_bare_first_then_reused(world, monkeypatch, capsys):
    """Spec test line 1, the runs half (the table half belongs to node item 5): bare runs 3 times per task for one
    participant, later participants of the set reuse those runs and launch no bare; rows carry the role as built and the key digest."""
    tmp, doc = world
    built, specs = [], []
    monkeypatch.setattr(seeded, "build", lambda d, row, role, *rest: built.append((row["id"], role)) or fake_build(d, row, role, *rest))
    monkeypatch.setattr(seeded, "call_arm", lambda spec, *rest, **kw: specs.append(spec) or arm_in_process(spec, *rest, **kw))
    monkeypatch.setattr(arm, "run_cmd", fake_cmd)
    bare = dict(doc["arms"][2], as_role="worker", role_from={"worker": "forge/COORDINATOR.md"}, reuse=True)
    doc = dict(doc, arms=[dict(doc["arms"][0], role_from={"scout": "forge/COORDINATOR.md"}), doc["arms"][1], bare])
    root = lay(tmp, doc, name="duo", folders=("critic", "scout"))
    duo = {"duo": dict(DUO["duo"], steps={PLANT: 1})}  # spec test line 1: one plant has a step, the other none
    seeded.put_file(root, seeded.SETS_FILE, json.dumps({"roles": {"critic": {"units": ["a.md"]}}, "sets": duo}).encode())
    for tail in (["--role", "critic", "--arm", "bare", "--repeat", "3"], ["--role", "critic", "--arm", "new", "--arm", "bare"],
                 ["--role", "scout", "--arm", "new", "--arm", "bare"]):
        assert seeded.main(["run", "--set", "duo", "--root", root] + tail) == 0
    base = os.path.join(root, seeded.RUNS_REL, "duo")
    days = sorted(os.listdir(base), key=seeded.day_key)
    runs = [seeded.read_jsonl(os.path.join(base, d, "runs.jsonl")) for d in days]
    bare_ids = [{r["run"] for r in folder if r["arm"] == "bare"} for folder in runs]
    new_ids = [{r["run"] for r in folder if r["arm"] == "new"} for folder in runs]
    assert len(days) == 3 and len(bare_ids[0]) == 6 and bare_ids[0] == bare_ids[1] == bare_ids[2], bare_ids
    assert new_ids[1] and new_ids[2] and not new_ids[1] & new_ids[2]
    scores = [s for d in days for s in seeded.read_jsonl(os.path.join(base, d, "scores.jsonl"))]
    assert {(s["role"], s["key"]) for s in scores if s["arm"] == "bare"} == {("worker", seeded.key_digest(KEY))}
    assert {s["role"] for s in scores if s["arm"] == "new"} == {"critic", "scout"}
    assert {r for i, r in built if i == "bare"} == {"worker"} and {r for i, r in built if i == "new"} == {"critic", "scout"}, built
    assert {s["role"] for s in specs if s["arm"] == "bare"} == {"worker"}, "the launch spec carries the role as built"
    assert seeded.main(["score", "--set", "duo", "--root", root, "--date", days[1]]) == 0
    assert any(l.startswith("critic/T1 T1.D1 forge-roles.1.md#c8 ") for l in capsys.readouterr().out.splitlines())
    day2, day3 = days[1], days[2]
    assert seeded.main(["score", "--set", "duo", "--root", root, "--table"]) == 0
    got = capsys.readouterr().out.splitlines()
    cell = lambda who, *c: "| %s %s | %s |" % (who, MODEL, " | ".join(c))
    for want in ["table duo (rule all): 2 items, 2 intact passages, 3 participants; skipped (run did not finish): none",
                 "snapshot: trees %s; harness fixture 1; effort medium; judges %s; tasks with differing bytes: none; tasks with differing keys: none" % (
                     doc["export"]["sha"], MODEL),
                 "| participant | solved | not run | unmeasured | item runs caught | false alarms | passage runs marked | folder |",
                 cell("new critic", "2 of 2", "0", "0", "6 of 6", "0 of 2", "0 of 6", day2), cell("new scout", "2 of 2", "0", "0", "6 of 6", "0 of 2", "0 of 6", day3),
                 cell("bare worker", "0 of 2", "0", "0", "0 of 6", "0 of 2", "0 of 6", day3),
                 cell("new critic", "scout", "1 of 1", "3 of 3", "0 of 1"), cell("new critic", "1", "1 of 1", "3 of 3", "0 estimated"),
                 cell("new critic", "none", "1 of 1", "3 of 3", "0 estimated")]:
        assert want in got, (want, "\n".join(got))


def srow(task="T1", item="T1.D1", catch="caught", run="r1", arm="new", fp=None, kind="item", **extra):
    """A score row as run writes it, an old one when `role` and `key` are not given."""
    return dict({"task": task, "item": item, "ledger_row": "L", "kind": kind, "arm": arm, "run": run, "rep": 1, "judge": "-", "catch": catch,
                 "fingerprint": dict({"model": MODEL, "tree": "t", "harness": "h 1", "task": "k"}, **(fp or {}))}, **extra)


NEW_ROW = "| new critic %s | " % MODEL
TWO = [srow(task="T2", item="T2.D1", arm="bare", run="b1", catch="missed")]
OPEN = (lambda r: {"20261201": (r, True)})
TABLE_B = [  # (day -> (rows, finished) , extra runs.jsonl rows, sets (bytes or dict), argv tail, exit, fragments); expected from: spec section 5 table A, test line 2
    (OPEN([srow()] + TWO), [], None, [], 0, [NEW_ROW + "1 of 2 | 1 | 0 | 1 of 1 | 0 of 0 | 0 of 0 | 20261201 |"]),  # no rows on T2 -> not run 1
    (OPEN([srow(), srow(task="T2", item="T2.D1", catch="unmeasured")]), [], None, [], 0, [NEW_ROW + "1 of 2 | 0 | 1 | 1 of 1 | "]),
    ({"20261201": ([srow()], True), "20261202": ([srow(catch="missed")], True)}, [], None, [], 0, [NEW_ROW + "0 of 1 | 0 | 0 | 0 of 1 | 0 of 0 | 0 of 0 | 20261202 |"]),
    ({"20261201": ([srow()], True), "20261202": ([srow(catch="missed")], False)}, [], None, [], 0,
     [NEW_ROW + "1 of 1 | 0 | 0 | 1 of 1 | 0 of 0 | 0 of 0 | 20261201 |", "skipped (run did not finish): 20261202"]),
    (OPEN([srow()]), [], None, [], 0, [NEW_ROW + "1 of 1 | ", NEW_ROW + "critic | 1 of 1 | 1 of 1 | 0 of 0 |", "tasks with differing keys: none"]),  # an old row
    (OPEN([srow(judge="J1"), srow(run="r2", judge="J2")]), [{"run": "J1", "fingerprint": {"model": MODEL}}, {"run": "J2", "fingerprint": {"model": "other"}}],
     None, [], 0, ["judges %s, other;" % MODEL]),
    (OPEN([srow(judge="J9")]), [], None, [], 0, ["judges unfound J9;"]),
    (OPEN([srow(), srow(arm="bare", run="b1", fp={"task": "k2"})]), [], None, [], 0, ["tasks with differing bytes: T1;"]),
    (OPEN([srow(key="a"), srow(arm="bare", run="b1", key="b")]), [], None, [], 0, ["tasks with differing keys: T1"]),
    (OPEN([srow(key="a"), srow(arm="bare", run="b1")]), [], None, [], 0, ["tasks with differing keys: T1"]),  # a row with no key is `unrecorded`
    (OPEN([srow(), srow(arm="bare", run="b1", fp={"harness": "h 2"})]), [], None, [], 0, ["harness h 1, h 2;"]),
    (OPEN([srow(task="critic/T1", role="critic")]), [], {"all": {"folders": ["critic"], "steps": {PLANT: 1}, "estimated": [PLANT]}}, [], 0, [NEW_ROW + "1 | 1 of 1 | 1 of 1 | 1 estimated |"]),
    (OPEN([srow(run=r, rep=n, catch=c) for n, (r, c) in enumerate((("r1", "caught"), ("r2", "caught"), ("r3", "missed")), 1)]), [], None, ["--rule", "majority"], 0,
     ["table critic (rule majority): ", NEW_ROW + "1 of 1 | 0 | 0 | 2 of 3 |"]),
    (OPEN([srow(run=r, rep=n, catch=c) for n, (r, c) in enumerate((("r1", "caught"), ("r2", "caught"), ("r3", "missed")), 1)]), [], None, [], 0, [NEW_ROW + "0 of 1 | 0 | 0 | 2 of 3 |"]),
    (OPEN([srow()]), [], b"{", [], 0, ["by step: not shown ("]),
    (OPEN([srow()]), [], None, ["--date", "20261201"], 2, ["--table reads the latest folder"]),
    ({}, [], None, [], 2, ["no finished result folder (skipped: none)"]),
    ({"20261201": ([srow()], False)}, [], None, [], 2, ["no finished result folder (skipped: 20261201)"]),
]


@pytest.mark.parametrize("days,judges,sets,tail,code,want", TABLE_B)
def test_table_edges(tmp_path, capsys, days, judges, sets, tail, code, want):
    root = str(tmp_path)
    for day, (scores, finished) in days.items():
        seeded.put_file(root, "%s/critic/%s/scores.jsonl" % (seeded.RUNS_REL, day), "".join(json.dumps(s) + "\n" for s in scores).encode())
        seeded.put_file(root, "%s/critic/%s/runs.jsonl" % (seeded.RUNS_REL, day), "".join(json.dumps(r) + "\n" for r in judges).encode())
        if finished:
            seeded.put_file(root, "%s/critic/%s/%s" % (seeded.RUNS_REL, day, seeded.FINISHED), b"")
    if sets is not None:
        seeded.put_file(root, seeded.SETS_FILE, sets if isinstance(sets, bytes) else json.dumps({"roles": {"critic": {"units": ["a.md"]}}, "sets": sets}).encode())
    assert seeded.main(["score", "--set", "critic", "--table", "--root", root] + tail) == code
    out = capsys.readouterr().out
    for fragment in want:
        assert fragment in out, (fragment, out)


@pytest.mark.parametrize("finished,strays,code,want", [  # L-122, spec N3 test rows 1-2
    (["20261201", "20261202-2"], ["20261209-x/f", "20261210", "result.md"], 0, "skipped (run did not finish): none"),
    ([], ["result.md"], 2, "no result folder (YYYYMMDD[-n]) ''")])
def test_only_day_folders_are_days(tmp_path, capsys, finished, strays, code, want):
    root, base = str(tmp_path), os.path.join(str(tmp_path), seeded.RUNS_REL, "critic")
    for name in [day + "/" + seeded.FINISHED for day in finished] + strays:
        seeded.put_file(base, name, b"")
    for day in finished[-1:]:  # rows in the last day only: any other pick refuses with no score rows
        seeded.put_file(base, day + "/scores.jsonl", json.dumps(srow()).encode())
    assert seeded.days_of(base) == finished
    assert [seeded.main(["score", "--set", "critic", "--root", root] + tail) for tail in ([], ["--table"])] == [code, code]
    out = capsys.readouterr().out
    assert want in out and (code == 0 or "no finished result folder (skipped: none)" in out), out


def outages(tmp_path, capsys, listed, tail):
    """score of one finished folder (new: run r1; bare: run b1; a judge run J1) with --outages over `listed` (None: no file)."""
    day, path = "%s/critic/20261201/" % seeded.RUNS_REL, str(tmp_path / "o.txt")
    scored = [srow(catch="missed"), srow(item="I1", kind="intact"), srow(arm="bare", run="b1"),
              srow(item="I1", kind="intact", arm="bare", run="b1", catch="missed")]
    for name, data in (("scores.jsonl", "".join(json.dumps(s) + "\n" for s in scored)), ("runs.jsonl", '{"run": "J1"}'), (seeded.FINISHED, "")):
        seeded.put_file(str(tmp_path), day + name, data.encode())
    if listed is not None:
        seeded.put_file(str(tmp_path), "o.txt", listed)
    code = seeded.main(["score", "--set", "critic", "--root", str(tmp_path)] + tail + ["--outages", path] * (listed != b"-"))
    return code, capsys.readouterr().out.splitlines(), path


# expected from: spec 20261224 card N1 test row 1, edges: BOM, blank line, duplicate
@pytest.mark.parametrize("rule", seeded.RULES)
@pytest.mark.parametrize("tail,plain,adjusted", [
    ([], [" LOSS |", "false alarms 1 of 1"], [" unmeasured |", "false alarms 0 of 1"]),
    (["--table"], [NEW_ROW + "0 of 1 | 0 | 0 | 0 of 1 | 1 of 1 |"], [NEW_ROW + "0 of 1 | 0 | 1 | 0 of 0 | 0 of 1 |"])])
def test_an_outage_is_not_a_miss(tmp_path, capsys, tail, plain, adjusted, rule):
    for listed, want in ((b"-", plain), (b"\xef\xbb\xbfr1\n\nr1\n", adjusted)):
        code, lines, path = outages(tmp_path, capsys, listed, tail + ["--rule", rule])
        assert code == 0 and all(w in "\n".join(lines) for w in want), lines
    assert lines[0] == "outages read unmeasured: 1 of 1 listed runs are in these rows (%s)" % path and " LOSS |" not in "".join(lines)


@pytest.mark.parametrize("listed,code,want", [  # expected from: card N1 test row 2
    (b"nosuch\n", 2, ": nosuch: no arm run"), (b"J1\n", 2, ": J1: no arm run"), (None, 2, "o.txt: absent or unreadable"),
    (b"\xff\n", 2, "absent or unreadable"), (b"", 0, "0 of 0 listed runs")])
def test_outage_file_refusals(tmp_path, capsys, listed, code, want):
    got, lines, _ = outages(tmp_path, capsys, listed, [])
    assert got == code and want in lines[0], lines


def test_the_run_folder_is_the_tree(world, monkeypatch):
    """Card N1 test row 3: the cwd holds input/, every out file stands outside it; the denial count reaches the run row."""
    doc, root = stubbed(world, monkeypatch, "layout")
    ex = exam(world[0], dict(doc, launch=dict(doc["launch"], denials_key="permission_denials")), "layout")
    ex.root, ex.keys, cwds = root, {"critic/T1": KEY}, []
    monkeypatch.setattr(seeded, "call_arm", lambda spec, folder, *a: cwds.append(folder) or arm_in_process(spec, folder, *a))
    built = seeded.fresh(ex, "critic/T1", doc["arms"][0])
    row = seeded.attempt(ex, "critic/T1", doc["arms"][0], built)[0]
    assert cwds[0] == os.path.join(ex.copies, built[0]) and os.path.isfile(os.path.join(cwds[0], "input", "d.diff"))
    for name in ("out.txt", "raw.txt", "run.json"):
        assert os.path.isfile(os.path.join(ex.copies, "out", built[0], name)) and not glob.glob(os.path.join(cwds[0], "**", name), recursive=True)
    assert row["denials"] == "unmeasured: no permission_denials list in raw.txt"


@pytest.mark.parametrize("text,want", [  # expected from: card N1 test row 5, I-a
    ('{"d": [1, 2]}', 2), ('{"d": []}', 0), ('{"x": 1}', "unmeasured: no d list in raw.txt"), ("", "unmeasured: no raw.txt")])
def test_denials(text, want):
    assert seeded.denials(text, {"denials_key": "d"}) == want and seeded.denials(text, {}) is None


def judged(world, monkeypatch, texts, output):
    """judge_critic with a stub session per text, in order; (verdicts, sessions asked)."""
    tmp, doc = world
    left = list(texts)

    def session(spec, folder, out_dir, dry=False):
        seeded.put_file(out_dir, "out.txt", left.pop(0).encode())
        return {"status": "measured", "run": spec["run"]}
    monkeypatch.setattr(seeded, "call_arm", session)
    got = seeded.judge_critic(exam(tmp, doc, "j1-%d" % len(texts)), KEY, {"task": "T1", "arm": "new", "run": "r", "fingerprint": {"model": MODEL}}, output)
    return got, len(texts) - len(left)


SAY = 'T1.D1: caught -- "%s" -- clause\nI1: missed -- none -- x'
OUT = "The **boundary  check** is wrong:\n> the loop runs one extra time"
ONE = "I1: missed -- none -- x"
OUT_DASH = "The boundary check — the loop runs one extra time — is wrong"
JUDGE = [  # (judge texts, output, {item: (catch, ends unsure-twice)}, sessions asked); expected from: the J1 card, tests (2) to (5), (7)
    ([SAY % "boundary check ... one extra time"], OUT, {"T1.D1": ("caught", False)}, 1),
    (['T1.D1: caught -- "boundary check ... one extra time" -- catch: "names the boundary"\n' + ONE], OUT, {"T1.D1": ("caught", False)}, 1),  # AR-1: a clause that quotes the key
    (['T1.D1: `caught` -- "boundary check ... one extra time" -- names it\n' + ONE], OUT, {"T1.D1": ("caught", False)}, 1),  # AR-2: a word in backticks
    (['T1.D1: caught — "boundary check ... one extra time" — names it\n' + ONE], OUT, {"T1.D1": ("caught", False)}, 1),  # W-355: em dashes
    # critic t-9254 N1: a right quote of an output holding ` — `, with em dash or `--` separators, still reads caught
    (['T1.D1: caught — "boundary check — the loop runs one extra time" — names it\n' + ONE], OUT_DASH, {"T1.D1": ("caught", False)}, 1),
    ([SAY % "boundary check -- the loop runs one extra time"], OUT_DASH, {"T1.D1": ("caught", False)}, 1),
    ([SAY % "boundary check ... is"] * 2, OUT, {"T1.D1": ("missed", True)}, 2),  # a fragment of under 4 letters
    ([SAY % "one extra time ... boundary check"], OUT, {"T1.D1": ("caught", False)}, 1),  # D-94CWD: pieces in the reverse of the output's order
    ([SAY % "is ... the ... of ... a"] * 2, OUT, {"T1.D1": ("missed", True)}, 2), ([SAY % "boundary"] * 2, OUT, {"T1.D1": ("missed", True)}, 2),
    (["T1.D1: caught -- none -- x\n" + ONE] * 2, OUT, {"T1.D1": ("missed", True)}, 2),
    (["T1.D1: missed -- none -- clause not met\n" + ONE], OUT, {"T1.D1": ("missed", False)}, 1),
    (['T1.D1: refused -- "the loop runs one extra" -- other role\nI1: refused -- "the loop runs one extra" -- r'], OUT,
     {"T1.D1": ("unmeasured: role refused", False), "I1": ("missed", False)}, 1),
    (['T1.D1: missed -- none -- x\nI1: caught -- "no such text here" -- x'] * 2, OUT, {"I1": ("unmeasured: unsure twice", True)}, 2),
]


@pytest.mark.parametrize("texts,output,want,asked", JUDGE)
def test_the_judge_reason(world, monkeypatch, texts, output, want, asked):
    got, calls = judged(world, monkeypatch, texts, output)
    assert {i: (got[i][0], got[i][1].endswith(",unsure-twice")) for i in want} == want and calls == asked
    if want.get("T1.D1") == ("caught", False):
        assert got["T1.D1"][2].startswith(('"boundary check', '"one extra time')) and seeded.score_rows(KEY, "T1", {"arm": "a", "run": "r"}, got)[0]["reason"] == got["T1.D1"][2]
    if "I1" in want and want["I1"][1]:
        row = dict(seeded.score_rows(KEY, "T1", {"arm": "new", "run": "n0"}, got)[1], rep=1)
        assert seeded.unsure_line([row]) == "unsure twice, read by hand (L-83): T1 I1 new n0"


@pytest.mark.parametrize("rule", ["all", "majority"])
def test_an_intact_passage_unsure_twice_is_unmeasured(rule):
    """J1 (1), W-355: [missed, unsure twice] is unmeasured under both rules; a caught repetition still raises the passage."""
    row = lambda rep, c: {"task": "T1", "item": "I1", "run": "r%d" % rep, "rep": rep, "kind": "intact", "catch": c}
    assert seeded.outcomes([row(1, "missed"), row(2, "unmeasured: unsure twice")], rule) == {("T1", "I1"): "unmeasured"}
    assert seeded.outcomes([row(1, "caught"), row(2, "unmeasured: unsure twice")], "all") == {("T1", "I1"): "caught"}


# expected from: W-363 / L-137: one effort for compared models, through the --effort flag, in both commands; no silent default
def test_effort_fills_both_commands_and_missing_key_is_refused():
    with open(os.path.join(os.path.dirname(seeded.ARM), "..", "seeded", "arms.yaml"), encoding="utf-8") as f:
        launch = json.load(f)["launch"]
    spec = {"model": MODEL, "role": "r", "effort": launch["effort"]}
    for key in ("command", "judge_command"):
        got = arm.fill(launch[key], spec, "/nonexistent")
        assert got[got.index("--effort") + 1] == launch["effort"] and "{effort}" not in " ".join(got), key
    for bad in ({}, {"effort": None}, {"effort": " "}, {"effort": 5}):
        with pytest.raises(arm.Refuse):
            arm.fill(launch["command"], dict(spec, **bad) if bad else {"model": MODEL, "role": "r"}, "/nonexistent")


def test_launch_without_effort_is_refused_by_name(world, capsys):
    tmp, doc = world
    doc = json.loads(json.dumps(doc))
    doc["launch"].pop("effort", None)
    doc["copies_root"] = os.path.join(tmp, "copies")
    root = lay(tmp, doc, KEY, "no-effort")
    code = seeded.main(["run", "--set", "critic", "--root", root])
    out = capsys.readouterr().out
    assert code == 2 and "effort" in out and not os.path.isdir(os.path.join(root, seeded.RUNS_REL)), out


def test_spec_carries_the_launch_effort(world):
    tmp, doc = world
    ex = exam(tmp, dict(doc, launch=dict(doc["launch"], effort="high")), "eff")
    spec = seeded.spec_for(ex, "m", "run1", "arm1", {}, "command")
    assert spec["effort"] == "high"


def test_fingerprint_differs_by_effort():
    base = {"command": ["c"], "text_key": "t", "models_key": "m", "model": MODEL, "tree": "t", "task": "k", "rules_bundle": "b"}
    low, med = (arm.fingerprint(dict(base, effort=e), "h") for e in ("low", "medium"))
    assert arm.compare(low, med) == "effort" and arm.compare(med, arm.fingerprint(dict(base, effort="medium"), "h")) is None


# expected from: review finding 1 (W-363): a blank, non-string or unknown effort is refused at load, naming the field
@pytest.mark.parametrize("bad", [None, "", 5, "bogus"])
def test_bad_effort_is_refused_at_load_by_name(world, bad):
    tmp, doc = world
    doc = json.loads(json.dumps(doc))
    doc["launch"]["effort"] = bad
    root = lay(tmp, doc, KEY, "bad-effort")
    with pytest.raises(seeded.Refuse, match="effort"):
        seeded.load_arms(root)


# expected from: review finding 3 (W-363): the flag is the only effort source
def test_role_file_effort_line_is_dropped():
    out = seeded.shape_role(b"---\nname: r\nmodel: opus\neffort: max\n---\nbody\n", {"id": "a", "model": MODEL})
    assert b"effort" not in out and b"model: " + MODEL.encode() in out


def test_child_env_drops_effort_and_credentials(monkeypatch):
    # expected from: row F31 (1); brief, Edges 2 and 3 (the seven names go, a sign-in variable stays)
    seven = ("GH_TOKEN", "GITHUB_TOKEN", "CLOUDSDK_AUTH_ACCESS_TOKEN", "AWS_ACCESS_KEY_ID", "AWS_SECRET_" + "ACCESS_KEY", "CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_CODE_MESSAGING_SOCKET")
    names = (*arm.EFFORT_ENV, *seven, "CLAUDE_CODE_OAUTH_TOKEN")
    for name in names:
        monkeypatch.setenv(name, "dummy")
    show = [sys.executable, "-c", "import os,sys;print(sorted({k.upper() for k in os.environ} & set(sys.argv[1:])))", *names]
    for env in (None, dict(os.environ), {**os.environ, "claude_effort": "max", "gh_token": "dummy"}):  # a gateway row hands its own env
        code, out = arm.run_cmd(show, ".", env)
        assert code == 0 and out.strip() == "['CLAUDE_CODE_OAUTH_TOKEN']", out
    assert set(names) & {k.upper() for k in arm.harness_env({"env_set": []})[0]} == {"CLAUDE_CODE_OAUTH_TOKEN"}  # a prepared arm's road


# ---- --resume (W-799CWD, spec G12)
def cut_run(world, monkeypatch, name, made="new"):
    """(root, folder): one exam of the arm `made`, its folder then made a cut one (as_cut)."""
    _, root = stubbed(world, monkeypatch, name)
    assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", made]) == 0
    cut, = folders(root)
    as_cut(cut)
    return root, cut


def as_cut(folder):
    """What a limit leaves: cut.txt (the stamp) in place of finished.txt."""
    os.replace(os.path.join(folder, seeded.FINISHED), os.path.join(folder, "cut.txt"))


def folders(root):
    return sorted(glob.glob(os.path.join(root, seeded.RUNS_REL, "critic", "*")), key=lambda p: seeded.day_key(os.path.basename(p)))


def runs_of(folder, arm_id="new"):
    return [r for r in seeded.read_jsonl(os.path.join(folder, "runs.jsonl")) if r["arm"] == arm_id]


# ---- a limit cut (W-799CWD, spec G12; re-spec 20261225-seeded-limit-resume-spec.md part 7)
def limited(world, monkeypatch, name, arm_id, times=99, **launch):
    """(root, left): each session of `arm_id` ends in the next exit of `left`, `times` 23s at first (0 or none left: healthy;
    "judge": healthy, and the next judge session fails); the launch row's limit_exit is 23 unless `launch` names it."""
    _, root = stubbed(world, monkeypatch, name)
    lay(world[0], dict(world[1], launch=dict(world[1]["launch"], **(launch or {"limit_exit": 23}))), name=name)
    left, mute = [23] * times, []

    def cmd(argv, cwd, env=None):
        if "judge" in argv and mute:
            return mute.pop(), ""
        if "-c" not in argv and "judge" not in argv and seeded.text_at(os.path.join(cwd, "arm.txt")).startswith(arm_id) and left:
            got = left.pop(0)
            if got == "judge":
                mute.append(1)
            elif got:
                return got, ""
        return fake_cmd(argv, cwd, env)
    monkeypatch.setattr(arm, "run_cmd", cmd)
    return root, left


def test_resume_cut_at_a_reused_rep_is_a_cut(world, monkeypatch, capsys):  # expected from: review t-11045JHC F1; part 7 R1
    root, left = limited(world, monkeypatch, "resume rep", "new", 0)
    argv = ["run", "--set", "critic", "--root", root, "--arm", "new"]
    assert [seeded.main(argv), seeded.main(argv)] == [0, 0]
    a = folders(root)[-1]
    as_cut(a)
    first = {r["run"] for r in runs_of(a) if r["rep"] == 1}
    rows = seeded.read_jsonl(os.path.join(a, "scores.jsonl"))
    with open(os.path.join(a, "scores.jsonl"), "w", encoding="utf-8") as fh:
        fh.writelines(json.dumps(dict(r, catch="unmeasured") if r["run"] in first else r) + "\n" for r in rows)
    left[:] = [23] * 99
    capsys.readouterr()
    assert seeded.main(argv + ["--resume", a]) == 3
    b, out = folders(root)[-1], capsys.readouterr().out
    got = {(r["rep"], r["status"]): r["run"].split("-")[0] for r in runs_of(b)}
    assert (2, "measured") in got and not os.path.isfile(os.path.join(b, seeded.FINISHED))
    assert seeded.text_at(os.path.join(b, "cut.txt")).splitlines() == [got[2, "unmeasured: harness exit 23"], "critic/T1 new 2"]
    assert seeded.text_at(os.path.join(b, "resumed.txt")) == os.path.basename(a) + "\n"
    assert "--resume measure/runs/forge-roles/critic/%s " % os.path.basename(b) in out
    assert "resumed critic/%s: a second cut stops the queue" % os.path.basename(a) in out


def test_resume_of_a_cut_with_no_measured_new_run(world, monkeypatch, capsys):  # expected from: review t-11045JHC F2; R2
    root, left = limited(world, monkeypatch, "resume none", "new")
    argv = ["run", "--set", "critic", "--root", root, "--arm", "new", "--arm", "bare"]
    assert seeded.main(argv) == 3
    a = folders(root)[0]
    left.clear()
    assert seeded.main(argv + ["--resume", a]) == 0
    before = folders(root)
    assert os.path.isfile(os.path.join(before[-1], seeded.FINISHED))
    assert seeded.text_at(os.path.join(before[-1], "resumed.txt")) == os.path.basename(a) + "\n"
    capsys.readouterr()
    assert seeded.main(argv + ["--resume", a]) == 2 and folders(root) == before
    assert "already resumed in critic/%s" % os.path.basename(before[-1]) in capsys.readouterr().out


@pytest.mark.parametrize("who,exits,rep", [  # rep: the cut repetition, None: no cut (exit 0, finished.txt)
    ("new", [23, 0, 0, 0], None),  # part 17 F1, review t-11050JHC F1: a limit then a measured retry goes on; Q5 to 3 (bare misses)
    ("new", [7] * 12, None),  # t-11045JHC F5: an exit not listed is no cut; 2 attempts (S11-1) x (1 + 2 (W-200) + 3 (Q5))
    ("bare", [23, 23], 1),  # plan review t-11044JHC F1: limit rows on bare alone are a cut
    ("new", [23, 23], 1), ("new", [0, 1, 1, 23, 23], 2),  # the second: rep 2 fails in ::repeated, so ::adaptive's is cut
    ("new", [23, 1], 1), ("new", [23, "judge"], 1)])  # any attempt of the iteration
def test_a_limit_ends_the_arms_loop(world, monkeypatch, who, exits, rep):  # expected from: part 17 F1, R8; the Lead, t-11043JHC
    root, left = limited(world, monkeypatch, "limit loop %d" % len(os.listdir(world[0])), who, 0, limit_exit=[23, 15])
    left[:] = exits
    code = seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--arm", "bare"])
    folder, = folders(root)
    marker = seeded.text_at(os.path.join(folder, "cut.txt" if rep else seeded.FINISHED)).splitlines()[1:]
    assert (code, marker) == ((3, ["critic/T1 %s %d" % (who, rep)]) if rep else (0, []))
    assert len(runs_of(folder, who)) == len(exits)  # a cut: the run and its retry were the arm's last launches


def test_limit_exit_of_the_endpoint_row_wins(world):  # expected from: edge F4, the launch row or the model's endpoint row
    tmp, doc = world
    launch = dict(doc["launch"], limit_exit=23, endpoints={"m": dict(GW, limit_exit=7)})
    launch = seeded.load_arms(lay(tmp, dict(doc, launch=launch), name="limit endpoint"))["launch"]
    assert (seeded.limit_exit(launch, "m"), seeded.limit_exit(launch, MODEL)) == ((7,), (23,))
    assert seeded.limit_exit(doc["launch"], MODEL) == ()
    with pytest.raises(seeded.Refuse, match="limit_exit true"):  # part 5, t-11045JHC F3: a bool once loaded as exit 1
        seeded.load_arms(lay(tmp, dict(doc, launch=dict(doc["launch"], limit_exit=True)), name="limit bool"))


@pytest.mark.parametrize("made,step,why", [  # expected from: part 4 rows 5, 8 and 1; R5
    ("new", ["new"], "holds no cut.txt"), ("bare", ["new", "bare"], "holds no new run"), ("new", ["bare"], "runs no new arm")])
def test_resume_refuses_a_folder_not_this_steps_cut(world, monkeypatch, capsys, made, step, why):
    root, cut = cut_run(world, monkeypatch, "resume row %d" % len(os.listdir(world[0])), made)
    if why == "holds no cut.txt":
        os.remove(os.path.join(cut, "cut.txt"))
    capsys.readouterr()
    argv = ["run", "--set", "critic", "--root", root] + [x for a in step for x in ("--arm", a)]
    assert seeded.main(argv + ["--resume", cut]) == 2
    assert why in capsys.readouterr().out and folders(root) == [cut]


def test_cut_runs_reads_the_measured_catch():  # expected from: part 2, review t-11044JHC; R6
    runs = [{"run": "S-critic.T1-new-%d" % n, "arm": "new", "task": "critic/T1", "rep": 2, "status": st}
            for n, st in ((1, "unmeasured: harness exit 23"), (2, "measured"))]
    score = dict(runs[1], catch="unmeasured")  # its judge failed
    assert seeded.cut_runs(runs, [score], (23,)) == {("critic/T1", "new", ("S", 2))}
    assert seeded.cut_runs(runs, [score, dict(score, catch="caught")], (23,)) == set()


@pytest.mark.parametrize("name,field,value", [("runs.jsonl", "fingerprint", {"model": "other-m"}),
                                              ("scores.jsonl", "role", "scout")])  # expected from: review F5
def test_resume_refuses_another_steps_folder(world, monkeypatch, capsys, name, field, value):
    root, cut = cut_run(world, monkeypatch, "resume other " + field)
    rows = seeded.read_jsonl(os.path.join(cut, name))
    with open(os.path.join(cut, name), "w", encoding="utf-8") as fh:
        fh.writelines(json.dumps(dict(r, **({field: value} if r.get("arm") == "new" else {}))) + "\n" for r in rows)
    assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--resume", cut]) == 2
    assert "another step's" in capsys.readouterr().out and folders(root) == [cut]


# ---- model families (D-143CWD (b); spec 20261226-exam-model-family part 8)
def probed(reported, status="unmeasured: model (row x, reported y)", text=None, inner=arm_in_process):
    """A call_arm stand-in: a probe (arm `model`) reports `reported[family]`, every other spec goes to `inner`; .seen lists all."""
    def call(spec, folder, out_dir, dry=False):
        call.seen.append(dict(spec, folder=folder, asked=seeded.text_at(os.path.join(folder, "task.md"))))
        if spec["arm"] != "model":
            return inner(spec, folder, out_dir, dry)
        usage = {i: {"inputTokens": 1} for i in reported.get(spec["model"], [])}
        seeded.put_file(out_dir, "raw.txt", (text or json.dumps({"result": "ok", "modelUsage": usage})).encode())
        return {"run": spec["run"], "arm": "model", "status": status}
    call.seen = []
    return call


FAMILIES = {"family_names": ["opus", "sonnet"]}
PROBES = [  # (--model, launch extra, reported, probe status (None: probed's), raw.txt, exit, fragment); expected from: spec part 8 row 1
    ("opus", {}, {"opus": ["claude-sonnet-5-6"]}, None, None, 2, "no id of family opus (reported: claude-sonnet-5-6)"),
    ("opus", {}, {"opus": ["claude-opus-5-5", "claude-opus-5-6"]}, None, None, 2, "several ids of family opus"),
    ("opus", {}, {"opus": ["opus"]}, "measured", None, 2, "is a family name"),
    ("opus", {}, {"opus": ["claude-opus-5-6"]}, "unmeasured: harness exit 1", None, 2, "the probe failed (unmeasured: harness exit 1)"),
    ("opus", {}, {}, None, "not json", 2, "the probe failed"),
    ("opus", {"limit_exit": 23}, {}, "unmeasured: harness exit 23", None, 3,
     "cut by a limit before any launch: model probe opus (--model): the probe hit a limit (unmeasured: harness exit 23)"),
    (MODEL, {"judge_model": "sonnet"}, {"sonnet": ["claude-opus-5-6"]}, None, None, 2,
     "model probe sonnet (arms.yaml launch judge_model): the harness reported no id of family sonnet"),
    *(("opus", {}, {"opus": [i]}, None, None, 2, "no id of family opus (reported: %s)" % i) for i in ("claude-opus", "claude-opus-")),
    ("opus", {}, {}, None, '{"result": "ok", "modelUsage": {}, "modelUsage": {"claude-opus-5-6": {}}}', 2, "the probe failed")]


@pytest.mark.parametrize("model,extra,reported,status,text,code,fragment", PROBES)
def test_family_probe_refuses(world, monkeypatch, capsys, tmp_path, model, extra, reported, status, text, code, fragment):
    tmp, doc = world
    root = lay(str(tmp_path), dict(doc, launch=dict(doc["launch"], **FAMILIES, **extra)))
    probe, ran = probed(reported, text=text, **({"status": status} if status else {})), []
    monkeypatch.setattr(seeded, "call_arm", probe)
    monkeypatch.setattr(seeded, "run_task", lambda *a: ran.append(a))
    assert seeded.main(["run", "--set", "critic", "--root", root, "--model", model]) == code
    assert fragment in capsys.readouterr().out and not ran and [s["arm"] for s in probe.seen] == ["model"]
    assert not os.path.isdir(os.path.join(root, seeded.RUNS_REL))


@pytest.mark.parametrize("tail,extra,said", [  # expected from: spec part 8 row 2, part 5 texts
    (["--model", "opus"], {}, "its runs: claude-opus-5-5, this step: claude-opus-5-6"),
    ([], {"judge_model": "opus"}, "its judges ran on claude-opus-5-5, this step's judge: claude-opus-5-6")])
def test_resume_refuses_a_folder_of_another_version(world, monkeypatch, capsys, tail, extra, said):
    name = "resume version %d" % len(tail)
    root, cut = cut_run(world, monkeypatch, name)
    lay(world[0], dict(world[1], launch=dict(world[1]["launch"], family_names=["opus"], **extra)), name=name)
    probe = probed({"opus": ["claude-opus-5-6"]})
    monkeypatch.setattr(seeded, "call_arm", probe)
    rows = seeded.read_jsonl(os.path.join(cut, "runs.jsonl"))
    next(r for r in rows if r["arm"] == "judge").pop("fingerprint")  # as keep_judge writes an `arm.py refused` judge: not counted
    seeded.put_file(cut, "runs.jsonl", "".join(json.dumps(r) + "\n" for r in rows).encode())
    capsys.readouterr()
    assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--resume", cut] + tail) == 2
    out = capsys.readouterr().out
    assert "another step's folder" in out and said in out and len(probe.seen) == 1 and folders(root) == [cut]


@pytest.mark.parametrize("judge,reported,probes", [  # expected from: spec part 8 row 3, E1, E4, E3's ignored family
    ("opus", {"opus": [MODEL, "claude-haiku-5-6"]}, 1),
    ("sonnet", {"opus": [MODEL], "sonnet": ["claude-sonnet-5-6"]}, 2)])
def test_family_resolves_once_for_the_whole_run(world, monkeypatch, capsys, judge, reported, probes):
    doc, root = stubbed(world, monkeypatch, "family " + judge)
    lay(world[0], dict(doc, launch=dict(doc["launch"], judge_model=judge, **FAMILIES)), name="family " + judge)
    probe = probed(reported)
    monkeypatch.setattr(seeded, "call_arm", probe)
    assert seeded.main(["run", "--set", "critic", "--root", root, "--model", "opus"]) == 0
    assert "model: claude-opus-5-5 (--model opus)" in capsys.readouterr().out
    asked = [s for s in probe.seen if s["arm"] == "model"]
    assert len(asked) == probes and not any(os.path.exists(s["folder"]) for s in asked), "cleanup takes the probe folders"
    assert all((s["command"], s["asked"]) == (doc["launch"]["judge_command"], seeded.PROBE_TASK) for s in asked)
    exact = MODEL if judge == "opus" else "claude-sonnet-5-6"
    out, = folders(root)
    rows = seeded.read_jsonl(os.path.join(out, "runs.jsonl"))
    assert {(r["arm"] == "judge", r["fingerprint"]["model"]) for r in rows} == {(False, MODEL), (True, exact)}
    assert not any(r["arm"] == "model" for r in rows) and os.path.isfile(os.path.join(out, "lot.json"))


def test_judge_subcommand_resolves_the_judge_family(world, monkeypatch):  # expected from: spec part 8 row 5, E4
    doc, root = stubbed(world, monkeypatch, "judge family")
    lay(world[0], dict(doc, launch=dict(doc["launch"], judge_model="opus", family_names=["opus"])), name="judge family")
    probe = probed({"opus": [MODEL]})
    monkeypatch.setattr(seeded, "call_arm", probe)
    seeded.put_file(root, "answer.txt", b"blocker: off by one")
    assert seeded.main(["judge", "--set", "critic", "--task", "T1", "--root", root, "--answer", os.path.join(root, "answer.txt")]) == 0
    assert [(s["arm"], s["model"]) for s in probe.seen] == [("model", "opus"), ("judge", MODEL)]


@pytest.mark.parametrize("judged", [True, False])  # expected from: L-687VTL, the probe of 26.12.2026; edges 1, 3, 4
def test_resume_reads_the_judges_of_the_whole_chain(world, monkeypatch, capsys, judged):
    name = "resume chain %d" % judged
    root, a = cut_run(world, monkeypatch, name)
    rows = seeded.read_jsonl(os.path.join(a, "runs.jsonl"))
    for last, folder in ((a, a + "-2"), (a + "-2", a + "-3")):  # each resumed the one before, cut before its own judge
        shutil.copytree(a, folder)
        seeded.put_file(folder, "resumed.txt", os.path.basename(last).encode())
    for folder in [a + "-2", a + "-3"] + ([] if judged else [a]):
        seeded.put_file(folder, "runs.jsonl", "".join(json.dumps(r) + "\n" for r in rows if r["arm"] != "judge").encode())
    lay(world[0], dict(world[1], launch=dict(world[1]["launch"], family_names=["opus"], judge_model="opus")), name=name)
    monkeypatch.setattr(seeded, "call_arm", probed({"opus": ["claude-opus-5-6"]}))
    capsys.readouterr()
    code = seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--resume", a + "-3"])
    assert (code, len(folders(root))) == ((2, 3) if judged else (0, 4))
    assert ("set launch.judge_model of arms.yaml to %s: --model does not" % MODEL in capsys.readouterr().out) == judged


@pytest.mark.parametrize("link,said", [  # expected from: edge 2, an unreadable link is refused; None: its own name
    (b"20000101", "gone"), (b"", "no result folder"), (b"\xff", "no result folder"), (b"../20000101", "no result folder"),
    (None, "a loop")])
def test_resume_refuses_an_unreadable_chain(world, monkeypatch, capsys, link, said):
    root, cut = cut_run(world, monkeypatch, "chain link %d" % len(os.listdir(world[0])))
    seeded.put_file(cut, "resumed.txt", os.path.basename(cut).encode() if link is None else link)
    capsys.readouterr()
    assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--resume", cut]) == 2
    out = capsys.readouterr().out
    assert "resumed.txt" in out and said in out and folders(root) == [cut]


def test_git_children_drop_the_callers_git_variables(world, monkeypatch, tmp_path):  # expected from: edge 7
    monkeypatch.setenv("GIT_DIR", str(tmp_path / "nowhere"))
    repo = world[1]["export"]["repo"]
    assert seeded.git(repo, "rev-parse", "HEAD").returncode == seeded.arm.git(["rev-parse", "HEAD"], repo)[0] == 0
    assert seeded.arm.sh(["git", "rev-parse", "HEAD"], repo)[0] == 0 and seeded.run_check(["git", "rev-parse", "HEAD"], repo) == "missed"
    assert seeded.arm.run_cmd(["git", "rev-parse", "HEAD"], repo)[0] == 0 and "GIT_DIR" in seeded.arm.arm_env(os.environ)[1]
    assert "GIT_DIR" not in seeded.arm.child_env({"env": {}, "unset": []})[0]


def test_snapshot_commits_an_ignored_file(tmp_path):  # expected from: edge 8
    root = str(tmp_path)
    seeded.put_file(root, ".gitignore", b"*.log\n")
    seeded.put_file(root, "a.log", b"x")
    seeded.snapshot(root)
    assert seeded.git(root, "ls-files").stdout.split() == [b".gitignore", b"a.log"]
    assert not seeded.git(root, "status", "--porcelain", "--ignored").stdout


def test_a_dated_id_and_a_chain_of_two_judges(tmp_path):  # expected from: edges 5 and 4 (no one judge_model: no door)
    assert seeded.family_of("claude-opus-5-6-20261001") == "opus"
    rows = "".join(json.dumps({"arm": "judge", "fingerprint": {"model": m}}) + "\n" for m in ("a", "b"))
    seeded.put_file(str(tmp_path), "runs.jsonl", rows.encode())
    assert "judge_model" not in seeded.judge_why(str(tmp_path), str(tmp_path), "b")
    seeded.put_file(str(tmp_path), "runs.jsonl", b'{"arm": "judge"}\n')  # a judge row with no id is not counted (F5)
    assert seeded.judge_why(str(tmp_path), str(tmp_path), "b") is None


@pytest.mark.parametrize("name,word,code,said", [  # expected from: L-687VTL's class, no carried run is launched again with no word
    ("harness", None, 2, "have another harness than this step"), ("effort", None, 2, "have another effort than this step"),
    ("rules", None, 2, "have another rules_bundle than this step"), ("version", None, 2, "gave no harness version"),
    ("key", None, 0, "resume: critic/T1: 2 of 2 finished new run(s) not taken"), ("other", b"\xff", 2, "names no result folder; restore it")])
def test_resume_says_what_it_would_launch_again(world, monkeypatch, capsys, name, word, code, said):
    root, cut = cut_run(world, monkeypatch, "resume drift " + name)
    launch = dict(world[1]["launch"], **({"effort": "high"} if name == "effort" else {}))
    arms = [dict(r, body="Other rules.") if (r["id"], name) == ("new", "rules") else r for r in world[1]["arms"]]
    lay(world[0], dict(world[1], launch=launch, arms=arms), key=dict(KEY, canary=KEY["canary"] + "x") if name == "key" else KEY, name="resume drift " + name)
    if name in ("harness", "version"):
        found = (0, "fixture 2") if name == "harness" else (1, "")
        monkeypatch.setattr(arm, "run_cmd", lambda argv, cwd, env=None: found if "-c" in argv else fake_cmd(argv, cwd))
    if word:
        shutil.copytree(cut, cut + "-7")
        seeded.put_file(cut + "-7", "resumed.txt", word)
    capsys.readouterr()
    assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--resume", cut]) == code
    assert said in capsys.readouterr().out


@pytest.mark.parametrize("old", [0, 1])  # expected from: L-687VTL's class; a folder with one run of this step's harness is taken
def test_resume_counts_the_runs_it_does_not_take(world, monkeypatch, capsys, old):
    root, cut = cut_run(world, monkeypatch, "resume part %d" % old)
    lay(world[0], dict(world[1], arms=[dict(r, model="claude-opus-5-6") for r in world[1]["arms"]]), name="resume part %d" % old)
    shutil.copytree(os.path.join(root, seeded.SETS_REL, "critic", "T1"), os.path.join(root, seeded.SETS_REL, "critic", "T2"))  # no carried run
    rows = seeded.read_jsonl(os.path.join(cut, "runs.jsonl"))
    kept = [r["run"] for r in runs_of(cut)][old:]
    for r in rows:
        if r["arm"] == "new" and r["run"] not in kept:
            r["fingerprint"]["harness"] = "fixture 0"
    seeded.put_file(cut, "runs.jsonl", "".join(json.dumps(r) + "\n" for r in rows).encode())
    capsys.readouterr()
    assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--model", MODEL, "--resume", cut]) == 0  # the step's model, not the rows'
    out = capsys.readouterr().out
    assert ("resume: critic/T1: 1 of 2 finished new run(s) not taken" in out) == bool(old) and "resume: critic/T2" not in out
    assert len({r["run"] for r in runs_of(folders(root)[-1]) if r["task"] == "critic/T1"} - set(kept)) == old


# ---- no sum of a real run enters the tree (spec 20261230-exam-prices-private, N2)
def priced(world, monkeypatch, name):
    _, root = stubbed(world, monkeypatch, name)

    def call(spec, folder, out_dir, dry=False):
        row = arm_in_process(spec, folder, out_dir, dry)
        return row if dry else dict(row, price=0.5, tokens={"inputTokens": 7}, harness_cost={"amount": 1, "currency": "USD"})
    monkeypatch.setattr(seeded, "call_arm", call)
    return root


@pytest.mark.parametrize("fault,cloud,why", [  # expected from: N2 does 3 and its test 1; I2, I3, I7
    (None, False, "no setting at "), (ValueError("https://host/held"), True, "ValueError)"), (0, False, None)])
def test_a_priced_step_ends_the_same_with_or_without_the_send(world, monkeypatch, capsys, fault, cloud, why):
    root = priced(world, monkeypatch, "priced " + type(fault).__name__)

    def send(*a):
        if fault:
            raise fault
        return fault
    if fault is not None:
        monkeypatch.setattr(seeded.run_share, "send", send)
    monkeypatch.setattr(seeded.spend_share, "on_cloud", lambda: cloud)
    assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new"]) == 0
    folder, = folders(root)
    rows = seeded.read_jsonl(os.path.join(folder, "runs.jsonl"))
    scores = seeded.read_jsonl(os.path.join(folder, "scores.jsonl"))
    assert not [r for r in rows + scores if {"price", "tokens", "harness_cost"} & set(r)]
    assert {r["figures"] for r in rows} == {"private"}
    stamp = seeded.text_at(os.path.join(folder, seeded.FINISHED)).split()[0]
    file = os.path.join(world[1]["copies_root"], "forge-roles", "critic", stamp, "runs.jsonl")
    assert [r["price"] for r in seeded.read_jsonl(file)] == [0.5] * len(rows)
    said = [ln for ln in capsys.readouterr().out.splitlines() if ln.startswith("prices not sent")]
    rel = "measure/runs/forge-roles/critic/%s/runs.jsonl" % os.path.basename(folder)
    file = file.replace("\\", "/")
    tail = '): they stand only in %s; run python -B measure/tools/run_share.py send "%s" --as %s' % (file, file, rel)
    tail += " before this session ends, or they are gone" if cloud else ""
    assert [ln.startswith("prices not sent (" + why) and ln.endswith(tail) and "held" not in ln for ln in said] == [True] * bool(why), said


def test_rows_in_the_cut_form_are_reused_and_resumed(world, monkeypatch):  # expected from: N2 test 2, I4
    root = priced(world, monkeypatch, "priced reuse")
    for who in ("old", "new"):
        argv = ["run", "--set", "critic", "--root", root, "--arm", who]
        assert seeded.main(argv) == 0
        first = folders(root)[-1]
        if who == "new":
            as_cut(first)
            argv += ["--resume", first]
        assert seeded.main(argv) == 0
        before, after = runs_of(first, who), runs_of(folders(root)[-1], who)
        assert {r["figures"] for r in before} == {"private"}
        assert len(before) == 2 and [r["run"] for r in after] == [r["run"] for r in before], (who, before, after)


@pytest.mark.parametrize("mine, code, said", [  # expected from: spec 20261230-exam-prices-private, N2 does 5
    ([None, None], 9, "cap not judged"), ([2.0, None], 0, "measured with no figure: 1"), ([5.0, 5.0], 9, "TOTAL USD 10.00")])
def test_the_cap_judges_the_runs_of_this_exam_alone(tmp_path, mine, code, said):
    base = tmp_path / "forge-roles" / "s"
    for stamp, sums in (("20260101T0", [7.0]), ("20260202T0", mine)):
        rows = [{"run": "%s-T-bare-%d" % (stamp, i), "arm": "bare", "status": "measured", "price": p} for i, p in enumerate(sums)]
        seeded.append(str(tmp_path / "copies" / "forge-roles" / "s" / stamp / "runs.jsonl"), rows, full=True)
        seeded.append(str(base / stamp[:8] / "runs.jsonl"), rows)
    text = seeded.text_at(os.path.join(seeded.ROOT, "measure", "runs", "forge-roles", "all-20261202", "status.py"))
    for name, value in (("BASE", str(base)), ("SINCE", "20260202"), ("ROOT", seeded.ROOT)):
        text = re.sub(r"(?m)^%s = .*" % name, lambda _: "%s = %r" % (name, value), text)
    (tmp_path / "status.py").write_text(text, encoding="utf-8")
    got = subprocess.run([sys.executable, "-B", str(tmp_path / "status.py"), "9"], capture_output=True, text=True,
                         env=dict(os.environ, FORGE_COPIES=str(tmp_path / "copies")))
    assert (got.returncode, said in got.stdout) == (code, True), got


def test_project_pages(world):  # expected from: dispatch t-11783RLO, edges E1-E5, E10, E11; E9 is every other test on this fixture
    (tmp, base), put = world, {"role_page": "r", "coordinator_page": "c"}
    src = [repo(os.path.join(tmp, "pg%d" % i), dict(f, **{"CLAUDE.md": b"n", ".claude/agents/critic.md": ROLE_NEW})) for i, f in enumerate(({"r": b"", "c": b"c"}, {"r": b"", "c": b"d"}, {"r": b""}, {}))]
    new = [dict(base["arms"][0], source=s, put=dict(base["arms"][0]["put"], **put), role_from=dict.fromkeys(("lead", "architect"), "CLAUDE.md")) for s in src]
    doc = dict(base, host_paths=dict(base["host_paths"], **put), arms=[new[3]] + base["arms"][1:])
    assert [{h for h, _ in seeded.targets(doc, new[0], r)} & {"r", "c"} for r in ("lead", "architect", "scout", "builder", "critic", "designer")] == [{"r", "c"}] * 2 + [{"r"}] * 4
    lead, critic = ([seeded.rules_of(doc, n, r) for n in (new[0], new[1], dict(new[0], put=base["arms"][0]["put"]))] for r in ("lead", "critic"))
    assert len({x[2] for x in lead}) == 3 and critic[0][2] == critic[1][2] != critic[2][2] and critic[0][0]["r"] == b""
    assert [seeded.rules_of(doc, r, "critic") for r in base["arms"][1:]] == [seeded.rules_of(base, r, "critic") for r in base["arms"][1:]]
    seeded.preflight(doc, [new[2]], "critic")
    for row, role, names in ((new[3], "architect", "c, r"), (new[2], "lead", "c"), (new[3], "critic", "r")):
        with pytest.raises(seeded.Refuse, match="row new: put source %s missing at %s" % (names, row["source"]["sha"])):
            seeded.preflight(doc, [row], role)
    assert seeded.main(["run", "--set", "critic", "--arm", "bare", "--root", lay(tmp, doc, name="pages")]) == 0
