# card: B4
"""Tables for measure/tools/price.py (card B4, revised by B12). Each row ends with `expected from:`. Rates are fixtures."""
import os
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


def rates(tmp_path, *rows):
    p = tmp_path / "rates.yaml"
    p.write_text("# header\n" + "".join(rows), encoding="utf-8")
    return str(p)


@pytest.mark.parametrize("harness, agree, price_", [
    (18.05, "yes", 18.0), (18.5, "no", None), (None, "one source", 18.0),
    ({"amount": 18.0, "currency": "EUR"}, "not comparable: currency", 18.0)])
def test_two_sources(tmp_path, harness, agree, price_):
    # expected from: B4 Delivers: tolerance = 1M x 0.5 x 10^-1 per kind (in, out written with 1 decimal) = 0.10;
    # tokens x rate = 3.0 + 15.0 = 18.0; beyond -> range from/to + finding; no figure -> one source, label.
    r = price.compute({"m-a": T}, harness, path=rates(tmp_path, A))
    assert r["agree"] == agree and r.get("price") == price_
    if agree == "no":
        assert (r["from"], r["to"]) == (18.0, 18.5) and "m-a" in r["finding"] and "from 18.0 to 18.5" in price.show(r)
    if agree == "one source":
        assert "unchecked -- one source" in price.show(r) and "tariff 2026-01-01" in price.show(r)


def test_per_model_and_at(tmp_path):
    # expected from: B4 edges (priced per model; --at picks the row dated on or before); m-b = 1 + 5 = 6.
    p = rates(tmp_path, A, B, A2)
    assert price.compute({"m-a": T, "m-b": T}, at="2026-03-01", path=p)["price"] == 24.0
    r = price.compute({"m-a": T}, path=p)
    assert r["price"] == 21.0 and r["rate_rows"] == {"m-a": "2026-06-01"}


@pytest.mark.parametrize("toks, rows, why", [
    ({"m-a-2026": T}, [A], "no rate for m-a-2026"), ({"m-a": {"in": 1, "out": 1, "cache_read": 0}}, [A], "token field cache_write"),
    ({"mixed:m-a,m-b": T}, [A, B], "mixed models"), ({"m-a": T}, [], "no rate"),
    ({"m-a@fast": T}, [A], "no rate for m-a@fast"), ({"m-a": dict(T, cache_write_1h=5)}, [A], "cache_write_1h"),
    ({"m-a": T, "m-b": T}, [A, EUR], "refused, mixed currency")])
def test_unmeasured(tmp_path, toks, rows, why):
    # expected from: B4 K2 and edges (never 0, never a partial total; exact model id, prefix is no match; one rate never
    # prices another model's tokens; mixed currency refused naming rows); B12 (ii) (a bucket or a 1h write with no row).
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
    assert price.compute({"m-a>200000": dict(T, cache_write_1h=M)}, path=p)["price"] == 24.0


def test_writer_and_ratchet(tmp_path):
    # expected from: B4 K6, Delivers: add-rate refuses a row equal in model + tariff_date; check red on an edited or
    # removed row, green on an appended one.
    p = rates(tmp_path, A)
    ns = price.argparse.Namespace
    args = ns(model="m-a", out="1", cache_read="1", cache_write="1", cache_write_1h=None, currency="USD",
              tariff_date="2026-01-01", source="s", basis="list_price", speed=None, prompt_over=None)
    setattr(args, "in", "1")
    with pytest.raises(SystemExit):
        price.add_rate(args, p)
    git = lambda *x: subprocess.run(["git", "-C", str(tmp_path), "-c", "user.name=t", "-c", "user.email=t@t", *x], check=True, capture_output=True)  # noqa: E731
    git("init", "-q"), git("add", "-A"), git("commit", "-q", "--no-verify", "-m", "x")
    args.tariff_date = "2026-07-01"
    price.add_rate(args, p)
    assert price.check("HEAD", p) == []
    open(p, "w").write("# header\n" + A.replace("15.0", "16.0"))
    assert price.check("HEAD", p) == [A.rstrip()]
