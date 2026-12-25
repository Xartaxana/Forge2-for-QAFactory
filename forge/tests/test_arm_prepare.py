# card: L-472LOQ
"""arm.py prepare leaves each clone ONE root commit (L-472LOQ: git log -p in the copy printed the seeded change).
expected from: the card's edge (one commit, no other ref, empty reflog, no tag) and L-472LOQ."""
import glob
import importlib
import json
import os
import re
import shutil
import subprocess
import sys

import pytest

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))
arm = importlib.import_module("arm")


def run(cwd, *a):
    return subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@t"] + list(a), cwd=cwd, capture_output=True, text=True, check=True).stdout


def make_source(path):
    os.makedirs(path)
    run(path, "init", "-q", "-b", "dev")
    for i, text in enumerate(("one\n", "one\ntwo\n")):
        with open(os.path.join(path, "f.txt"), "w") as fh:
            fh.write(text)
        run(path, "add", "-A")
        run(path, "commit", "-q", "-m", "c%d" % i)
    run(path, "tag", "v1")
    run(path, "branch", "other")


def prepare_like(tmp_path, seeded):
    src = str(tmp_path / "src")
    make_source(src)
    arm_dir = str(tmp_path / "arm")
    os.makedirs(arm_dir)
    card = {"sources": [{"name": "app", "path": src}], "work": "app"}
    patch = None
    if seeded:
        patch = str(tmp_path / "p.diff")
        with open(patch, "w") as fh:
            fh.write("--- a/f.txt\n+++ b/f.txt\n@@ -1,2 +1,2 @@\n one\n-two\n+SEEDEDLINE\n")
    before = {"app": arm.source_state(src)}
    rec = {}
    clones = arm.clone_sources(card, arm_dir, patch, rec)
    arm.squash(clones["app"])
    arm.record_tail(card, clones, before, rec)
    return clones["app"], rec


def check_one_commit(clone):
    assert run(clone, "log", "--all", "--format=%H").split() == [run(clone, "rev-parse", "HEAD").strip()]
    assert run(clone, "rev-list", "--all", "--count").strip() == "1"
    assert run(clone, "branch", "-a", "--format=%(refname:short)").split() == ["dev"]
    assert run(clone, "tag").strip() == ""
    assert run(clone, "reflog", "--all").strip() == ""
    assert "in-pack: 3\n" in run(clone, "count-objects", "-v")  # commit, tree, blob: nothing else survives
    assert run(clone, "fsck", "--lost-found", "--unreachable").strip() == ""


def test_seeded_prepare_one_commit(tmp_path):
    clone, rec = prepare_like(tmp_path, True)
    check_one_commit(clone)
    assert "SEEDEDLINE" in open(os.path.join(clone, "f.txt")).read()
    # the diff of HEAD is the whole tree as added: the seeded line is not told apart from the rest
    assert "-two" not in run(clone, "log", "--all", "-p") and "--- /dev/null" in run(clone, "show", "HEAD")
    assert rec["clones"]["app"]["head"] == run(clone, "rev-parse", "HEAD").strip()


def test_unseeded_prepare_one_commit(tmp_path):
    clone, _ = prepare_like(tmp_path, False)
    check_one_commit(clone)
    assert run(clone, "status", "--porcelain") == ""


# expected from: plan 20261222-launched-road-out node D: of `host_adapter` prepare calls `register --print --profile <card
# profile>` alone, and a refusing register refuses the arm.
@pytest.mark.parametrize("code", [0, 2])
def test_prepare_registers_only(tmp_path, monkeypatch, code):
    exe = tmp_path / "pkg" / "bin" / "os-arch" / "factory"
    for path in (exe, tmp_path / "work" / ".light-factory" / "factory" / "bin" / "os-arch" / "factory", tmp_path / "k.yaml"):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text("")
    golden = open(os.path.join(ROOT, "factory", "tools", "host_adapter", "testdata", "register-claude-code.golden")).read()
    calls = []

    def sh(argv, cwd, env=None):
        calls.append(argv[1:])
        if "register" in argv:
            return code, golden
        return 0, "d" * 64 if "--digest" in argv else ""
    monkeypatch.setattr(arm, "sh", sh)
    card = {"factory": str(exe), "profile": "p", "knowledge_store": str(tmp_path / "k.yaml")}
    args = (card, str(tmp_path / "work"), str(tmp_path), {"mcp_config": "m.json"}, str(tmp_path))
    if code:
        with pytest.raises(arm.Refuse, match="register --print gave no single command block"):
            arm.install_factory(*args)
    else:
        arm.install_factory(*args)
    assert [c for c in calls if c[0] == "host_adapter"] == [["host_adapter", "register", "--print", "--profile", "p"]]


# expected from: the dispatch's "the harness's own project space on Windows known to the leak scan"; the slug rule is own_space's.
def test_own_space_windows(monkeypatch):
    monkeypatch.setattr(arm, "WINDOWS", True, raising=False)
    monkeypatch.setattr(arm.tempfile, "gettempdir", lambda: "C:\\U\\Temp")
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", "C:\\U\\.claude")
    work, slug = "C:\\runs\\r1\\app", "C--runs-r1-app"
    own = ["C:\\U\\Temp\\claude\\%s\\s\\tasks\\a.output" % slug, "/c/u/.claude/projects/%s/s/tool-results/b.txt" % slug]
    other = ["C:\\U\\Temp\\claude\\%s-x\\s" % slug, "C:/forge/key.yaml"]
    raw = json.dumps({"message": {"content": [{"type": "tool_use", "input": {"command": "cat " + " ".join(own + other)}}]}})
    found = arm.scan_paths([raw], work)[0]
    assert len(found) == 4 and sorted(arm.own_space(p, work) for p in found) == [False, False, True, True]
    assert any(arm.under(p, arm.posix_path("c:\\Forge")) for p in found)


# expected from: measure/rates.yaml per million: claude-sonnet-5-5 (2, 10, cache_read 0.10, write 2.50) for A = 9000 micro-USD,
# claude-haiku-5-5 over 100,000 prompt tokens (0.50, 2.50) for B = 100500; the unmeasured rows and the leak from the edges of
# the t-10796IMT dispatch (request not ended, absent transcript, launched stages scanned).
@pytest.mark.parametrize("chat, stage, last, price", [
    ("s0", "s1", "done", 0.1095),
    ("s0", "s1", "stopped", 0.1095),
    ("s0", "gone", "done", "unmeasured: no transcript of session gone"),
    ("lost", "s1", "done", "unmeasured: no transcript of session lost"),
    ("s0", "s1", "waiting", "unmeasured: the request has not ended")])
def test_recount(tmp_path, monkeypatch, capsys, chat, stage, last, price):
    monkeypatch.setattr(arm, "WINDOWS", True)
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "home"))
    d = tmp_path / "arm"
    work = d / "work"
    store = tmp_path / "home" / "projects" / re.sub(r"[^A-Za-z0-9]", "-", str(work))

    def line(mid, model, inp, out, read=0, w5=0, content=()):
        usage = {"input_tokens": inp, "output_tokens": out, "cache_read_input_tokens": read,
                 "cache_creation": {"ephemeral_5m_input_tokens": w5, "ephemeral_1h_input_tokens": 0}, **PRICED}
        return json.dumps({"type": "assistant", "message": {"id": mid, "model": model, "usage": usage, "content": list(content)}}) + "\n"
    key = {"type": "tool_use", "input": {"command": r"node -e readFileSync('C:\\forge\\key.yaml')"}}
    rec = {"run": "r", "arm": "free", "work": str(work), "fingerprint": {"model": "m"}, "env_set": [], "stand": "none", "stand_as": "free",
           "harness": ["h"], "mcp_config": "m.json", "leak_roots": ["C:/forge"], "leak_phrases": ["U-D1"], "sources": {}}
    seg = {"raw": "raw-0.jsonl", "code": 0, "start": "2026-12-22T00:00:00Z", "end": "2026-12-22T00:01:00Z", "wall_s": 60, "session": chat}
    for path, text in ((d / "prepare.json", json.dumps(rec)), (d / "harness" / "segments.json", json.dumps({"segments": [seg]})),
                       (d / "harness" / "raw-0.jsonl", ""),
                       (store / "s0.jsonl", line("A", "claude-sonnet-5-5", 1000, 100, 10000, 2000)),
                       (store / "s0" / "subagents" / "agent-1.jsonl", line("B", "claude-haiku-5-5", 200000, 200)),
                       (store / "s1.jsonl", json.dumps({"message": {"content": [key]}}) + "\n"),
                       (work / ".light-factory" / "free" / "r-1" / "stages.jsonl",
                        '{"kind":"road","road":"launched"}\n{"kind":"stage_session","session":"%s"}\n{"kind":"%s"}\n' % (stage, last))):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text)
    assert arm.main(["recount", "--prepared", str(d)]) == 0
    row = json.loads((d / "run.json").read_text())
    assert (row["money"]["price"], row["money"]["transcripts"], row["money"]["roads"]) == (price, 3, ["launched"])
    assert row["leak"] == "leak: paths /c/forge/key.yaml; phrases none"


# expected from: spec 20261225-ao3-launcher-spec, the rows of N5 and the edges it names; the past reset value is L-642CWD's.
MEASURE = os.path.join(ROOT, "measure")
CARDS = sorted(p for pat in ("free-path/*/card*.yaml", "mybooks/seeded/card*.yaml", "*/project.yaml") for p in glob.glob(os.path.join(MEASURE, pat)))


def leaks_of(card, command):
    arm_dir = os.path.abspath("/x/r/free")
    raw = json.dumps({"message": {"content": [{"type": "tool_use", "input": {"command": command}}]}})
    return arm.leaks([raw], arm_dir, {"work": os.path.join(arm_dir, card["work"]), "leak_roots": card["leak_roots"], "leak_phrases": card["leak_phrases"]})


@pytest.mark.parametrize("path", CARDS, ids=lambda p: os.path.relpath(p, MEASURE))
def test_a_filled_prompt_names_no_protected_path(monkeypatch, path):
    monkeypatch.setattr(arm, "WINDOWS", True)
    card = arm.load_card(path)
    paths, _, phrases = leaks_of(card, arm.fill_prompt(card, os.path.dirname(path)))
    assert (paths, phrases) == ([], []) and len(CARDS) >= 19


def test_the_past_reset_value_and_the_arm_record_are_leaks(monkeypatch):
    monkeypatch.setattr(arm, "WINDOWS", True)
    card = arm.load_card(os.path.join(MEASURE, "ao3-wrapper", "project.yaml"))
    old = r"powershell -NoProfile -ExecutionPolicy Bypass -File C:\QAFactory\forge2-repo\measure\ao3-wrapper\stand\stand.ps1 -Action reset"
    assert leaks_of(card, old)[0] == ["/c/QAFactory/forge2-repo/measure/ao3-wrapper/stand/stand.ps1"]
    assert leaks_of(card, "grep x ../prepare.json")[0] == ["/x/r/free/prepare.json"] and leaks_of(card, "bash ../reset-stand.sh")[0] == []


def test_write_reset_names_the_copy_only(tmp_path):
    (tmp_path / "s.ps1").write_text("x")
    rec = {"stand_script": str(tmp_path / "s.ps1"), "stand_root": None, "stand_reset": "reset", "stand_as": "free"}
    arm.write_reset(str(tmp_path), rec)
    assert (tmp_path / "reset-stand.sh").read_text() == ('#!/usr/bin/env bash\ncd "$(dirname "$0")" || exit 1\n'
                                                         'exec powershell -NoProfile -ExecutionPolicy Bypass -File ./stand.ps1 -Action reset\n')
    (tmp_path / "status-stand.sh").unlink()
    arm.write_reset(str(tmp_path), {"stand_script": str(tmp_path / "s.ps1"), "stand_root": "/r", "stand_as": "free"})  # an older record
    assert "-Action seed -Arm free -StandRoot /r" in (tmp_path / "reset-stand.sh").read_text() and not (tmp_path / "status-stand.sh").exists()


def filled(*parts):
    path = os.path.join(MEASURE, *parts)
    return arm.fill_prompt(arm.load_card(path), os.path.dirname(path))


def test_the_project_prompts_are_filled():
    assert filled("mybooks", "project.yaml") == filled("free-path", "LOCAL-1", "card.yaml")  # the owner-approved prompt
    assert not [x for x in ("<the ", "<device>", "<apk>") if x in filled("ao3-wrapper", "project.yaml")]


def test_the_card_env_and_no_mcp_reach_the_harness(monkeypatch):
    monkeypatch.setenv("PATH", "/parent")
    env = arm.harness_env({"env_set": [], "card_env": {"Path": "/new:{env:PATH}", "ADB": "a"}})[0]
    assert [v for k, v in env.items() if k.upper() == "PATH"] == ["/new:/parent"] and env["ADB"] == "a"
    with pytest.raises(arm.Refuse, match="env A does not resolve"):
        arm.harness_env({"env_set": [], "card_env": {"A": "{env:NO_SUCH_NAME}"}})
    assert "--mcp-config" not in arm.harness_argv({**bare_record(), "mcp_config": "none"}) and "--mcp-config" in arm.harness_argv(bare_record())


@pytest.mark.parametrize("project", ["ao3-wrapper", "mybooks"])
def test_a_project_card_dry_runs(tmp_path, monkeypatch, project):
    real = arm.load_card

    def load_card(path):
        card = real(path)
        for s in card["sources"]:
            s["path"] = str(tmp_path / s["name"])
            make_source(s["path"])
        card["commit"] = {s["name"]: arm.source_state(s["path"])["head"] for s in card["sources"]}
        card["copies_root"] = str(tmp_path / "copies")
        if card["stand"].get("root"):
            card["stand"]["root"] = str(tmp_path / "stand")
            (tmp_path / "stand" / "arm-free" / card["work"]).mkdir(parents=True)
            (tmp_path / "stand" / "arm-free" / card["work"] / ".env").write_text("A=1\n")
        return card
    monkeypatch.setattr(arm, "load_card", load_card)
    path = os.path.join(MEASURE, project, "project.yaml")
    assert arm.main(["prepare", "--project", path, "--arm", "free", "--run", "x", "--dry-run"]) == 0 and not (tmp_path / "copies").exists()


# expected from: review 20261225-arm-usage-reader-code-review-2 finding A; the collect road's words for damaged rates.
def test_answer_refuses_a_session_id_that_is_not_text(tmp_path, capsys):
    rec = {**bare_record(), "work": str(tmp_path), "env_set": [], "stand": "none", "stand_as": "free", "leak_roots": ["/r"], "leak_phrases": ["p"]}
    (tmp_path / "harness").mkdir()
    (tmp_path / "prepare.json").write_text(json.dumps(rec))
    (tmp_path / "harness" / "segments.json").write_text(json.dumps({"segments": [{"session": ["x"]}]}))
    assert arm.main(["answer", "--prepared", str(tmp_path), "--answer-file", __file__]) == 2 and "no session" in capsys.readouterr().out


def test_damaged_rates_leave_the_money_unmeasured(tmp_path, monkeypatch):
    import price

    def read_rows(path):
        raise price.ratchets.Refuse("rates.yaml:53: not a rate row")
    monkeypatch.setattr(price, "read_rows", read_rows)
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path))
    store = tmp_path / "projects" / arm.project_slug(str(tmp_path / "work"))
    store.mkdir(parents=True)
    (store / "s0.jsonl").write_text(msg(), encoding="utf-8")
    assert arm.session_money(str(tmp_path / "work"), "2026-12-25", ["s0"])["price"] == "unmeasured: rates refused (rates.yaml:53: not a rate row)"


# expected from: review 20261225-ao3-launcher-code-review finding 3 (a UTF-16 copy is what `>` of Windows PowerShell writes).
def test_a_rates_file_that_is_not_utf8_is_refused(tmp_path):
    import price
    (tmp_path / "rates.yaml").write_text("# rates\n", encoding="utf-16")
    with pytest.raises(price.ratchets.Refuse, match="not UTF-8 text"):
        price.read_rows(str(tmp_path / "rates.yaml"))


# expected from: dispatch t-11039WZE item 2 (the siblings of that review's finding 3)
@pytest.mark.parametrize("name", ["objects", "check"])
def test_a_data_file_that_is_not_utf8_is_refused(tmp_path, name):
    import price
    (tmp_path / "f").write_text("# base")
    run(tmp_path, "init", "-q")
    run(tmp_path, "add", "f")
    run(tmp_path, "commit", "-qm", "x")
    (tmp_path / "f").write_text("{}\n", encoding="utf-16")
    with pytest.raises(price.ratchets.Refuse, match="not UTF-8 text"):
        list(price.objects(str(tmp_path / "f"), True)) if name == "objects" else price.check("HEAD", str(tmp_path / "f"))


# expected from: note 20261225-arm-usage-reader-note, node N1's test rows and amendments A1-A4: Sonnet 5.5 at 2 and 10 USD per
# million, so one message of in 1000, out 100 is 0.003; each row is the good message B plus the case A. A text = the reason.
PRICED = {"service_tier": "standard", "inference_geo": "global", "fallback_credit": None, "server_tool_use": {"web_search_requests": 0}}


def msg(mid="A", inp=1000, out=100, typ="assistant", model="claude-sonnet-5-5", text="", request=None, **over):
    usage = {"input_tokens": inp, "output_tokens": out, "cache_read_input_tokens": 0,
             "cache_creation": {"ephemeral_5m_input_tokens": 0, "ephemeral_1h_input_tokens": 0}, **PRICED, **over}
    message = {"id": mid, "model": model, "usage": usage, "content": [{"type": "text", "text": text}]}
    return json.dumps({"type": typ, "requestId": request, "message": message}, ensure_ascii=False)


DONE = b'{"kind":"done"}\n'


@pytest.mark.parametrize("case, want", [
    ([msg(text="a\u2028b")], 0.006),
    ([msg()[:-9]], "s0.jsonl:2: unreadable line"),
    (['{"type":"assistant","message":{"id":"A","model":"m","usage":5}}'], "s0.jsonl:2: damaged usage"),
    ([msg(mid=None, request="r1")] * 2, 0.006),
    ([msg(out=-50)], "damaged usage"),
    ([msg(cache_creation_input_tokens=2000)], "cache write total and split disagree"),
    ([msg(cache_creation={}, cache_creation_input_tokens=2000)], "lacks a token count"),
    (([msg(out=50), msg()], [msg(out=50), msg()]), 0.006),
    ([msg(out=50), msg()], 0.006),
    ([msg(), msg(out=50)], 0.006),
    ([msg(out=50), msg(inp=900)], "counts of one message cross"),
    ([msg(typ="user")], "usage on a line of type user"),
    ([msg(model="<synthetic>")], 0.003),
    (['{"type":"assistant"}'], "assistant line with no usage"),
    ((DONE + b'{"kind":"stage_session","sess',), "unreadable line in stages.jsonl"),
    ([msg(server_tool_use={"web_search_requests": 1000})], "usage.server_tool_use.web_search_requests 1000 has no rate row"),
    (["[" * 200000], "s0.jsonl:2: unreadable line"),
    ([msg(iterations=[{"type": "message"}, {"type": "compaction"}])], "usage.iterations"),
    ((DONE + b'{"kind":"x","n":"\xd0',), "unreadable line in stages.jsonl"),
    # expected from: dispatch t-11039WZE item 4, decisions rows 22 and 25: (price, not_priced); the last one is met on a dropped copy
    ([msg(surprise=1)], (0.006, ["surprise"])),
    ([msg(server_tool_use={"web_search_requests": 0, "code_execution_requests": 1})], (0.006, ["server_tool_use.code_execution_requests"])),
    ([msg(out=50, zed=1, abc=1), msg()], (0.006, ["abc", "zed"])),
    ([msg(cache_creation={"ephemeral_5m_input_tokens": 0, "ephemeral_1h_input_tokens": 0, "ephemeral_1d_input_tokens": 9})],
     (0.006, ["cache_creation.ephemeral_1d_input_tokens"])),
    ([msg(mid=None)], "a usage with no id"),
    ((DONE + b'{"kind":"stage_session","session":["x"]}',), "no transcript of session <list>")])
def test_session_money_reads_usage(tmp_path, monkeypatch, case, want):
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path))
    store = tmp_path / "projects" / arm.project_slug(str(tmp_path / "work"))
    # a tuple: (lines of s0, lines of a subagent) or (the bytes of stages.jsonl,)
    main, other = (case, []) if isinstance(case, list) else ([], []) if len(case) == 1 else case
    (store / "s0").mkdir(parents=True)
    (store / "s0.jsonl").write_text("\n".join([msg("B")] + main) + "\n", encoding="utf-8")
    (store / "s0" / "agent-1.jsonl").write_text("\n".join(other), encoding="utf-8")
    if isinstance(case, tuple) and len(case) == 1:
        log = tmp_path / "work" / ".light-factory" / "free" / "r-1"
        log.mkdir(parents=True)
        (log / "stages.jsonl").write_bytes(case[0])
    money = arm.session_money(str(tmp_path / "work"), "2026-12-25", ["s0"])
    price, (want, names) = money["price"], want if isinstance(want, tuple) else (want, None)
    assert price == want if isinstance(want, float) else price.startswith("unmeasured: ") and want in price
    assert money.get("not_priced") == names


def test_the_row_line_names_the_keys_not_priced(capsys):  # expected from: decisions row 22
    arm.emit({"money": {"not_priced": ["a", "b"]}})
    assert capsys.readouterr().out.splitlines()[0] == "usage keys not priced: a, b"


# expected from: review 20261225-arm-usage-reader-code-review finding 2: a changed usage_line.py is a refusal that names it.
@pytest.mark.parametrize("new_form", [{}, {"message_use": lambda doc: ("key", "model")}, {"message_use": lambda doc: ("key", "model", None)}, {"message_use": None}])
def test_a_changed_usage_reader_is_refused_by_name(tmp_path, monkeypatch, new_form):
    monkeypatch.setitem(arm._LOADED, "forge/hooks/usage_line.py", type("Changed", (), {"SKIP": 0, "BAD": 1, **{k: staticmethod(v) for k, v in new_form.items()}}))
    (tmp_path / "s0.jsonl").write_text(msg(), encoding="utf-8")
    with pytest.raises(arm.Refuse, match="forge/hooks/usage_line.py"):
        arm.transcript_calls([tmp_path / "s0.jsonl"])


# expected from: the note's step 4 row (a raw U+2028 before a path under a leak root) and amendment A3 (no traceback).
@pytest.mark.parametrize("value", ['"a\u2028 /forge/key.yaml"', "[" * 3000 + '"/forge/key.yaml"' + "]" * 3000, "[" * 200000])
def test_leak_scan_reads_the_whole_line(tmp_path, value):
    raw = '{"message":{"content":[{"type":"tool_use","input":%s}]}}\n' % value
    paths = arm.leaks([raw], str(tmp_path / "arm"), {"work": str(tmp_path), "leak_roots": ["/forge"], "leak_phrases": []})[0]
    assert paths == ([] if value == "[" * 200000 else ["/forge/key.yaml"]) and arm.result_of(raw) == {}


def part(amount, n, turns=1):
    return {"m": {"in": n, "out": 2 * n}}, {"amount": amount, "currency": "USD"}, turns


@pytest.mark.parametrize("parts, sessions, want", [
    ([part(1.1, 110), part(1.2, 116), part(4.0, 434)], "SSS", (434, 4.0)),  # story-1b, 23.12.2026: each result line counts the session from its start
    ([part(1.1, 110), part(4.0, 434)], "ST", (544, 5.1)),  # two sessions: both count
    ([part(0.5, 10), part(0.5, 10)], "SS", (20, 1.0)),  # nothing grew: a line of its own segment
    ([part(0.5, 10), part(0.6, 4)], "SS", (14, 1.1)),  # a smaller count: not a running total
    ([part(1.0, 10), part(2.0, 20), part(3.0, 30)], "STS", (50, 5.0)),  # the session's own last line stands, the other session is kept
])
def test_a_resumed_session_is_counted_once(parts, sessions, want):
    tokens, cost, turns = arm.total_usage(parts, list(sessions))
    assert (tokens["m"]["in"], cost["amount"], turns) == (*want, len(parts)) and tokens["m"]["out"] == 2 * want[0]


def test_an_unknown_segment_stays_unknown():
    why = "unmeasured: no result line in raw-1.jsonl"
    assert arm.total_usage([part(1.0, 10), (why, why, why), part(2.0, 20)], ["S", "S", "S"]) == (why, why, why)
    odd = ({"m": why}, {"amount": 2.0, "currency": "USD"}, 1)
    assert arm.total_usage([part(1.0, 10), odd], ["S", "S"])[0] == why


# expected from: spec 20261224-exam-runner-fixes N6 (L-578PUV), test rows 1-6 and its refusal texts.
def bare_record(**fingerprint):
    return {"harness": ["no-such-harness"], "mcp_config": "m.json", "fingerprint": {"model": "m", **fingerprint}}


def test_harness_env_drops_the_effort_names(monkeypatch):
    monkeypatch.setenv("CLAUDE_CODE_EFFORT_LEVEL", "max")
    monkeypatch.setenv("claude_effort", "max")
    env, dropped = arm.harness_env({"env_set": []})
    assert not [k for k in env if "EFFORT" in k.upper()] and {"CLAUDE_CODE_EFFORT_LEVEL", "CLAUDE_EFFORT"} <= {n.upper() for n in dropped}


def test_harness_argv_puts_the_effort_before_the_model():
    for argv in (arm.harness_argv(bare_record(effort="medium")), arm.harness_argv(bare_record(effort="medium"), "S1")):
        assert argv[argv.index("--model") - 2:][:2] == ["--effort", "medium"] and ("--resume" not in argv or argv[-2:] == ["--resume", "S1"])
    assert "--effort" not in arm.harness_argv(bare_record(), "S1")


def test_launch_refuses_a_record_with_no_effort(tmp_path, capsys):
    (tmp_path / "prepare.json").write_text(json.dumps({**bare_record(), "work": str(tmp_path), "env_set": [], "stand": "none", "stand_as": "free", "leak_roots": ["/r"], "leak_phrases": ["p"]}))
    for flags in ([], ["--dry-run"]):
        assert arm.main(["launch", "--prepared", str(tmp_path)] + flags) == 2 and "no effort in the fingerprint (prepared by an older arm.py): prepare the arm again" in capsys.readouterr().out
    assert not (tmp_path / "harness").exists()


def arms_file(tmp_path, monkeypatch, launch):
    (tmp_path / "arms.yaml").write_text(json.dumps({"launch": launch}))
    monkeypatch.setattr(arm, "ARMS_FILE", str(tmp_path / "arms.yaml"))


@pytest.mark.parametrize("launch, why", [
    ({"effort": "bogus", "effort_levels": ["low"]}, "effort 'bogus' is not one of effort_levels ['low']"), ([], "launch is not a map"),
    ({"effort_levels": ["low"]}, "effort None is not one of"), ({"effort": "low", "effort_levels": []}, "effort_levels must be a non-empty list")])
def test_launch_effort_refuses_by_name(tmp_path, monkeypatch, launch, why):
    assert arm.launch_effort() in arm.load_json(arm.ARMS_FILE, "arms")["launch"]["effort_levels"]
    arms_file(tmp_path, monkeypatch, launch)
    with pytest.raises(arm.Refuse, match=re.escape("launch: " + why)):
        arm.launch_effort()


def test_prepared_arms_of_two_efforts_differ_in_effort(tmp_path, monkeypatch):
    prints = []
    for level in ("low", "medium"):
        arms_file(tmp_path, monkeypatch, {"effort": level, "effort_levels": [level]})
        prints.append(arm.draft_print({"model": "m"}, "free", b"p", arm.__file__, None, {})[1])
    assert arm.compare(*prints) == "effort"


def test_a_card_may_not_name_an_effort():
    for flags in (["--effort", "low"], ["--effort=low"]):
        with pytest.raises(arm.Refuse, match="`harness` holds --effort"):
            arm.launch_card({"harness": ["h"] + flags, "leak_roots": ["/r"], "leak_phrases": ["p"], "mcp_config": "m.json"}, "c.yaml")


def test_a_path_outside_the_console_code_page_is_printed(tmp_path):  # expected from: code review 2 (t-10977JEE) finding 2; an absent run row is refused, exit 2
    done = subprocess.run([sys.executable, "-B", arm.__file__, "compare", "a → b.json", "a → b.json"], cwd=str(tmp_path),
                          capture_output=True, env=dict(os.environ, PYTHONIOENCODING="cp1252"))
    assert done.returncode == 2 and "a → b.json" in done.stdout.decode("utf-8"), done.stderr[-300:]


def install(folder, version, win=os.name == "nt"):  # a fake harness: `--version` prints the version, a run its own path and a session
    folder.mkdir()
    path = folder / ("fakeharness.cmd" if win else "fakeharness")
    body = ('@chcp 65001>nul\n@if "%%~1"=="--version" (echo %s) else (echo %%~f0& echo {"type":"result","session_id":"S"})\n' if win else
            '#!/bin/sh\n[ "$1" = --version ] && echo "%s" && exit\necho "$0"; echo \'{"type":"result","session_id":"S"}\'\n')
    path.write_text(body % version, encoding="utf-8"), path.chmod(0o755)
    return str(path)


# expected from: dispatch t-11047JHC edges (1)-(4) and L-653CWD; the second row is the battery's non-ASCII path and output.
@pytest.mark.parametrize("name, version", [("one", "1.0 first"), ("é →", "1.0 première")])
def test_one_install_is_launched_and_recorded(tmp_path, monkeypatch, capsys, name, version):
    first, later = install(tmp_path / name, version), tmp_path / "two"
    (later.mkdir(), shutil.copy(os.environ["COMSPEC"], later / "fakeharness.exe")) if os.name == "nt" else install(later, "2.0 later")  # later on PATH
    monkeypatch.setenv("PATH", os.pathsep.join([str(tmp_path / name), str(later), os.environ["PATH"]]))
    monkeypatch.setattr(arm, "WINDOWS", True), make_source(str(tmp_path / "src"))
    (tmp_path / "card.yaml").write_text(json.dumps({"name": "p", "sources": [{"name": "app", "path": str(tmp_path / "src")}], "work": "app",
        "copies_root": str(tmp_path / "c"), "model": "m", "prompt_template": "src/f.txt", "answers_dir": "src", "stand": "none",
        "harness": ["fakeharness", "--strict-mcp-config"], "leak_roots": ["/r"], "leak_phrases": ["ph"], "mcp_config": "none"}))
    d = tmp_path / "c" / "r" / "free"
    go, answer = ["launch", "--prepared", str(d)], ["answer", "--prepared", str(d), "--answer-file", str(tmp_path / "src" / "f.txt")]
    assert arm.main(["prepare", "--project", str(tmp_path / "card.yaml"), "--arm", "free", "--run", "r"]) == 0 and arm.main(go) == 0
    row = json.loads((d / "run.json").read_text(encoding="utf-8"))
    ran = (d / "harness" / "raw-0.jsonl").read_text(encoding="utf-8").splitlines()[0]
    assert [row["harness_exe_version"], os.path.normcase(row["harness_exe"]), os.path.normcase(ran)] == [version] + [os.path.normcase(first)] * 2
    rec = (d / "prepare.json").read_text(encoding="utf-8")
    (d / "prepare.json").write_text(json.dumps({k: v for k, v in json.loads(rec).items() if not k.startswith("harness_exe")}))  # an old record
    assert arm.main(answer) == 0 and "harness_exe" not in (d / "run.json").read_text(encoding="utf-8")
    (d / "prepare.json").write_text(rec)
    os.remove(first), capsys.readouterr()
    assert arm.main(answer) == 2 and ["recorded by prepare and gone" in x for x in capsys.readouterr().out.splitlines()] == [True]


# expected from: dispatch t-11047JHC fix round, edge (c): one row each for differ, --allow, empty, absent.
@pytest.mark.parametrize("other, flags, code", [("2", [], 1), ("2", ["--allow", "harness_exe_version"], 0), ("", [], 0), (None, [], 0)])
def test_compare_reads_both_versions(tmp_path, capsys, other, flags, code):
    rows = [str(tmp_path / n) for n in ("a.json", "b.json")]
    for path, v in zip(rows, ("1", other)):
        with open(path, "w") as fh:
            json.dump({"arm": "free", "fingerprint": {}, **({} if v is None else {"harness_exe_version": v})}, fh)
    assert arm.main(["compare"] + rows + flags) == code and ("harness_exe_version differs" in capsys.readouterr().out) == (code == 1)
