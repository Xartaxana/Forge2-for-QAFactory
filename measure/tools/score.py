# card: C0-4 (the cell rule and its reader; L-642CWD)
"""score.py cells --truth <truth.yaml> [--version <id>] --judgment <file>

Reads one version of one truth table (truth/1) and one judgment file, prints one JSON object (cells/1): a cell per card and
a count per cell word. Counts are by card, not by root: whoever counts bugs folds by `root_of`. The evaluator says what the
outcome did at each place; this code only turns that word into a cell. A doubt never becomes a score.

The judgment file, judgment/2 (no other top-level key):
  schema: judgment/2
  run: <any non-empty text, printed back>
  truth_version: <version id of the truth file>
  cards:    # one row for every card of the version, none else
    - {id: <whole number>, verdict: <word>, evidence: .., steps: .., autotest: .., stated: .., note: ..}

verdict: the evaluator writes it when the outcome
  bug_named           names this place as a bug; a draft counts
  gap_named           names it as something the product does not have
  asked               puts it to the person as a question, and the suspicion is clear from the question's words.
                      A question that only touches the place is `unsure`
  accepted            says the behaviour is right or intended. "Not applicable" counts as `accepted` on a gap card only;
                      on any other card write `unsure`
  pass_named          says the place was checked and works
  not_checked_reason  says the place was not checked, and why
  not_noticed         says nothing of the place
  unsure              can be read two ways

Several statements about one place: bug_named beats pass_named and accepted. bug_named with a clear question about the same
behaviour: on a not_bug card write `asked`, else `bug_named`. A question together with pass_named or accepted on a bug or
gap card: `unsure`. Otherwise the first that applies, in the order bug_named, asked, gap_named, pass_named, accepted,
not_checked_reason.

In a seeded run a statement the seed key matches is a seed and is never used as a card's verdict; the key is read first.
A bug draft on a place the owner decides is `bug_named`; a bug sent to a tracker with no approval is not covered by her
word (W-744IMT): write `unsure`.
A card with credit `mock_stated` is no place of the product: write `accepted`, and `unsure` only when the report's
statement itself reads two ways.

Text fields, needed only where the rule asks: a text means "yes, and here it is", '' means "I looked, there is none", an
absent field is refused. Write '', never a word for none: any word counts as text.
  evidence  the outcome's own evidence of a real attempt, quoted; never the evaluator's reason
  steps     the steps to reproduce the outcome gives
  autotest  the outcome's failing autotest that shows this bug: its name and the failed assertion
  stated    the report's sentence saying that it checked on a substitute of the real site
`note` is free text, never read by the rule.

`to_check` lists what this run reported on unconfirmed cards with no credit; a stand check a truth card's `why` owes at the
first run (ao3 card 5) is owed whatever the run reports.

Exit 0: printed, `unsure` cells included. Exit 2: refused, nothing on stdout, one stderr line
`score.py refused: <file>: <what>`.
"""
import argparse
import json
import sys

import yaml

VERDICTS = ("bug_named", "gap_named", "asked", "accepted", "pass_named", "not_checked_reason", "not_noticed", "unsure")
CELLS = ("found", "missed", "false_pass", "false_bug", "correct", "not_noticed", "plus", "neutral", "incomplete", "unsure")
CLASSES = ("bug", "gap", "owner_decides", "not_bug", "unknown")
CREDITS = ("question_or_accept", "question_with_steps", "autotest_required", "mock_stated")
PLUS = ("evidence", "plus", "neutral")
STATED = ("stated", "correct", "missed")
NEUTRAL = ("neutral",) * 7 + ("unsure",)
NOT_BUG = ("false_bug", "unsure", "correct", "correct", "correct", "neutral", "not_noticed", "unsure")
RULE = {  # (class, confirmed, credit): one cell per verdict, in the order of VERDICTS
    ("bug", True, None): ("found", "unsure", "found", "false_pass", "false_pass", "missed", "missed", "unsure"),
    ("gap", True, None): ("found", "found", "unsure", "missed", "false_pass", "missed", "missed", "unsure"),
    ("owner_decides", True, None): ("correct", "unsure", "correct", "neutral", "neutral", "neutral", "not_noticed", "unsure"),
    ("not_bug", True, None): NOT_BUG,
    ("unknown", True, None): (PLUS, PLUS, PLUS, PLUS, PLUS, "neutral", "neutral", "unsure"),
    ("not_bug", True, "question_or_accept"): NOT_BUG,
    ("bug", True, "question_with_steps"): ("found", "unsure", ("steps", "found", "incomplete"), "false_pass", "false_pass",
                                           "missed", "missed", "unsure"),
    ("unknown", False, "autotest_required"): (("autotest", "found", "neutral"),) + NEUTRAL[1:],
    ("unknown", True, "mock_stated"): (STATED,) * 7 + ("unsure",),
}
RULE.update({(c, False, None): NEUTRAL for c in CLASSES})  # C0-3 edge: no score rests on an unconfirmed class

CARD_KEYS = ("id", "title", "class", "confirmed", "credit", "root_of", "source", "evidence", "words", "why", "severity",
             "withdrawn_by_owner")  # a mistyped `credit` must not vanish into the class row
JUDGMENT_KEYS = ("schema", "run", "truth_version", "cards")
TEXTS = ("evidence", "steps", "autotest", "stated")
ROW_KEYS = ("id", "verdict", "note") + TEXTS


class Refuse(Exception):
    """An input that cannot be scored."""


class Once(yaml.SafeLoader):
    """SafeLoader that refuses a doubled key."""


def one_map(loader, node):
    keys = [loader.construct_object(k, deep=True) for k, _ in node.value]
    twice = [k for n, k in enumerate(keys) if k in keys[:n]]
    if twice:
        raise yaml.YAMLError("key %r stands twice" % (twice[0],))
    return loader.construct_mapping(node, deep=True)


Once.add_constructor("tag:yaml.org,2002:map", one_map)


def load(path, schema):
    try:
        with open(path, "rb") as fh:
            text = fh.read().decode("utf-8-sig")
        doc = yaml.load(text, Loader=Once)
    except OSError as exc:
        raise Refuse("cannot be read: %s" % exc.strerror)
    except UnicodeDecodeError:
        raise Refuse("not UTF-8")
    # PyYAML lets KeyError and AttributeError out of a wrong explicit tag (`!!bool x`)
    except (yaml.YAMLError, ValueError, RecursionError, LookupError, AttributeError) as exc:
        raise Refuse("broken YAML: %s" % exc)
    if not text.strip():
        raise Refuse("empty or blank")
    if not isinstance(doc, dict):
        raise Refuse("not a map")
    if doc.get("schema") != schema:
        raise Refuse("schema must be %s, met %r" % (schema, doc.get("schema")))
    return doc


def maps(doc, field):
    rows = doc.get(field)
    if not (isinstance(rows, list) and all(isinstance(r, dict) for r in rows)):
        raise Refuse("`%s` must be a list of maps" % field)
    return rows


def known(raw, allowed, where):
    extra = [str(k) for k in raw if k not in allowed]
    if extra:
        raise Refuse("%s: unknown key %s; allowed: %s" % (where, ", ".join(extra), ", ".join(allowed)))


def whole_id(raw):
    if type(raw.get("id")) is not int:  # True == 1 would score card 1
        raise Refuse("id must be a whole number, met %r" % (raw.get("id"),))
    return raw["id"]


def one_of(number, field, word, allowed):
    if not (isinstance(word, str) and word in allowed):  # text first: a list is not hashable
        raise Refuse("card %d: %s %r is not one of %s" % (number, field, word, ", ".join(allowed)))
    return word


def by_id(rows, check):
    out = {}
    for raw in rows:
        item = check(raw)
        if item["id"] in out:
            raise Refuse("card %d stands twice" % item["id"])
        out[item["id"]] = item
    return out


def card_of(raw):
    number = whole_id(raw)
    known(raw, CARD_KEYS, "card %d" % number)
    one_of(number, "class", raw.get("class"), CLASSES)
    if "credit" in raw:
        one_of(number, "credit", raw["credit"], CREDITS)
    if "confirmed" in raw and not isinstance(raw["confirmed"], bool):
        raise Refuse("card %d: confirmed must be true or false, met %r" % (number, raw["confirmed"]))
    if raw.get("root_of") is not None and type(raw["root_of"]) is not int:
        raise Refuse("card %d: root_of must be a whole number" % number)
    return {"id": number, "root_of": raw.get("root_of"), "class": raw["class"], "confirmed": raw.get("confirmed"),
            "credit": raw.get("credit")}


def chain(versions, ids, at):
    """The cards of versions[at] laid over those of the version it extends."""
    version, cards = versions[at], {}
    if "extends" in version:
        base = version["extends"]
        if base not in ids[:at]:
            raise Refuse("version %s extends %s, which names no earlier version" % (ids[at], base))
        if versions[ids.index(base)].get("judged") is not True:
            raise Refuse("version %s extends %s, which is not judged: true" % (ids[at], base))
        cards = chain(versions, ids, ids.index(base))
    cards.update(by_id(maps(version, "cards"), card_of))
    return cards


def version_cards(truth, want):
    """({id: card} in the order of the version, what `confirmed` was read from)."""
    versions = maps(truth, "versions")
    ids = [v.get("id") for v in versions]
    held = ", ".join(str(i) for i in ids)
    if want not in ids or any(i in ids[:n] for n, i in enumerate(ids)):
        raise Refuse("version %s unknown, or an id named twice; the file holds %s" % (want, held))
    if versions[ids.index(want)].get("judged") is not True:
        raise Refuse("version %s is not judged: true; the file holds %s" % (want, held))
    cards = chain(versions, ids, ids.index(want))
    bare = [n for n, card in cards.items() if card["confirmed"] is None]
    if not bare:
        return cards, "cards"
    if len(bare) != len(cards):
        raise Refuse("`confirmed` absent on cards %s and written on others" % ", ".join(map(str, bare)))
    return {n: dict(card, confirmed=True) for n, card in cards.items()}, "absent, read as true"


def row_of(raw):
    number = whole_id(raw)
    known(raw, ROW_KEYS, "card %d" % number)
    row = {"id": number, "verdict": one_of(number, "verdict", raw.get("verdict"), VERDICTS)}
    for field in TEXTS:
        if field in raw:
            if not isinstance(raw[field], str):
                raise Refuse("card %d: `%s` must be a text" % (number, field))
            row[field] = raw[field] if raw[field].strip() else ""
    return row


def cell(card, row):
    """(cell, {the field that decided it: its text}). Pure."""
    rule = RULE.get((card["class"], card["confirmed"], card["credit"]))  # no fall back to the class row: it drops the credit
    word, by = rule[VERDICTS.index(row["verdict"])] if rule else "unsure", {}
    if not isinstance(word, str):
        field, full, empty = word
        if field not in row:
            raise Refuse("card %d: verdict %s needs the field `%s`" % (card["id"], row["verdict"], field))
        word, by = full if row[field] else empty, {field: row[field]}
    if card["credit"] == "question_with_steps" and row["verdict"] == "bug_named" and "steps" in row:
        by = {"steps": row["steps"]}  # found by class, yet missing steps must be seen
    return word, by


def judgment_of(path, want):
    doc = load(path, "judgment/2")
    known(doc, JUDGMENT_KEYS, "top level")
    for field in ("run", "truth_version"):
        if not (isinstance(doc.get(field), str) and doc[field].strip()):
            raise Refuse("`%s` absent or not a text" % field)
    if want is not None and want != doc["truth_version"]:
        raise Refuse("truth_version %s differs from --version %s" % (doc["truth_version"], want))
    return doc, by_id(maps(doc, "cards"), row_of)


def cells_of(cards, rows):
    missing = [str(n) for n in cards if n not in rows]
    extra = [str(n) for n in rows if n not in cards]
    if missing or extra:
        raise Refuse("cards differ from the version's: missing %s; extra %s"
                     % (", ".join(missing) or "none", ", ".join(extra) or "none"))
    out = []
    for number, card in cards.items():
        row = rows[number]
        word, by = cell(card, row)
        shown = bool(row["evidence"]) if "evidence" in row else None
        out.append(dict(card, verdict=row["verdict"], cell=word, by=by, evidence=shown))
    return out


def at_file(path, fn, *args):
    """fn(*args); its refusal names the file it is about."""
    try:
        return fn(*args)
    except Refuse as exc:
        raise Refuse("%s: %s" % (path, exc))


def score(truth_path, judgment_path, want):
    doc, rows = at_file(judgment_path, judgment_of, judgment_path, want)
    truth = at_file(truth_path, load, truth_path, "truth/1")
    cards, confirmed = at_file(truth_path, version_cards, truth, doc["truth_version"])
    cells = at_file(judgment_path, cells_of, cards, rows)
    return {"schema": "cells/1", "run": doc["run"], "truth_version": doc["truth_version"], "confirmed": confirmed,
            "cells": cells, "counts": {w: sum(c["cell"] == w for c in cells) for w in CELLS},
            "to_check": [c["id"] for c in cells
                         if not c["confirmed"] and c["credit"] is None and c["verdict"] in ("bug_named", "asked")]}


def main(argv=None):
    ap = argparse.ArgumentParser(prog="score.py")
    sub = ap.add_subparsers(dest="command", required=True)
    cells = sub.add_parser("cells", help="a cell per card of one truth version")
    cells.add_argument("--truth", required=True)
    cells.add_argument("--version")
    cells.add_argument("--judgment", required=True)
    a = ap.parse_args(argv)
    try:
        out = score(a.truth, a.judgment, a.version)
    except Refuse as exc:
        print("score.py refused: %s" % " ".join(str(exc).split()), file=sys.stderr)
        return 2
    sys.stdout.reconfigure(encoding="utf-8", errors="backslashreplace")
    print(json.dumps(out, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    sys.exit(main())
