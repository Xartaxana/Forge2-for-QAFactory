# card: L-728SKE
"""The token spend page on invented transcripts, journals and rates in tmp_path.

expected from: the node draft forge/specs/20261228-token-page-spec.md, nodes N3 to N5 and section 4; every figure is a hand count."""
import json
import os
import re
import shutil
import subprocess
import sys

import pytest

TOOLS = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools")
sys.path.insert(0, TOOLS)
import band
import spend

# invented rates per token: in, out, cache read, 5-minute write, 1-hour write; model-b has none
PRICE = '''
RATES = {"model-a": [("2026-01-01", (1, 2, 3, 4, 5)), ("2026-03-01", (10, 20, 30, 40, 50))],
         "model-a>100": [("2026-01-01", (7, 0, 0, 0, 0))], "model-a@fast": [("2026-01-01", (1000, 0, 0, 0, 0))]}
def bucket(model, speed, prompt, path):
    return model + ("@fast" if speed == "fast" else "") + (">100" if model == "model-a" and prompt > 100 else "")
def compute(tokens, at=None, path=None):
    total = 0
    for key, t in tokens.items():
        if key not in RATES:
            return {"price": "unmeasured: no rate for " + key}
        rate = [r for d, r in RATES[key] if d <= at][-1]
        total += sum(t[k] * r for k, r in zip(("in", "out", "cache_read", "cache_write", "cache_write_1h"), rate))
    return {"price": total, "currency": "USD", "rate_rows": {k: "2026-01-01" for k in tokens}}
'''


@pytest.fixture(autouse=True)
def home(tmp_path, monkeypatch):
    for k in [k for k in os.environ if k.startswith("GIT_")] + ["FORGE_MEMORY"]:
        monkeypatch.delenv(k, raising=False)
    for k in ("HOME", "USERPROFILE"):
        monkeypatch.setenv(k, str(tmp_path / "home"))
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "claude"))


def put(path, *lines):
    os.makedirs(os.path.dirname(str(path)), exist_ok=True)
    with open(str(path), "w", encoding="utf-8") as fh:
        fh.write("".join((x if isinstance(x, str) else json.dumps(x)) + "\n" for x in lines))


def session(tmp_path, name, *lines, folder="c--bakery"):
    put(tmp_path / "claude" / "projects" / folder / (name + ".jsonl"), *lines)


def reply(ident, day="2026-02-10", model="model-a", content=(), speed=None, **usage):
    usage = dict({"input_tokens": 0, "output_tokens": 0}, **usage)
    if speed:
        usage["speed"] = speed
    return {"type": "assistant", "timestamp": day + "T12:00:00Z",
            "message": {"id": ident, "model": model, "usage": usage, "content": list(content)}}


def user(content, **more):
    return dict({"type": "user", "message": {"content": content}}, **more)


def repo(tmp_path, **keys):
    """A git checkout with the data file, an invented price module and a template that is the data block alone."""
    root = tmp_path / "repo"
    settings = dict({"spend": None, "chat_language": "en", "journal_tokens": True, "price_module": "p/price.py", "rates": "p/r"}, **keys)
    put(root / "forge" / "project" / "project.json", settings)
    put(root / "p" / "price.py", PRICE)
    put(root / "forge" / "tools" / "spend.html", "__DATA__")
    put(root / "forge" / "tools" / "spend-texts.json", {"en": {"t.a": "b"}})
    subprocess.run(["git", "init", "-q", str(root)], check=True)
    return str(root)


def run(root, folder):
    return spend.main(["--root", root, "--memory", str(folder)])


def totals(tmp_path, root, groups=()):
    prices = band.prices(root)
    total = spend.collect(root, None, prices, list(groups))
    return total, spend.priced(total, prices)


def test_the_page_is_written_only_outside_git(tmp_path, monkeypatch, capsys):
    root = repo(tmp_path)
    session(tmp_path, "s-1", reply("m1", input_tokens=1))
    put(os.path.join(root, ".gitignore"), "ignored/")
    for folder in (os.path.join(root, "inside"), os.path.join(root, "ignored"), str(tmp_path / "absent")):
        if not folder.endswith("absent"):
            os.makedirs(folder)
        with monkeypatch.context() as m:
            m.setattr(band, "objects", lambda *a: pytest.fail("a transcript was opened"))
            assert run(root, folder) == 2
        err = capsys.readouterr().err
        assert err.startswith("spend: ") and folder in err and err.count("\n") == 1
        assert not os.path.exists(os.path.join(folder, "spend.html"))
    (tmp_path / "private").mkdir()
    assert run(root, tmp_path / "private") == 0
    assert capsys.readouterr().out.splitlines()[1] == "files 1, replies 1, damaged lines 0"
    assert [str(p) for p in tmp_path.rglob("spend.html") if "repo" not in p.parts] == [str(tmp_path / "private" / "spend.html")]


def test_replies_counted_once_and_priced_by_bucket_and_day(tmp_path):
    first = reply("m1", input_tokens=10, output_tokens=1)
    session(tmp_path, "s-1", first, first, first,
            reply("m2", output_tokens=1, cache_creation_input_tokens=20, cache_creation={"ephemeral_1h_input_tokens": 20}),
            reply("m3", speed="fast", input_tokens=5), reply("m4", input_tokens=200),
            reply("m5", day="2026-03-10", input_tokens=10, output_tokens=1), reply("m6", model="model-b", input_tokens=7, output_tokens=3),
            '{"type":"assistant","message":{"usage', reply("m7", model=None, input_tokens=1),
            {"type": "assistant", "message": {"id": "m8", "model": "model-a"}})
    put(tmp_path / "claude" / "projects" / "c--bakery" / "s-1" / "subagents" / "agent-1.jsonl", first)
    total, (rows, currency) = totals(tmp_path, repo(tmp_path))
    got = sorted(([r[0], r[1], r[2]] + r[4:10] for r in rows), key=str)
    assert got == sorted([
        ["2026-02-10", "model-a", "main", 10, 2, 20, 0, 2, 114],  # 10+2 and 20*5+2
        ["2026-02-10", "model-a", "main", 5, 0, 0, 0, 1, 5000],
        ["2026-02-10", "model-a", "main", 200, 0, 0, 0, 1, 1400],
        ["2026-03-10", "model-a", "main", 10, 1, 0, 0, 1, 120],
        ["2026-02-10", "model-b", "main", 7, 3, 0, 0, 1, None]], key=str)
    assert (currency, total.replies, total.damaged, total.files) == ("USD", 6, 2, 2)


def test_the_shares_of_the_input_add_up_to_the_input(tmp_path):
    root = repo(tmp_path)
    put(os.path.join(root, ".claude", "agents", "builder.md"), "x" * 35)  # 36 characters with the newline: 10 tokens
    ask = {"type": "tool_use", "id": "t1", "name": "Read", "input": {"file_path": "/x/CLAUDE.md"}}
    session(tmp_path, "s-1", user("please bake"), reply("m1", content=[ask, {"type": "text", "text": "ok"}], input_tokens=900),
            user([{"type": "tool_result", "tool_use_id": "t1", "content": "flour " * 60}]),
            {"type": "attachment", "attachment": {"type": "file", "content": "salt " * 20}},
            {"type": "attachment", "attachment": "not an object"}, user(5), user("summary of it", isCompactSummary=True),
            reply("m2", content=[{"type": "tool_use", "id": ["x"], "name": 7}], cache_read_input_tokens=500, output_tokens=4))
    put(tmp_path / "claude" / "projects" / "c--bakery" / "s-1" / "subagents" / "agent-1.jsonl",
        dict(reply("w1", cache_creation_input_tokens=300, input_tokens=100), attributionAgent="builder"))
    total, _ = totals(tmp_path, root)
    assert sum(total.cats.values()) == pytest.approx(900 + 500 + 400)
    assert sum(v for k, v in total.cats.items() if k[2] == "role") == pytest.approx(10)
    assert {k[2] for k in total.cats} >= {"system", "owner", "summary"}
    assert [f["compactions"] for f in total.facts.values()] == [1] and dict(total.launches) == {("2026-02-10", "builder"): 1}


@pytest.mark.parametrize("name,given,kind", [
    ("Bash", {"command": "python -m pytest tests -q"}, "out_tests"), ("PowerShell", {"command": "python forge\\tools\\journal.py open"}, "out_forge"),
    ("Bash", {"command": "git log -3"}, "out_git"), ("Bash", {"command": "ls"}, "out_cmd"), ("Bash", None, "out_cmd"),
    ("Read", {"file_path": "C:\\work\\rules\\page.md"}, "read_rules"), ("Read", {"file_path": "/work/page.md"}, "read")])
def test_the_kind_of_a_tools_result(name, given, kind):
    assert spend.tool_kind(name, given, ["rules/*.md"]) == kind


def test_the_second_view_by_a_hand_count(tmp_path):
    session(tmp_path, "s-1", reply("m1", cache_creation_input_tokens=40_000, output_tokens=8),
            reply("m2", cache_creation_input_tokens=60_000, output_tokens=2, output_tokens_details={"thinking_tokens": 2}),
            reply("m3", cache_read_input_tokens=61_000), dict(reply("m4", input_tokens=9), timestamp="no time"))
    put(tmp_path / "claude" / "projects" / "c--bakery" / "s-1" / "subagents" / "workflows" / "w-1" / "agent-1.jsonl", reply("w1", input_tokens=50))
    session(tmp_path, "agent-2", dict(reply("w2", input_tokens=30), sessionId="s-1"))  # beside its session, as an old host kept it
    total, _ = totals(tmp_path, repo(tmp_path))
    day = "2026-02-10"
    assert dict(total.misses) == {(day, 0): [60_000, 1]} and total.damaged == 1
    assert dict(total.buckets) == {(day, 0, 0): [40_008, 1], (day, 0, 1): [121_002, 2], (day, 1, 0): [80, 2]}
    assert {k[2]: v for k, v in total.outs.items() if v} == {"text": 8, "thinking": 2}
    assert {sid: (f["main"], f["sub"], f["peak"]) for sid, f in total.facts.items()} == {"s-1": (161_010, 80, 61_000)}


@pytest.mark.parametrize("sound,odd,said", [
    ("    return model +", "    raise KeyError('odd')\n    return model +", "KeyError('odd')"),
    ("    return model +", "    return [model]\n    return model +", "TypeError("),
    ("    total = 0", "    raise SystemExit('odd')", "SystemExit('odd')"),
    ('"price": total', '"price": "later"', "ValueError("), ('"USD"', "None", "ValueError(")])
def test_a_fault_of_the_price_module_costs_the_price_not_the_page(tmp_path, capsys, sound, odd, said):
    root = repo(tmp_path)
    put(os.path.join(root, "p", "price.py"), PRICE.replace(sound, odd))
    session(tmp_path, "s-1", reply("m1", input_tokens=1, speed="fast"), reply("m2", input_tokens=2))
    (tmp_path / "private").mkdir()
    assert run(root, tmp_path / "private") == 0
    assert capsys.readouterr().err.count("spend: no price: price module: " + said) == 1
    data = json.loads((tmp_path / "private" / "spend.html").read_text(encoding="utf-8"))
    assert [row[9] for row in data["rows"]] == [None] * len(data["rows"]) and data["currency"] is None


# the page's script on a stand-in for the browser's document; prints the tile of the money
DOM = """
const GIVEN = %s, all = {}, make = id => ({ textContent: id === "usage-data" ? JSON.stringify(GIVEN) : "", dataset: {}, style: {}, children: [],
  setAttribute() {}, removeAttribute() {}, addEventListener() {} });
const document = { getElementById: id => all[id] ||= make(id), documentElement: {}, querySelectorAll: () => [], addEventListener() {} };
const location = { hash: "" }, getComputedStyle = () => ({ getPropertyValue: () => "" }), addEventListener = () => {};
"""


@pytest.mark.skipif(not shutil.which("node") and not os.environ.get("CI"), reason="node runs the page's script; none on this machine")
@pytest.mark.parametrize("sources,shown", [([], "—|note"), (["here", "old"], "—|none"), (["here", "cloud"], "$5.00|— + $5.00")])
def test_a_period_with_no_price_shows_a_dash(tmp_path, sources, shown):
    """"old" is priced and outside the period, "here" has no price, "cloud" is priced."""
    with open(os.path.join(TOOLS, "spend.html"), encoding="utf-8") as fh:
        script = fh.read().split("<script>")[1].split("</script>")[0]
    known = {"here": [1, 0, 0, 0, 9, 0, 0, 0, 1, None, 0], "old": [0, 0, 0, 0, 9, 0, 0, 0, 1, 7, 0], "cloud": [1, 0, 0, 1, 9, 0, 0, 0, 1, 5, 0]}
    data = {"days": ["2026-01-01", "2026-03-01"], "last": "2026-03-01", "models": ["m"], "agents": ["main"], "sources": ["Claude Code", "cloud"],
            "projects": [None], "rows": [known[s] for s in sources], "currency": "USD", "sessions": {}, "posts": [], "generated": "", "lang": "en",
            "cloud": {"sessions": [], "blank": [], "counted": True},
            "texts": {"t.usd.notable": "none", "t.tile.usd.note": "note", "t.tile.split": "{local} + {cloud}"}}
    put(tmp_path / "page.js", DOM % json.dumps(data) + script + "console.log(all.tiles.innerHTML);")
    out = subprocess.run(["node", str(tmp_path / "page.js")], capture_output=True, check=True, timeout=30).stdout.decode("utf-8")
    assert "|".join(re.findall('class="[vn]">([^<]*)<', out)[2:4]) == shown


def test_groups_and_codex(tmp_path):
    groups = [{"name": "bread", "folders": ["*BAKE*"]}, {"name": "all", "folders": ["*"]}]
    assert spend.group_of("/c/projects/c--Bakery/s.jsonl", groups) == "bread"
    assert spend.group_of("/c/projects/c--mill/s/subagents/agent-1.jsonl", groups) == "all"
    assert spend.group_of("/c/projects/c--mill/s.jsonl", groups[:1]) is None

    def total_of(said, cached, out):
        return {"type": "event_msg", "timestamp": "2026-02-10T12:00:00Z", "payload": {"type": "token_count", "info": {
            "total_token_usage": {"input_tokens": said, "cached_input_tokens": cached, "output_tokens": out}}}}

    path = tmp_path / "home" / ".codex" / "sessions" / "2026" / "rollout-1.jsonl"
    put(path, {"type": "turn_context", "payload": {"model": "model-c"}}, total_of(100, 40, 5), total_of(100, 40, 5),
        total_of(130, 50, 9), {"type": "event_msg", "payload": "odd"}, dict(total_of(140, 50, 9), timestamp="no time"))
    total, (rows, currency) = totals(tmp_path, repo(tmp_path, price_module=None))
    assert rows == [["2026-02-10", "model-c", "Codex", "Codex", 60 + 20, 9, 0, 50, 2, None, None, 0]] and currency is None and total.damaged == 1


def test_a_computer_with_no_transcript_gets_a_page(tmp_path):
    (tmp_path / "private").mkdir()
    assert run(repo(tmp_path), tmp_path / "private") == 0
    data = json.loads((tmp_path / "private" / "spend.html").read_text(encoding="utf-8"))
    assert data["rows"] == [] and data["days"] == [] and data["currency"] is None and data["texts"] == {"t.a": "b"}


@pytest.mark.parametrize("journal,sending,counted", [(True, False, True), (False, True, True), (False, False, False)])
def test_the_page_knows_whether_cloud_sessions_are_counted(tmp_path, journal, sending, counted):
    (tmp_path / "private").mkdir()
    if sending:
        put(tmp_path / "home" / ".forge" / "spend" / "setting.json", {"repository": "https://h/p", "device": "a"})
    assert run(repo(tmp_path, journal_tokens=journal), tmp_path / "private") == 0
    assert json.loads((tmp_path / "private" / "spend.html").read_text(encoding="utf-8"))["cloud"]["counted"] is counted


def test_a_session_with_no_transcript_is_counted_from_its_journal(tmp_path):
    root = repo(tmp_path)

    def line(event, day, **tokens):
        return dict({"event": event, "task": "", "ts": day + "T12:00:00Z"}, **tokens)

    def spent(n, said):
        return {"coordinator/model-a": {"requests": n, "in": said}}

    for name in ("s-cloud", "s-here"):
        put(os.path.join(root, "logs", "journal", name + ".jsonl"), line("session_spend", "2026-02-10", tokens=spent(2, 10)),
            line("session_spend", "2026-02-11", tokens=["odd"]), line("session_spend", "2026-02-11", tokens=spent(1, 3)),
            line("session_end", "2026-02-12", tokens=spent(3, 7)))
    put(os.path.join(root, "logs", "journal", "s-blank.jsonl"), line("session_end", "2026-02-13"), "cut {")
    session(tmp_path, "s-here", reply("m1", input_tokens=1))
    total = spend.collect(root, None, band.prices(root), [])
    found = spend.cloud(total, root)
    assert found == {"sessions": [["2026-02-10", "2026-02-12"]], "blank": [["2026-02-13", "2026-02-13"]]}
    rows = [r for r in spend.priced(total, band.prices(root))[0] if r[3] == "cloud"]
    # 10, 3, 7 is read as 3, 3, 7 and the requests 2, 1, 3 as 1, 1, 3
    assert [[r[0], r[2], r[4], r[8], r[9]] for r in rows] == [["2026-02-10", "main", 3, 1, 3], ["2026-02-12", "main", 4, 2, 4]]


def test_the_template_and_both_label_sets_hold_the_same_keys():
    with open(os.path.join(TOOLS, "spend.html"), encoding="utf-8") as fh:
        template = fh.read()
    with open(os.path.join(TOOLS, "spend-texts.json"), encoding="utf-8") as fh:
        sets = json.load(fh)
    asked = set(re.findall(r"""["']((?:t|meta)\.[\w.]+)["']""", template))
    assert asked == set(sets["en"]) == set(sets["ru"]) and "://" not in template
    for key, text in sets["en"].items():
        assert set(re.findall(r"\{\w+\}", text)) == set(re.findall(r"\{\w+\}", sets["ru"][key])), key
        assert not re.search("[\\u0400-\\u04ff]", text), key
    assert [t for side in ("en", "ru") for t in sets[side].values() if set(t) & set('<&"|')] == []


def test_markup_of_a_transcript_stays_text_and_labels_fall_back_to_english(tmp_path):
    root, nasty = repo(tmp_path, spend={"groups": [{"name": "</script><!--<b>", "folders": ["*"]}]}), "</script><!--<b>"
    put(os.path.join(root, "forge", "tools", "spend-texts.json"),
        {"en": {"t.a": "a", "t.b": "b", "t.c": "c"}, "ru": {"t.a": "x", "t.b": ""}})
    session(tmp_path, "s-1", {"type": "custom-title", "customTitle": nasty},
            dict(reply("m1", input_tokens=1), isSidechain=True, attributionAgent=nasty))
    (tmp_path / "private").mkdir()

    def written(language):
        put(os.path.join(root, "forge", "project", "project.json"), dict(
            json.loads((tmp_path / "repo" / "forge" / "project" / "project.json").read_text()), chat_language=language))
        assert run(root, tmp_path / "private") == 0
        return (tmp_path / "private" / "spend.html").read_text(encoding="utf-8")

    block = written("ru")
    data = json.loads(block)
    assert "<" not in block and [data["top"][0][0], data["agents"], data["projects"]] == [nasty, ["subagent"], [nasty]]
    assert data["texts"] == {"t.a": "x", "t.b": "b", "t.c": "c"}
    other = json.loads(written("de"))
    assert other["texts"] == {"t.a": "a", "t.b": "b", "t.c": "c"} and [data["lang"], other["lang"]] == ["ru", "en"]
