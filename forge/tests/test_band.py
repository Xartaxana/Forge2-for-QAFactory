# card: B12
"""Table for forge/tools/band.py (card B12). Each row ends with `expected from:`. Rates and transcripts are fixtures built here."""
import json
import os
import re
import sys

import pytest

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
sys.path.insert(0, os.path.join(ROOT, "forge", "tools"))
import band  # noqa: E402

ROW = '- {"model": "%s", "in": 1, "out": 2, "cache_read": 0.5, "cache_write": 1.25%s, "currency": "USD", "tariff_date": "%s", "source": "s", "basis": "list_price"%s}\n'
SID = "sess-1"


def row(model="model-a", date="2026-01-01", w1h="", extra=""):
    return ROW % (model, w1h, date, extra)


def rates(tmp_path, *rows):
    p = tmp_path / "rates.yaml"
    p.write_text("# header\n" + "".join(rows), encoding="utf-8")
    return str(p)


def msg(ident, model="model-a", ts="2026-12-01T10:00:00Z", **u):
    base = {"input_tokens": 0, "output_tokens": 0, "cache_read_input_tokens": 0}
    return json.dumps({"type": "assistant", "timestamp": ts, "message": {"id": ident, "model": model, "usage": dict(base, **u)}})


def put(tmp_path, lines, sub=None):
    d = tmp_path / "cfg" / "projects" / "p"
    (d / SID / "subagents").mkdir(parents=True, exist_ok=True)
    target = d / (SID + ".jsonl") if sub is None else d / SID / "subagents" / (sub + ".jsonl")
    target.write_text("\n".join(lines) + "\n", encoding="utf-8")
    return target


def run(tmp_path, rates_path, sid=SID):
    return band.report(sid, str(tmp_path / "cfg"), str(tmp_path), rates_path)


def test_prefix_is_never_a_rate(tmp_path):
    # expected from: card B12 K2 and B4 (i): exact equality of the model id; `model-a-2026` is not `model-a`; r1 F8: a subagent on another model.
    r = rates(tmp_path, row())
    put(tmp_path, [msg("1", "model-a-2026", input_tokens=7)])
    out = run(tmp_path, r)
    assert out["unknown_rate"] == ["model-a-2026"] and "price" not in out and out["main"]["in"] == 7
    put(tmp_path, [msg("1", input_tokens=7)])
    put(tmp_path, [msg("2", "model-b", input_tokens=1)], sub="a")
    out = run(tmp_path, r)
    assert out["unknown_rate"] == ["model-b"] and "price" not in out and out["sub"]["in"] == 1


def test_tokens_per_bucket_from_fixture(tmp_path):
    # expected from: card B12 K1, hand count of the fixture lines: main in 100+200, out 10+20, cache_read 1000, 5m 50, 1h 300; subs in 15, out 3, read 7.
    main = [msg("m1", input_tokens=100, output_tokens=10, cache_read_input_tokens=1000, cache_creation={"ephemeral_5m_input_tokens": 50}),
            msg("m1", input_tokens=100), msg("x", "<synthetic>", input_tokens=999), '{"type": "user", "message": {"content": "hi"}}',
            msg("m2", "model-b", "2026-12-01T10:05:00Z", input_tokens=200, output_tokens=20, cache_creation={"ephemeral_1h_input_tokens": 300}),
            msg("m3", "model-b", "2026-12-01T10:06:00Z")]  # the 1h write is not on the last line: any 1h write seen keeps the ttl
    put(tmp_path, main)
    put(tmp_path, [msg("s1", input_tokens=10, output_tokens=1)], sub="a")
    put(tmp_path, [msg("s2", input_tokens=5, output_tokens=2, cache_read_input_tokens=7)], sub="b")
    out = run(tmp_path, rates(tmp_path, row()))
    assert out["main"] == {"in": 300, "out": 30, "cache_read": 1000, "cache_write_5m": 50, "cache_write_1h": 300}
    assert out["sub"] == {"in": 15, "out": 3, "cache_read": 7, "cache_write_5m": 0, "cache_write_1h": 0} and out["agents"] == 2
    assert (out["ttl_ms"], out["last_ts"], out["model"]) == (3600000, "2026-12-01T10:06:00Z", "model-b")
    assert out["cache_hit"] == 1007 / 1672  # read / (input + read + writes), all scopes


def test_price_is_the_one_source(tmp_path):
    # expected from: card B12 Delivers: price = compute's, dates oldest..newest; a 1h write on a row without cache_write_1h and a long prompt with no row are unknown.
    put(tmp_path, [msg("1", input_tokens=10**6, output_tokens=10**6)])
    put(tmp_path, [msg("2", "model-b", input_tokens=10**6)], sub="a")
    out = run(tmp_path, rates(tmp_path, row(), row("model-b", "2026-03-01")))
    assert (out["price"], out["currency"], out["tariff_from"], out["tariff_to"]) == (4.0, "USD", "2026-01-01", "2026-03-01")
    put(tmp_path, [msg("1", cache_creation={"ephemeral_1h_input_tokens": 10**6})])
    put(tmp_path, [msg("2")], sub="a")  # a 1h write is priced by the row's cache_write_1h, not cache_write
    assert run(tmp_path, rates(tmp_path, row(w1h=', "cache_write_1h": 2')))["price"] == 2.0
    put(tmp_path, [msg("1", cache_creation={"ephemeral_1h_input_tokens": 5})])
    put(tmp_path, [msg("2", input_tokens=1)], sub="a")
    assert run(tmp_path, rates(tmp_path, row()))["unknown_rate"] == ["model-a"]
    put(tmp_path, [msg("1", input_tokens=300)])
    put(tmp_path, [msg("2", "model-b", cache_read_input_tokens=300)], sub="a")
    long = rates(tmp_path, row(extra=', "prompt_over": 200'), row("model-a", "2026-01-02", extra=', "prompt_over": 200').replace("1.25", "1.5"))
    assert run(tmp_path, long)["unknown_rate"] == ["model-b"]  # model-a>200 has a row; model-b has none
    put(tmp_path, [msg("1", input_tokens=300, speed="fast")])
    put(tmp_path, [msg("2", input_tokens=1)], sub="a")
    assert run(tmp_path, rates(tmp_path, row()))["unknown_rate"] == ["model-a@fast"]


def test_no_rates_keeps_tokens(tmp_path, monkeypatch):
    # expected from: card B12 K3 and edges: price.py absent / rates.yaml absent / malformed -> `no_rates` with its why, tokens present.
    put(tmp_path, [msg("1", input_tokens=7)])
    gone = run(tmp_path, str(tmp_path / "none.yaml"))
    assert gone["no_rates"] == "no measure/rates.yaml" and gone["main"]["in"] == 7
    bad = run(tmp_path, rates(tmp_path, "- {not json}\n"))
    assert "not a rate row" in bad["no_rates"] and bad["main"]["in"] == 7
    put(tmp_path, [msg("2", "model-b", input_tokens=1)], sub="a")
    mixed = run(tmp_path, rates(tmp_path, row(), row("model-b").replace("USD", "EUR")))
    assert mixed["no_rates"].startswith("refused, mixed currency") and mixed["main"]["in"] == 7 and mixed["sub"]["in"] == 1
    monkeypatch.setattr(band, "price", None)
    out = run(tmp_path, str(tmp_path / "none.yaml"))
    assert out["no_rates"] == "price.py not built" and out["main"]["in"] == 7


def test_state_file_is_a_cache_never_a_price(tmp_path):
    # expected from: card B12 K4 and edges: no price, rate or currency key in the state file; absent / unreadable / not sealed / shrank -> rescan, same figures.
    r = rates(tmp_path, row())
    f = put(tmp_path, [msg("1", input_tokens=7), msg("2", input_tokens=3)])
    first = run(tmp_path, r)
    st = tmp_path / ("cost-band-%s.json" % SID)
    saved = st.read_text(encoding="utf-8")
    assert not re.search(r"price|rate|currency|tariff", saved) and first["main"]["in"] == 10
    assert run(tmp_path, r) == first  # incremental: nothing re-added
    old = json.dumps({"v": 1, "stamp": "x", "files": json.loads(saved)["files"]})  # E8: the previous code's unsealed file
    for broken in ("{not json", "[]", "{}", '"x"', "[" * 100000, old):
        st.write_text(broken, encoding="utf-8")
        assert run(tmp_path, r) == first
    assert "sha256" in json.loads(st.read_text(encoding="utf-8"))  # rescanned once, then sealed
    f.write_text(msg("9", input_tokens=1) + "\n", encoding="utf-8")  # the transcript shrank below the saved offset
    assert run(tmp_path, r)["main"]["in"] == 1


def test_state_is_read_only_under_its_seal(tmp_path):
    # expected from: D-7 / dispatch E2, E3: a wrong hash or a wrong version is a cold run; review 2's eight wrong-typed entries.
    r = rates(tmp_path, row())
    put(tmp_path, [msg("1", input_tokens=7), msg("2", input_tokens=3)])
    first = run(tmp_path, r)
    st = tmp_path / ("cost-band-%s.json" % SID)
    saved = json.loads(st.read_text(encoding="utf-8"))
    key = next(iter(saved["files"]))

    def edited(field, value, seal=False, v=band.VERSION):
        s = json.loads(json.dumps(saved))
        s["files"][key][field] = value
        if seal:
            s.update(band.stamp(band.rates_tag(r), s["files"]), v=v)
        st.write_text(json.dumps(s), encoding="utf-8")
        return run(tmp_path, r)

    eight = (("totals", {}), ("seen", [[1]]), ("by_bucket", {"b": {"in": "x"}}), ("totals", dict.fromkeys(band.KINDS, "x")),
             ("last", {"model": 5}), ("last", {"ts": [1]}), ("last", {"ttl1h": "no"}), ("offset", True))
    for field, value in eight:
        assert edited(field, value) == first  # the old hash no longer matches
    inflated = dict(saved["files"][key]["totals"], **{"in": 999})
    assert edited("totals", inflated, seal=True, v=band.VERSION + 1) == first  # right hash, wrong version
    assert edited("totals", inflated, seal=True)["main"]["in"] == 999  # control: under a true seal the entry is trusted whole


TS = "2026-12-01T10:00:00Z"


@pytest.mark.parametrize("j, folded, bad, last_ts", [
    ({"model": 5}, 0, 1, None),  # review 3 N7: no model id to bucket: counted, not folded
    ({"model": ""}, 0, 1, None),
    ({"usage": 5}, 0, 1, None),
    ({"timestamp": [1]}, 1, 0, None),  # the field is dropped: no false `cold` in the pane
    ({"timestamp": "t"}, 1, 0, None),  # review 3 N8: not an ISO instant, Date.parse gives NaN
    ({"usage": {"input_tokens": "1", "output_tokens": True, "cache_read_input_tokens": -1}}, 0, 1, None),  # review 4 N11, D-14
    ({"usage": {"input_tokens": 1, "cache_creation": "x", "cache_creation_input_tokens": 2.5}}, 0, 1, None),
    *[({"usage": {"input_tokens": 1, k: v}}, 0, 1, None) for k, v in (("input_tokens", "1500"), ("output_tokens", True),
      ("cache_read_input_tokens", -1), ("cache_creation", {"ephemeral_1h_input_tokens": "5"}),
      ("input_tokens", None), ("cache_creation", "x"))],  # one bad count alone is enough; null and a non-dict split: review 5 N13 N14
    ({"message": 5, "uuid": "usage"}, 0, 1, None),  # review 4 N11 / W3 message5+usage: counted, not skipped
    *[({"timestamp": t}, 1, 0, None) for t in ("2026-W48-2", "20261201T100000Z", "2026-12-01T10", "2026-12-01T10:00:00+00",
      "2026-12-01T10:00:00", "2026-12-01", "2026-12-01T10:00:00z", "2026-12-01T10:00:61Z", "2026-12-01T10:00:00+00:60",
      "2026-12-01T10:00:00+24:00", "2026-12-01T10:00:00+05:75")],  # review 4 N10 / W4, D-14; review 5 N12 / W5: Date.parse NaN
    *[({"timestamp": t}, 1, 0, t) for t in ("2026-12-01T10:00:00.123Z", "2026-12-01T10:00:00+01:00", "2026-12-01T10:00:00-23:59")],
    ({"usage": {"input_tokens": 1, "speed": 5}}, 0, 1, None),  # a wrong-typed speed names no bucket: counted, not folded
    ({"id": ["x"]}, 2, 0, TS),  # no dedup key: both copies fold; a real stamp with Z is kept
])
def test_transcript_fields_are_typed_in_fold(tmp_path, j, folded, bad, last_ts):
    # expected from: D-7 / dispatch E4, review 3 N7 N8: the transcript is outside input, each field typed where fold reads it; never a crash.
    line = {"type": "assistant", "timestamp": TS, "message": {"id": "a", "model": "model-a", "usage": {"input_tokens": 1}}}
    for k, v in j.items():
        (line if k in ("timestamp", "message", "uuid") else line["message"])[k] = v
    put(tmp_path, [json.dumps(line)] * 2)
    out = run(tmp_path, str(tmp_path / "none.yaml"))
    assert (sum(out["main"].values()), out["bad_lines"], out["last_ts"]) == (folded, bad * 2, last_ts)


def test_stamp_follows_price_import(tmp_path, monkeypatch):
    # expected from: critic F4: buckets cached without price.py are bare model ids and must not outlive the import coming back.
    r = rates(tmp_path, row(extra=', "prompt_over": 100'), row(date="2026-01-02", extra=', "prompt_over": 100'))
    put(tmp_path, [msg("1", input_tokens=500)])
    real = band.price
    monkeypatch.setattr(band, "price", None)
    run(tmp_path, r)
    monkeypatch.setattr(band, "price", real)
    assert "unknown_rate" not in run(tmp_path, r)


def test_rates_edit_mid_run_is_never_sealed_as_current(tmp_path, monkeypatch):
    # expected from: review 3 N6 / W1, AR-27: buckets cut under one rates state are never sealed under another; the next run equals a cold run.
    r = rates(tmp_path, row())
    put(tmp_path, [msg("1", input_tokens=200)])
    real = band.price.bucket

    def bucket(*a):  # the first bucket is cut under the old rates, then rates.yaml changes mid-run
        out = real(*a)
        monkeypatch.setattr(band.price, "bucket", real)
        rates(tmp_path, row(), row(extra=', "prompt_over": 100').replace('"in": 1,', '"in": 10,'))
        return out

    monkeypatch.setattr(band.price, "bucket", bucket)
    run(tmp_path, r)
    after = run(tmp_path, r)
    os.remove(tmp_path / ("cost-band-%s.json" % SID))
    assert after == run(tmp_path, r)


@pytest.mark.parametrize("sid, error",[(None, "no session id"), ("", "no session id"), ("../x", "no session id"), ("a/b", "no session id"),
                                         ("a b", "no session id"), ("б", "no session id"), ("a" * 200, "transcript not found")])
def test_session_id_battery(tmp_path, sid, error):
    # expected from: card B12 edges: an id absent or not [\w-]+ -> `no session id`, nothing read; a long valid id is only not found.
    put(tmp_path, [msg("1")])
    out = run(tmp_path, str(tmp_path / "none.yaml"), sid)
    assert out["error"] == error and not [p for p in os.listdir(tmp_path) if p.startswith("cost-band-")]


def test_missing_root_and_damaged_lines(tmp_path, monkeypatch, capsys):
    # expected from: card B12 edges: root absent -> not found naming the root; a malformed usage line -> skipped and counted in bad_lines;
    # a line longer than a chunk is skipped, the next line still counts (carried).
    assert band.report(SID, str(tmp_path / "nowhere"), str(tmp_path), "x") == {"error": "transcript not found", "root": str(tmp_path / "nowhere" / "projects")}
    put(tmp_path, ['{"usage": torn', msg("1", input_tokens=4)])
    assert run(tmp_path, str(tmp_path / "none.yaml"))["bad_lines"] == 1
    put(tmp_path, ['["usage"]', msg("1", input_tokens=4)])  # review 3 N7: a non-object line is damaged too
    assert run(tmp_path, str(tmp_path / "none.yaml"))["bad_lines"] == 1
    monkeypatch.setattr(band, "CHUNK", 300)
    put(tmp_path, ['{"usage": "' + "x" * 200 + '"}', msg("1", input_tokens=4), msg("2", input_tokens=5)])
    assert run(tmp_path, str(tmp_path / "none.yaml"))["main"]["in"] == 9
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "nowhere"))
    assert band.main([SID]) == 0 and json.loads(capsys.readouterr().out)["error"] == "transcript not found"


# expected from: t-9576 F7 (one road for band and retro, AR-13): the main transcript first, then the subagents', [] when none
def test_transcripts_is_main_then_subagents(tmp_path):
    main, sub = put(tmp_path, [msg("m1")]), put(tmp_path, [msg("m2")], sub="a1")
    assert band.transcripts(SID, str(tmp_path / "cfg")) == [str(main), str(sub)]
    assert band.transcripts(SID, str(tmp_path / "none")) == []
