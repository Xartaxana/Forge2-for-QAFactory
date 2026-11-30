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
            msg("m2", "model-b", "2026-12-01T10:05:00Z", input_tokens=200, output_tokens=20, cache_creation={"ephemeral_1h_input_tokens": 300})]
    put(tmp_path, main)
    put(tmp_path, [msg("s1", input_tokens=10, output_tokens=1)], sub="a")
    put(tmp_path, [msg("s2", input_tokens=5, output_tokens=2, cache_read_input_tokens=7)], sub="b")
    out = run(tmp_path, rates(tmp_path, row()))
    assert out["main"] == {"in": 300, "out": 30, "cache_read": 1000, "cache_write_5m": 50, "cache_write_1h": 300}
    assert out["sub"] == {"in": 15, "out": 3, "cache_read": 7, "cache_write_5m": 0, "cache_write_1h": 0} and out["agents"] == 2
    assert (out["ttl_ms"], out["last_ts"], out["model"]) == (3600000, "2026-12-01T10:05:00Z", "model-b")
    assert out["cache_hit"] == 1007 / 1672  # read / (input + read + writes), all scopes


def test_price_is_the_one_source(tmp_path):
    # expected from: card B12 Delivers: price = compute's, dates oldest..newest; a 1h write on a row without cache_write_1h and a long prompt with no row are unknown.
    put(tmp_path, [msg("1", input_tokens=10**6, output_tokens=10**6)])
    put(tmp_path, [msg("2", "model-b", input_tokens=10**6)], sub="a")
    out = run(tmp_path, rates(tmp_path, row(), row("model-b", "2026-03-01")))
    assert (out["price"], out["currency"], out["tariff_from"], out["tariff_to"]) == (4.0, "USD", "2026-01-01", "2026-03-01")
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
    mixed = run(tmp_path, rates(tmp_path, row(), row("model-b").replace("USD", "EUR")))
    assert mixed["main"]["in"] == 7 and "price" in mixed  # only model-a is used: model-b's currency is never read
    monkeypatch.setattr(band, "price", None)
    out = run(tmp_path, str(tmp_path / "none.yaml"))
    assert out["no_rates"] == "price.py not built" and out["main"]["in"] == 7


def test_state_file_is_a_cache_never_a_price(tmp_path):
    # expected from: card B12 K4 and edges: no price, rate or currency key in the state file; absent / corrupt / other schema / shrank -> rescan, same figures.
    r = rates(tmp_path, row())
    f = put(tmp_path, [msg("1", input_tokens=7), msg("2", input_tokens=3)])
    first = run(tmp_path, r)
    st = tmp_path / ("cost-band-%s.json" % SID)
    saved = st.read_text(encoding="utf-8")
    assert not re.search(r"price|rate|currency|tariff", saved) and first["main"]["in"] == 10
    assert run(tmp_path, r) == first  # incremental: nothing re-added
    for broken in ("{not json", '{"v": 2, "files": {}}', '{"v": 1, "stamp": "x", "files": {}}', saved.replace('"offset": ', '"offset": 99999')):
        st.write_text(broken, encoding="utf-8")
        assert run(tmp_path, r) == first
    st.write_text(saved.replace('"offset": ', '"offset": 99999'), encoding="utf-8")  # an offset past the end of the file
    assert run(tmp_path, r) == first
    f.write_text(msg("9", input_tokens=1) + "\n", encoding="utf-8")  # the transcript shrank below the saved offset
    assert run(tmp_path, r)["main"]["in"] == 1


@pytest.mark.parametrize("sid, error", [(None, "no session id"), ("", "no session id"), ("../x", "no session id"), ("a/b", "no session id"),
                                         ("a b", "no session id"), ("б", "no session id"), ("a" * 200, "transcript not found")])
def test_session_id_battery(tmp_path, sid, error):
    # expected from: card B12 edges: an id absent or not [\w-]+ -> `no session id`, nothing read; a long valid id is only not found.
    put(tmp_path, [msg("1")])
    out = run(tmp_path, str(tmp_path / "none.yaml"), sid)
    assert out["error"] == error and not [p for p in os.listdir(tmp_path) if p.startswith("cost-band-")]


def test_missing_root_and_damaged_lines(tmp_path, monkeypatch, capsys):
    # expected from: card B12 edges: root absent -> not found naming the root; a malformed usage line -> skipped and counted in bad_lines;
    # a line longer than a chunk is skipped, the next line still counts (carried).
    assert band.report(SID, str(tmp_path / "nowhere"), str(tmp_path), "x") == {"error": "transcript not found", "root": str(tmp_path / "nowhere")}
    put(tmp_path, ['{"usage": torn', msg("1", input_tokens=4)])
    assert run(tmp_path, str(tmp_path / "none.yaml"))["bad_lines"] == 1
    monkeypatch.setattr(band, "CHUNK", 300)
    put(tmp_path, ['{"usage": "' + "x" * 200 + '"}', msg("1", input_tokens=4), msg("2", input_tokens=5)])
    assert run(tmp_path, str(tmp_path / "none.yaml"))["main"]["in"] == 9
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "nowhere"))
    assert band.main([SID]) == 0 and json.loads(capsys.readouterr().out)["error"] == "transcript not found"


def test_no_price_table_in_the_band(tmp_path):
    # expected from: card B12 K5: no model-priced number or price table in band.py or under forge/mods/cost-band (grep, positive control first).
    pat = re.compile(r"claude-(opus|sonnet|haiku|fable|mythos)|\bUSD\b|\$\d|cache_write\w*\s*[:=]\s*\d")
    ctl = tmp_path / "control.py"
    ctl.write_text("PRICES = [('claude-opus-5', 5, 25)]\n", encoding="utf-8")
    assert pat.search(ctl.read_text(encoding="utf-8"))
    paths = [os.path.join(ROOT, "forge", "tools", "band.py")]
    paths += [os.path.join(d, n) for d, _, ns in os.walk(os.path.join(ROOT, "forge", "mods", "cost-band")) for n in ns]
    assert len(paths) >= 4 and not [p for p in paths if pat.search(open(p, encoding="utf-8").read())]
