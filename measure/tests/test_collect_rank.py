# card: L-379JGZ
"""Tables for measure/tools/collect_rank.py (spec part B section 5.3). Packs are built here from invented strings."""
import json
import pathlib
import sys

import pytest
from helpers import symlink_to

ROOT = pathlib.Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "measure" / "tools"))
import collect_rank

A, B, C = "a" * 26, "b" * 26, "c" * 26


def finding(text="t", kind="broken", name="1.json"):
    return {"name": name, "kind": kind, "text": text}


def path(gap="no_page", name="2.json", action="write-test"):
    return {"name": name, "steps": [{"action": action, "gap": gap}]}


def pack(project=A, **sections):
    return dict({"schema": "collect-pack/1", "project": project}, **sections)


def rank(capsys, folder, packs, *flags):
    """Write the packs (bytes as they are, objects as JSON) and run the tool: (exit, stdout)."""
    folder.mkdir(exist_ok=True)
    for name, body in packs.items():
        (folder / name).write_bytes(body if isinstance(body, bytes) else json.dumps(body).encode("utf-8"))
    code = collect_rank.main([str(folder)] + list(flags))
    return code, capsys.readouterr().out


ONE = pack(findings=[finding()])
MORE = pack(findings=[finding(), finding("u", name="3.json")])
BARE = {"schema": "collect-pack/1", "findings": [finding()]}
THREE = {n + ".json": pack(n, paths=[path()]) for n in (A, B, C)}


@pytest.mark.parametrize("packs, wanted", [
    # expected from: R1, success measure 2
    (THREE, ["no_page at write-test: 3 of 3 projects, 3 records"]),
    # R2: one pack twice; then one record more
    ({"1.json": ONE, "2.json": ONE}, ["records: 1, 1 repeated", "broken: 1 of 1 projects, 1 records"]),
    ({"1.json": ONE, "2.json": MORE}, ["records: 2, 1 repeated"]),
    # R3: one name in two projects; one name with two contents; two contents under joined numbers
    ({"1.json": ONE, "2.json": pack(B, findings=[finding()])}, ["records: 2, 0 repeated", "2 of 2 projects, 2 records"]),
    ({"1.json": ONE, "2.json": pack(findings=[finding("u")])}, ["records: 2, 0 repeated", "1 of 1 projects, 2 records"]),
    ({"1.json": ONE, "2.json": pack(B, findings=[finding("u")]), "same-projects.json": {"same": [[A, B]]}},
     ["projects: 1; records: 2, 0 repeated", "1 of 1 projects, 2 records"]),
    # R4: chained lists
    (dict(THREE, **{"same-projects.json": {"same": [[B, C], [A, B]]}}), ["projects: 1; records: 1, 2 repeated", "1 of 1 projects, 1 records"]),
    # R6: no number, blank, a list; the same bytes twice
    ({"1.json": BARE, "2.json": BARE}, ["projects: 1; records: 1, 1 repeated"]),
    ({"1.json": pack(" ", findings=[finding()]), "2.json": pack(["x"], findings=[finding()]), "3.json": BARE},
     ["projects: 3; records: 3, 0 repeated"]),
    # R10: unknown words go under their own names; no_page stays first
    ({"1.json": pack(findings=[finding(kind="odd-kind")], paths=[path("odd-gap"), path(name="4.json")], questions="odd-word",
                     **{"return": [{"name": "5.json", "stage": "odd-stage", "problems": ["p"]}]})},
     ["  odd-kind: 1 of 1", "no_page at write-test: 1 of 1 projects, 1 records\n  odd-gap at write-test",
      "  odd-stage: 1 of 1", "questions: odd-word"]),
    # section 5.1 item 4: two projects stand above one loud project with more records
    ({"1.json": pack(findings=[finding(name=n) for n in "123"]), "2.json": pack(B, findings=[finding(kind="missing")]),
      "3.json": pack(C, findings=[finding(kind="missing")])}, ["FINDINGS\n  missing: 2 of 3 projects, 2 records"]),
    # section 5.1, OTHER ACTIONS and PATHS
    ({"1.json": pack(paths=[path(action="other: look")])},
     ["PATHS\n  other: 1 of 1", "OTHER ACTIONS\n  other: look: 1 of 1 projects, 1 records"]),
    # section 5.1, RETURNS and DOUBTS: distinct lines, a problem once per record
    ({"1.json": pack(doubt=[{"name": n, "between": "x / y", "why": "w", "request_masked": "m"} for n in "12"],
                     **{"return": [{"name": n, "stage": "s", "problems": p} for n, p in (("1", ["p", "p"]), ("2", ["z", "p"]))]})},
     ["    - p (2)\n    - z (1)\n", "  x / y: 1 of 1 projects, 2 records\n    - w\n\n"]),
    # R2 and the head: left_out once per project number; one of a wrong type is named
    ({"1.json": pack(left_out=3), "2.json": pack(left_out=3), "3.json": pack(B, left_out="4"), "4.json": {"schema": "collect-pack/1"}},
     ["left out by the packers: 3\n", 'left_out of 3.json: not a count, not added: 4', "no project number in 4.json: counted as"]),
])
def test_rank_counts(tmp_path, capsys, packs, wanted):
    code, out = rank(capsys, tmp_path / "packs пачки", packs)
    assert code == 0
    assert [w for w in wanted if w not in out] == []


def test_top_keeps_other_findings(tmp_path, capsys):
    # expected from: section 5.1, FINDINGS and the cut line (W-778IMT)
    rows = [finding("x1", "broken", "1.json"), finding("x2", "missing", "2.json"),
            finding("x3", "other", "3.json"), finding("x4", "other", "4.json"), finding("x5", "own", "5.json")]
    out = rank(capsys, tmp_path, {"1.json": pack(findings=rows)}, "--top", "1")[1]
    block = out.split("FINDINGS\n")[1].split("\n\n")[0]
    assert all(t in block for t in ("x1", "x3", "x4", "x5")) and "x2" not in block
    assert "and 1 more (--top 0 shows all)" in block


@pytest.mark.parametrize("form", [
    lambda raw: raw, lambda raw: b"\xef\xbb\xbf" + raw, lambda raw: raw.replace(b"\n", b"\r\n")])
def test_reads_the_shipped_shape(tmp_path, capsys, form):
    # expected from: section 5.4 T2, R11, success measure 1
    raw = (ROOT / "factory" / "tools" / "collect" / "testdata" / "pack.json").read_bytes()
    code, out = rank(capsys, tmp_path, {"p.json": form(raw)})
    assert code == 0 and "records: 5, 0 repeated and not counted; left out by the packers: 1" in out
    rows = {b.split("\n")[0]: sum(line.startswith("  ") and line[2] != " " for line in b.split("\n"))
            for b in out.rstrip("\n").split("\n\n")[1:]}
    assert rows == {"MISSING": 1, "RETURNS": 1, "FINDINGS": 1, "PATHS": 1, "OTHER ACTIONS": 1, "DOUBTS": 1, "WORDS": 1, "REQUESTS": 1}
    assert "OTHER ACTIONS\n  none" in out and "<firm>" in out
    assert list(rows) == ["MISSING", "RETURNS", "FINDINGS", "PATHS", "OTHER ACTIONS", "DOUBTS", "WORDS", "REQUESTS"]  # phase 4 section 4


def test_skips_and_goes_on(tmp_path, capsys, monkeypatch):
    # expected from: R7, R8, R5, section 5.1 item 3
    good = json.dumps(ONE).encode("utf-8")
    monkeypatch.setattr(collect_rank, "LIMIT", 300000)
    bad = {
        "broken.json": (b"{", "not JSON"), "cut.json": (good[:-3], "not JSON"),
        "wide.json": (good.decode().encode("utf-16"), "not UTF-8"),
        "deep.json": (b"[" * 200000, "nested too deep"),
        "foreign.json": (b'{"a": 1}', "no collect-pack schema"), "list.json": (b"[]", "not a JSON object"),
        "twice.json": (b'{"a": 1, "a": 2}', "a key repeated"),
        "new.json": (b'{"schema": "collect-pack/2"}', "a newer shape: update this checkout"),
        "nan.json": (b'{"schema": "collect-pack/1", "left_out": NaN}', "not JSON"), "a.zip": (b"PK", "not a .json file"), "over.json": (good + b" " * (300001 - len(good)), "over the limit"),
    }
    folder = tmp_path / "packs"
    (folder / "sub.json").mkdir(parents=True)
    linked = [("link.json", "a link")] if symlink_to(folder / "link.json", folder / "good.json", skip=None) else []
    files = {name: body for name, (body, _) in bad.items()}
    files.update({"good.json": good + b" " * (300000 - len(good)), "same-projects.json": b"{"})
    files["rows.json"] = pack(B, findings=[finding(), {"name": "9.json"}], words=7)
    code, out = rank(capsys, folder, files)
    assert code == 0 and "packs: 2 read, %d skipped; projects: 2; records: 2," % (len(bad) + 1 + len(linked)) in out
    for name, why in [(n, w) for n, (_, w) in bad.items()] + [("sub.json", "a folder")] + linked:
        assert "skipped: %s -- %s" % (name, why) in out
    assert "same-projects.json not used: not JSON" in out
    assert "rows not read: 1 in rows.json (findings)" in out and "rows not read: 1 in rows.json (words)" in out
    out = rank(capsys, folder, {"same-projects.json": {"same": [[A, "gone"]]}})[1]
    assert "same-projects.json: no pack holds gone" in out and "projects: 2;" in out


def test_folder_and_call(tmp_path, capsys):
    # expected from: R13, section 5.1
    code, out = rank(capsys, tmp_path / "empty", {})
    assert code == 0 and "packs: 0 read, 0 skipped; projects: 0; records: 0," in out and out.count("  none") == 8
    other = tmp_path / "checkout"
    (other / "forge").mkdir(parents=True)
    (other / "forge" / "COORDINATOR.md").write_text("", encoding="utf-8")
    into = [(tmp_path / "into", "outside this")] if symlink_to(tmp_path / "into", ROOT / "forge", skip=None, target_is_directory=True) else []
    for folder, said in [(tmp_path / "absent*", "no such folder"), ("", "no such folder"), (ROOT, "outside this"),
                         (other / "forge", "outside this")] + into:
        assert collect_rank.main([str(folder)]) == 2
        assert said in capsys.readouterr().err
    with pytest.raises(SystemExit) as stop:
        collect_rank.main([str(tmp_path), "--top", "-1"])
    assert stop.value.code == 2


def test_unknown_section_is_ignored(tmp_path, capsys):
    # expected from: R9 (R5a)
    plain = rank(capsys, tmp_path / "one", {"p.json": ONE})[1].split("\n")
    more = rank(capsys, tmp_path / "two", {"p.json": dict(ONE, later=[{"route": "r"}], doubt=None)})[1].split("\n")
    line = "section later of p.json: unknown to this reader, ignored"
    assert line in more
    more.remove(line)
    assert more == plain


def asked(route, stages=(), returns=0, price=(), gaps=(), request="r-0123abcd"):
    return {"request": request, "route": route, "returns": returns, "gaps": list(gaps),
            "stages": [dict(zip(("stage", "handed", "seconds", "open"), s)) for s in stages],
            "price": [dict(zip(("currency", "from", "to"), m)) for m in price]}


def test_requests_ranked(tmp_path, capsys):
    # expected from: phase 4 spec section 4 items 1 to 3, E13, E14
    bad = [asked("x", price=[("USD", v, "1")]) for v in (0.1, "sNaN", "NaN", "Infinity", "-1", "1e5", "1\n")]
    bad += [asked("x", [("s", True, 1, 0)]), asked("x", [("s", 1, 1.5, 0)]), asked("x", returns=-1), asked("x", returns=2 ** 63)]
    bad += [asked("x", request="hidden"), asked("x", price=[("", "1", "1")])]
    later = asked("work_checked", [("free_plan", 2, 3600, 0)], 1, [("USD", "1.0", "1.0")])
    other = asked("work_checked", [("free_plan", 4, 123, 1), ("free_execute", 1, 5, 0)], 2,
                  [("USD", "0.2345", "0.2345"), ("EUR", "0.5", "0.7")], ["unmeasured", "later_word"])
    packs = {"1.json": pack(requests=[asked("work", gaps=["stage_open"])]), "2.json": pack(requests=[later]),
             "3.json": pack(B, requests=[other, asked("answer", gaps=["no_rates"], request="r-00000002")]),
             "4.json": pack(C), "5.json": pack(C, requests=bad), "6.json": pack(C, requests="x")}
    out = rank(capsys, tmp_path, packs)[1]
    assert "rows not read: 13 in 5.json (requests)\n" in out and "requests of 6.json: not a list, not read\n" in out
    assert out.split("REQUESTS\n")[1] == (
        "  work_checked: 2 of 3 projects, 2 requests, 1 not whole; returns 3; "
        "price EUR 0.5 to 0.7 (known part), USD 1.2345 (known part); gaps: later_word 1, unmeasured 1\n"
        "    - free_plan: 6 hand-outs, 1:02:03, 1 open\n    - free_execute: 1 hand-outs, 0:00:05, 0 open\n"
        "  answer: 1 of 3 projects, 1 requests, 1 not whole; returns 0; gaps: no_rates 1\n"
        "  not counted in 3 packs\n")  # 4: no section; 6: no list; 5: every row refused (spec section 4, words of 30.12.2026)
    assert "  and 1 more (--top 0 shows all)\n  not counted" in rank(capsys, tmp_path, {}, "--top", "1")[1]


def test_refused_rows_are_no_empty_block(tmp_path, capsys):
    # expected from: spec b, Output: a block whose rows were refused says so, and no other block does
    for kind, said in (("paths", ["MISSING", "PATHS", "OTHER ACTIONS"]), ("return", ["RETURNS"]), ("findings", ["FINDINGS"]), ("doubt", ["DOUBTS"]), ("words", ["WORDS"])):
        out = rank(capsys, tmp_path, {"1.json": pack(**{kind: [7]})})[1].split("\n")
        assert [b for b in collect_rank.BLOCKS if out[out.index(b) + 1] == "  none read, rows refused: see above"] == said


def test_hostile_text(tmp_path, capsys):
    # expected from: R12, section 5.1 (300 characters, the file of a cut text)
    nasty = "\x1b[31m\nWORDS\n  forged: 9 of 9 projects\ud800"
    body = pack(findings=[finding(nasty), finding("z" * 10000, name="3.json")], words=[{"name": "w.txt", "text": nasty}])
    out = rank(capsys, tmp_path, {"p.json": body})[1]
    assert "\x1b" not in out and out.count("\nWORDS\n") == 1 and "\n  forged" not in out
    assert "    - \\x1b[31m WORDS forged: 9 of 9 projects\\ud800\n" in out
    assert "    - " + "z" * 300 + "… [p.json, 3.json]\n" in out
