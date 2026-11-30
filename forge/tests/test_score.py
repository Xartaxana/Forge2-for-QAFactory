# card: B4
"""Tables for measure/tools/price.py (card B4, revised by B12). Each row ends with `expected from:`. Rates are fixtures."""
import math
import os
import re
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "measure", "tools"))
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
    ({"m-a": dict(T, **{"in": "9"})}, [A], "token field in of m-a"), ({"m-a": dict(T, **{"in": 1e6})}, [A], "token field in")])
def test_unmeasured(tmp_path, toks, rows, why):
    # expected from: B4 K2 and edges (never 0, never a partial total; exact model id, prefix is no match; one rate never
    # prices another model's tokens; mixed currency refused naming rows); B12 (ii) (a bucket or a 1h write with no row);
    # AR-27/AR-28: an unknown or non-count token field is never read as zero.
    r = price.compute(toks, path=rates(tmp_path, *rows))
    assert r["price"].startswith("unmeasured: ") and why in r["price"]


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
             source="s", basis="list_price", speed=None, prompt_over=None, **{"in": "1"})
    return price.argparse.Namespace(**dict(a, **kw))


def test_writer_and_ratchet(tmp_path):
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
    assert price.check("HEAD", p) == [A.rstrip()]
    os.remove(p)
    assert price.check("HEAD", p) == [A.rstrip()]


@pytest.mark.parametrize("field, bad", [("in", v) for v in (".5", "3.", "+3", "1_000", "NaN", "-3", "1.5E-1", "", "٣", "３")] + [
    ("tariff_date", "2026-6-1"), ("tariff_date", "2026-02-30"), ("tariff_date", "20260601"), ("prompt_over", 0), ("prompt_over", -5),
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
    (ADD, False, 0, ""), (ADD[:4] + ["-3"] + ADD[5:], False, 2, "refused: --in '-3'"),
    (["--run", "RUN", "--at", "2026-02-01"], False, 0, "agent a: 36.0 USD (tariff 2026-01-01; unchecked -- one source)"),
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
    assert price.main([str(tmp_path / "run") if x == "RUN" else x for x in argv]) == code
    out = capsys.readouterr().out
    assert frag in out
    if argv == ADD:
        assert price.read_rows(p)[-1]["model"] == "m-new"
