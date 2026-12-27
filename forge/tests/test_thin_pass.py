# card: A27
"""The data joints of the thin pass of the story flow and the split of one run by stage (part D section 6, D-4).

Every `expected from:` quotes forge/specs/20261224-story-flow-part-D.md, section 6, or a ruling Q of the story-flow seams."""
import hashlib
import importlib
import json
import pathlib
import sys

import pytest

ROOT = pathlib.Path(__file__).resolve().parents[2]
SEEDED = ROOT / "measure" / "mybooks" / "seeded"
sys.path.insert(0, str(ROOT / "measure" / "tools"))
sys.path.insert(0, str(SEEDED))
arm, stage_cost, outside_writes = (importlib.import_module(name) for name in ("arm", "stage_cost", "outside_writes"))

# expected from: "under this one start line (Q23):"
START_LINE = ("Start this request with `factory free start --flow story --request-file <request file>`, where `factory` is the "
              "program the command text names. The request file holds the text below this line, word for word, without this line.")
# expected from: seams Q45, the paragraph's exact words
MERGED = ("The code of this story is already merged and is what the stand runs: test what is built. This folder's history holds "
          "one commit, so the merge itself is not in it.")
LOCAL1 = ROOT / "measure" / "free-path" / "LOCAL-1" / "card-1.2.0.yaml"


def test_cards_and_prompts():
    # expected from: "the changes: relative paths from the new folder, `seed_target: MyBooks`, `leak_roots` with
    # `C:/QAFactory/mybooks-seeds`, `leak_phrases` LOCAL-1's six plus `v2026-12-23`, `truth_version: v2026-12-23-owner`, in the
    # free card and the request card `prompt_template: prompt-free.md`, in the request card also `factory_mode: live` and the
    # package, and in the story card `factory_mode: comparison`, the package and `prompt_template: prompt-story.md`" (the story's mode since: part M)
    local1 = arm.load_card(LOCAL1)
    cards = {arm_: arm.load_card(SEEDED / ("card-%s.yaml" % arm_)) for arm_ in ("free", "story", "request")}
    paths = {"name", "seed_target", "leak_roots", "leak_phrases", "truth_version", "mcp_config", "answers_dir", "stand",
             "prompt_template", "factory_mode", "factory", "knowledge_store", "profile", "model"}
    # expected from: D-143CWD (c), "a measuring card of a past run keeps its exact id; a new pass takes the latest": LOCAL-1's
    # card keeps its own, and the three cards of one pass name one model
    assert len({card["model"] for card in cards.values()}) == 1
    for name, card in cards.items():
        assert {k for k in {*card, *local1} if card.get(k) != local1.get(k)} <= paths, name
        assert card["seed_target"] == "MyBooks" and card["truth_version"] == "v2026-12-23-owner"
        assert set(card["leak_roots"]) == {*local1["leak_roots"], "C:/QAFactory/mybooks-seeds"}
        assert card["leak_phrases"] == local1["leak_phrases"] + ["v2026-12-23"]
        for rel in (card["mcp_config"], card["answers_dir"], card["stand"]["script"], card["prompt_template"]):
            assert (SEEDED / rel).exists(), rel
    assert cards["story"]["factory_mode"] == "live" and cards["story"]["prompt_template"] == "prompt-story.md"
    assert (SEEDED / cards["story"]["knowledge_store"]).is_file()
    # expected from: seams Q43, the story card but for the prompt; story-road part M: "`factory_mode` of the story becomes `live`"
    story_card, request = cards["story"], cards["request"]
    assert {k for k in {*story_card, *request} if story_card.get(k) != request.get(k)} == {"prompt_template"}
    assert request["factory_mode"] == "live" and {cards["free"]["prompt_template"], request["prompt_template"]} == {"prompt-free.md"}
    # expected from: seams Q45, the words, "directly after the paragraph that begins ..., before \"## What you have\"", and
    # "the text of `measure/free-path/LOCAL-1/prompt.md` ... plus this paragraph"
    local, free, story = (arm.fill_prompt(c, str(base)) for c, base in ((local1, LOCAL1.parent), (cards["free"], SEEDED), (story_card, SEEDED)))
    before, mark, after = local.partition("\n\n## What you have")
    assert before.split("\n\n")[-1].startswith("The same text lies in this folder as `task/LOCAL-1.md`")
    assert free == before + "\n\n" + MERGED + mark + after and MERGED not in local
    # expected from: "the story's `prompt.md` without everything up to the end of the start line has the sha256 of the free prompt"
    head, _, rest = story.partition(START_LINE)
    assert head == "\n" and hashlib.sha256(rest.encode()).digest() == hashlib.sha256(free.encode()).digest()


def row(kind, second, stage=None, **more):
    return {"kind": kind, "at": "2026-12-25T00:%02d:%02dZ" % divmod(second, 60), **({"stage": stage, "group": 0} if stage else {}), **more}


def rows():
    return [row("start", 0), row("stage_start", 0, "sources"), row("gate", 10, "sources"), row("stage_start", 20, "report"),
            row("gate_return", 30, "report"), row("stage_start", 31, "report"), row("gate", 60, "report"), row("done", 61)]


def line(message_id, tokens_in, out=0, read=0, m5=0, h1=0):
    usage = {"input_tokens": tokens_in, "output_tokens": out, "cache_read_input_tokens": read,
             "cache_creation": {"ephemeral_5m_input_tokens": m5, "ephemeral_1h_input_tokens": h1},
             "service_tier": "standard", "inference_geo": "global", "fallback_credit": None, "server_tool_use": {"web_search_requests": 0}}
    return json.dumps({"type": "assistant", "message": {"role": "assistant", "id": message_id, "model": "claude-sonnet-5-5", "usage": usage}})


def brief(text):
    return json.dumps({"message": {"role": "user", "content": text}}, ensure_ascii=False)


def run_dir(tmp_path, monkeypatch, stage_rows, subagents, leader=line("m0", 3000)):
    """A prepared arm dir with its stages.jsonl and transcripts: the `leader` line and `subagents`, {name: lines}."""
    work = tmp_path / "work"
    (work / ".light-factory" / "free" / "r1").mkdir(parents=True)
    if stage_rows is not None:
        (work / ".light-factory" / "free" / "r1" / "stages.jsonl").write_text("".join(json.dumps(r, ensure_ascii=False) + "\n" for r in stage_rows), encoding="utf-8")
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "home"))
    logs = tmp_path / "home" / "projects" / arm.project_slug(str(work))
    (logs / "s1" / "subagents").mkdir(parents=True)
    (logs / "s1.jsonl").write_text(brief("test the cart") + "\n" + leader + "\n", encoding="utf-8")
    for name, lines in subagents.items():
        (logs / "s1" / "subagents" / ("%s.jsonl" % name)).write_text("\n".join(lines) + "\n", encoding="utf-8")
    rec = dict.fromkeys(arm.LAUNCH_KEYS, "x")
    (tmp_path / "prepare.json").write_text(json.dumps(dict(rec, work=str(work), stand="none")), encoding="utf-8")
    return str(tmp_path)


SUBAGENTS = {"a": [brief("Read .light-factory/free/r1/briefs/1-sources.md\u2028now"), line("m1", 1000)],
             "b": [brief("Read .light-factory\\free\\r1\\briefs\\2-report.md"), line("m2", 500), line("m3", 1500)]}


def block(kind, key, text):
    return json.dumps({"message": {"role": "user", "content": [{"type": kind, key: text}]}})


# the hand fixture of forge/specs/reviews/20261225-thin-pass-files-review.md: sources 630 s with a gate return, report 240 s
HAND_ROWS = [row("start", 0), row("stage_start", 0, "sources"), row("gate_return", 100, "sources"), row("stage_start", 110, "sources"),
             row("gate", 630, "sources"), row("stage_start", 700, "report"), row("gate", 940, "report"), row("done", 941)]
HAND = {"a": [SUBAGENTS["a"][0], block("tool_result", "content", "briefs/9-report.md"),
              line("w1", 10, 5000, 200000, 0, 50000), line("w1", 10, 5000, 200000, 0, 50000)],
        "b": [brief("Read .light-factory\\free\\r1\\briefs\\2-sources.md"), line("w2", 500, 1000, 0, 10000), line("w1", 10, 1, 200000, 0, 50000)],
        "c": [brief("Read .light-factory/free/r1/briefs/3-report.md"), line("r1", 0, 10000, 1000000)]}


def change(index, **fields):
    def apply(stage_rows):
        stage_rows[index] = {k: v for k, v in dict(stage_rows[index], **fields).items() if v is not None}
        return stage_rows
    return apply


def no_count(subagents):
    return dict(subagents, a=[subagents["a"][0], line("m1", None)])


# expected from: input rate 2 USD per million, so the first two rows by hand; the third is the review's hand-computed table
@pytest.mark.parametrize("stage_rows, leader, subagents, times, money, unnamed", [
    (rows() + [row("critic_note", 62, text="a\u2028b")], line("m0", 3000), SUBAGENTS, (10, 40),
     {"sources": 0.002, "report": 0.004, "the leading agent": 0.006, "total": 0.012}, 0),
    (rows(), line("m0", 3000), dict(SUBAGENTS, c=[brief("count the files"), line("m4", 500)]), (10, 40),
     {"sources": 0.002, "report": 0.004, "the leading agent": 0.006, "subagents naming no brief": 0.001, "total": 0.013}, 1),
    (HAND_ROWS, line("m0", 1000, 2000, 100000, 40000), HAND, (630, 240),
     {"sources": 0.30602, "report": 0.2, "the leading agent": 0.132, "total": 0.63802}, 0)])
def test_split(tmp_path, monkeypatch, capsys, stage_rows, leader, subagents, times, money, unnamed):
    # expected from: "Time: the field `at` from a stage's first `stage_start` row to its closing `gate` row in the request's
    # `stages.jsonl`, over any `gate_return` rows between"; "The rows must sum to the price of `recount`"; decisions row 18:
    # "a printed row of its own", "never the leader's row, and the output then says the stage rows are lower bounds"
    assert stage_cost.main(["--prepared", run_dir(tmp_path, monkeypatch, stage_rows, subagents, leader)]) == 0
    out = capsys.readouterr().out.splitlines()
    priced, note = out[:len(money)], out[len(money):]
    assert [x.split(":")[0] for x in priced] == list(money)
    assert [float(x.split()[-2]) for x in priced] == pytest.approx(list(money.values()))
    assert [" %d.0 s," % s in x for s, x in zip(times, priced)] == [True, True]
    assert len(note) == bool(unnamed) and all("lower bounds" in x and str(unnamed) in x for x in note)


@pytest.mark.parametrize("edit_rows, edit_subagents, run_json, why", [
    (None, None, {"money": {"price": 100.0}, "start": "2026-12-25T00:00:00Z"}, "the rows sum to"),
    (change(1, kind=None), None, None, "with no `kind`"),
    (change(2, at=None), None, None, "with no `at`"),
    (None, no_count, None, "damaged usage"),
    (lambda r: None, None, None, "no stages.jsonl"),
    (lambda r: r[:2], None, None, "no closing gate"),
    (None, lambda s: {"a": s["a"]}, None, "no subagent transcript names a brief of stage report"),
    (None, lambda s: dict(s, c=[brief("Read briefs/3-free_final.md"), line("m4", 1)]), None, "free_final, which has no stage_start row"),
    (None, lambda s: dict(s, a=s["a"] + [block("text", "text", "Now briefs/3-report.md")]), None, "names briefs of"),
    # the usage reading review's table: "torn line" wants unmeasured; the run.json price is test_split's first row, so only the why stops it
    (None, lambda s: dict(s, a=s["a"] + ['{"message']), {"money": {"price": 0.012}, "start": "2026-12-25T00:00:00Z"}, "a.jsonl:3: unreadable line"),
    (None, lambda s: dict(s, c=[s["a"][0], line("m1", 900, 1)]), {"money": {"price": 0.01181}, "start": "2026-12-25T00:00:00Z"}, "sources: counts of one message cross")])
def test_unmeasured(tmp_path, monkeypatch, capsys, edit_rows, edit_subagents, run_json, why):
    # expected from: "if they do not, the split is `unmeasured: <why>`"; "Price or time not measured -> `unmeasured: <why>`"
    stage_rows = edit_rows(rows()) if edit_rows else rows()
    subagents = edit_subagents(SUBAGENTS) if edit_subagents else SUBAGENTS
    prepared = run_dir(tmp_path, monkeypatch, stage_rows, subagents)
    if run_json:
        (tmp_path / "run.json").write_text(json.dumps(run_json), encoding="utf-8")
    assert stage_cost.main(["--prepared", prepared]) == 0
    out = capsys.readouterr().out.strip()
    assert out.startswith("unmeasured: ") and why in out and "\n" not in out


def test_reader_refused(tmp_path, monkeypatch, capsys):
    def refuse(rel):
        raise arm.Refuse("cannot load %s" % rel)
    prepared = run_dir(tmp_path, monkeypatch, rows(), SUBAGENTS)
    monkeypatch.setattr(arm, "by_path", refuse)
    assert stage_cost.main(["--prepared", prepared]) == 0
    assert "unmeasured: cannot load forge/hooks/usage_line.py" in capsys.readouterr().out


# expected from: story-road part M, --briefs: "a line a hand-out: step, brief, seconds, price, calls, largest context", a brief
# named again "makes no border", "Sums must equal the step's price"; 2 USD per million input tokens by hand
@pytest.mark.parametrize("before, money", [([], ["0.002000 USD", "0.004000 USD", "0.004000 USD"]),
                                           ([line("m0x", 100)], ["s, unmeasured: 1 calls of tests stand under no one brief"] * 3)])
def test_briefs(tmp_path, monkeypatch, capsys, before, money):
    handed = [row("stage_start", s, "tests", brief="briefs/%d-tests.md" % n) for n, s in ((1, 0), (2, 10), (3, 30))]
    handed.insert(2, row("dead_end", 25))  # the wait for the person after it is no hand-out's time
    worker = before + [brief("Read briefs/1-tests.md"), line("m1", 1000), brief("Read briefs\\2-tests.md"), line("m2", 500),
                       brief("Again briefs/1-tests.md"), line("m3", 1500), brief("Read briefs/3-tests.md"), line("m4", 2000)]
    assert stage_cost.main(["--prepared", run_dir(tmp_path, monkeypatch, handed + [row("gate", 60, "tests")], {"a": worker}),
                            "--briefs"]) == 0
    out = capsys.readouterr().out.splitlines()
    assert [x.split(": ")[0] for x in out] == ["tests %d-tests.md" % n for n in (1, 2, 3)]
    assert [" %d.0 s, " % s in x and m in x for x, s, m in zip(out, (10, 15, 30), money)] == [True] * 3
    if not before:
        assert [x.split(" USD, ")[1] for x in out] == ["%d calls, largest context %d tokens" % c for c in ((1, 1000), (2, 1500), (1, 2000))]


def call(name, cwd=None, **given):
    return json.dumps({"cwd": cwd, "message": {"content": [{"type": "tool_use", "id": str(given), "name": name, "input": given}]}})


# expected from: card L-694CWD (3): what the run wrote outside its folder, "a doubtful one is printed, never dropped"; 0 read, 2 not
@pytest.mark.parametrize("name, given", [
    ("Write", {"file_path": "/opt/e/a"}), ("Write", {"file_path": "sub/a.py", "content": "open('/opt/e/a', 'w')"}), ("Teleport", {"to": "Mars"}), ("Bash", {"cwd": "/opt/e", "command": "touch a"}), ("PowerShell", {"command": "ni $HOME\\a"}), *(("Bash", {"command": c}) for c in (
        "echo a > /opt/e/a", 'echo "a > /opt/e/q"', "mkdir -p /opt/e", "cat > /opt/e/s <<'E'@x@E", "touch ../../a", "mkdir $TEMP/a",
        "npx playwright install firefox", "cat /opt/e/a", "cd .. && touch ../a", "pip install x", "curl -sSL -o /opt/e/z https://h/z", "python -c \"urlretrieve(u, '/opt/e/x')\""))])
def test_outside_write_found(tmp_path, monkeypatch, capsys, name, given):
    given = {k: v.replace("@", chr(10)) for k, v in given.items()}
    assert outside_writes.main([run_dir(tmp_path, monkeypatch, None, {"a": [call(name, **given)]})]) == 0
    out = capsys.readouterr().out.splitlines()
    assert out[0].split("\t")[:2] == ["a.jsonl", name] and out[-1].startswith("to read: 1;") and len(out) == 2


def test_outside_nothing_temp_and_unread(tmp_path, monkeypatch, capsys):
    here, slug = str(tmp_path), arm.project_slug(str(tmp_path / "work"))
    forms = [here + "/a", arm.posix_path(here) + "/a", "sub/a"] + ([here.upper() + "/a"] if arm.WINDOWS else [])
    quiet = [call("Write", file_path=f) for f in forms] + [call("Read", file_path="/opt/e/a"), *(call("Bash", command=c) for c in (
        "cat sub/a 2>/dev/null", "curl -o /dev/null https://h/api/x", "cd sub/deep && touch ../../a", "mkdir out && ls /cart"))]
    temp = call("Bash", command="echo a > /tmp/claude-1/%s/t" % slug)
    prepared = run_dir(tmp_path, monkeypatch, None, {"a": quiet + [temp]})
    assert outside_writes.main([prepared]) == 0
    out = capsys.readouterr().out.splitlines()
    assert "harness temp: " in out[0] and out[1:] == ["to read: 0; in the harness's temp folder, not counted: 1"]
    log = tmp_path / "home" / "projects" / arm.project_slug(str(tmp_path / "work")) / "s1.jsonl"
    log.write_text("{torn", encoding="utf-8")
    assert outside_writes.main([prepared]) == 2 and "not read: s1.jsonl line 1" in capsys.readouterr().out
    for f in log.parent.rglob("*.jsonl"):
        f.unlink()
    assert outside_writes.main([prepared]) == 2 and "no transcript" in capsys.readouterr().out
