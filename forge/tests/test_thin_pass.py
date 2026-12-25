# card: A27
"""The data joints of the thin pass of the story flow and the split of one run by stage (part D section 6, D-4).

Every `expected from:` quotes forge/specs/20261224-story-flow-part-D.md, section 6."""
import hashlib
import importlib
import json
import pathlib
import re
import sys

import pytest

ROOT = pathlib.Path(__file__).resolve().parents[2]
SEEDED = ROOT / "measure" / "mybooks" / "seeded"
sys.path.insert(0, str(ROOT / "measure" / "tools"))
sys.path.insert(0, str(SEEDED))
arm, stage_cost = (importlib.import_module(name) for name in ("arm", "stage_cost"))

# expected from: "under this one start line (Q23):"
START_LINE = ("Start this request with `factory free start --flow story --request-file <request file>`, where `factory` is the "
              "program the command text names. The request file holds the text below this line, word for word, without this line.")
LOCAL1 = ROOT / "measure" / "free-path" / "LOCAL-1" / "card-1.2.0.yaml"


def test_cards_and_prompts():
    # expected from: "the changes: relative paths from the new folder, `seed_target: MyBooks`, `leak_roots` with
    # `C:/QAFactory/mybooks-seeds`, `leak_phrases` LOCAL-1's six plus `v2026-12-23`, `truth_version: v2026-12-23-owner`, and in
    # the story card `factory_mode: comparison`, the package and `prompt_template: prompt-story.md`"
    local1 = arm.load_card(LOCAL1)
    cards = {arm_: arm.load_card(SEEDED / ("card-%s.yaml" % arm_)) for arm_ in ("free", "story")}
    paths = {"name", "seed_target", "leak_roots", "leak_phrases", "truth_version", "mcp_config", "answers_dir", "stand",
             "prompt_template", "factory_mode", "factory", "knowledge_store", "profile"}
    for name, card in cards.items():
        assert {k for k in {*card, *local1} if card.get(k) != local1.get(k)} <= paths, name
        assert card["seed_target"] == "MyBooks" and card["truth_version"] == "v2026-12-23-owner"
        assert set(card["leak_roots"]) == {*local1["leak_roots"], "C:/QAFactory/mybooks-seeds"}
        assert card["leak_phrases"] == local1["leak_phrases"] + ["v2026-12-23"]
        for rel in (card["mcp_config"], card["answers_dir"], card["stand"]["script"], card["prompt_template"]):
            assert (SEEDED / rel).exists(), rel
    assert cards["story"]["factory_mode"] == "comparison" and cards["story"]["prompt_template"] == "prompt-story.md"
    assert (SEEDED / cards["story"]["knowledge_store"]).is_file()
    # expected from: "the story's `prompt.md` without everything up to the end of the start line has the sha256 of the free prompt"
    free, story = (arm.fill_prompt(cards[n], str(SEEDED)) for n in ("free", "story"))
    head, _, rest = story.partition(START_LINE)
    assert head == "\n" and hashlib.sha256(rest.encode()).digest() == hashlib.sha256(free.encode()).digest()
    # expected from: "`prompt-story.md` holds the marker `=====` exactly twice"
    text = (SEEDED / "prompt-story.md").read_text(encoding="utf-8")
    assert len(re.findall(r"^===== *$", text, re.M)) == 2


def row(kind, second, stage=None, **more):
    return {"kind": kind, "at": "2026-12-25T00:%02d:%02dZ" % divmod(second, 60), **({"stage": stage, "group": 0} if stage else {}), **more}


def rows():
    return [row("start", 0), row("stage_start", 0, "sources"), row("gate", 10, "sources"), row("stage_start", 20, "report"),
            row("gate_return", 30, "report"), row("stage_start", 31, "report"), row("gate", 60, "report"), row("done", 61)]


def line(message_id, tokens_in):
    usage = {"input_tokens": tokens_in, "output_tokens": 0, "cache_read_input_tokens": 0,
             "cache_creation": {"ephemeral_5m_input_tokens": 0, "ephemeral_1h_input_tokens": 0}}
    return json.dumps({"message": {"role": "assistant", "id": message_id, "model": "claude-sonnet-5-5", "usage": usage}})


def brief(text):
    return json.dumps({"message": {"role": "user", "content": text}})


def run_dir(tmp_path, monkeypatch, stage_rows, subagents):
    """A prepared arm dir with its stages.jsonl and transcripts: the leader (3000 tokens) and `subagents`, {name: lines}."""
    work = tmp_path / "work"
    (work / ".light-factory" / "free" / "r1").mkdir(parents=True)
    if stage_rows is not None:
        (work / ".light-factory" / "free" / "r1" / "stages.jsonl").write_text("".join(json.dumps(r) + "\n" for r in stage_rows), encoding="utf-8")
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "home"))
    logs = tmp_path / "home" / "projects" / arm.project_slug(str(work))
    (logs / "s1" / "subagents").mkdir(parents=True)
    (logs / "s1.jsonl").write_text(brief("test the cart") + "\n" + line("m0", 3000) + "\n", encoding="utf-8")
    for name, lines in subagents.items():
        (logs / "s1" / "subagents" / ("%s.jsonl" % name)).write_text("\n".join(lines) + "\n", encoding="utf-8")
    rec = dict.fromkeys(arm.LAUNCH_KEYS, "x")
    (tmp_path / "prepare.json").write_text(json.dumps(dict(rec, work=str(work), stand="none")), encoding="utf-8")
    return str(tmp_path)


SUBAGENTS = {"a": [brief("Read .light-factory/free/r1/briefs/1-sources.md"), line("m1", 1000)],
             "b": [brief("Read .light-factory\\free\\r1\\briefs\\2-report.md"), line("m2", 500), line("m3", 1500)]}


def change(index, **fields):
    def apply(stage_rows):
        stage_rows[index] = {k: v for k, v in dict(stage_rows[index], **fields).items() if v is not None}
        return stage_rows
    return apply


def no_count(subagents):
    return dict(subagents, a=[subagents["a"][0], line("m1", None)])


def test_split(tmp_path, monkeypatch, capsys):
    # expected from: "Time: the field `at` from a stage's first `stage_start` row to its closing `gate` row in the request's
    # `stages.jsonl`, over any `gate_return` rows between"; "so both slashes are matched); what is left is the row \"the
    # leading agent\". The rows must sum to the price of `recount`". Input tokens 1000 : 2000 : 3000 price as 1 : 2 : 3.
    assert stage_cost.main(["--prepared", run_dir(tmp_path, monkeypatch, rows(), SUBAGENTS)]) == 0
    out = capsys.readouterr().out.splitlines()
    assert [x.split(":")[0] for x in out] == ["sources", "report", "the leading agent", "total"]
    assert " 10.0 s," in out[0] and " 40.0 s," in out[1]
    sources, report, leader, total = (float(x.split()[-2]) for x in out)
    assert sources > 0 and (report, leader, total) == pytest.approx((2 * sources, 3 * sources, 6 * sources))


@pytest.mark.parametrize("edit_rows, edit_subagents, run_json, why", [
    (None, None, {"money": {"price": 100.0}, "start": "2026-12-25T00:00:00Z"}, "the rows sum to"),
    (change(1, kind="new_step"), None, None, "unknown row kind"),
    (change(2, at=None), None, None, "with no `at`"),
    (None, no_count, None, "lacks a token count"),
    (lambda r: None, None, None, "no stages.jsonl"),
    (lambda r: r[:2], None, None, "no closing gate"),
    (None, lambda s: {"a": s["a"]}, None, "no subagent transcript names a brief of stage report")])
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
