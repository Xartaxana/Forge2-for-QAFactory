# card: B15
"""The carry ledger checker (card B15): every thing of the old factory and forge has a row with a verdict.

carry.py [--root D] freeze <ledger> --source-root DIR   write the freeze block from `git ls-tree` of the source commit
carry.py [--root D] check [--base REF] [--final]        the CI row `carry`: a decision exists for every thing (never fidelity)
carry.py [--root D] rows --card X [--for critic] [--handback FILE]
                                                        the carry line of card X's dispatch; refuses when X is blocked
Exit: 0 green, 1 red or refused (each miss named), 2 cannot judge (folder absent, not UTF-8, BOM, unknown base).
Not in this part (decomposable): late, dropped, waiting, unplaced, themes, `same as`, deferred card, --source-root headings.
"""
import argparse
import fnmatch
import json
import os
import re
import subprocess
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import ratchets  # noqa: E402
import refs  # noqa: E402
import words  # noqa: E402
import worklist  # noqa: E402

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
DIR = "forge/specs/recon/carry"
COLS = ["id", "source", "section", "kind", "what", "verdict", "where", "proof", "note", "searched", "decider", "topic"]
VERDICTS = ("carried", "carried-differently", "dropped", "waits-owner", "not-found")
KINDS = ("mechanism", "technique", "rule", "vocabulary", "limit", "idea", "lesson")
HEADS = ("carrier", "part", "root", "source commit", "prefix", "state", "blocks", "cap")
LIM = {"what": (20, 240), "note": (0, 300), "searched": (0, 200), "proof": (0, 160)}
ROW_MAX, ROWS_MAX, BYTES_MAX = 1200, 300, 150000
HEAD_RE = re.compile(r"^(%s): (.*)$" % "|".join(HEADS + ("glob",)))
DECIDER = re.compile(r"(-|owner\?|spec (\S+)|architect (\d{4}-\d{2}-\d{2})( (\S+))?|owner (W-\d+))")
CRAFT = "f/data/craft-pages.yaml"
CYR = re.compile("[Ѐ-ӿ]")
Cannot = ratchets.Refuse


def read(root, rel):
    path = os.path.join(root, rel)
    try:
        raw = open(path, "rb").read()
    except OSError:
        raise Cannot("%s: absent or unreadable" % rel)
    if raw.startswith(b"\xef\xbb\xbf"):
        raise Cannot("%s: byte offset 0: BOM" % rel)
    try:
        return raw.decode("utf-8")
    except UnicodeDecodeError as e:
        raise Cannot("%s: not UTF-8 at byte offset %d" % (rel, e.start))


def head_line(L, line):
    """A head line `key: value` above the table; False when the line is none (a row or the header was seen, or no key)."""
    m = HEAD_RE.match(line)
    if not m or L["rows"] or L["header"] is not None:
        return False
    if m.group(1) == "glob":
        L["globs"].append(m.group(2).strip())
    else:
        L["head"][m.group(1)] = m.group(2).strip()
    return True


def parse(text):
    """{head, globs, freeze: [(path, sha)] | None, rows: [(lineno, line, cells)]}; a line starting `| <prefix>-` is a row."""
    L = {"head": {}, "globs": [], "freeze": None, "rows": [], "header": None, "bytes": len(text.encode("utf-8"))}
    inside = False
    for n, line in enumerate(text.split("\n"), 1):
        pre = L["head"].get("prefix")
        if line.strip() == "<!-- freeze:begin -->":
            inside, L["freeze"] = True, []
        elif line.strip() == "<!-- freeze:end -->":
            inside = False
        elif inside:
            m = re.match(r"^- (\S+) ([0-9a-f]{12})$", line.strip())
            L["freeze"].append((m.group(1), m.group(2)) if m else ("-", line.strip()[2:]))
        elif line.startswith("| id |"):
            L["header"] = [c.strip() for c in line.strip().strip("|").split("|")]
        elif not head_line(L, line) and re.match(r"^\| ?%s-\d+ " % (re.escape(pre) if pre else "[A-Z]{2,3}"), line):
            L["rows"].append((n, line, [c.strip() for c in line.strip().strip("|").split("|")]))
    return L


def cards_of(cell):
    """The tokens of a `where` cell (`;` or `,`); a card token with a suffix (`C3-3 part3`) is its first word, `gate <id>` stays whole."""
    toks = [t.strip() for t in re.split(r"[;,]", cell) if t.strip()]
    return [t if t.startswith("gate ") else t.split()[0] for t in toks]


def blocked_ids(blocks):
    """Card ids of a `blocks` head value; `C2-1..C2-5` and `A1..A3` are every card between (a range blocks its interior)."""
    out = []
    for t in cards_of(blocks.split(" -- ")[0]):
        m = re.fullmatch(r"(.*?)(\d+)\.\.(.*?)(\d+)", t)
        if m and m.group(1) == m.group(3) and int(m.group(2)) <= int(m.group(4)):
            out += ["%s%d" % (m.group(1), i) for i in range(int(m.group(2)), int(m.group(4)) + 1)]
        else:
            out += t.split("..")
    return [t for t in out if t != "none"]


def head_findings(rel, L):
    h, out = L["head"], []
    for k in ("carrier", "root", "source commit", "prefix", "state", "blocks"):
        if not h.get(k):
            out.append("%s: head line `%s:` missing" % (rel, k))
    if h.get("source commit") and not re.fullmatch(r"[0-9a-f]{7,40}", h["source commit"]):
        out.append("%s: source commit not 7-40 hex" % rel)
    if h.get("prefix") and not re.fullmatch(r"[A-Z]{2,3}", h["prefix"]):
        out.append("%s: prefix not 2-3 capitals" % rel)
    if h.get("state") not in (None, "open", "inventoried"):
        out.append("%s: state is open or inventoried" % rel)
    if not L["globs"]:
        out.append("%s: head line `glob:` missing" % rel)
    if L["freeze"] is None:
        out.append("%s: freeze block missing (carry.py freeze)" % rel)
    elif any(p == "-" and not s.startswith("none -- ") for p, s in L["freeze"]):
        out.append("%s: freeze block does not parse" % rel)
    if L["header"] is not None and L["header"] != COLS:
        out.append("%s: header row is not the 12-cell form: migrate (B15)" % rel)
    if L["header"] is None:
        out.append("%s: header row missing" % rel)
    return out


def limit_findings(rel, L):
    cap, files = L["head"].get("cap", ""), [p for p, _ in (L["freeze"] or []) if p != "-"]
    lifted = cap.startswith("lifted -- one file ") and files == [cap[len("lifted -- one file "):].strip()]  # two files: no lift
    if not lifted and (len(L["rows"]) > ROWS_MAX or L["bytes"] > BYTES_MAX):
        return ["%s: %d rows, %d bytes: split the carrier into parts" % (rel, len(L["rows"]), L["bytes"])]
    return []


def cell_bad(c, k):
    lo, hi = LIM[k]
    return not lo <= len(c) <= hi


def cells_findings(rel, n, line, cells):
    where = "%s:%d" % (rel, n)
    if len(cells) != len(COLS):
        return ["%s: %d cells, 12 expected (a pipe inside a cell is no cell)" % (where, len(cells))]
    r = dict(zip(COLS, cells))
    out = []
    if len(line) > ROW_MAX:
        out.append("%s: row over %d chars" % (where, ROW_MAX))
    if CYR.search(line):
        out.append("%s: Cyrillic in a row" % where)
    out += ["%s: %s length outside %d..%d" % (where, k, *LIM[k]) for k in LIM if cell_bad(r[k], k)]
    return out


class Ctx:
    def __init__(self, root):
        self.root, self.cards = root, refs.card_index(root)
        self.topics = self.load_topics()
        self.craft = os.path.isfile(os.path.join(root, CRAFT))
        self.spec = "\n".join(ratchets.text_file(root, f) for f in sorted(
            {x for c in self.cards.values() for x in c["files"]}))
        self.lists = refs.list_ids(root)

    def load_topics(self):
        """B11's topic ids (worklist.py's own reader), or None before B11."""
        if not os.path.isfile(os.path.join(self.root, worklist.ROWS)):
            return None
        try:
            return set(worklist.ids_of(worklist.load_rows(self.root), "topics"))
        except worklist.Refuse as e:
            raise Cannot(str(e))

    def spec_key(self, key):
        return key in self.cards or bool(re.search(r"\*\*%s\*\*|^#+ %s\b" % (re.escape(key), re.escape(key)), self.spec, re.M))


def where_findings(ctx, where, r):
    """Every card token of `where` resolves exactly once (any verdict: a gone card blocks no dispatch); a carried row names one."""
    out, homes = [], [t for t in cards_of(r["where"]) if not t.startswith("gate ") and t not in ("-", "none")]
    for tok in homes:
        if re.fullmatch(r"L-\d+", tok):
            if ctx.lists is None or tok not in ctx.lists:
                out.append("%s: %s cannot resolve" % (where, tok))
        elif len(ctx.cards.get(tok, {"files": []})["files"]) != 1:
            out.append("%s: card %s gone or twice: point the row at the card that carries it now" % (where, tok))
    if r["verdict"].startswith("carried") and not homes:
        out.append("%s: carried names no card or L-<n>" % where)
    return out


def proof_findings(ctx, where, r):
    p, cards = r["proof"], cards_of(r["where"])
    if r["verdict"] not in ("carried", "carried-differently"):
        return [] if p == "-" else ["%s: proof is - for verdict %s" % (where, r["verdict"])]
    m = re.fullmatch(r"(\S+) K(\d+)", p)
    if m:
        c = ctx.cards.get(m.group(1))
        if m.group(1) not in cards or c is None:
            return ["%s: proof card %s is not among where" % (where, m.group(1))]
        if not c["keys"]:
            return ["%s: card %s has no keys line: use gate, advice or none" % (where, m.group(1))]
        return [] if re.search(r"\bK%s\b" % m.group(2), c["keys"]) else ["%s: proof K%s is not on %s keys line" % (
            where, m.group(2), m.group(1))]
    ok = re.fullmatch(r"gate \S+|advice -- \S+|none -- \S.*", p)
    return [] if ok else ["%s: proof %r outside the four forms" % (where, p)]


def decider_findings(ctx, where, r, carrier):
    d, m = r["decider"], DECIDER.fullmatch(r["decider"])
    if not m:
        return ["%s: decider %r is in no form" % (where, d)]
    if m.group(2) and not ctx.spec_key(m.group(2)):
        return ["%s: decider spec %s does not resolve" % (where, m.group(2))]
    if m.group(6) and not words.resolve_id(ctx.root, m.group(6)):
        return ["%s: decider %s does not resolve" % (where, m.group(6))]
    if m.group(5) and not os.path.isfile(os.path.join(ctx.root, DIR, "%s-themes.md" % carrier)):
        return ["%s: no themes file for %s" % (where, carrier)]  # THEMES proper (ids, verdicts) is part 2
    if r["verdict"] == "dropped" and not (m.group(2) or m.group(3) or m.group(6)):
        return ["%s: dropped needs a decider spec <id>, architect <date> or owner W-<n>" % where]
    if r["verdict"] == "dropped" and r["note"].startswith("opposite:") and m.group(2):
        return ["%s: dropped `opposite:` with a spec decider: write it `not-found` for the Architect" % where]
    return []


def row_findings(ctx, rel, n, line, cells, carrier):
    out = cells_findings(rel, n, line, cells)
    if len(cells) != len(COLS):
        return out
    r, where = dict(zip(COLS, cells)), "%s:%d" % (rel, n)
    for k, ok in (("verdict", VERDICTS), ("kind", KINDS)):
        if r[k] not in ok:
            out.append("%s: %s %r not in its set" % (where, k, r[k]))
    if ctx.topics is not None and r["topic"] != "-" and r["topic"] not in ctx.topics:
        out.append("%s: topic %r not in B11 topics" % (where, r["topic"]))
    out += where_findings(ctx, where, r)
    for v, k in (("carried-differently", "note"), ("dropped", "note"), ("waits-owner", "note"), ("not-found", "searched")):
        if r["verdict"] == v and r[k] in ("", "-"):
            out.append("%s: %s needs a non-empty %s" % (where, v, k))
    return out + proof_findings(ctx, where, r) + decider_findings(ctx, where, r, carrier)


def cover_findings(rel, L):
    """State inventoried: every frozen file is a row's source (no-mechanism lines are not read in this part)."""
    if L["head"].get("state") != "inventoried" or not L["freeze"]:
        return []
    srcs = {c[1] for _, _, c in L["rows"] if len(c) > 1}
    return ["%s: frozen file %s has no row" % (rel, p) for p, _ in L["freeze"] if p != "-" and p not in srcs]


def blocks_findings(ctx, rel, L):
    return ["%s: blocks %s: no such card" % (rel, i) for i in blocked_ids(L["head"].get("blocks", "")) if i not in ctx.cards]


def ledger_findings(ctx, rel, L):
    out = head_findings(rel, L) + blocks_findings(ctx, rel, L) + limit_findings(rel, L) + cover_findings(rel, L)
    for n, line, cells in L["rows"]:
        out += row_findings(ctx, rel, n, line, cells, L["head"].get("carrier"))
    return out


def id_findings(items):
    """Ids unique across the parts of a carrier and increasing in file order within a part, a prefix used by one carrier, a
    frozen path in one ledger file (parts of one carrier never share a file either)."""
    out, pre, seen, froze = [], {}, {}, {}
    for rel, L in items:
        h, last = L["head"], 0
        c, p = h.get("carrier"), h.get("prefix")
        if p and pre.setdefault(p, c) != c:
            out.append("%s: prefix %s used by carriers %s and %s" % (rel, p, pre[p], c))
        for n, _, cells in L["rows"]:
            num = int(re.search(r"(\d+)$", cells[0]).group(1))
            if cells[0] in seen and seen[cells[0]][0] == c:
                out.append("%s:%d: id %s repeated (also %s)" % (rel, n, cells[0], seen[cells[0]][1]))
            elif num <= last:
                out.append("%s:%d: id %s does not increase in file order" % (rel, n, cells[0]))
            seen[cells[0]], last = (c, rel), num
        for path, _ in (L["freeze"] or []):
            if path != "-" and path in froze and froze[path] != rel:
                out.append("%s: frozen path %s also frozen by %s" % (rel, path, froze[path]))
            froze.setdefault(path, rel)
    return out


def ledgers(root):
    folder = os.path.join(root, DIR)
    if not os.path.isdir(folder):
        raise Cannot("%s: ledger folder absent" % DIR)
    names = sorted(f for f in os.listdir(folder) if f.endswith(".md") and not f.endswith(("-themes.md", "-assessment.md")))
    return [("%s/%s" % (DIR, f), parse(read(root, "%s/%s" % (DIR, f)))) for f in names]


def base_findings(root, base, items):
    """Every row id at the base is present at head in a ledger of the same carrier (a row moved between parts is not gone)."""
    now = {}
    for _, L in items:
        now.setdefault(L["head"].get("carrier"), set()).update(c[0] for _, _, c in L["rows"])
    out = []
    ls = ratchets.git(root, "ls-tree", "--name-only", base, DIR + "/")
    for rel in (x for x in ratchets.text_of(ls).split("\n") if x.endswith(".md")):
        text = refs.at_base(root, base, rel)
        old = parse(text.decode("utf-8", "replace"))
        gone = [c[0] for _, _, c in old["rows"] if c[0] not in now.get(old["head"].get("carrier"), set())]
        out += ["%s: row %s present at the base is gone" % (rel, i) for i in gone]
    return out


def notes_of(ctx, items):
    rows = [dict(zip(COLS, c)) for _, L in items for _, _, c in L["rows"] if len(c) == len(COLS)]
    out = ["topic not judged: no worklist-rows.yaml (B11)"] if ctx.topics is None else []
    n = sum(r["topic"] == "-" for r in rows)
    out += ["topic not set: %d rows" % n] if n else []
    if not ctx.craft and any(r["proof"].startswith("advice -- ") for r in rows):
        out.append("advice pages not judged: no craft-pages.yaml (C2-1)")
    return out


def check(root, base=None, final=False):
    items = ledgers(root)
    if final and not items:
        raise Cannot("--final with no ledger: unknown is never zero")
    ctx, out = Ctx(root), []
    for rel, L in items:
        out += ledger_findings(ctx, rel, L)
        if final:
            out += ["%s:%d: not-found row %s under --final" % (rel, n, c[0]) for n, _, c in L["rows"]
                    if len(c) > 5 and c[5] == "not-found"]
    out += id_findings(items)
    if base:
        out += base_findings(root, base, items)
    return out, notes_of(ctx, items)


def card_rows(items, card):
    """([(carrier, row dict)] naming card in where, [(rel, L)] open ledgers blocking it, [ids of rows not in the 12-cell form
    that hold the card token]); a malformed row is never read as no row (the gate errs toward refusing)."""
    tok = re.compile(r"(?<![\w-])%s(?![\w-])" % re.escape(card))
    hit, bad = [], []
    for _, L in items:
        for _, line, c in L["rows"]:
            if len(c) != len(COLS) and tok.search(line):
                bad.append(c[0])
            elif len(c) == len(COLS) and card in cards_of(c[6]):
                hit.append((L["head"].get("carrier"), dict(zip(COLS, c))))
    blocks = [(rel, L) for rel, L in items if L["head"].get("state") == "open" and card in blocked_ids(L["head"].get("blocks", ""))]
    return hit, blocks, bad


def refusals(items, card):
    hit, blocks, bad = card_rows(items, card)
    out, by = [], {}
    for carrier, r in hit:
        if r["verdict"] in ("not-found", "waits-owner"):
            by.setdefault(carrier, []).append(r["id"])
    if by:
        out.append('blocked: %s: rows %s without a verdict; door: the Architect writes their verdicts (B15), '
                   'or --carry-skip "<reason>"' % (card, "; ".join("%s (%s)" % (", ".join(v), k) for k, v in by.items())))
    out += ["blocked: %s: row %s not in the card form; door: migrate (B15), or --carry-skip" % (card, i) for i in bad]
    for rel, L in blocks:
        srcs = {c[1] for _, _, c in L["rows"] if len(c) > 1}
        files = [p for p, _ in (L["freeze"] or []) if p != "-"]
        out.append("blocked: %s: carrier %s not inventoried (%d/%d files); door: inventory it (B15), or --carry-skip" % (
            card, L["head"].get("carrier"), len([p for p in files if p in srcs]), len(files)))
    return out, hit


def rows_cmd(root, card, critic, handback):
    items = ledgers(root)
    out, hit = refusals(items, card)
    if critic:
        out = ["%s: %s | %s" % (r["id"], r["what"], r["proof"]) for _, r in hit if r["verdict"].startswith("carried")]
    elif handback:
        text = read(os.path.dirname(handback) or ".", os.path.basename(handback)) if os.path.isabs(handback) else read(
            ".", handback)
        out = ["no carry line in the hand-back: %s" % r["id"] for _, r in hit if not re.search(
            r"^carry: %s\b" % re.escape(r["id"]), text, re.M)]
    elif not out:
        print("carry: %s -- %s" % (card, ", ".join(r["id"] for _, r in hit) or "none"))
    for line in out:
        print(line)
    return 1 if out and not critic else 0


def freeze_cmd(root, rel, source_root):
    text = read(root, rel)
    L = parse(text)
    sha = L["head"].get("source commit")
    r = subprocess.run(["git", "-C", source_root, "ls-tree", "-r", sha], capture_output=True)
    if not sha or r.returncode:
        raise Cannot("%s: source commit %s unknown in %s" % (rel, sha, source_root))
    files = []
    for ln in r.stdout.decode("utf-8", "replace").splitlines():
        meta, path = ln.split("\t", 1)
        hit = any(fnmatch.fnmatch(path, g) or refs.glob_match(g, path) for g in L["globs"] if not g.startswith("!"))
        if hit and not any(refs.glob_match(g[1:], path) for g in L["globs"] if g.startswith("!")):
            files.append("- %s %s" % (path, meta.split()[2][:12]))
    block = "<!-- freeze:begin -->\n%s\n<!-- freeze:end -->" % ("\n".join(files) if files else "- none -- empty carrier")
    if L["freeze"] is None:
        text = text.replace("\n| id |", "\n%s\n\n| id |" % block, 1)
    else:
        text = re.sub(r"<!-- freeze:begin -->.*?<!-- freeze:end -->", lambda m: block, text, flags=re.S)
    open(os.path.join(root, rel), "w", encoding="utf-8", newline="").write(text)
    print("froze %d files in %s" % (len(files), rel))
    return 0


def main(argv=None):
    ap = argparse.ArgumentParser(prog="carry.py")
    ap.add_argument("--root", default=ROOT)
    sub = ap.add_subparsers(dest="cmd", required=True)
    c = sub.add_parser("check")
    c.add_argument("--base")
    c.add_argument("--final", action="store_true")
    r = sub.add_parser("rows")
    r.add_argument("--card", required=True)
    r.add_argument("--for", dest="who")
    r.add_argument("--handback")
    f = sub.add_parser("freeze")
    f.add_argument("ledger")
    f.add_argument("--source-root", required=True)
    a = ap.parse_args(argv)
    root = os.path.abspath(a.root)
    try:
        if a.cmd == "freeze":
            return freeze_cmd(root, a.ledger, a.source_root)
        if a.cmd == "rows":
            return rows_cmd(root, a.card, a.who == "critic", a.handback)
        red, notes = check(root, ratchets.base_of(root, a.base), a.final)
    except Cannot as e:
        print("cannot judge: %s" % e)
        return 2
    for line in notes + red:
        print(line)
    print("carry: %s" % ("red, %d findings" % len(red) if red else "green"))
    return 1 if red else 0


if __name__ == "__main__":
    sys.exit(main())
