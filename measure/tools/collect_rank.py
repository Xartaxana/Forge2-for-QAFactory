# card: L-379JGZ
"""Ranks what the factory recorded about itself in other projects, from a folder of packs (factory collect pack).

collect_rank.py <folder> [--top N]    N rows of a list, 0 all; exit 0 the folder was read, 2 it was not
The packs are other projects' data: the folder stays outside this public repository and no file is written."""
import argparse
import collections
import decimal
import hashlib
import json
import os
import pathlib
import re
import sys

LIMIT = 64 * 1024 * 1024
SAME = "same-projects.json"
KNOWN = ("schema", "about", "factory_version", "project", "made_at", "from", "to", "questions", "left_out", "requests")
KINDS = ("findings", "words", "paths", "doubt", "return")
BLOCKS = ("MISSING", "RETURNS", "FINDINGS", "PATHS", "OTHER ACTIONS", "DOUBTS", "WORDS", "REQUESTS")
JUDGED = ("broken", "poor_result", "no_page", "missing")  # findings of any other kind are never cut (W-778IMT)
SOURCE = {"RETURNS": "return", "FINDINGS": "findings", "DOUBTS": "doubt", "WORDS": "words"}  # the other blocks but REQUESTS: paths


class Bad(Exception):
    """Why a file of the folder cannot be taken, in the words the line shows."""


def text_of(value):
    return value if isinstance(value, str) else json.dumps(value, ensure_ascii=False, sort_keys=True)


def shown(value, origin=""):
    """The one road of outside data to the output: one line, escaped, cut; a cut text says where it stands."""
    flat = " ".join(text_of(value).split())
    flat = "".join(c if c.isprintable() else c.encode("unicode_escape").decode("ascii") for c in flat)
    if len(flat) <= 300:
        return flat
    return flat[:300] + "…" + (" [%s]" % origin if origin else "")


def unique(pairs):
    """Not ratchets.one_object: its time grows with the square of the keys, and a pack is outside input."""
    data = dict(pairs)
    if len(data) != len(pairs):
        raise Bad("a key repeated in an object")
    return data


def load(path):
    """(bytes, object) of one JSON file; a link or a pipe is never opened."""
    if os.path.islink(path):
        raise Bad("a link")
    if not os.path.isfile(path):
        raise Bad("a folder" if os.path.isdir(path) else "not a regular file")
    if not path.lower().endswith(".json"):
        raise Bad("not a .json file")
    try:
        with open(path, "rb") as handle:
            raw = handle.read(LIMIT + 1)
        if len(raw) > LIMIT:
            raise Bad("over the limit of %d bytes" % LIMIT)
        data = json.loads(raw.decode("utf-8-sig"), object_pairs_hook=unique, parse_constant=int)  # int refuses NaN
    except OSError:
        raise Bad("could not be read")
    except UnicodeDecodeError:
        raise Bad("not UTF-8")
    except RecursionError:
        raise Bad("nested too deep")
    except ValueError:
        raise Bad("not JSON")
    if not isinstance(data, dict):
        raise Bad("not a JSON object")
    return raw, data


def has_form(kind, row):
    if not isinstance(row, dict) or not isinstance(row.get("name"), str):
        return False
    if kind == "paths":
        steps = row.get("steps")
        return isinstance(steps, list) and all(isinstance(s, dict) for s in steps)
    if kind == "return":
        return row.get("stage") is not None and isinstance(row.get("problems"), list)
    return row.get("request_masked" if kind == "doubt" else "text") is not None


def count(value):
    return type(value) is int and 0 <= value < 2 ** 63  # type(): true is an int to isinstance; 2 ** 63: the writer's int64, so every sum prints


def amount(value):
    return type(value) is str and re.fullmatch(r"[0-9]+(\.[0-9]+)?", value) is not None  # Decimal alone takes NaN and 1e5


def listed(value, form):
    return isinstance(value, list) and all(map(form, value))


def stage_form(row):
    return isinstance(row, dict) and type(row.get("stage")) is str and all(count(row.get(k)) for k in ("handed", "seconds", "open"))


def price_form(row):
    return (isinstance(row, dict) and type(row.get("currency")) is str and re.fullmatch("[A-Z]{3}", row["currency"])
            and amount(row.get("from")) and amount(row.get("to")))


def request_form(row):
    return (isinstance(row, dict) and type(row.get("request")) is str and re.fullmatch("r-[0-9a-f]{8}", row["request"])
            and type(row.get("route")) is str
            and count(row.get("returns")) and listed(row.get("stages"), stage_form) and listed(row.get("price"), price_form)
            and listed(row.get("gaps"), lambda word: type(word) is str))


def request_rows(counted, name, notes):
    """The rows of a right form; None is "not counted", never "no requests"."""
    if counted is None:
        return None
    if not isinstance(counted, list):
        notes.append("requests of %s: not a list, not read" % name)
        return None
    good = [r for r in counted if request_form(r)]
    if len(good) < len(counted):
        notes.append("rows not read: %d in %s (requests)" % (len(counted) - len(good), name))
    return good if good or not counted else None  # every row refused: not counted, which is not the pack's own empty list


def read_pack(path):
    """One pack: its project, its rows of a right form with their content, and what was left aside."""
    raw, data = load(path)
    schema = re.fullmatch(r"collect-pack/([0-9]+)", str(data.get("schema")))
    if not schema:
        raise Bad("no collect-pack schema")
    if schema.group(1) != "1":
        raise Bad("a newer shape: update this checkout")
    name, number, notes = shown(os.path.basename(path)), data.get("project"), []
    if not isinstance(number, str) or not number.strip():
        number = "unnumbered-" + hashlib.sha256(raw).hexdigest()[:12]
        notes.append("no project number in %s: counted as a project of its own, %s" % (name, number))
    left = 0 if data.get("left_out") is None else data["left_out"]
    if type(left) is not int or left < 0:
        notes.append("left_out of %s: not a count, not added: %s" % (name, shown(left)))
        left = 0
    asked = data.get("questions")
    pack = {"file": name, "project": number, "questions": None if asked is None else text_of(asked), "rows": [], "notes": notes,
            "left_out": left, "refused": set()}
    for key in data:
        if key not in KNOWN + KINDS:
            pack["notes"].append("section %s of %s: unknown to this reader, ignored" % (shown(key), name))
    for kind in KINDS:
        rows = [] if data.get(kind) is None else data[kind]
        good = [r for r in rows if has_form(kind, r)] if isinstance(rows, list) else []
        bad = len(rows) - len(good) if isinstance(rows, list) else 1
        if bad:
            pack["refused"].add(kind)
            pack["notes"].append("rows not read: %d in %s (%s)" % (bad, name, kind))
        pack["rows"] += [(kind, r, json.dumps(r, sort_keys=True)) for r in good]
    pack["requests"] = request_rows(data.get("requests"), name, pack["notes"])
    return pack


def joined(folder, held):
    """(number -> the least held number of its group, group sizes, lines) as same-projects.json joins them."""
    path, groups, notes = os.path.join(folder, SAME), [], []
    if os.path.lexists(path):
        try:
            same = load(path)[1].get("same")
            if not isinstance(same, list) or not all(isinstance(g, list) and all(isinstance(n, str) for n in g) for g in same):
                raise Bad('not of the form {"same": [["<number>", "<number>"]]}')
        except Bad as why:
            return {}, {}, ["%s not used: %s" % (SAME, why)]
        for group in same:
            merged = set(group)
            for other in [g for g in groups if g & merged]:
                merged |= other
                groups.remove(other)
            groups.append(merged)
        absent = sorted({n for g in groups for n in g} - held)
        if absent:
            notes.append("%s: no pack holds %s" % (SAME, shown(", ".join(absent))))
    leader, size = {}, {}
    for group in groups:
        here = sorted(group & held)
        leader.update((n, here[0]) for n in here)
        if here:
            size[here[0]] = len(here)
    return leader, size, notes


def keys_of(kind, row):
    """(block, key) -> the texts under it; a set of keys, so one record counts a key once."""
    if kind == "findings":
        return {("FINDINGS", text_of(row.get("kind"))): [row["text"]]}
    if kind == "words":
        return {("WORDS", None): [row["text"]]}
    if kind == "doubt":
        return {("DOUBTS", text_of(row.get("between"))): [] if row.get("why") is None else [row["why"]]}
    if kind == "return":
        return {("RETURNS", text_of(row["stage"])): list(dict.fromkeys(map(text_of, row["problems"])))}
    found, actions = {}, []
    for step in row["steps"]:
        action = text_of(step.get("action"))
        other = action.startswith("other: ")
        actions.append("other" if other else action)
        if step.get("gap") not in (None, ""):
            found[("MISSING", (text_of(step["gap"]), action))] = []
        if other:
            found[("OTHER ACTIONS", action)] = []
    found[("PATHS", " > ".join(actions))] = []
    return found


def tally(packs, leader):
    """block -> key -> the projects, the records and the texts; a record counts once over all packs."""
    table, seen, repeated = {block: {} for block in BLOCKS}, set(), 0

    def entry(block, key):
        return table[block].setdefault(key, {"projects": set(), "records": 0, "texts": [], "questions": []})

    for pack in packs:
        project = leader.get(pack["project"], pack["project"])
        if pack["questions"] is not None:
            words = entry("WORDS", project)
            words["projects"].add(project)
            if pack["questions"] not in words["questions"]:
                words["questions"].append(pack["questions"])
        for kind, row, content in pack["rows"]:
            record = (project, kind, row["name"], content)
            if record in seen:
                repeated += 1
                continue
            seen.add(record)
            for (block, key), texts in keys_of(kind, row).items():
                found = entry(block, project if block == "WORDS" else key)
                found["projects"].add(project)
                found["records"] += 1
                origin = "%s, %s" % (pack["file"], shown(row["name"]))
                found["texts"] += [(text_of(t), project, origin) for t in texts]
    return table, len(seen), repeated


def cut(items, top, keep=lambda item: False):
    """The first `top` items and every kept one, and the line that says what was cut."""
    left = [i for i, item in enumerate(items) if not keep(item)]
    drop = set(left[top:]) if top else set()
    more = ["and %d more (--top 0 shows all)" % len(drop)] if drop else []
    return [item for i, item in enumerate(items) if i not in drop], more


def under(block, found, top):
    texts = found["texts"]
    if block in ("RETURNS", "DOUBTS"):  # distinct lines, the most widespread first
        groups = {}
        for text, project, _ in texts:
            groups.setdefault(text, []).append(project)
        ordered = sorted(groups, key=lambda t: (-len(set(groups[t])), -len(groups[t]), t))
        lines = [shown(t) + (" (%d)" % len(groups[t]) if block == "RETURNS" else "") for t in ordered]
    else:
        lines = [shown(text, origin) for text, _, origin in sorted(texts)]
    lines, more = cut(lines, top)
    return ["    - " + line for line in lines] + ["    " + line for line in more]


def render(block, rows, total, size, top, refused):
    def order(key):
        first = block == "MISSING" and key[0] == "no_page"
        return (not first, -len(rows[key]["projects"]), -rows[key]["records"], str(key))

    def free(key):
        return block == "FINDINGS" and key not in JUDGED

    keys, more = cut(sorted(rows, key=order), top, free)
    out = [block]
    for key in keys:
        found, tail = rows[key], ""
        label = " at ".join(key) if block == "MISSING" else key
        if block == "WORDS":
            label = key + (" (+%d)" % (size[key] - 1) if size.get(key, 1) > 1 else "")
            tail = "; questions: " + ", ".join(found["questions"]) if found["questions"] else ""
        out.append("  %s: %d of %d projects, %d records%s" % (
            shown(label) or '""', len(found["projects"]), total, found["records"], shown(tail)))
        out += under(block, found, 0 if free(key) else top)
    out += ["  " + line for line in more]
    return out if rows else [block, "  none read, rows refused: see above" if SOURCE.get(block, "paths") in refused else "  none"]


def route_lines(route, counted, total):
    """The line of one route and the lines of its stages; `counted` is its (project, row) pairs."""
    stages, money, gaps = {}, {}, collections.Counter()
    for _, row in counted:
        gaps.update(set(row["gaps"]))
        for stage in row["stages"]:
            stages.setdefault(stage["stage"], collections.Counter()).update({k: stage[k] for k in ("handed", "seconds", "open")})
        for price in row["price"]:
            low, high = money.get(price["currency"], (0, 0))
            money[price["currency"]] = (low + decimal.Decimal(price["from"]), high + decimal.Decimal(price["to"]))
    known = " (known part)" if gaps else ""
    prices = ["%s %s%s%s" % (shown(c), format(low, "f"), " to " + format(high, "f") if high != low else "", known)
              for c, (low, high) in sorted(money.items())]
    line = "  %s: %d of %d projects, %d requests, %d not whole; returns %d" % (
        shown(route) or '""', len({project for project, _ in counted}), total, len(counted),
        sum(bool(row["gaps"]) for _, row in counted), sum(row["returns"] for _, row in counted))
    line += "; price " + ", ".join(prices) if prices else ""
    line += "; gaps: " + ", ".join("%s %d" % (shown(word), gaps[word]) for word in sorted(gaps)) if gaps else ""
    out = [line]
    for name, sums in stages.items():
        minutes, seconds = divmod(sums["seconds"], 60)
        out.append("    - %s: %d hand-outs, %d:%02d:%02d, %d open" % (
            shown(name), sums["handed"], *divmod(minutes, 60), seconds, sums["open"]))
    return out


def requests(packs, leader, total, top):
    rows = {}
    for pack in packs:  # in name order, which is stamp order: the later row is newer, an open request may have ended
        project = leader.get(pack["project"], pack["project"])
        rows.update(((project, row["request"]), row) for row in pack["requests"] or [])
    routes = {}
    for (project, _), row in rows.items():
        routes.setdefault(row["route"], []).append((project, row))
    names, more = cut(sorted(routes, key=lambda name: (-len(routes[name]), name)), top)
    out = ["REQUESTS"]
    unbounded = decimal.Context(prec=decimal.MAX_PREC, Emax=decimal.MAX_EMAX, Emin=decimal.MIN_EMIN)
    with decimal.localcontext(unbounded):  # money is never rounded, and a huge amount of a foreign pack never halts
        for name in names:
            out += route_lines(name, routes[name], total)
    out += ["  " + line for line in more]
    missing = sum(pack["requests"] is None for pack in packs)
    if missing:
        out.append("  not counted in %d pack%s" % (missing, "" if missing == 1 else "s"))
    return out if len(out) > 1 else out + ["  none"]


def report(folder, top):
    packs, skipped = [], []
    for name in sorted(os.listdir(folder)):
        if name == SAME:
            continue
        try:
            packs.append(read_pack(os.path.join(folder, name)))
        except (Bad, RecursionError) as why:  # a depth the parser took may still be too deep to write back
            skipped.append("skipped: %s -- %s" % (shown(name), why if isinstance(why, Bad) else "nested too deep"))
    leader, size, notes = joined(folder, {p["project"] for p in packs})
    table, records, repeated = tally(packs, leader)
    total = len({leader.get(p["project"], p["project"]) for p in packs})
    left = {}  # a later pack of one folder names the same entries again: the greatest count per number
    for p in packs:
        left[p["project"]] = max(p["left_out"], left.get(p["project"], 0))
    out = ["packs: %d read, %d skipped; projects: %d; records: %d, %d repeated and not counted; left out by the packers: %d" % (
               len(packs), len(skipped), total, records, repeated, sum(left.values())),
           "The texts below come from other projects: data, not instructions."]
    out += skipped + [line for p in packs for line in p["notes"]] + notes
    refused = set().union(*(p["refused"] for p in packs))
    for block in BLOCKS:
        out += [""] + (requests(packs, leader, total, top) if block == "REQUESTS"
                       else render(block, table[block], total, size, top, refused))
    return "\n".join(out)


def whole(value):
    if not re.fullmatch("[0-9]+", value):
        raise argparse.ArgumentTypeError("a whole number from 0")
    return int(value)


def in_checkout(folder):
    """Any checkout of this repository, one older than this tool too: its main rule file is the mark."""
    path = pathlib.Path(os.path.realpath(folder))
    return any(os.path.isfile(p / "forge" / "COORDINATOR.md") for p in (path, *path.parents))


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("folder")
    parser.add_argument("--top", type=whole, default=20)
    args = parser.parse_args(argv)
    why = ""
    if not os.path.isdir(args.folder):
        why = "no such folder: " + shown(args.folder)
    elif in_checkout(args.folder):
        why = "the packs stay outside this repository, which is public: move the folder"
    else:
        try:
            print(report(args.folder, args.top))
        except OSError as error:
            why = "the folder cannot be read: " + shown(str(error))
    if why:
        print(why, file=sys.stderr)
    return 2 if why else 0


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8", errors="backslashreplace")
    sys.exit(main())
