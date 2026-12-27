# card: B4
"""Tables for measure/tools/price.py (card B4, revised by B12). Each row ends with `expected from:`. Rates are fixtures."""
import hashlib
import json
import math
import os
import pathlib
import re
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "measure", "tools"))
import arm  # noqa: E402
import price  # noqa: E402

A = '- {"model": "m-a", "in": 3.0, "out": 15.0, "cache_read": 0.30, "cache_write": 3.75, "currency": "USD", "tariff_date": "2026-01-01", "source": "s", "basis": "list_price"}\n'
A2 = A.replace("3.0", "6.0").replace("2026-01-01", "2026-06-01")
B = '- {"model": "m-b", "in": 1, "out": 5, "cache_read": 0, "cache_write": 1, "currency": "USD", "tariff_date": "2026-01-01", "source": "s", "basis": "list_price"}\n'
EUR = B.replace('"USD"', '"EUR"')
FAST = A.replace('"m-a"', '"m-a", "speed": "fast"').replace("3.0", "9.0")
LONG = A.replace('"m-a"', '"m-a", "prompt_over": 200000, "cache_write_1h": 6.0')
M = 10**6
T = {"in": M, "out": M, "cache_read": 0, "cache_write": 0}
J = '{"event": "launch", "agent": "%s", "stage": "s", "story": "t", "model": "%s", "tokens": %s}\n'
FULL = '{"in": 1000000, "out": 1000000, "cache_read": 0, "cache_write": 0}'


def rates(tmp_path, *rows):
    p = tmp_path / "rates.yaml"
    p.write_text("# header\n" + "".join(rows), encoding="utf-8")
    return str(p)


@pytest.mark.parametrize("harness, agree, price_", [
    (18.05, "yes", 18.0), (18.10, "yes", 18.0), (18.11, "no", None), (18.5, "no", None), (None, "one source", 18.0), (10**400, "one source", 18.0),
    ("unmeasured: no figure", "one source", 18.0), ({"amount": "unmeasured: x", "currency": "USD"}, "one source", 18.0),
    ({"amount": 18.0, "currency": "EUR"}, "not comparable: currency", 18.0)])
def test_two_sources(tmp_path, harness, agree, price_):
    # expected from: B4 Delivers: tolerance = 1M x 0.5 x 10^-1 per kind (in, out written with 1 decimal) = 0.10, the edge 18.10 is inside;
    # a harness_cost `unmeasured: <why>` (B4 amends C0-4 K2) is no figure;
    # tokens x rate = 3.0 + 15.0 = 18.0; beyond -> range from/to + finding; no figure -> one source, label.
    r = price.compute({"m-a": T}, harness, path=rates(tmp_path, A))
    assert r["agree"] == agree and r.get("price") == price_
    if agree == "no":
        assert (r["from"], r["to"]) == (18.0, harness) and "m-a" in r["finding"] and "from 18.0 to %s" % harness in price.show(r)
    if agree == "one source":
        assert "unchecked -- one source" in price.show(r) and "tariff 2026-01-01" in price.show(r)


def test_per_model_and_at(tmp_path):
    # expected from: B4 edges (priced per model; --at picks the row dated on or before); m-b = 1 + 5 = 6.
    p = rates(tmp_path, A, B, A2)
    assert price.compute({"m-a": T, "m-b": T}, at="2026-03-01", path=p)["price"] == 24.0
    r = price.compute({"m-a": T}, path=p)
    assert r["price"] == 21.0 and r["rate_rows"] == {"m-a": "2026-06-01"}
    assert price.compute({"m-a": T}, at="2026-06-01", path=p)["price"] == 21.0  # AT the tariff date: the row dated that day
    with pytest.raises(price.ratchets.Refuse, match="not a date"):  # dispatch t-2105 edge F10: --at only YYYY-MM-DD
        price.compute({"m-a": T}, at="2026-1-15", path=p)


@pytest.mark.parametrize("toks, rows, why", [
    ({"m-a-2026": T}, [A], "no rate for m-a-2026"), ({"m-a": {"in": 1, "out": 1, "cache_read": 0}}, [A], "token field cache_write"),
    ({"mixed:m-a,m-b": T}, [A, B], "mixed models"), ({"m-a": T}, [], "no rate"),
    ({"m-a@fast": T}, [A], "no rate for m-a@fast"), ({"m-a": dict(T, cache_write_1h=5)}, [A], "cache_write_1h"),
    ({"m-a": T, "m-b": T}, [A, EUR], "refused, mixed currency"), ({}, [A], "no tokens"),
    ({None: T}, [A], "no model named"), ({"m-a": dict(T, cache_write_5m=M)}, [A], "unknown token field cache_write_5m"),
    ({"m-a": dict(T, **{"in": "9"})}, [A], "token field in of m-a"),
    ({"m-a": T}, [A.replace('"m-a"', '"m-a", "off_peak": 0.5')], "no single rate for m-a: its price depends on the hour"), ({"m-a": dict(T, **{"in": 1e6})}, [A], "token field in")])
def test_unmeasured(tmp_path, toks, rows, why):
    # expected from: B4 K2 and edges (never 0, never a partial total; exact model id, prefix is no match; one rate never
    # prices another model's tokens; mixed currency refused naming rows); B12 (ii) (a bucket or a 1h write with no row);
    # AR-27/AR-28: an unknown or non-count token field is never read as zero.
    r = price.compute(toks, path=rates(tmp_path, *rows))
    assert r["price"].startswith("unmeasured: ") and why in r["price"]


def test_no_day_is_today(tmp_path):  # review t-10946IMT F3: a row dated ahead never prices work of no named day
    p = rates(tmp_path, A, A.replace('"in": 3.0', '"in": 6.0').replace("2026-01-01", "2999-01-01"))
    assert price.compute({"m-a": T}, path=p)["price"] == price.compute({"m-a": T}, at="2026-06-01", path=p)["price"]


def test_no_file(tmp_path):
    # expected from: B4 edges: `rates.yaml` absent -> `unmeasured: no rates file`.
    assert price.compute({"m-a": T}, path=str(tmp_path / "none.yaml"))["price"] == "unmeasured: no rates file"


def test_bucket(tmp_path):
    # expected from: B12 (ii) per F102 (a): the tier comes from the rows' own prompt_over; fast with no row names its bucket.
    p = rates(tmp_path, A, LONG, FAST)
    assert price.bucket("m-a", "standard", 100, p) == "m-a" and price.bucket("m-a", None, 200001, p) == "m-a>200000"
    assert price.bucket("m-a", "fast", 5, p) == "m-a@fast" and price.bucket("m-b", "fast", 5, p) == "m-b@fast"
    assert price.bucket("m-a", "standard", 200000, p) == "m-a"  # AT prompt_over: not over
    assert price.bucket("m-a", "fast", 300000, p) == "m-a@fast>200000"  # B12 edge: long fast prompt, no such row
    assert price.compute({"m-a@fast>200000": T}, path=p)["price"] == "unmeasured: no rate for m-a@fast>200000"
    assert price.compute({"m-a": dict(T, cache_write_1h=0)}, path=p)["price"] == 18.0  # 1h write 0 needs no 1h rate
    assert price.compute({"m-a>200000": dict(T, cache_write_1h=M)}, path=p)["price"] == 24.0


def args_of(**kw):
    a = dict(model="m-a", out="1", cache_read="1", cache_write="1", cache_write_1h=None, currency="USD", tariff_date="2027-01-01",
             source="s", basis="list_price", speed=None, prompt_over=None, off_peak=None, **{"in": "1"})
    return price.argparse.Namespace(**dict(a, **kw))


def test_writer_and_ratchet(tmp_path, capsys, monkeypatch):
    # expected from: B4 K6, Delivers: add-rate refuses a row equal in model + tariff_date; check red on an edited or removed
    # row, green on an appended one; dispatch t-2105 edge F12: rates.yaml deleted at head names the removed rows (red);
    # ratchets.py::base_of: a base that is no commit is refused (exit 2), a commit holding no file is born; edge F10:
    # prompt_over 1 is AT the limit (a positive integer); B12 edge: what add-rate writes reads back.
    p = rates(tmp_path, A)
    git = lambda *x: subprocess.run(["git", "-C", str(tmp_path), "-c", "user.name=t", "-c", "user.email=t@t", *x], check=True, capture_output=True)  # noqa: E731
    git("init", "-q"), git("commit", "-q", "--no-verify", "--allow-empty", "-m", "e")
    seen = []
    assert price.check("HEAD", p, seen.append) == [] and "born" in seen[0]
    with pytest.raises(price.ratchets.Refuse, match="not a commit"):
        price.check("no-such-ref-xyz", p)
    with pytest.raises(price.ratchets.Refuse, match="exists"):
        price.add_rate(args_of(tariff_date="2026-01-01"), p)
    git("add", "-A"), git("commit", "-q", "--no-verify", "-m", "x")
    price.add_rate(args_of(prompt_over=1, **{"in": "1.5"}), p)
    assert price.read_rows(p)[-1]["in"] == 1.5 and price.read_rows(p)[-1]["prompt_over"] == 1 and price.check("HEAD", p) == []
    open(p, "w").write("# header\n" + A.replace("15.0", "16.0"))
    monkeypatch.setattr(price, "RATES", p)  # t-11000AQF S2: the door follows the named rows, and only them
    assert price.main(["check", "--base", "HEAD"]) == 1 and capsys.readouterr().out == "rate row changed or removed: " + A + price.ratchets.ci.BASE_DOOR + "\n"
    os.remove(p)
    assert price.check("HEAD", p) == [A.rstrip()]
    # review t-10652LOQ F5: an indented comment, a line of spaces and CRLF at base, removed at head with every row kept: no changed row
    open(p, "w", newline="").write("  # note\r\n   \r\n" + A.replace("\n", "\r\n"))
    git("add", "-A"), git("commit", "-q", "--no-verify", "-m", "y")
    open(p, "w").write(A)
    assert price.main(["check", "--base", "HEAD"]) == 0 and capsys.readouterr().out == "rates: append-only holds\n"


@pytest.mark.parametrize("field, bad", [("in", v) for v in (".5", "3.", "+3", "1_000", "NaN", "-3", "1.5E-1", "", "٣", "３")] + [
    ("tariff_date", "2026-6-1"), ("tariff_date", "2026-02-30"), ("tariff_date", "20260601"), ("prompt_over", 0), ("prompt_over", -5),
    ("off_peak", "0"), ("off_peak", "1"), ("off_peak", "1.5"), ("off_peak", "half"),
    ("in", "1"*400), ("in", "1"*400+".0"), ("in", "1"*13), ("in", "0." + "1"*13)])
def test_add_rate_refuses_what_its_reader_misreads(tmp_path, field, bad):
    # expected from: B12 edge "rates.yaml malformed -> refusal": a row the next read cannot parse is never written; dispatch
    # t-2105 edge F10: tariff_date only YYYY-MM-DD and a real date, prompt_over only a positive integer (0 BEYOND, 1 AT above).
    p = rates(tmp_path, A)
    with pytest.raises(price.ratchets.Refuse):
        price.add_rate(args_of(**{field: bad}), p)
    assert open(p).read() == "# header\n" + A


@pytest.mark.parametrize("name, bad", [
    ("rates.yaml", "- {not json\n"), ("rates.yaml", '- {"model": "m-a"}\n'), ("rates.yaml", A.replace("2026-01-01", "2026-6-1")),
    ("rates.yaml", A.replace('"m-a"', '"m-a", "prompt_over": -5')), ("rates.yaml", A.replace("3.0", '"x"')),
    ("rates.yaml", A.replace('"m-a"', '"m-a", "off_peak": null')),
    ("rates.yaml", A.replace("3.0", "-3.0")), ("journal.jsonl", '{"event": "launch", "agent": ["a"]}\n'),
    ("journal.jsonl", '{"event": "launch", "agent": "a"\n'), ("journal.jsonl", "[1]\n"), ("runs.jsonl", "\n"),
    ("runs.jsonl", '{"tokens": {"m-a": {"in": ' + "1" * 4400 + '}}}\n')])
def test_broken_line_is_a_refusal_naming_it(tmp_path, name, bad):
    # expected from: B12 edge: a malformed or incomplete row shows B4's refusal text with the file:line, not a traceback;
    # dispatch t-2105 edges F10 (a hand-written tariff_date not YYYY-MM-DD), F11 (a torn journal line, a blank runs.jsonl line).
    good = {"rates.yaml": "# header\n" + A, "journal.jsonl": J % ("a", "m-a", FULL), "runs.jsonl": '{"tokens": {"m-a": %s}}\n' % FULL}
    for n, text in good.items():
        (tmp_path / n).write_text(text + (bad if n == name else ""), encoding="utf-8")
    with pytest.raises(price.ratchets.Refuse, match=re.escape(name) + ":%d:" % (3 if name == "rates.yaml" else 2)):
        price.run_report(str(tmp_path), path=str(tmp_path / "rates.yaml"))


def test_run_report(tmp_path):
    # expected from: C4-6/frame 2f: a field with no carrier is `unmeasured`; a non-launch event is no launch; the harness_cost
    # `unmeasured: <why>` row is priced as one source. Two launches of 1M in + 1M out at 3.0 + 15.0 = 36.0; one run row = 18.0;
    # dispatch t-2105 edge F11: an unknown token field on the --run road -> unmeasured, as compute does.
    extra = FULL.replace("}", ', "cache_write_5m": 1000000}')
    (tmp_path / "journal.jsonl").write_text(J % ("a", "m-a", FULL) * 2 + '{"event": "note", "agent": ["a"], "tokens": {}}\n' + J % ("b", "m-b", '{"in": "x"}')
                                            + J % ("c", "m-a", extra), encoding="utf-8")
    (tmp_path / "runs.jsonl").write_text('{"tokens": {"m-a": %s}, "harness_cost": "unmeasured: none"}\n' % FULL, encoding="utf-8")
    out = price.run_report(str(tmp_path), path=rates(tmp_path, A, B))
    assert "agent a: 36.0 USD (tariff 2026-01-01; unchecked -- one source)" in out
    assert "agent b: unmeasured: token field in of m-b" in out and "run 0: 18.0 USD (tariff 2026-01-01; unchecked -- one source)" in out
    assert "agent c: unmeasured: unknown token field cache_write_5m of m-a" in out


HAND = [A.replace("3.0", v) for v in ("1e-7", "-3.0", "1E400", "1234567890123", '"3"', "3.00, \"in\": 1e-7")] + [A.replace('"in": 3.0', '"in" : 1e-7')]


@pytest.mark.parametrize("bad", HAND)
def test_hand_row_outside_the_mask_refuses_the_whole_file(tmp_path, bad):
    # expected from: card B4 number contract N1 (raw text of each rate fully matches the mask, no duplicate key; a refusal
    # refuses the WHOLE file: an older row of the same model must not price the tokens), error direction: toward refusing.
    p = rates(tmp_path, A, bad)
    with pytest.raises(price.ratchets.Refuse, match=re.escape(p) + ":3: not a rate row"):
        price.compute({"m-a": T}, path=p)


def test_exact_decimal_and_written_precision(tmp_path):
    # expected from: card B4 N1 (d = digits after the point as written, rate = Decimal(raw text), no float in the sum): the same
    # harness figure 3.01 against rate 3 (tol 0.5) and 3.00 (tol 0.005); 123456789012.000000000001 x 1M vs 123456789012 is no.
    t = dict(T, out=0)
    for rate, agree in (("3", "yes"), ("3.00", "no")):
        assert price.compute({"m-a": t}, 3.01, path=rates(tmp_path, A.replace("3.0", rate)))["agree"] == agree
    big = A.replace("3.0", "123456789012.000000000001")
    assert price.compute({"m-a": t}, 123456789012, path=rates(tmp_path, big))["agree"] == "no"


def test_token_bound_and_finite_price(tmp_path):
    # expected from: card B4 N2 (a count is an integer 0..10^12; above it unmeasured, as K2) and N3 (finite at both bounds).
    hi = A.replace("3.0", "999999999999.999999999999")
    top = dict(T, **{"in": 10**12, "out": 0})
    r = price.compute({"m-a": top}, path=rates(tmp_path, hi))
    assert math.isfinite(r["price"]) and "USD" in price.show(r)
    assert price.compute({"m-a": top}, path=rates(tmp_path, A))["price"] == 3000000.0
    assert price.compute({"m-a": dict(top, **{"in": 10**12 + 1})}, path=rates(tmp_path, A))["price"].startswith("unmeasured: ")


@pytest.mark.parametrize("before, rows", [("# header\n" + A.rstrip(), 2), ("", 1)])
def test_add_rate_appends_after_a_missing_line_feed(tmp_path, before, rows):
    # expected from: card B4 N4 (a missing last line feed is written first, existing bytes unchanged; an empty file gets no blank line).
    p = tmp_path / "rates.yaml"
    p.write_bytes(before.encode())
    price.add_rate(args_of(), str(p))
    got = p.read_bytes().decode()
    assert got.startswith(before) and len(got.splitlines()) == rows + (before != "") and not got.startswith("\n")
    assert len(price.read_rows(str(p))) == rows


ADD = ["add-rate", "--model", "m-new", "--in", "1", "--out", "1", "--cache-read", "1", "--cache-write", "1", "--currency", "USD",
       "--tariff-date", "2027-01-01", "--source", "s"]


@pytest.mark.parametrize("argv, edit, code, frag", [
    (["check", "--base", "HEAD"], False, 0, "rates: append-only holds"),
    (["check", "--base", "HEAD"], True, 1, "rate row changed or removed: " + A.rstrip()),
    (ADD, False, 0, ""), (ADD[:7] + ADD[11:], False, 0, ""),  # no cache price: rates spec section 1
    (ADD[:4] + ["-3"] + ADD[5:], False, 2, "refused: --in '-3'"),
    (["--run", "RUN", "--at", "2026-02-01"], False, 0, "agent a: 36.0 USD (tariff 2026-01-01; unchecked -- one source)"),
    (["ship", "--check"], False, 1, "is absent, not"), (["ship"], False, 0, "written"),
    ([], False, 2, "usage: price.py")])
def test_main_runs_each_command(tmp_path, monkeypatch, capsys, argv, edit, code, frag):
    # expected from: card B4 Delivers (the commands `add-rate`, `check --base`, `--run <folder> [--at D]`; check red names the changed row
    # and exits 1, green prints `rates: append-only holds`; a refusal prints `refused: ...` and exits 2; no command prints help, exit 2).
    p = rates(tmp_path, A)
    git = lambda *x: subprocess.run(["git", "-C", str(tmp_path), "-c", "user.name=t", "-c", "user.email=t@t", *x], check=True, capture_output=True)  # noqa: E731
    git("init", "-q"), git("add", "-A"), git("commit", "-q", "--no-verify", "-m", "x")
    (tmp_path / "run").mkdir()
    (tmp_path / "run" / "journal.jsonl").write_text(J % ("a", "m-a", FULL) * 2, encoding="utf-8")
    if edit:
        open(p, "w").write("# header\n" + A.replace("15.0", "16.0"))
    monkeypatch.setattr(price, "RATES", p)
    monkeypatch.setattr(price, "SHIPPED", str(tmp_path / "shipped.yaml"))  # add-rate ships: never into the real package copy
    assert price.main([str(tmp_path / "run") if x == "RUN" else x for x in argv]) == code
    out = capsys.readouterr().out
    assert frag in out
    if argv == ADD:
        assert price.read_rows(p)[-1]["model"] == "m-new"


# --- arm.py collect (draft t-9121 N1; C0-4 as B4 amends it). The fixtures copy the shape of a real harness raw.txt (T1-judge-2).
OPUS, HAIKU, U, DEL = "claude-opus-5-5", "claude-haiku-5-5", "unmeasured: ", object()
OP = '- {"model": "%s", "in": 4, "out": 20, "cache_read": 0.20, "cache_write": 5, "cache_write_1h": 8, "currency": "USD", "tariff_date": "%s", "source": "s", "basis": "list_price"}\n'
USAGE = {"inputTokens": 2, "outputTokens": 228, "cacheReadInputTokens": 649, "cacheCreationInputTokens": 5621, "webSearchRequests": 0, "costUSD": 0.0496658,
         "contextWindow": 1000000, "maxOutputTokens": 128000, "thinkingTokens": 202, "cacheCreationEphemeral5mInputTokens": 0,
         "cacheCreationEphemeral1hInputTokens": 5621, "canonicalModel": OPUS, "provider": "firstParty", "costBasis": "list"}
RAW = {"total_cost_usd": 0.0496658, "usage": {"service_tier": "standard", "inference_geo": "global", "speed": "standard", "fallback_credit": None,
                 "server_tool_use": {"web_search_requests": 0}},
       "fast_mode_state": "off", "modelUsage": {OPUS: USAGE}}
RUN = {"run": "r1", "arm": "a", "mode": "comparison", "fingerprint": {"harness": "h"}, "start": "2026-11-26T23:14:57Z", "end": "2026-11-26T23:15:03Z",
       "wall_s": 5.5, "tokens": {OPUS: {"inputTokens": 2}}, "status": "measured"}
SHAPE = json.load(open(os.path.join(os.path.dirname(os.path.dirname(price.__file__)), "seeded", "arms.yaml"), encoding="utf-8"))["shapes"]["modelUsage"]  # the data row, D-20 Q3 (b)
SPEC = dict.fromkeys(arm.SPEC_FIELDS, "x") | {"run": "r1", "model": OPUS, "models_key": "modelUsage", "shape": SHAPE}
MU = ("modelUsage", OPUS)
WS = ("usage", "server_tool_use", "web_search_requests")


def edited(base, *edits):
    doc = json.loads(json.dumps(base))
    for path, v in edits:
        node = doc
        for k in path[:-1]:
            node = node[k]
        if v is DEL:
            del node[path[-1]]
        else:
            node[path[-1]] = v
    return doc


R = lambda *e: {"raw": edited(RAW, *e)}  # noqa: E731
N = lambda *e: {"run": edited(RUN, *e)}  # noqa: E731
U_ = lambda k, v: R((MU + (k,), v))  # noqa: E731
HR = json.loads(json.dumps(RAW).replace(OPUS, HAIKU))
TIER = OP % (HAIKU, "2026-11-01") + (OP % (HAIKU, "2026-11-01")).replace('"model": "%s"' % HAIKU, '"model": "%s", "prompt_over": 100000' % HAIKU)


@pytest.fixture
def cx(tmp_path, monkeypatch, capsys):
    def go(raw=RAW, run=RUN, spec=SPEC, rate=OP % (OPUS, "2026-11-01")):
        d = tmp_path / "out"
        d.mkdir(exist_ok=True)
        for name, v in (("raw.txt", raw), ("run.json", run), ("launch.json", spec)):
            if v is not None:
                (d / name).write_bytes(v if isinstance(v, bytes) else json.dumps(v).encode())
        monkeypatch.setattr(price, "RATES", rates(tmp_path, rate))
        code = arm.main(["collect", "--spec", str(d / "launch.json"), "--out", str(d)])
        f = d / "collected.json"
        return code, capsys.readouterr().out, f.exists() and json.loads(f.read_bytes()), d
    return go


@pytest.mark.parametrize("dated", ["2026-11-01", "2026-12-01"])  # before the run; after it: the earliest row (rates spec section 3)
def test_real_shape_prices_and_agrees(cx, dated):
    # expected from: draft 1.1 hand arithmetic 2x4 + 228x20 + 649x0.20 + 5621x8 = 49665.8 per million = 0.0496658 = the harness's total_cost_usd (B4 two sources)
    code, out, row, _ = cx(rate=OP % (OPUS, dated))
    assert code == 0 and json.loads(out.splitlines()[-1]) == row
    assert row["tokens"] == {OPUS: {"in": 2, "out": 228, "cache_read": 649, "cache_write": 0, "cache_write_1h": 5621}}
    assert (row["price"], row["agree"], row["rate_rows"], row["harness_cost"]) == (0.0496658, "yes", {OPUS: dated}, {"amount": 0.0496658, "currency": "USD"})
    bad = cx(raw=edited(RAW, (("total_cost_usd",), 0.06)))[2]
    assert (bad["agree"], bad["from"], bad["to"], "price" in bad, bool(bad["finding"])) == ("no", 0.0496658, 0.06, False, True)


CASES = [  # (cx kwargs, field, expected); "*" = tokens, harness_cost and price alike. expected from: draft N1 rules 3-7, each text verbatim
    ({"rate": OP % (OPUS, "2026-12-01")}, "harness_cost", {"amount": 0.0496658, "currency": "USD"}),
    (N((("start",), "x")), "price", U + "no run start date (start 'x')"),
    (N((("start",), DEL), (("status",), U + "harness version unknown")), "*", U + "no harness session"),
    (N((("status",), U + "harness exit 1")), "price", U + "run unmeasured"),
    ({"spec": edited(SPEC, (("shape",), DEL))}, "*", U + "spec names no usage shape"),  # N2 (D-20 Q3 (b)): was `no usage shape for models_key other`
    ({"raw": None}, "*", U + "raw.txt absent"), ({"raw": b""}, "*", U + "raw.txt empty"), ({"raw": b"   "}, "*", U + "raw.txt empty"),
    ({"raw": ("﻿" + json.dumps(RAW)).encode()}, "*", U + "raw.txt not JSON (JSONDecodeError)"),
    ({"raw": b"\xff"}, "*", U + "raw.txt not UTF-8"), ({"raw": b"[1]"}, "*", U + "raw.txt not one JSON object"),
    ({"raw": b'{"a":1,"a":2}'}, "*", U + "raw.txt not JSON (ValueError)"), ({"raw": b"NaN"}, "*", U + "raw.txt not JSON (ValueError)"),
    ({"raw": b"[" * 100000}, "*", U + "raw.txt not JSON (RecursionError)"),
    (R((("total_cost_usd",), DEL)), "harness_cost", U + "no total_cost_usd in raw.txt"),
    (R((("total_cost_usd",), "0.05")), "harness_cost", U + "total_cost_usd '0.05' is not a finite number"),
    (R((("total_cost_usd",), True)), "harness_cost", U + "total_cost_usd True is not a finite number"),
    ({"raw": json.dumps(RAW).replace("0.0496658", "1E400").encode()}, "harness_cost", U + "total_cost_usd inf is not a finite number"),
    (R((("total_cost_usd",), -1)), "harness_cost", U + "total_cost_usd is negative"),
    (U_("costBasis", "subscription"), "harness_cost", U + "cost basis subscription of claude-opus-5-5, not list"),
    (U_("newTokens", 5), "price", U + "tokens: unknown usage key newTokens of claude-opus-5-5"),
    (U_("cacheWriteCostTokens", 5), "price", U + "tokens: unknown usage key cacheWriteCostTokens of claude-opus-5-5"),
    (U_("inputTokens", DEL), "price", U + "tokens: no inputTokens for claude-opus-5-5"),
    (U_("inputTokens", 2.0), "price", U + "tokens: inputTokens of claude-opus-5-5 is not a whole number"),
    (U_("inputTokens", True), "price", U + "tokens: inputTokens of claude-opus-5-5 is not a whole number"),
    (U_("inputTokens", -1), "price", U + "tokens: inputTokens of claude-opus-5-5 is negative"),
    (U_("inputTokens", 10**12 + 1), "price", U + "tokens: inputTokens of claude-opus-5-5 is over 1000000000000"),
    (U_("cacheCreationInputTokens", 5), "price", U + "tokens: cache write total 5 of claude-opus-5-5 is not 5m 0 + 1h 5621"),
    (U_("cacheCreationEphemeral1hInputTokens", DEL), "price", U + "tokens: no cacheCreationEphemeral1hInputTokens for claude-opus-5-5"),
    (U_("canonicalModel", "x"), "price", U + "tokens: canonicalModel of claude-opus-5-5 is x, expected claude-opus-5-5"),
    (U_("provider", "bedrock"), "price", U + "tokens: provider of claude-opus-5-5 is bedrock, expected firstParty"),
    (U_("webSearchRequests", 1), "price", U + "1 webSearchRequests of claude-opus-5-5 have no rate row"),
    (R((("usage", "service_tier"), "priority")), "price", U + "usage.service_tier 'priority' has no rate row"),
    (R((("usage", "service_tier"), DEL)), "price", U + "usage.service_tier absent"),
    (R((("usage", "inference_geo"), "us")), "price", U + "usage.inference_geo 'us' has no rate row"),
    (R((("usage", "fallback_credit"), 1)), "price", U + "usage.fallback_credit 1 has no rate row"),
    (R((("fast_mode_state",), "on")), "price", U + "fast_mode_state 'on' has no rate row"),
    (R((("usage", "speed"), DEL)), "price", U + "speed None not reported"),
    (R((("usage", "speed"), "fast")), "price", U + "no rate for claude-opus-5-5@fast at 2026-11-26"),
    ({"raw": HR, "spec": edited(SPEC, (("model",), HAIKU)), "rate": TIER}, "price", U + "no per-call usage for tiered model claude-haiku-5-5"),
    (R((("modelUsage", HAIKU), edited(USAGE, (("canonicalModel",), HAIKU)))), "price", U + "model (row claude-opus-5-5, reported claude-haiku-5-5, claude-opus-5-5)"),
    ({"raw": HR}, "price", U + "model (row claude-opus-5-5, reported claude-haiku-5-5)"),
    (N((("status",), U + "model (row claude-opus-5-5, reported claude-haiku-5-5, claude-opus-5-5)")), "price", U + "run unmeasured"),
    ({**N((("status",), U + "harness exit 1")), **R((("usage", "service_tier"), "priority"))}, "price", U + "run unmeasured"),  # two rule-7 lines: (a) first
    (U_("webSearchRequests", DEL), "price", U + "no webSearchRequests for claude-opus-5-5"),
    (R((WS, 3)), "price", U + "usage.server_tool_use.web_search_requests 3 has no rate row"),
    (R((WS, 0.0)), "price", U + "usage.server_tool_use.web_search_requests 0.0 has no rate row"),
    (R((WS, False)), "price", U + "usage.server_tool_use.web_search_requests False has no rate row"),
    (R((WS, DEL)), "price", U + "usage.server_tool_use.web_search_requests absent"),
    # AR-27, review r2 "similar:": a harness dict or list is named by its type only, a long scalar cut at 60 characters
    ({"spec": edited(SPEC, (("shape", "run_expect"), [[["usage"], "x"]]))}, "price", U + "usage <dict> has no rate row"),
    (R((("usage", "service_tier"), [1])), "price", U + "usage.service_tier <list> has no rate row"),
    (R((("usage", "service_tier"), "a" * 5000)), "price", U + "usage.service_tier '" + "a" * 56 + "... has no rate row"),
    ({"spec": edited(SPEC, (("shape", "speed_path"), ["modelUsage"]))}, "price", U + "speed <dict> not reported"),
    # review r3 R1: harness names too; the joined model ids cut as one text at 60 characters, the first ids still named
    (R((("modelUsage",), {OPUS: USAGE, **{"claude-haiku-4-5-2025100%d" % i: USAGE for i in range(1, 7)}})), "price",
     U + "model (row claude-opus-5-5, reported claude-haiku-4-5-20251001, claude-haiku-4-5-20251002, cla...)"),
    (U_("k" * 300, 5), "price", U + "tokens: unknown usage key " + "k" * 57 + "... of claude-opus-5-5"),
    ({"raw": json.dumps(RAW).replace(OPUS, "claude-USD-1").encode(), "spec": edited(SPEC, (("model",), "claude-USD-1"))}, "price", U + "model id claude-USD-1 matches cost|usd|price")]


@pytest.mark.parametrize("kw, field, want", CASES)
def test_unknown_battery(cx, kw, field, want):
    # expected from: draft N1 test row 3 (the brief's edges 1-3, 6-9: an unknown is `unmeasured: <why>`, never a number, the row is still written)
    code, _, row, _ = cx(**kw)
    got = [row[f] for f in ("tokens", "harness_cost", "price")] if field == "*" else [row[field]]
    assert code == 0 and got == [want] * len(got) and not any(isinstance(g, (int, float)) for g in got)
    assert not isinstance(row["price"], str) or (len(row["price"]) < 200 and "{" not in row["price"] and "costUSD" not in row["price"])


MANY = lambda n: {"m%d" % i: edited(USAGE, (("canonicalModel",), "m%d" % i)) for i in range(n)}  # noqa: E731
ONE = lambda n: {OPUS: edited(USAGE, (("inputTokens",), n))}  # noqa: E731


@pytest.mark.parametrize("mu, take, want", [
    (MANY(8), len, 8), (MANY(9), lambda t: t, U + "9 models over 8"),
    (ONE(10**12), lambda t: t[OPUS]["in"], 10**12), (ONE(10**12 + 1), lambda t: t[OPUS], U + "inputTokens of claude-opus-5-5 is over 1000000000000")])
def test_limits_models_and_counts(cx, mu, take, want):
    # expected from: draft N1 Limits (8 models normalised, 9 unmeasured; a count of 10^12 accepted, 10^12 + 1 unmeasured); each row names its own extractor
    assert take(cx(raw=edited(RAW, (("modelUsage",), mu)))[2]["tokens"]) == want


@pytest.mark.parametrize("start, priced", [("2028-02-29T00:00:00Z", True), ("2026-02-29T00:00:00Z", False), ("2026-13-01T00:00:00Z", False)])
def test_start_must_be_a_calendar_day(cx, start, priced):
    # expected from: verdict finding 4 (2026-02-29 has no leap day, 2026-13-01 no month; 2028 is a leap year)
    price_ = cx(run=edited(RUN, (("start",), start)), rate=OP % (OPUS, "2026-11-01"))[2]["price"]
    assert price_ == (0.0496658 if priced else U + "no run start date (start %r)" % start)


def test_write_failure_leaves_nothing(cx, monkeypatch):
    # expected from: draft N1 rule 9 / verdict finding 2 (exit 2 = nothing written: no collected.json, no .tmp)
    monkeypatch.setattr(os, "replace", lambda *a: (_ for _ in ()).throw(PermissionError("x")))
    code, out, row, d = cx()
    assert (code, row, sorted(os.listdir(d))) == (2, False, ["launch.json", "raw.txt", "run.json"]) and out.startswith("refused: collected.json")


@pytest.mark.parametrize("target, extra", [("raw", 0), ("raw", 1), ("run", 0), ("run", 1)])
def test_caps_at_and_beyond(cx, tmp_path, target, extra):
    # expected from: draft N1 Limits: exactly RAW_CAP bytes is read, RAW_CAP + 1 is over 16777216 bytes (raw: three fields; run.json: refusal)
    base = json.dumps(RAW if target == "raw" else RUN).encode()
    code, out, row, d = cx(**{target: base + b" " * (16 * 2**20 + extra - len(base))})
    if target == "run" and extra:
        assert (code, row, out.strip()) == (2, False, "refused: run row %s: over 16777216 bytes" % (d / "run.json"))
    else:
        assert code == 0 and row["price"] == (U + "raw.txt over 16777216 bytes" if extra else 0.0496658)


def test_twice_same_bytes_and_evidence_untouched(cx):
    # expected from: draft N1 rule 9 and keys K3, K4 (sha256 of run.json, raw.txt, launch.json before and after; second collect, same bytes, one file)
    d = cx()[3]
    sums = lambda: [hashlib.sha256((d / n).read_bytes()).hexdigest() for n in ("run.json", "raw.txt", "launch.json")]  # noqa: E731
    before, first = sums(), (d / "collected.json").read_bytes()
    assert arm.main(["collect", "--spec", str(d / "launch.json"), "--out", str(d)]) == 0
    assert (d / "collected.json").read_bytes() == first and sums() == before and sorted(os.listdir(d)) == ["collected.json", "launch.json", "raw.txt", "run.json"]


def test_allow_list_keeps_exact_top_level_names_only():
    # expected from: draft 1.4 direction of error and N1 test row 5 (a key wrongly kept is worse than one wrongly dropped); default = launch behaviour
    row = {"price": 1, "Price": 2, "harness_cost ": 3, "cost_note": 4, "tokens": {"m": {"price": 5, "costUSD": 6}}}
    assert arm.drop_money(row, keep=arm.MONEY_KEEP) == {"price": 1, "tokens": {"m": {}}}
    assert arm.drop_money({"harness_cost": 1}) == {}


@pytest.mark.parametrize("run, why", [
    (None, "absent"), (b"[]", "not one JSON object"), (edited(RUN, (("run",), "other")), "run other is not the spec's run r1"),
    (b"[" * 100000, "not JSON (RecursionError)"), (b'{"status": "unmeasured: x", "status": "measured"}', "not JSON (ValueError)"),
    (json.dumps(RUN).replace("5.5", "NaN").encode(), "not JSON (ValueError)"), (("﻿" + json.dumps(RUN)).encode(), "not JSON (JSONDecodeError)"),
    (b"\xff", "not UTF-8"), (b"", "empty")])
def test_run_row_refusals(cx, run, why):
    # expected from: draft N1 rule 1 (exit 2, `refused: run row <p>: <why>`, nothing written; a duplicate status never flips a run to priced)
    code, out, row, d = cx(run=run)
    assert (code, row, out.strip()) == (2, False, "refused: run row %s: %s" % (d / "run.json", why))


NE = "a non-empty list of non-empty strings"  # expected from: the dispatch edge (1) of t-9141 fix round 2, "the text says non-empty"
RX = "a list of [path (%s), scalar or null]" % NE


@pytest.mark.parametrize("spec, why", [(b'{"model": "a", "model": "b"}', "not JSON (ValueError)"), (b"[]", "not one JSON object"), (edited(SPEC, (("model",), DEL)), "no model"),
    (edited(SPEC, (("shape",), [1])), "shape is not an object"), (edited(SPEC, (("shape", "cost_key"), DEL)), "shape has no cost_key"),
    (edited(SPEC, (("shape", "map"), [])), "shape field map must be a dict")] + [
    # t-9141 finding 3, INV-7: the inner form of each field; each was a traceback or a silent unmeasured with collect
    (edited(SPEC, (("shape", f), v)), "shape field %s must be %s" % (f, form))
    for f, v, form in (("money", [], "a list of two strings"), ("money", ["costUSD"], "a list of two strings"),
                       ("run_expect", [1], RX), ("run_expect", [["fast_mode_state", "off"]], RX),
                       ("info", [["x"]], "a list of strings"), ("map", dict(SHAPE["map"], inputTokens=5), "a map onto the five token names, each once"),
                       ("expect", {"provider": 1}, "a map of strings or null"), ("speed_path", [1], NE),
                       # review r2 N1: an empty path, or an empty step, is refused (at_path([]) is the whole raw document)
                       ("speed_path", [], NE), ("speed_path", [""], NE), ("run_expect", [[[], "x"]], RX), ("run_expect", [[[""], "x"]], RX))] + [
    # Savant gateway N2 (plan 4.1 read_spec, 4.6 T4): env, unset and endpoint come together, the digest is 64 hex, no credential reference
    (edited(SPEC, (("env",), {"A": "x"})), "env, unset and endpoint come together"),
    (edited(SPEC, (("env",), {"A": "x"}), (("unset",), []), (("endpoint",), "abc")), "endpoint is not 64 lowercase hex"),
    (edited(SPEC, (("env",), {"A": "{env:SAVANT_API_KEY}"}), (("unset",), []), (("endpoint",), "0" * 64)),
     "env A: {env:SAVANT_API_KEY} names a credential; the key goes to the gateway only")])
def test_spec_refusals_from_collect_and_launch(cx, tmp_path, capsys, spec, why):
    # expected from: draft N1 rule 1, D-20 Q3 (b) (the shape: an object with every field; the AT row is the no-shape spec above, exit 0) and D-23 Q9 (the spec goes through the strict reader, in collect and in launch --dry-run alike)
    code, out, row, d = cx(spec=spec)
    want = "refused: spec %s: %s" % (d / "launch.json", why)
    assert (code, row, out.strip()) == (2, False, want)
    assert arm.main(["launch", "--task", str(tmp_path), "--spec", str(d / "launch.json"), "--out", str(d), "--dry-run"]) == 2
    assert capsys.readouterr().out.strip() == want


# --- arm.py prepare, thin pass (card C0-4; spec 20261212-c04-new-arms-spec sections 2, 4; plan 20261215 decisions 3, 4, 6). Fixture factory, no harness, stand or network.
FAKE = """#!/bin/bash
echo "$* GH_TOKEN=${GH_TOKEN-unset}" >> "$FAKE_LOG"
echo "$0" >> "$FAKE_LOG.ran"
[ "$FAKE_FAIL" = "$1" ] && exit 1
[ -n "$FAKE_FAIL" ] && [ "$FAKE_FAIL" = "$1 $2" ] && exit 1
case "$1 $2" in
  "install --digest") [ -n "$FAKE_DIGEST_NOISE" ] && echo noise; echo dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd ;;
  "install --project") for b in ${FAKE_BINS:-linux-amd64/factory}; do d="$3/.light-factory/factory/bin/$(dirname $b)"; mkdir -p "$d"; cp "$0" "$d/$(basename $b)"; done; echo "follow .light-factory/factory/START.md" ;;
  "host_adapter register") cat "$FAKE_REGISTER" ;;
  "knowledge list") cat "$FAKE_CONTEXT" ;;
esac
"""
# the fake `register --print` stdout is the golden: the real stdout of the shipped package for claude-code (spec section 4);
# the variants below are small edits of it, never a retyped copy
REG = (pathlib.Path(__file__).resolve().parents[2] / "factory/tools/host_adapter/testdata/register-claude-code.golden").read_text()
LINE = REG.split("\n")[1]
CMDTAIL = REG[REG.index("command place:"):]
CMD = CMDTAIL.split(">>> command file\n")[1].split("\n<<< command file")[0]
# the fake `knowledge list` stdout is a golden too (L-494LOQ), written by factory tests
CTX = (pathlib.Path(__file__).resolve().parents[2] / "factory/tools/host_adapter/testdata/knowledge-list.golden").read_text()
ROW = CTX.split("\n")[1]
BLOCK = CTX[:CTX.index("Project knowledge:")].encode()  # expected from spec F4: the fence line up to, not including, the common line
STORE = b"rows:\n- text: row one\r\n  by: onboarding\n"  # an arbitrary non-text-clean store: copied byte for byte
PATCH = "--- a/app.txt\n+++ b/app.txt\n@@ -1 +1 @@\n-one\n+two\n"
G = ["git", "-c", "user.name=t", "-c", "user.email=t@t"]


def gitrun(cwd, *a):
    return subprocess.run(G + list(a), cwd=cwd, capture_output=True, text=True, check=True).stdout


@pytest.fixture
def world(tmp_path, monkeypatch, capsys):
    for n, files in (("MyBooks", {"app.txt": "one\n"}), ("tests", {"t.txt": "t\n", ".gitignore": ".env\n"})):
        d = tmp_path / "src" / n
        d.mkdir(parents=True)
        for f, t in files.items():
            (d / f).write_text(t)
        gitrun(d, "init", "-q")
        gitrun(d, "add", "-A")
        gitrun(d, "commit", "-qm", "c")
    (tmp_path / "answers").mkdir()
    (tmp_path / "answers" / "a.md").write_text("a")
    (tmp_path / "tmpl.md").write_text("x\n=====\nStand <stand> go\n=====\n")
    exe = tmp_path / "pkg" / "bin" / "linux-amd64" / "factory"  # N4: the card names a package's executable (L-393JGZ)
    exe.parent.mkdir(parents=True)
    exe.write_text(FAKE, newline="\n")  # bash reads a CRLF script as a syntax error
    exe.chmod(0o755)
    real = arm.sh  # Windows starts no `#!` file (WinError 193): the fake goes through bash on every OS
    monkeypatch.setattr(arm, "sh", lambda argv, cwd, env=None: real((["bash"] if os.path.isfile(argv[0]) else []) + argv, cwd, env))
    seed = tmp_path / "seed"
    seed.mkdir()
    (seed / "patch.diff").write_text(PATCH, newline="\n")  # a test hashes PATCH as the seed
    (seed / "key.yaml").write_text("secret: 1\n")
    for k, v in (("FAKE_LOG", tmp_path / "log"), ("FAKE_REGISTER", tmp_path / "reg"), ("FAKE_CONTEXT", tmp_path / "ctx")):
        monkeypatch.setenv(k, str(v))
    (tmp_path / "reg").write_text(REG)
    (tmp_path / "ctx").write_text(CTX)
    (tmp_path / "store.yaml").write_bytes(STORE)
    (tmp_path / "bin").mkdir()  # what which() finds first, never the machine's claude: claude.cmd on Windows, claude on POSIX (review F2)
    (tmp_path / "bin" / "claude.cmd").write_text("@echo fake 1\n")
    (tmp_path / "bin" / "claude").write_text("#!/bin/sh\necho fake 1\n", newline="\n")
    (tmp_path / "bin" / "claude").chmod(0o755)
    monkeypatch.setenv("PATH", "%s%s%s" % (tmp_path / "bin", os.pathsep, os.environ["PATH"]))
    stand =tmp_path / "stand"
    (stand / "arm-free" / "tests").mkdir(parents=True)
    (stand / "arm-free" / "tests" / ".env").write_text("SECRET=1\n")
    (stand / "stand.sh").write_text('echo \'arm free  app :3001 {"status":"ok","db":"up"} | db x\'\n', newline="\n")
    card = {"name": "p", "sources": [{"name": "MyBooks", "path": str(tmp_path / "src" / "MyBooks")}, {"name": "tests", "path": str(tmp_path / "src" / "tests")}],
            "work": "tests", "seed_target": "MyBooks", "copies_root": str(tmp_path / "copies"), "model": "m", "prompt_template": "tmpl.md",
            "prompt_values": {"<stand>": "S"}, "answers_dir": "answers", "factory": str(exe), "knowledge_store": "store.yaml",
            "stand": {"script": "stand/stand.sh", "root": str(stand)}, "profile": "claude-code", "mcp_config": "mcp.json",
            "harness": ["claude", "-p", "--output-format", "stream-json", "--verbose", "--strict-mcp-config"],
            "leak_roots": [str(tmp_path / "secret"), str(tmp_path / "home" / "forge")], "leak_phrases": ["KEYPHRASE"]}

    def go(arm="free+factory", run="r1", seed_dir=None, dry=False, **edit):
        import yaml
        c = {k: v for k, v in {**card, **edit}.items() if v is not DEL}
        (tmp_path / "project.yaml").write_text(yaml.safe_dump(c))
        argv = ["prepare", "--project", str(tmp_path / "project.yaml"), "--arm", arm, "--run", run] + (["--seed", seed_dir] if seed_dir else []) + ["--dry-run"] * dry
        capsys.readouterr()
        code = arm_main(argv)
        return code, capsys.readouterr().out
    go.tmp, go.seed = tmp_path, str(seed)
    return go


arm_main = arm.main


def state(tmp):
    return [(gitrun(tmp / "src" / n, "rev-parse", "HEAD"), gitrun(tmp / "src" / n, "status", "--porcelain")) for n in ("MyBooks", "tests")]


def entry_source(tmp):
    (tmp / "src" / "tests" / "CLAUDE.md").write_text(LINE + "\n")
    gitrun(tmp / "src" / "tests", "add", "-A")
    gitrun(tmp / "src" / "tests", "commit", "-qm", "entry")


def utf16_source(tmp):
    (tmp / "src" / "tests" / "CLAUDE.md").write_text("x\n", encoding="utf-16")
    gitrun(tmp / "src" / "tests", "add", "-A")
    gitrun(tmp / "src" / "tests", "commit", "-qm", "utf16")


def dirty(tmp):
    (tmp / "src" / "MyBooks" / "app.txt").write_text("dirty\n")


def pkg_source(tmp):
    (tmp / "src" / "tests" / ".light-factory").mkdir()
    (tmp / "src" / "tests" / ".light-factory" / "x").write_text("x")
    gitrun(tmp / "src" / "tests", "add", "-A")
    gitrun(tmp / "src" / "tests", "commit", "-qm", "pkg")


@pytest.mark.parametrize("template, want", [  # expected from: L-641CWD and t-10996CWD's five edges; 3681 is the dispatcher's count of the real file
    (None, 3681),  # the mybooks template: its head quotes the marker inside a line
    ("h\n=====\np\n=====\nt\n", "\np\n"),
    ("h ===== q ===== r\n=====\np\n", None),  # one marker line: the whole text
    ("h\n===== \np\n=====\r\nt", "\np\n"),
    ("=====\na\n=====\nb\n=====\n", "\na\n")])
def test_fill_prompt_takes_the_text_between_marker_lines(tmp_path, template, want):
    base, name = (pathlib.Path(__file__).parents[2] / "measure" / "mybooks", "free-prompt.md") if template is None else (tmp_path, "t.md")
    if template is not None:
        (tmp_path / name).write_bytes(template.encode())
    got = arm.fill_prompt({"prompt_template": name}, str(base))
    if template is None:
        assert (len(got), got[0], "Статус" in got) == (want, "\n", False)
    else:
        assert got == (template if want is None else want)


@pytest.mark.parametrize("arm_, pre, kw, frag", [
    ("free", dirty, {}, "is dirty"), ("free", entry_source, {}, "holds the factory entry line"), ("free+factory", entry_source, {}, "holds the factory entry line"),
    ("free", pkg_source, {}, "holds the package folder"), ("free+factory", None, {"knowledge_store": DEL}, "a free+factory card gives knowledge_store (a knowledge.yaml from an onboarding run)"),
    ("free+factory", None, {"knowledge_store": "nowhere.yaml"}, "nowhere.yaml is not an existing file"),
    ("free+factory", None, {"knowledge_store": "."}, "is not an existing file"),
    ("free+factory", None, {"knowledge": ["row"]}, "give knowledge_store, not knowledge rows"),
    ("free", None, {"answers_dir": "nowhere"}, "answers_dir"), ("free", None, {"stand": {"script": "stand/stand.sh", "root": "/nonexistent"}}, "stand .env"), ("factory", None, {}, "not built (thin pass)"),
    ("free", None, {"seed": "bad"}, "seed patch does not apply"),
    ("free", None, {"leak_roots": DEL}, "`leak_roots`"), ("free", None, {"leak_phrases": DEL}, "`leak_phrases`"), ("free", None, {"harness": DEL}, "`harness`"),
    ("free+factory", None, {"factory": ""}, "`factory` is not an executable; door: python -B forge/tools/factory_build.py package"),  # "" would join to the card folder (AR-28)
    ("free+factory", None, {"profile": DEL}, "`profile` absent"), ("free", "again", {}, "exists: no reuse"),
    ("free", lambda t: (t / "tmpl.md").write_text("x", encoding="utf-16"), {}, "prompt template tmpl.md: unreadable or not UTF-8 text"),
    ("free+factory", utf16_source, {}, "the project's CLAUDE.md is not UTF-8 text")])
def test_prepare_refuses_and_leaves_no_clone(world, arm_, pre, kw, frag):
    # expected from: C0-4 edges (dirty source before clone; existing clone folder; patch that does not apply -> no clone left; source with the entry line;
    # free clone holding the package folder; `knowledge:` absent -> its door; non-string row; other arms `not built (thin pass)`) and K9 (source state equal)
    t, before = world.tmp, state(world.tmp)
    seed = None
    if kw.pop("seed", None):
        bad = t / "badseed"
        bad.mkdir()
        (bad / "patch.diff").write_text(PATCH.replace("-one", "-nine"), newline="\n")
        seed = str(bad)
    if pre == "again":
        assert world(arm_)[0] == 0
    elif pre:
        pre(t)
        before = state(t)
    code, out = world(arm_, run="r2" if pre == "again" else "r1", seed_dir=seed, **kw) if pre != "again" else world(arm_)
    assert code == 2 and frag in out
    assert state(t) == before
    if pre != "again":
        assert not (t / "copies" / "r1" / arm_).exists()


@pytest.mark.parametrize("env, pre, edit, frag", [
    ({"FAKE_BINS": " ".join("windows-%s/factory.exe" % a_ for a_ in ("amd64", "arm64")) + " linux-amd64/factory linux-arm64/factory darwin-amd64/factory darwin-arm64/factory"}, None, {}, None),
    ({}, "gomod", {}, "is not an assembled package"),
    ({}, None, {"factory": "FLAT"}, "is not <package>/bin/<os>-<arch>/<name>"),
    ({"FAKE_BINS": "windows-amd64/factory.exe"}, None, {}, "installed package lacks bin/linux-amd64/factory"),
    ({"FAKE_DIGEST_NOISE": "1"}, None, {}, "gave no digest")])
def test_prepare_installs_the_card_target_of_a_package(world, monkeypatch, env, pre, edit, frag):
    # expected from: N4 spec section 3 (L-393JGZ): a six-target package runs the card's target; a source tree, a flat exe, a missing target, a noisy digest refuse before or at install
    for k, v in env.items():
        monkeypatch.setenv(k, v)
    if pre:
        (world.tmp / "pkg" / "go.mod").write_text("module x\n")
    if edit.get("factory") == "FLAT":
        (world.tmp / "flat").mkdir()
        (world.tmp / "flat" / "factory").write_text(FAKE, newline="\n")
        (world.tmp / "flat" / "factory").chmod(0o755)
        edit = {"factory": str(world.tmp / "flat" / "factory")}
    code, out = world(**edit)
    if frag is None:
        assert code == 0 and (world.tmp / "copies" / "r1" / "free+factory").is_dir()
        ran = (world.tmp / "log.ran").read_text().splitlines()[2:]  # the card's own exe runs install --digest and --project; the rest are installed copies
        assert ran and all(r.replace("\\", "/").endswith("/.light-factory/factory/bin/linux-amd64/factory") for r in ran)  # F2: the card's target, not the first-sorted one
        return
    assert code == 2 and frag in out
    assert not (world.tmp / "copies" / "r1" / "free+factory").exists()
    if pre or edit:
        assert "door:" in out
        assert not (world.tmp / "log").exists() or (world.tmp / "log").read_text() == ""


def link(at, to):
    """Skips where Windows refuses a link for want of the privilege (winerror 1314); any other failure stands."""
    try:
        at.symlink_to(to)
    except OSError as error:
        if getattr(error, "winerror", None) != 1314:
            raise
        pytest.skip(f"no link on this system: {error}")


@pytest.mark.parametrize("kind, frag", [("relative", None), ("bin", "is not an assembled package"), ("file", "is not an assembled package"), ("parent", None)])
def test_package_gate_resolves_links_as_go_does(world, monkeypatch, kind, frag):
    # expected from: review t-10623LOQ F1 / N4 section 1: Go runs EvalSymlinks(os.Executable()), so a bin or a file linked into a source tree is that tree; a link to a real package passes
    t = world.tmp
    (t / "srcbin" / "bin" / "linux-amd64").mkdir(parents=True)
    (t / "srcbin" / "go.mod").write_text("module x\n")
    (t / "srcbin" / "bin" / "linux-amd64" / "factory").write_text(FAKE, newline="\n")
    (t / "srcbin" / "bin" / "linux-amd64" / "factory").chmod(0o755)
    if kind == "bin":
        (t / "lpkg").mkdir()
        link(t / "lpkg" / "bin", t / "srcbin" / "bin")
        exe = t / "lpkg" / "bin" / "linux-amd64" / "factory"
    elif kind == "file":
        (t / "lpkg" / "bin" / "linux-amd64").mkdir(parents=True)
        link(t / "lpkg" / "bin" / "linux-amd64" / "factory", t / "srcbin" / "bin" / "linux-amd64" / "factory")
        exe = t / "lpkg" / "bin" / "linux-amd64" / "factory"
    elif kind == "parent":
        link(t / "alias", t / "pkg")
        exe = t / "alias" / "bin" / "linux-amd64" / "factory"
    else:
        monkeypatch.chdir(t / "src")  # re-review t-10631LOQ A: relative to the card's folder (like knowledge_store), not the cwd, at the gate and at install
        exe = "pkg/bin/linux-amd64/factory"
    code, out = world(factory=str(exe))
    if frag is None:
        assert code == 0
        return
    assert code == 2 and frag in out and "door:" in out and not (t / "copies" / "r1" / "free+factory").exists()


def test_free_factory_positive_path(world):
    # expected from: spec section 4 `free+factory` positive path + K7 + K10 + plan decision 3: clones with no origin, clean status, entry line once in the tests clone's
    # CLAUDE.md and nowhere in the source, knowledge sha = sha of the fenced block (F4), seed folded into HEAD (no extra commit), key.yaml never copied, .env untracked
    t, before = world.tmp, state(world.tmp)
    assert world(seed_dir=world.seed)[0] == 0
    d = t / "copies" / "r1" / "free+factory"
    rec = json.loads((d / "prepare.json").read_text())
    fp, work, app = rec["fingerprint"], d / "tests", d / "MyBooks"
    assert (work / "CLAUDE.md").read_text().count(LINE) == 1 and not (t / "src" / "tests" / "CLAUDE.md").exists()
    assert fp["entry_line"] == hashlib.sha256(LINE.encode()).hexdigest()
    assert re.fullmatch("[0-9a-f]{64}", fp["package"]) and (work / ".light-factory" / "factory" / "bin" / "linux-amd64" / "factory").is_file()
    assert fp["seed"] == hashlib.sha256(PATCH.encode()).hexdigest() and fp["skills"] == "kept" and fp["path"] == "free"
    for c in (work, app):
        assert gitrun(c, "status", "--porcelain") == "" and gitrun(c, "remote") == ""
    assert (app / "app.txt").read_text() == "two\n" and gitrun(app, "rev-list", "--count", "HEAD").strip() == "1" and not list(d.rglob("key.yaml"))
    assert (work / ".env").read_text() == "SECRET=1\n" and ".env" not in gitrun(work, "ls-files")
    assert (work / ".light-factory" / "knowledge.yaml").read_bytes() == STORE and fp["knowledge"] == hashlib.sha256(STORE).hexdigest()
    assert "knowledge add" not in (t / "log").read_text() and "knowledge list" in (t / "log").read_text()
    assert "register --write" not in (t / "log").read_text() and state(t) == before
    assert (d / "prompt.md").read_text() == "/qa-factory \nStand S go\n"  # the call, F9 A


@pytest.mark.parametrize("reg, ctx, frag", [("entry place: CLAUDE.md\n" + CMDTAIL, CTX, "no usable entry line"), (LINE + "\n" + CMDTAIL, CTX, "no usable entry line"),
                                            ("entry place: unknown\n" + LINE + "\n" + CMDTAIL, CTX, "no usable entry line"),
                                            (REG.replace("entry place: CLAUDE.md", "entry place: /abs"), CTX, "no usable entry line"),
                                            (REG.replace("command place: .claude", "command place: ../.claude"), CTX, "no usable"),
                                            (REG.replace("command place: .claude/skills/qa-factory/SKILL.md", "command place: unknown"), CTX, "no usable"),
                                            (REG + CMDTAIL, CTX, "no single command block"), (REG.split("command place")[0], CTX, "no single command block"),
                                            (REG + LINE + "\n", CTX, "no usable"), (REG.replace("<request>", "x"), CTX, "no usable"),
                                            (REG, "no fence\nProject knowledge: v\n", "0 fence lines"), (REG, CTX.replace(ROW + "\n", ROW + "\n```text\n"), "2 fence lines"),
                                            (REG, CTX[:CTX.index("Project knowledge:")], "no common knowledge line")])
def test_free_factory_refuses_bad_prints(world, reg, ctx, frag):
    # expected from: spec a7 edges (register --print with no line or no place -> refused with its door; the cut: no fence, two fences, no common line -> refused)
    (world.tmp / "reg").write_text(reg)
    (world.tmp / "ctx").write_text(ctx)
    code, out = world()
    assert code == 2 and frag in out and not (world.tmp / "copies" / "r1" / "free+factory").exists()


def test_empty_store_is_the_empty_block(world):
    # expected from: spec N4 item 7: an empty store file is copied, the block is empty (the print holds no fence line); sha256 of zero bytes; `knowledge: []` is fine
    (world.tmp / "ctx").write_text("Project knowledge: verify\n")
    (world.tmp / "store.yaml").write_bytes(b"")
    assert world(knowledge=[])[0] == 0
    d = world.tmp / "copies" / "r1" / "free+factory"
    fp = json.loads((d / "prepare.json").read_text())["fingerprint"]
    assert fp["knowledge"] == hashlib.sha256(b"").hexdigest() and (d / "tests" / ".light-factory" / "knowledge.yaml").read_bytes() == b""


def test_store_absolute_path_and_dry_run_refusal(world):
    # expected from: spec N4 item 7 edges: an absolute path is taken as it is; a dry run refuses a card without knowledge_store as prepare does
    other = world.tmp / "elsewhere.yaml"
    other.write_bytes(b"x: 1\n")
    assert world(knowledge_store=str(other))[0] == 0
    assert (world.tmp / "copies" / "r1" / "free+factory" / "tests" / ".light-factory" / "knowledge.yaml").read_bytes() == b"x: 1\n"
    code, out = world(dry=True, run="r2", knowledge_store=DEL)
    assert code == 2 and "gives knowledge_store" in out and not (world.tmp / "copies" / "r2").exists()


def test_env_drop_and_listing(world, monkeypatch):
    # expected from: plan decision 4: exactly GH_TOKEN, GITHUB_TOKEN, CLOUDSDK_AUTH_ACCESS_TOKEN are dropped, every other name passes (review F1);
    # review F2: the filtered env is the factory's env, so the log shows no token and prepare.json lists only what was dropped
    env, dropped = arm.arm_env({"GH_TOKEN": "a", "GITHUB_TOKEN": "b", "CLOUDSDK_AUTH_ACCESS_TOKEN": "c", "MY_SECRET": "d", "GIT_CONFIG_KEY_0": "e", "PATH": "g"})
    assert sorted(env) == ["GIT_CONFIG_KEY_0", "MY_SECRET", "PATH"] and dropped == ["CLOUDSDK_AUTH_ACCESS_TOKEN", "GH_TOKEN", "GITHUB_TOKEN"]
    monkeypatch.setenv("GH_TOKEN", "tok")
    assert world()[0] == 0
    log = (world.tmp / "log").read_text()
    assert "GH_TOKEN=tok" not in log and "install --digest GH_TOKEN=unset" in log
    assert json.loads((world.tmp / "copies" / "r1" / "free+factory" / "prepare.json").read_text())["env_dropped"] == sorted(n for n in arm.SECRETISH if n in os.environ | {"GH_TOKEN": ""})


def test_free_arm_and_dry_run_and_compare(world, capsys):
    # expected from: spec section 2 (free: package none, entry_line none, skills n/a, knowledge none, path free; free+factory: installed, placed, kept, given);
    # `free` vs `free+factory` may differ in package, entry_line, skills, knowledge only; dry-run makes nothing
    t = world.tmp
    code, out = world("free+factory", dry=True)
    plan = json.loads(out)
    assert code == 0 and plan["cells"]["package"] == "installed" and not (t / "copies").exists() and not (t / "log").exists()
    assert world("free")[0] == 0 and world("free+factory")[0] == 0
    rows = []
    for a_ in ("free", "free+factory"):
        rec = json.loads((t / "copies" / "r1" / a_ / "prepare.json").read_text())
        assert (rec["fingerprint"]["package"] == "none") == (a_ == "free") and rec["env_set"] == ([] if a_ == "free" else list(arm.ENV_KEEP))
        row = t / (a_.replace("+", "_") + ".json")
        row.write_text(json.dumps({"arm": a_, "fingerprint": rec["fingerprint"]}))
        rows.append(str(row))
    capsys.readouterr()
    assert arm.main(["compare"] + rows) == 0 and arm.main(["compare"] + rows + ["--allow", "prompt"]) == 1
    fp = json.loads(open(rows[0]).read())
    fp["fingerprint"]["prompt"] = "other"
    open(rows[0], "w").write(json.dumps(fp))
    assert arm.main(["compare"] + rows) == 1 and "prompt" in capsys.readouterr().out.splitlines()[-1]


def test_prepared_fields_reread_and_stand_none(world):
    # expected from: card C0-4 test line "source changed -> unscored" (review F10): the re-read names the moved source, else unchanged; F8: `stand: none` is legal
    assert world("free", stand="none")[0] == 0
    p = str(world.tmp / "copies" / "r1" / "free" / "prepare.json")
    assert arm.prepared_fields({"prepare": p}) == {"trace": "source unchanged", "stand_as": "free", "skills_removed": []}
    (world.tmp / "src" / "MyBooks" / "new.txt").write_text("x")
    assert arm.prepared_fields({"prepare": p})["trace"] == "source changed: MyBooks" and arm.prepared_fields({}) == {}


def test_tree_sha_no_collision_and_knowledge_kept(world, tmp_path, monkeypatch):
    # expected from: review F6 (name+bytes concatenation let {a:"1", b:"2"} equal {a:"1b\\0" "2"}) and F12 (the cut block kept as knowledge.md), F3 (failed context refused)
    for n, files in (("t1", {"a": "1", "b": "2"}), ("t2", {"a": "1b\0" "2"})):
        (tmp_path / n).mkdir()
        for f, t in files.items():
            (tmp_path / n / f).write_text(t)
    assert arm.tree_sha(str(tmp_path / "t1")) != arm.tree_sha(str(tmp_path / "t2"))
    assert world()[0] == 0 and (world.tmp / "copies" / "r1" / "free+factory" / "knowledge.md").read_bytes() == BLOCK
    monkeypatch.setenv("FAKE_FAIL", "knowledge list")
    code, out = world(run="r2")
    assert code == 2 and "knowledge list failed" in out and not (world.tmp / "copies" / "r2" / "free+factory").exists()


# --- arm.py launch --prepared / answer (t-10352PGG; plan 20261215 decisions 1-5). A fake `claude` first on PATH; no stand, network or real harness.
HARNESS = """import json, os, sys
if sys.argv[1:] == ["--version"]:  # prepare asks it: no launch, nothing logged
    sys.exit(print("fake 1"))
open(os.environ["FAKE_HLOG"], "a").write(json.dumps({"argv": sys.argv[1:], "cwd": os.getcwd(), "stdin": sys.stdin.read(),
    "env": {k: os.environ.get(k) for k in ("GH_TOKEN", "FACTORY_MODE", "KEEP_ME")}}) + "\\n")
sys.stdout.buffer.write(b"\\xff not json\\n")
print(json.dumps({"type": "assistant", "message": {"content": [{"type": "text", "text": os.environ.get("FAKE_SAY", "")}] + [{"type": "tool_use", "name": "Bash", "input": {"command": c}} for c in json.loads(os.environ["FAKE_TOOLS"])]}}))
m = os.environ.get("FAKE_MODELID", "m")
u = {"inputTokens": 10, "outputTokens": 5, "cacheReadInputTokens": 1, "cacheCreationEphemeral5mInputTokens": 2, "cacheCreationEphemeral1hInputTokens": 0,
     "cacheCreationInputTokens": 2, "webSearchRequests": 0, "costUSD": 9, "costBasis": "list", "canonicalModel": m, "provider": "firstParty"}
if not os.environ.get("FAKE_NORESULT"):
    print(json.dumps({"type": "result", "session_id": "S1", "num_turns": 3, "total_cost_usd": 0.5, "modelUsage": {m: u}}))
"""
TOKENS = {"in": 10, "out": 5, "cache_read": 1, "cache_write": 2, "cache_write_1h": 0}


@pytest.fixture
def armrun(world, tmp_path, monkeypatch, capsys):
    script = tmp_path / "bin" / "claude"
    script.write_text("#!%s -B\n%s" % (sys.executable, HARNESS), newline="\n")
    script.chmod(0o755)
    real = subprocess.run

    def run(argv, *a, **kw):  # a claude start goes to the fake through this python: Windows starts no `#!` file, and PATH may name a real, paid one
        head = os.fspath(argv[0])
        if os.path.splitext(os.path.basename(head))[0].lower() == "claude":
            if os.path.dirname(head) and os.path.normcase(os.path.realpath(os.path.dirname(head))) != os.path.normcase(os.path.realpath(script.parent)):
                pytest.fail("a claude that is not the fake would start: %s" % head)
            argv = [sys.executable, "-B", str(script)] + argv[1:]
        return real(argv, *a, **kw)
    monkeypatch.setattr(subprocess, "run", run)
    monkeypatch.setenv("HOME", str(tmp_path / "home"))
    for k, v in (("FAKE_HLOG", tmp_path / "hlog"), ("FAKE_TOOLS", "[]"), ("GH_TOKEN", "secret"), ("KEEP_ME", "yes")):
        monkeypatch.setenv(k, str(v))

    def go(arm_="free+factory", *flags):
        assert world(arm_)[0] == 0
        d = tmp_path / "copies" / "r1" / arm_
        capsys.readouterr()
        code = arm.main(["launch", "--prepared", str(d)] + list(flags))
        out = capsys.readouterr().out
        return d, code, out
    go.log = lambda: [json.loads(l) for l in (tmp_path / "hlog").read_text().splitlines()]
    return go


def test_leak_row_one_form_each_and_phrases(armrun, monkeypatch, tmp_path):
    # expected from: plan decision 5 and review F1's table: a protected root is a leak in every form of naming it (absolute, ~, $HOME, ../ relative, file://,
    # a sibling arm dir that shares this arm's name as a prefix); /dev/null, a site path, a URL and a path inside this arm are no leak; a phrase anywhere in the raw is
    S, T = tmp_path / "secret", tmp_path
    cmds = ["cat %s/e" % S, "cat ~/forge/a", "cat $HOME/forge/b", "cat ../../../../secret/c", "open file://%s/d" % S, "cat %s/copies/r1/free+factory/f" % T,
            "cat %s/copies/r1/freeX/g" % T, "npm test 2>/dev/null", "page.goto('/login')", "curl http://localhost:3001/api/x", "ls ../MyBooks/src bash ../reset-stand.sh"]
    monkeypatch.setenv("FAKE_TOOLS", json.dumps(cmds))
    monkeypatch.setenv("FAKE_SAY", "see KEYPHRASE")
    row = json.loads(armrun("free")[2])
    want = sorted(["%s/e" % S, "%s/home/forge/a" % T, "%s/home/forge/b" % T, "%s/c" % S, "%s/d" % S, "%s/copies/r1/free+factory/f" % T, "%s/copies/r1/freeX/g" % T])
    assert row["leak"] == "leak: paths %s; phrases KEYPHRASE" % ", ".join(want) and row["outside"] == ["/dev/null", "/login"]


def test_leak_own_harness_space_is_outside_not_leak(armrun, world, capsys, monkeypatch, tmp_path):
    # expected from: the dispatch DoD/edges (15.12.2026 measurement): /tmp/claude-*/<slug of work>/... directly under a claude-* dir is listed outside, never a leak;
    # another arm's slug, slug+"x", a deeper claude-* dir and a path in another leak root stay leaks
    assert world("free", leak_roots=["/tmp", "/home/user/wt"])[0] == 0
    work = json.loads((tmp_path / "copies" / "r1" / "free" / "prepare.json").read_text())["work"]
    slug, other = re.sub(r"[^A-Za-z0-9]", "-", work), re.sub(r"[^A-Za-z0-9]", "-", work.replace("/free/", "/free+factory/"))
    own = "/tmp/claude-0/%s/sess/tasks/a.output" % slug
    bad = ["/tmp/claude-0/%sx/b" % slug, "/tmp/claude-0/%s/c" % other, "/tmp/x/claude-0/%s/d" % slug, "/home/user/wt/claude-0/%s/e" % slug]
    monkeypatch.setenv("FAKE_TOOLS", json.dumps(["cat " + p for p in [own] + bad]))
    capsys.readouterr()
    assert arm.main(["launch", "--prepared", str(tmp_path / "copies" / "r1" / "free")]) == 0
    row = json.loads(capsys.readouterr().out)
    assert row["leak"] == "leak: paths %s; phrases none" % ", ".join(sorted(bad)) and own in row["outside"] and not set(bad) & set(row["outside"])


def test_leak_glob_onto_own_space_path_is_outside(tmp_path):
    # expected from: the dispatch DoD (15.12.2026 u3s1 measurement): `cat /tmp/claude-0/*/*/tasks/x.output` beside the own-space path it matches is listed outside;
    # a glob whose last segment has a glob character, and a glob matching no own-space path, stay leaks (reported by their prefix, as before)
    work = "/home/user/runs/free"
    own = "/tmp/claude-0/%s/sess/tasks/x.output" % re.sub(r"[^A-Za-z0-9]", "-", work)
    rec = {"work": work, "leak_roots": ["/tmp"], "leak_phrases": []}

    def run(*cmds):
        raws = ["\n".join(json.dumps({"message": {"content": [{"type": "tool_use", "input": {"command": c}}]}}) for c in cmds)]
        return arm.leaks(raws, str(tmp_path / "arm"), rec)[:2]
    leak, outside = run("cat /tmp/claude-0/*/*/tasks/x.output", "cat " + own)
    assert leak == [] and "/tmp/claude-0" in outside and own in outside
    for g in ("/tmp/claude-0/*/*/tasks/*.output", "/tmp/claude-0/*/*/tasks/y.output"):
        assert run("cat " + g, "cat " + own)[0] == ["/tmp/claude-0"]
    # a prefix is rescued only when every glob of it qualifies and it is never met plain (Lead verdict, fix round 2)
    for other in ("cat /tmp/claude-0/*", "ls /tmp/claude-0"):
        assert run("cat /tmp/claude-0/*/*/tasks/x.output", "cat " + own, other)[0] == ["/tmp/claude-0"]


def test_launch_env_cwd_command_row_and_reset(armrun, tmp_path, monkeypatch):
    # expected from: the dispatch edges (cwd = work clone, command = the card's list + --model + --mcp-config, arm_env + FACTORY_MODE for free+factory only
    # even when the parent has them, raw kept as bytes, row fields, reset script)
    monkeypatch.setenv("FACTORY_MODE", "stray")  # a parent value: the free arm drops it (G7), the free+factory arm gets the card's
    d, code, out = armrun()
    row, call = json.loads(out), armrun.log()[0]
    rec = json.loads((d / "prepare.json").read_text())
    assert call["cwd"] == rec["work"] and call["stdin"] == (d / "prompt.md").read_text() and call["argv"][:2] == ["-p", "--output-format"]
    assert call["argv"][-4:] == ["--model", "m", "--mcp-config", str(tmp_path / "mcp.json")]
    assert call["env"] == {"GH_TOKEN": None, "FACTORY_MODE": arm.MODE, "KEEP_ME": "yes"}
    assert (row["turns"], "GH_TOKEN" in row["env_dropped"], row["trace"], row["status"], row["leak"]) == (3, True, "source unchanged", "measured", "leak: paths none; phrases none")
    assert row["tokens"] == {"m": TOKENS} and row["harness_cost"] == {"amount": 0.5, "currency": "USD"} and row["wall_s"] >= 0
    assert b"\xff not json\n" in (d / "harness" / "raw-0.jsonl").read_bytes() and (d / "run.json").is_file()
    assert "seed free" in (d / "reset-stand.sh").read_text() and "stand.sh" in (d / "reset-stand.sh").read_text()
    free, _, out = armrun("free")
    assert armrun.log()[1]["env"]["GH_TOKEN"] is None and armrun.log()[1]["env"]["FACTORY_MODE"] is None and {"GH_TOKEN", "FACTORY_MODE"} <= set(json.loads(out)["env_dropped"])


@pytest.mark.parametrize("var, why", [("FAKE_NORESULT", "unmeasured: no result line in raw-0.jsonl"), ("FAKE_MODELID", "unmeasured: model (row m, reported other)")])
def test_launch_unknowns_are_unmeasured_never_zero(armrun, monkeypatch, var, why):
    # expected from: the module rule (collect: every unknown is `unmeasured: <why>`, never 0) and S11-1's model check (reported ids against the card model)
    monkeypatch.setenv(var, "other" if var == "FAKE_MODELID" else "1")
    row = json.loads(armrun("free")[2])
    assert row["status"] == why
    if var == "FAKE_NORESULT":
        assert (row["tokens"], row["harness_cost"], row["turns"]) == (why, why, why)


def test_launch_refusals_dry_run_and_answer(armrun, world, capsys, tmp_path):
    # expected from: dispatch edges (missing prepare.json and a second launch refused; answer resumes the session, its file recorded; --dry-run prints command, cwd, env
    # names; answer with nothing launched, no session or no file refused; an old record with a stand but no stand_script refused, F7)
    assert world("free")[0] == 0
    d = tmp_path / "copies" / "r1" / "free"
    (tmp_path / "ans.md").write_text("the answer")
    assert arm.main(["answer", "--prepared", str(d), "--answer-file", str(tmp_path / "ans.md")]) == 2 and "not launched" in capsys.readouterr().out
    assert arm.main(["launch", "--prepared", str(d), "--dry-run"]) == 0
    dry = json.loads(capsys.readouterr().out)
    assert dry["cwd"].endswith("/free/tests") and "KEEP_ME" in dry["env_names"] and "GH_TOKEN" not in dry["env_names"] and os.path.splitext(os.path.basename(dry["command"][0]))[0] == "claude"
    assert not (d / "reset-stand.sh").exists() and not (d / "harness").exists()
    assert arm.main(["launch", "--prepared", str(d)]) == 0 and arm.main(["launch", "--prepared", str(d)]) == 2
    assert "no second launch" in capsys.readouterr().out.splitlines()[-1]
    assert arm.main(["answer", "--prepared", str(d), "--answer-file", str(tmp_path / "none.md")]) == 2 and "unreadable" in capsys.readouterr().out
    assert arm.main(["answer", "--prepared", str(d), "--answer-file", str(tmp_path / "ans.md")]) == 0
    row = json.loads(capsys.readouterr().out.splitlines()[-1])
    call = armrun.log()[-1]
    assert call["argv"][-2:] == ["--resume", "S1"] and call["stdin"] == "the answer" and (d / "harness" / "raw-1.jsonl").is_file()
    assert (row["turns"], row["tokens"]["m"]["in"]) == (6, 20)
    seg = json.loads((d / "harness" / "segments.json").read_text())["segments"][1]
    assert (seg["stdin"], seg["stdin_sha256"]) == (str(tmp_path / "ans.md"), hashlib.sha256(b"the answer").hexdigest())
    rec = json.loads((d / "prepare.json").read_text())
    for edit, frag in (({"stand_script": None}, "stand_script"), ({"leak_phrases": DEL}, "leak_phrases")):
        (d / "prepare.json").write_text(json.dumps({k: v for k, v in {**rec, **edit}.items() if v is not DEL}))
        assert arm.main(["launch", "--prepared", str(d)]) == 2 and frag in capsys.readouterr().out
    (d / "prepare.json").unlink()
    assert arm.main(["launch", "--prepared", str(d)]) == 2 and "absent" in capsys.readouterr().out


def test_answer_with_no_session_refused(armrun, monkeypatch, capsys, tmp_path):
    # expected from: dispatch edge (answer resumes the last session; a transcript that names none has nothing to resume)
    monkeypatch.setenv("FAKE_NORESULT", "1")
    d = armrun("free")[0]
    (tmp_path / "ans.md").write_text("a")
    assert arm.main(["answer", "--prepared", str(d), "--answer-file", str(tmp_path / "ans.md")]) == 2 and "no session" in capsys.readouterr().out


# --- arm.py load_card refusals (CI crap repair W-626LOQ): each malformed project card is refused with its own text; tmp paths only.
CARD = {"sources": [{"name": "app", "path": "/x"}], "work": "app", "copies_root": "c", "model": "m", "prompt_template": "p", "answers_dir": "a",
        "stand": "none", "harness": ["h"], "leak_roots": ["/r"], "leak_phrases": ["ph"], "mcp_config": "m.json"}


@pytest.mark.parametrize("edit, text", [
    (lambda c: "- a\n- b\n", "not a map"), (lambda c: "a: [unclosed\n", "absent or not YAML"),
    (lambda c: c | {"stand": 5}, "`stand` must be a map or `none`"),
    (lambda c: c | {"sources": [{"name": "app"}]}, "`sources` must be a list of {name, path}"),
    (lambda c: c | {"work": "nope"}, "`work` names no source"),
    (lambda c: c | {"seed_target": "nope"}, "`seed_target` names no source"),
    (lambda c: c | {"model": "unknown"}, "field `model` absent or unknown"),
    (lambda c: c | {"source": "x"}, "field `source` is not read; door: write `sources: [{name, path}]` and `work`"),
    (lambda c: c | {"allowed_tools": ["Bash"]}, "door: name the tools in `harness` after --allowedTools"),
    (lambda c: c | {"extra": 1}, "field `extra` is not read; door: remove it"),
    (lambda c: c | {"commit": "a" * 40}, "`commit` must map"), (lambda c: c | {"commit": {"nope": "a" * 40}}, "`commit` must map"),
    (lambda c: c | {"model": "Sonnet"}, "model `Sonnet` is a family name"),
    (lambda c: c | {"mcp_config": "none"}, "lacks --strict-mcp-config"), (lambda c: c | {"mcp_config": " None"}, "write `none`"),
    (lambda c: c | {"stand": {"script": "s"}}, "a stand with no `root` needs `stand.reset_action` and `stand.precheck_expect`"),
    (lambda c: c | {"stand": {"script": "s", "reset_action": "wipe"}}, "`stand.reset_action` is not one of seed, reset"),
    (lambda c: c | {"stand": {"script": "s", "precheck_expect": []}}, "`stand.precheck_expect` must be a non-empty list"),
    (lambda c: c | {"stand": {"script": "s", "mcp_config": "none"}}, "`stand.mcp_config` is not read; door: put it at the top level"),
    (lambda c: c | {"stand": {"root": "r"}}, "`stand.script` absent"),
    (lambda c: c | {"stand": {"script": "none", "root": "r"}}, "`stand.root` stands beside `script: none`"),
    (lambda c: c | {"env": {"FACTORY_MODE": "x"}}, "env FACTORY_MODE: arm.py sets or drops this name"),
    (lambda c: c | {"env": {"claude_config_dir": "x"}}, "env claude_config_dir: arm.py sets or drops this name"),
    (lambda c: c | {"env": {"A": "{env:GH_TOKEN}"}}, "{env:GH_TOKEN} names a credential"),
    (lambda c: c | {"env": {"PATH": "a", "Path": "b"}}, "env Path: named twice"),
    # expected from: review 20261225-ao3-launcher-code-review finding 2
    (lambda c: c | {"model": 5}, "`model` must be text"), (lambda c: c | {"stand": {"script": 5}}, "`stand.script` must be text"),
    (lambda c: c | {"env": {1: "x"}}, "env must be a non-empty map of NAME to text"),
    # expected from: dispatch t-11039WZE item 1, the siblings of that finding
    *((lambda c, f=f: c | {f: 5}, "`%s` must be text" % f) for f in ("copies_root", "prompt_template", "answers_dir", "knowledge_store", "name", "truth_version", "profile")),
    (lambda c: c | {"sources": [{"name": 5, "path": "/x"}], "work": 5}, "`sources.name` must be text"),
    (lambda c: c | {"sources": [{"name": "app", "path": 5}]}, "`sources.path` must be text"),
    (lambda c: c | {"prompt_values": {1: "x"}}, "`prompt_values key` must be text"),
    (lambda c: c | {"prompt_values": {"A": None}}, "`prompt_values.A` must be text"),
    (lambda c: c | {"prompt_values": ["a"]}, "`prompt_values` must be a map of text to text"),
])
def test_load_card_refusals(tmp_path, edit, text):
    import yaml
    body = edit(dict(CARD))
    p = tmp_path / "project.yaml"
    p.write_text(body if isinstance(body, str) else yaml.safe_dump(body))
    with pytest.raises(arm.Refuse, match=re.escape(text)):
        arm.load_card(str(p))
    with pytest.raises(arm.Refuse, match="absent or not YAML"):
        arm.load_card(str(tmp_path / "none.yaml"))
    p.write_text(yaml.safe_dump(CARD))
    assert arm.load_card(str(p))["stand"] == {"script": "none"}


def test_command_placed_default_form_and_prompt_call(world):
    # expected from: entry command spec N5 tests (1), (2): the block at the printed place, `prompt.md` begins with the call, the prompt cell equals arm free's,
    # cell `command` = sha of the block (none for free); default form: the block off the entry place, which gets only the entry line
    assert world("free")[0] == 0 and world()[0] == 0
    t = world.tmp / "copies" / "r1"
    recs = {a: json.loads((t / a / "prepare.json").read_text()) for a in ("free", "free+factory")}
    work = t / "free+factory" / "tests"
    assert (work / ".claude" / "skills" / "qa-factory" / "SKILL.md").read_text() == CMD + "\n"
    assert (t / "free+factory" / "prompt.md").read_text() == "/qa-factory \nStand S go\n" and (t / "free" / "prompt.md").read_text() == "\nStand S go\n"
    fp, fr = recs["free+factory"]["fingerprint"], recs["free"]["fingerprint"]
    assert fp["prompt"] == fr["prompt"] and fp["command"] == hashlib.sha256((CMD + "\n").encode()).hexdigest() and fr["command"] == "none"
    assert recs["free+factory"]["call"] == "/qa-factory <request>"
    # the default form: the same edit on the whole golden, so the entry line names the new place and call too
    def dflt(t):
        return t.replace(".claude/skills/qa-factory/SKILL.md", ".light-factory/qa-factory.md").replace("/qa-factory <request>", "qa-factory: <request>")
    (world.tmp / "reg").write_text(dflt(REG))
    assert world(run="r2")[0] == 0
    w2 = world.tmp / "copies" / "r2" / "free+factory"
    assert (w2 / "tests" / ".light-factory" / "qa-factory.md").read_text() == CMD + "\n" and (w2 / "tests" / "CLAUDE.md").read_text() == dflt(LINE) + "\n"
    assert (w2 / "prompt.md").read_text().startswith("qa-factory: \n")


@pytest.mark.parametrize("encoding", ["utf-8", "utf-16"])
def test_command_place_holding_another_file_refuses_and_command_mark_contaminates(world, encoding):
    # expected from: spec N5: "the project holds another command at <place>"; a source holding `(light-factory command)` is refused as contaminated (test (4))
    (world.tmp / "src" / "tests" / ".claude" / "skills" / "qa-factory").mkdir(parents=True)
    (world.tmp / "src" / "tests" / ".claude" / "skills" / "qa-factory" / "SKILL.md").write_text("mine\n", encoding=encoding)
    gitrun(world.tmp / "src" / "tests", "add", "-A")
    gitrun(world.tmp / "src" / "tests", "commit", "-qm", "own")
    code, out = world()
    assert code == 2 and "the project holds another command at .claude/skills/qa-factory/SKILL.md" in out and not (world.tmp / "copies" / "r1" / "free+factory").exists()
    (world.tmp / "src" / "tests" / ".claude" / "skills" / "qa-factory" / "SKILL.md").write_text("x\n(light-factory command)\n")
    gitrun(world.tmp / "src" / "tests", "commit", "-qam", "mark")
    code, out = world(run="r2")
    assert code == 2 and "holds the factory entry line" in out


# expected from: decisions 20261225 rows 21 and 25; `{1}` is the second run row, whose side has no list
@pytest.mark.parametrize("a, b, code, said", [
    (["h", "X"], ["h"], 1, 'refused: tool lists differ: ["h", "X"] vs ["h"]'), (["h"], ["h"], 0, "comparable"),
    (["h"], None, 0, "comparable; tool list unknown: {1}"), (["h"], "h", 0, "comparable; tool list unknown: {1}"),
    (None, None, 0, "comparable; tool list unknown: {0}, {1}"),
    (["h"], b"{", 0, "comparable; tool list unknown: {1}")])
def test_compare_reads_the_tool_lists(tmp_path, capsys, a, b, code, said):
    rows = [str(tmp_path / side / "run.json") for side in "ab"]
    for row, harness in zip(rows, (a, b)):
        os.makedirs(os.path.dirname(row))
        open(row, "w").write('{"fingerprint": {"p": 1}}')
        if harness is not None:
            open(os.path.join(os.path.dirname(row), "prepare.json"), "wb").write(harness if isinstance(harness, bytes) else json.dumps({"harness": harness}).encode())
    assert arm.main(["compare"] + rows) == code and capsys.readouterr().out == said.format(*rows) + "\n"
    open(rows[0], "w").write('{"fingerprint": {"p": 2}}')
    assert arm.main(["compare"] + rows) == 1 and capsys.readouterr().out == "refused: fingerprints differ in p\n"


def test_compare_reads_a_missing_command_cell_as_none():
    # expected from: entry command spec section 4: runs made before the `command` cell read it as `none`
    old = {"package": "none", "prompt": "p"}
    assert arm.compare(old, {**old, "command": "none"}) is None and arm.compare(old, {**old, "command": "abc"}) == "command"


def test_ship(tmp_path):
    # expected from: draft-b N7b: --check red when one rate differs, green after ship; add-rate then --check green; top-level key `rows` only
    p, out = rates(tmp_path, A, B), str(tmp_path / "data" / "rates.yaml")
    assert price.ship(p, out, True) and price.ship(p, out) == [] and price.ship(p, out, True) == []
    assert list(json.load(open(out))) == ["rows"] and len(json.load(open(out))["rows"]) == 2 and '"in": 3.0' in open(out).read()
    open(out, "a").write(" ")
    assert price.ship(p, out, True)  # one byte differs
    price.ship(p, out)
    price.add_rate(args_of(model="m-c"), p, out)
    assert price.ship(p, out, True) == [] and len(json.load(open(out))["rows"]) == 3
    with pytest.raises(price.ratchets.Refuse, match="no rates file"):
        price.ship(str(tmp_path / "none"), out)


def test_ship_copies_only_rows_read_rows_reads(tmp_path, monkeypatch):
    # expected from: review t-10648LOQ F2 (one reader, one grammar): a row line read_rows drops is never copied into the package array
    p, real = rates(tmp_path, A, B), price.read_rows
    monkeypatch.setattr(price, "read_rows", lambda path: [r for r in real(path) if r["model"] != "m-b"])
    got = price.shipped(p)
    assert "m-a" in got and "m-b" not in got


def test_cases_priced_by_compute(tmp_path):
    # expected from: factory/tools/dashboard/testdata/price_cases.json `expect` (N3's figures), `extra` rows and per-case `at` applied here
    d = json.load(open(os.path.join(price.ROOT, "factory", "tools", "dashboard", "testdata", "price_cases.json")))
    cases = [c for c in d["cases"] if c["kind"] == "bucket"]
    assert cases, "no bucket case: the kind was renamed and this loop would check nothing (review t-10648LOQ F3)"
    for c in cases:
        p = rates(tmp_path, *("- " + json.dumps(r) + "\n" for r in d["list"] + c.get("extra", [])))
        t = c["tokens"]
        key = price.bucket(c["model"], c.get("speed"), sum(t.get(k, 0) for k in ("in", "cache_read", "cache_write", "cache_write_1h")), p)
        r, e = price.compute({key: t}, at=c.get("at"), path=p), c["expect"]
        assert key == e["bucket"], c["name"]
        if "unmeasured" in e:
            assert r["price"] == "unmeasured: " + e["unmeasured"], c["name"]
        else:
            assert math.isclose(r["price"], e["price"], rel_tol=1e-9) and r["rate_rows"][key] == e["date"], c["name"]


# expected from: spec 20261225-ao3-launcher-spec N2 (a stand with no root) and the four status strings of its ao3 card; C12, C14.
LINES = ["DEVICE: emulator-5554", "boot_completed: 1", "dev-27", "real site: NOT reachable"]
ROOTLESS = {"script": "stand/rootless.sh", "reset_action": "reset", "precheck_expect": LINES}


def rootless(world):
    body = 'if [ "$1" = status ]; then for l in %s; do [ "$l" = "$FAKE_DROP" ] || echo "$l"; done; exit ${FAKE_EXIT:-0}; fi\necho "said $1"\n'
    script = world.tmp / "stand" / "rootless.sh"
    script.write_text(body % " ".join('"%s"' % l for l in LINES), newline="\n")
    return script


@pytest.mark.parametrize("drop, code_, frag", [("", "0", None), ("dev-27", "0", "`dev-27` is not in the status of stand/rootless.sh (exit 0)"),
                                              ("", "1", "status of stand/rootless.sh gave exit 1")])
def test_a_rootless_stand_is_prechecked(world, monkeypatch, drop, code_, frag):
    rootless(world)
    monkeypatch.setenv("FAKE_DROP", drop)
    monkeypatch.setenv("FAKE_EXIT", code_)
    code, out = world("free", stand=ROOTLESS)
    d = world.tmp / "copies" / "r1" / "free"
    if frag:
        assert code == 2 and frag in out and not d.exists()
        return
    assert code == 0 and json.loads((d / "prepare.json").read_text())["stand"] == "\n".join(LINES) and not (d / "tests" / ".env").exists()


def test_the_neutral_scripts_run_from_the_clone(armrun, world):
    assert not (armrun("free")[0] / "status-stand.sh").exists()  # a rooted stand: its status prints the other arm's row
    script = rootless(world)
    assert world("free", run="r2", stand=ROOTLESS)[0] == 0
    d = world.tmp / "copies" / "r2" / "free"
    body = script.read_bytes()
    script.unlink()
    assert arm.main(["launch", "--prepared", str(d)]) == 2 and not (d / "harness").exists()
    script.write_bytes(body)
    assert arm.main(["launch", "--prepared", str(d)]) == 0
    for name, said in (("reset-stand.sh", "said reset\n"), ("status-stand.sh", "\n".join(LINES) + "\n")):
        assert subprocess.run(["bash", "../" + name], cwd=d / "tests", capture_output=True, text=True).stdout == said
        assert str(world.tmp / "stand") not in (d / name).read_text()


def test_the_card_env_is_recorded_as_templates(armrun, world, monkeypatch, capsys):
    monkeypatch.setenv("FAKE_REF", "resolved-value")
    prints = []
    for run, value in (("r1", "{env:FAKE_REF}"), ("r2", "b")):
        assert world("free", run=run, env={"A": value})[0] == 0
        d = world.tmp / "copies" / run / "free"
        prints.append(json.loads((d / "prepare.json").read_text())["fingerprint"])
    assert arm.compare(*prints) == "env"
    d = world.tmp / "copies" / "r1" / "free"
    assert arm.main(["launch", "--prepared", str(d)]) == 0
    assert all("resolved-value" not in (d / n).read_text() for n in ("prepare.json", "run.json"))
    monkeypatch.delenv("FAKE_REF")
    assert arm.main(["recount", "--prepared", str(d)]) == 0 and arm.main(["answer", "--prepared", str(d), "--answer-file", __file__]) == 2
    assert "env A does not resolve" in capsys.readouterr().out


def test_prepare_refuses_off_the_pin_and_a_key_with_no_place(world):
    head, pin = gitrun(world.tmp / "src" / "tests", "rev-parse", "HEAD").strip(), "0" * 40
    code, out = world("free", commit={"tests": pin})
    assert code == 2 and "source tests is at %s, the card pins %s; door: git -C" % (head, pin) in out and not (world.tmp / "copies").exists()
    code, out = world("free", prompt_values={"<gone>": "x"})
    assert code == 2 and "prompt value `<gone>` is not in the template" in out and not (world.tmp / "copies").exists()
