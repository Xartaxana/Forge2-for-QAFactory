# card: B4
"""Price is a forge metric (B4, revised by B12): tokens x dated rate row per model, checked against the harness figure.

price.py add-rate --model M --in N --out N --cache-read N --cache-write N --currency C --tariff-date D --source S
          [--basis list_price] [--cache-write-1h N] [--speed fast] [--prompt-over N]   (the ONE writer, append-only)
price.py check --base <ref>      every rate row at <ref> is byte-identical at head (CI job `rates`)
price.py --run <folder> [--at D]  price per agent, stage, story (factory journal.jsonl copy) and per run row
Never an invented rate: no row -> `unmeasured`, never 0, never a partial total."""
import argparse
import json
import os
import re
import subprocess
import sys
from decimal import Decimal

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
RATES = os.path.join(ROOT, "measure", "rates.yaml")
KINDS = ("in", "out", "cache_read", "cache_write", "cache_write_1h")
UNCHECKED = "unchecked -- one source"


def read_rows(path):
    """Rows with the written decimals of each rate (the tolerance is computed from them, no constant)."""
    if not os.path.isfile(path):
        return None
    rows = []
    for line in open(path, encoding="utf-8").read().splitlines():
        if not line.strip() or line.lstrip().startswith("#"):
            continue
        row = json.loads(line.strip()[1:])  # `- {JSON object}`: JSON syntax, valid YAML, no PyYAML
        row["_d"] = {k: len(m.group(1) or "") for k in KINDS
                     for m in [re.search(r'"%s": *-?\d+(?:\.(\d+))?' % k, line)] if m}
        rows.append(row)
    return rows


def row_id(model, speed, over):
    return model + ("@" + speed if speed != "standard" else "") + (">%d" % over if over else "")


def row_key(r):
    return row_id(r["model"], r.get("speed", "standard"), r.get("prompt_over"))


def bucket(model, speed="standard", prompt_tokens=0, path=RATES):
    """The id of the rate bucket one usage belongs to; exact model match, the tier by the rows' own prompt_over."""
    speed = speed or "standard"
    overs = sorted({r["prompt_over"] for r in read_rows(path) or [] if r["model"] == model
                    and r.get("speed", "standard") == speed and r.get("prompt_over")})
    hit = [t for t in overs if prompt_tokens > t]
    return row_id(model, speed, hit[-1] if hit else None)


def pick(rows, key, at):
    ok = [r for r in rows if row_key(r) == key and (not at or str(r["tariff_date"]) <= at)]
    return max(ok, key=lambda r: str(r["tariff_date"])) if ok else None


def unmeasured(why):
    return {"price": "unmeasured: " + why}


def compute(tokens_by_model, harness_cost=None, at=None, path=RATES):
    """tokens_by_model: {bucket id (a model id for plain use): {in, out, cache_read, cache_write[, cache_write_1h]}}.
    harness_cost: number or {amount, currency}. Returns price | from/to, currency, rate_rows, agree, finding."""
    rows = read_rows(path)
    if rows is None:
        return unmeasured("no rates file")
    used, total, tol = {}, Decimal(0), Decimal(0)
    for key, tok in tokens_by_model.items():
        if str(key).startswith("mixed:"):  # a total reported for several models: one rate never prices another's tokens
            return unmeasured("mixed models")
        row = pick(rows, key, at)
        if row is None:
            return unmeasured("no rate for " + key)
        for k in KINDS:
            n = (tok or {}).get(k)
            if n is None and k != "cache_write_1h":
                return unmeasured("token field %s of %s" % (k, key))
            if not n:
                continue
            if row.get(k) is None:
                return unmeasured("no rate for %s (%s)" % (key, k))
            total += Decimal(str(row[k])) * n / 10**6
            tol += Decimal(n) / 10**6 * Decimal("0.5") * Decimal(10) ** -row["_d"].get(k, 0)
        used[key] = row
    cur = {r["currency"] for r in used.values()}
    if len(cur) > 1:
        return unmeasured("refused, mixed currency in " + ", ".join("%s(%s)" % (k, r["currency"]) for k, r in used.items()))
    out = {"currency": cur.pop(), "rate_rows": {k: str(r["tariff_date"]) for k, r in used.items()}}
    h = harness_cost if isinstance(harness_cost, dict) else {"amount": harness_cost, "currency": out["currency"]}
    if h.get("amount") is None:
        return dict(out, price=float(total), agree="one source", label=UNCHECKED)
    if h.get("currency") != out["currency"]:
        return dict(out, price=float(total), agree="not comparable: currency",
                    finding="harness_cost in %s, rates in %s" % (h.get("currency"), out["currency"]))
    if abs(total - Decimal(str(h["amount"]))) <= tol:
        return dict(out, price=float(total), agree="yes")
    lo, hi = sorted((float(total), float(h["amount"])))
    return dict(out, agree="no", **{"from": lo, "to": hi},
                finding="tokens x rate %s vs harness %s over %s" % (float(total), h["amount"], ", ".join(used)))


def show(res):
    """Every printed price names its tariff date; a disagreement prints the range, never one figure."""
    if "rate_rows" not in res:
        return res["price"]
    dates = sorted(set(res["rate_rows"].values()))
    d = "tariff " + (dates[0] if len(dates) == 1 else dates[0] + ".." + dates[-1])
    amount = "from %s to %s" % (res["from"], res["to"]) if "from" in res else str(res["price"])
    return "%s %s (%s; %s)" % (amount, res["currency"], d, res.get("label") or "agree: " + res["agree"])


def add_rate(a, path=RATES):
    rows = read_rows(path) or []
    key = row_id(a.model, a.speed or "standard", a.prompt_over)
    if any(row_key(r) == key and str(r["tariff_date"]) == a.tariff_date for r in rows):
        sys.exit("refused: a row for %s with tariff_date %s exists; rows are never edited" % (key, a.tariff_date))
    parts = {'"model"': json.dumps(a.model)}
    for k in KINDS:
        v = getattr(a, k)
        if v is not None:
            Decimal(v)  # a bad number raises before anything is written
            parts['"%s"' % k] = v
    parts.update({'"currency"': json.dumps(a.currency), '"tariff_date"': json.dumps(a.tariff_date),
                  '"source"': json.dumps(a.source), '"basis"': json.dumps(a.basis)})
    if a.speed:
        parts['"speed"'] = json.dumps(a.speed)
    if a.prompt_over:
        parts['"prompt_over"'] = str(a.prompt_over)
    with open(path, "a", encoding="utf-8") as f:
        f.write("- {" + ", ".join("%s: %s" % kv for kv in parts.items()) + "}\n")


def check(base, path=RATES):
    cwd = os.path.dirname(path)
    git = subprocess.run(["git", "-C", cwd, "show", "%s:./%s" % (base, os.path.basename(path))], capture_output=True)
    if git.returncode:
        return []  # no file at the base: nothing to protect
    head = open(path, "rb").read().splitlines() if os.path.isfile(path) else []
    return [x.decode() for x in git.stdout.splitlines() if x.strip() and not x.startswith(b"#") and x not in head]


def journal_groups(folder):
    """Launch events of the factory story journal copied into the run folder, tokens per model per group."""
    groups = {"agent": {}, "stage": {}, "story": {}}
    for dirpath, _, names in os.walk(folder):
        for line in (l for n in names if n == "journal.jsonl" for l in open(os.path.join(dirpath, n), encoding="utf-8")):
            e = json.loads(line)
            if e.get("event", "launch") != "launch":
                continue
            for g in groups:
                tot = groups[g].setdefault(e.get(g), {}).setdefault(e.get("model"), dict.fromkeys(KINDS[:4], 0))
                for k in KINDS[:4]:
                    v = (e.get("tokens") or {}).get(k)
                    tot[k] = None if v is None or tot[k] is None else tot[k] + v
    return groups


def run_report(folder, at=None):
    lines = []
    for g, items in journal_groups(folder).items():
        lines += ["%s %s: %s" % (g, k, show(compute(v, at=at))) for k, v in sorted(items.items(), key=str)]
    p = os.path.join(folder, "runs.jsonl")
    for i, line in enumerate(open(p, encoding="utf-8") if os.path.isfile(p) else []):
        r = json.loads(line)
        lines.append("run %d: %s" % (i, show(compute(r.get("tokens") or {}, r.get("harness_cost"), at))))
    return lines


def main(argv):
    p = argparse.ArgumentParser(prog="price.py")
    p.add_argument("--run")
    p.add_argument("--at")
    sub = p.add_subparsers(dest="cmd")
    sub.add_parser("check").add_argument("--base", required=True)
    s = sub.add_parser("add-rate")
    for k in ("model", "currency", "tariff_date", "source") + KINDS[:4]:
        s.add_argument("--" + k.replace("_", "-"), dest=k, required=True)
    s.add_argument("--cache-write-1h", dest="cache_write_1h")
    s.add_argument("--basis", default="list_price")
    s.add_argument("--speed", choices=("standard", "fast"))
    s.add_argument("--prompt-over", type=int, dest="prompt_over")
    a = p.parse_args(argv)
    if a.cmd == "add-rate":
        add_rate(a)
    elif a.cmd == "check":
        bad = check(a.base)
        print("\n".join("rate row changed or removed: " + b for b in bad) or "rates: append-only holds")
        return 1 if bad else 0
    elif a.run:
        print("\n".join(run_report(a.run, a.at)))
    else:
        p.print_help()
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
