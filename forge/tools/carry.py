# card: B15
"""The carry ledger checker (card B15): every thing of the old factory and forge has a row with a verdict.

carry.py [--root D] freeze <ledger> --source-root DIR   write the freeze block from `git ls-tree` of the source commit
carry.py [--root D] check [--base REF] [--source-root DIR] [--final]
                                                        the CI row `carry`: a decision exists for every thing (never fidelity)
carry.py [--root D] rows --card X [--for critic] [--handback FILE]
                                                        the carry line of card X's dispatch; refuses when X is blocked
carry.py [--root D] dropped | waiting | unplaced | late [--since REF]    the owner's views: a print, never red
Exit: 0 green, 1 red or refused (each miss named), 2 cannot judge (folder absent, not UTF-8, BOM, unknown base, an
exception while judging one file, forge/rule-cuts.json unreadable).
Rule homes (D-5.1, D-5.2): the rule-file set is rule_cuts.in_set over the `files` of forge/rule-cuts.json, judged by
rule_cuts.CHECKS["files"] alone; headings and `carry:` lines come only from rule_cuts.walk.
"""
import argparse
import collections
import fnmatch
import io
import json
import os
import re
import subprocess
import sys
import tarfile
import tempfile

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import ratchets  # noqa: E402
import refs  # noqa: E402
import rule_cuts  # noqa: E402
import words  # noqa: E402
import worklist  # noqa: E402

DECIDER_DOOR = "(door: write the decider as -, owner?, spec <key>, architect <date>, or owner <W-id>)"  # F10, L-162JGZ
L_HOME_DOOR = "(door: add the record to the work list, or point the row at an id that stands there)"  # L-162JGZ

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
DIR = "forge/specs/recon/carry"
NOT_LEDGERS = ("topic-person-questions.md", "topic-person-questions-assessment.md")  # D-5.7: closed, D-11 NO MOVE
COLS = ["id", "source", "section", "kind", "what", "verdict", "where", "proof", "note", "searched", "decider", "topic"]
VERDICTS = ("carried", "carried-differently", "dropped", "waits-owner", "not-found")
UNION = "parts union not judged: no carrier glob"  # SPLIT: no data holds the carrier's globs yet
TOPIC = "topic not judged: no worklist-rows.yaml (B11)"  # check and dropped print one text (review part 2 r2 finding 9)
CARRIED = ("carried", "carried-differently")
KINDS = ("mechanism", "technique", "rule", "vocabulary", "limit", "idea", "lesson")
HEADS = ("carrier", "part", "root", "source commit", "prefix", "state", "blocks", "cap")
LIM = {"what": (20, 240), "note": (0, 300), "searched": (0, 400), "proof": (0, 160)}
SEP = re.compile(r"\|( *:?-+:? *\|)+")
CYR_OK = ("section", "searched")  # D-5.3: the old heading and the trace of a search; `note` inside straight quotes only
ROW_MAX, ROWS_MAX, BYTES_MAX = 1200, 300, 150000
HEAD_RE = re.compile(r"^(%s): (.*)$" % "|".join(HEADS + ("glob",)))
DECIDER = re.compile(r"(-|owner\?|spec (\S+)|architect (\d{4}-\d{2}-\d{2})( (\S+))?|owner (%s))" % words.journal.id_form("W"))
THEME_WORD = {"carry": "carried", "carried-differently": "carried-differently", "dropped": "dropped", "work-list": "carried"}
PART = re.compile(r"(?:^|; )(%s)(?: \([^)]*\))?:" % "|".join(THEME_WORD))  # THEMES: `split -- <word>: ...; <word>: ...`
ROW_ID = re.compile(r"[A-Z]{2,3}-\d+")
Cannot = ratchets.Refuse


def head_line(L, line):
    """A head line `key: value` above the table; False when the line is none (a row or the header was seen, or no key)."""
    m = HEAD_RE.match(line)
    if not m or L["rows"] or L["headers"]:
        return False
    if m.group(1) == "glob":
        L["globs"].append(m.group(2).strip())
    else:
        L["head"][m.group(1)] = m.group(2).strip()
    return True


def cells_of(line):
    return [c.strip() for c in line.strip().strip("|").split("|")]


def table_line(L, n, line, table):
    """D-6: a pipe line is a header (it opens a table), a row of the open table, or a stray kept with its text (never dropped:
    N1 of review 2, a stray naming a card blocks it); a row's first cell fullmatches `<prefix>-<n>` (N2: never a traceback)."""
    cells, pre = cells_of(line), L["head"].get("prefix")
    if cells[0] == "id":
        L["headers"].append((n, cells))
    elif not table:
        L["strays"].append((n, "table line outside the table", line))
    elif re.fullmatch(r"%s-\d+" % (re.escape(pre) if pre else "[A-Z]{2,3}"), cells[0]):
        L["rows"].append((n, line, cells))
    else:
        L["strays"].append((n, "table line is not a row: first cell %s is not %s-<n>" % (cells[0], pre or "<prefix>"), line))
    return table or cells[0] == "id"


def parse(text):
    """{head, globs, freeze: [(path, sha)] | None, headers: [(lineno, cells)], rows: [(lineno, line, cells)], strays:
    [(lineno, why, line)]}; a table ends at the first line that is not a pipe line (D-6, several tables per ledger)."""
    L = {"head": {}, "globs": [], "freeze": None, "rows": [], "headers": [], "strays": [], "bytes": len(text.encode("utf-8"))}
    inside, table, due = False, False, 0
    for n, line in enumerate(text.split("\n"), 1):
        line = line.rstrip("\r")  # F1 of review 3: a CRLF ledger's row was one char longer than the same LF row
        if due:  # the line right after a header must be its separator
            due, sep = 0, SEP.fullmatch(line.strip())
            if sep:
                continue
            L["strays"].append((n - 1, "header with no separator on the next line", ""))
        if line.strip() == "<!-- freeze:begin -->":
            inside, L["freeze"] = True, []
        elif line.strip() == "<!-- freeze:end -->":
            inside = False
        elif inside:
            m = re.match(r"^- (\S+) ([0-9a-f]{12})$", line.strip())
            L["freeze"].append((m.group(1), m.group(2)) if m else ("-", line.strip()[2:]))
        elif line.lstrip().startswith("|"):
            table = table_line(L, n, line, table)
            due = n if L["headers"] and L["headers"][-1][0] == n else 0
            continue
        else:
            head_line(L, line)
        table = False
    if due:
        L["strays"].append((due, "header with no separator on the next line", ""))
    return L


def cards_of(cell):
    """The tokens of a `where` cell (`;` or `,`); a card token with a suffix (`C3-3 part3`) is its first word, `gate <id>` stays whole."""
    toks = [t.strip() for t in re.split(r"[;,]", cell) if t.strip()]
    return [t if t.startswith("gate ") else t.split()[0] for t in toks]


def homes_of(cell):
    """D-5.1, the one tokenizer of where, proof and `rows --card`: parts split on ` + `; a part holding `::` is ONE rule-file
    home taken whole (`<file>::<heading>`, outer spaces stripped), any other part is a card list: a heading yields no card."""
    out = []
    for part in cell.split(" + "):
        if "::" in part:
            f, h = part.split("::", 1)
            out.append("%s::%s" % (f.strip(), h.strip()))
        else:
            out += cards_of(part)
    return out


def expand(blocks):
    """(card ids, range tokens that do not expand) of a `blocks` head value; `C2-1..C2-5` and `A1..A3` are every card between
    (a range blocks its interior); a range not ascending in one series keeps only its ends and is named (N3 of review 2)."""
    out, bad = [], []
    for t in cards_of(blocks.split(" -- ")[0]):
        m = re.fullmatch(r"(.*?)(\d+)\.\.(.*?)(\d+)", t)
        if m and m.group(1) == m.group(3) and int(m.group(2)) <= int(m.group(4)):
            out += ["%s%d" % (m.group(1), i) for i in range(int(m.group(2)), int(m.group(4)) + 1)]
        else:
            bad += [t] if ".." in t else []
            out += t.split("..")
    return [t for t in out if t != "none"], bad


def blocked_ids(blocks):
    return expand(blocks)[0]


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
    out += ["%s:%d: header row is not the 12-cell form: migrate (B15)" % (rel, n) for n, h in L["headers"] if h != COLS]
    if not L["headers"]:
        out.append("%s: header row missing" % rel)
    return out + ["%s:%d: %s" % (rel, n, why) for n, why, _ in L["strays"]]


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
    import universality  # late, as dispatch.py takes ci: at the top it would need one more suppression
    r = dict(zip(COLS, cells))
    out = []
    if len(line) > ROW_MAX:
        out.append("%s: row over %d chars" % (where, ROW_MAX))
    for k in (k for k in COLS if k not in CYR_OK):  # D-5.3: a note's `"..."` spans removed left to right, curly quotes none
        if universality.CYRILLIC.search(re.sub(r'"[^"]*"', "", r[k]) if k == "note" else r[k]):
            out.append("%s: %s" % (where, "Cyrillic outside double quotes in note" if k == "note" else "Cyrillic in " + k))
    out += ["%s: %s length outside %d..%d" % (where, k, *LIM[k]) for k in LIM if cell_bad(r[k], k)]
    return out


class Rules:
    """D-5.1/D-5.2, ONE SET, ONE READER: the rule files are the tracked paths rule_cuts.in_set accepts over the `files` of
    forge/rule-cuts.json as it stands (rule_cuts.CHECKS["files"], read once per run); each is walked once by rule_cuts.walk."""
    def __init__(self, root):
        path = os.path.join(root, rule_cuts.REL)
        if not os.path.isfile(path):
            raise Cannot("%s: files absent or malformed (no file)" % rule_cuts.REL)
        try:  # F4 of review 3: only `files` is judged here; the other keys are B22's alone
            cfg = json.loads(open(path, "rb").read())
        except ValueError as e:  # UnicodeDecodeError is one too
            raise Cannot("%s: not valid UTF-8 JSON (%s)" % (rule_cuts.REL, e))
        self.files = cfg.get("files") if isinstance(cfg, dict) else None
        if not rule_cuts.CHECKS["files"](self.files):
            raise Cannot("%s: files absent or malformed" % rule_cuts.REL)
        self.root, self.tracked, self.walked = root, set(refs.tracked(root)), {}
        self.set = sorted(p for p in self.tracked if rule_cuts.in_set(p, self.files))

    def walk(self, rel):
        if rel not in self.walked:
            self.walked[rel] = rule_cuts.walk(rel, ratchets.text_file(self.root, rel))
        return self.walked[rel]

    def miss(self, home):
        """None when `<file>::<heading>` resolves (a rule file, tracked, the heading exactly once, whole, case-sensitive)."""
        f, h = home.split("::", 1)
        if not rule_cuts.in_set(f, self.files):
            return ("%s is no rule file (not in the files of %s; door: the owner's word, then the commit line ratchet-raise: "
                    "rule-cuts.json files -- <W-n>)" % (f, rule_cuts.REL))
        if f not in self.tracked:
            return "%s is not tracked" % f
        k = sum(w.kind == "heading" and w.place == "%s::%s" % (f, h) for w in self.walk(f))  # F2: walk's own place
        return None if k == 1 else 'heading "%s" stands %d times in %s: exactly once' % (h, k, f)

    def carry_ids(self, rel):
        """[(place, id)] of the `carry:` lines of one rule file below its first heading, every place of an id kept; and
        whether a `carry:` line stands above the first heading (a fenced line is no carry line: walk gives it no kind ids)."""
        out, seen, above = [], False, False
        for w in self.walk(rel):
            seen |= w.kind == "heading"
            if w.kind == "ids" and w.raw.startswith("carry:"):
                above |= not seen
                out += [(w.place, t) for t in w.ids] if seen else []
        return out, above


class Ctx:
    def __init__(self, root):
        self.root, self.cards = root, refs.card_index(root)
        self.topics = self.load_topics(root)
        self.spec = "\n".join(ratchets.text_file(root, f) for f in sorted(
            {x for c in self.cards.values() for x in c["files"]}))
        self.lists = refs.list_ids(root)
        self.rules = Rules(root)
        self.aliases = refs.all_aliases(root, refs.load_cfg(root))  # D-5.5: once per run
        self.themes = {}

    def theme(self, carrier):
        if carrier not in self.themes:
            self.themes[carrier] = themes_of(self.root, carrier)
        return self.themes[carrier]

    @staticmethod
    def load_topics(root):
        """B11's topic ids (worklist.py's own reader), or None before B11; also the `dropped` view's door (AR-28)."""
        if not os.path.isfile(os.path.join(root, worklist.ROWS)):
            return None
        try:
            return set(worklist.ids_of(worklist.load_rows(root), "topics"))
        except worklist.Refuse as e:
            raise Cannot(str(e))

    def spec_key(self, key):
        return key in self.cards or bool(re.search(r"\*\*%s\*\*|^#+ %s\b" % (re.escape(key), re.escape(key)), self.spec, re.M))


def card_once(ctx, tok):
    """A card resolves when its heading stands exactly once (B13: a key not finding its target exactly once never counts; N7)."""
    return len(ctx.cards.get(tok, {"files": []})["files"]) == 1


def where_findings(ctx, where, r):
    """Every home of `where` resolves exactly once (any verdict: a gone card blocks no dispatch); a carried row names one."""
    out, homes = [], [t for t in homes_of(r["where"]) if not t.startswith("gate ") and t not in ("-", "none")]
    for tok in homes:
        miss = ctx.rules.miss(tok) if "::" in tok else None
        if miss:
            out.append("%s: where %s: %s" % (where, tok, miss))
        elif "::" in tok:
            continue
        elif re.fullmatch(words.journal.id_form("L"), tok):
            if ctx.lists is None or tok not in ctx.lists:
                out.append("%s: %s cannot resolve; %s" % (where, tok, L_HOME_DOOR))
        elif not card_once(ctx, tok):
            out.append("%s: card %s gone or twice: point the row at the card that carries it now" % (where, tok))
    if r["verdict"].startswith("carried") and not homes:
        out.append("%s: carried names no card or L-<n>" % where)
    return out


def proof_findings(ctx, where, r):
    p, cards = r["proof"], homes_of(r["where"])
    if r["verdict"] not in CARRIED:
        return [] if p == "-" else ["%s: proof is - for verdict %s" % (where, r["verdict"])]
    if p == "rule":  # D-5.2: the fifth form, on a where of rule-file homes only
        cards = [t for t in cards if "::" not in t]
        return ["%s: proof rule needs every where to be <rule file>::<heading>: %s" % (where, cards[0])] if cards else []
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
    return [] if ok else ["%s: proof %r outside the five forms" % (where, p)]


def themes_of(root, carrier):
    """THEMES (K17): ({theme id: [row ids, verdict word or None, verdict words]} or None when the file is absent, the
    file's own reds); the Architect's file is read, never written; unreadable, not UTF-8 or BOM is exit 2 (text_file)."""
    rel, T, out, cur = "%s/%s-themes.md" % (DIR, carrier), {}, [], None
    if not os.path.isfile(os.path.join(root, rel)):
        return None, []
    for n, line in enumerate(ratchets.text_file(root, rel).split("\n"), 1):
        line = line.rstrip("\r")
        if re.match(r"##( |$)", line):
            cur = (line[3:].split() + [None])[0]
            out += ["%s:%d: heading with no theme id" % (rel, n)] if not cur else []
            out += ["%s:%d: theme %s headed twice" % (rel, n, cur)] if cur in T else []
            T.setdefault(cur, [[], None, "", None, collections.Counter()])
        elif cur:
            out += theme_line(rel, n, line, T[cur])
    return T, out + two_themes(rel, T)


def theme_line(rel, n, line, row):
    """One bullet of a theme into row = [row ids, verdict word, verdict words, decider date, {line name: count}]; the reds of
    a bad id."""
    if line.startswith(("- rows not-found:", "- rows partly:")):
        toks = [t for t in re.split(r"[,\s]+", line.split(":", 1)[1]) if t and t != "none"]
        row[0] += toks
        return ["%s:%d: %s is no row id" % (rel, n, t) for t in toks if not ROW_ID.fullmatch(t)]
    if line.startswith("- verdict:"):
        w, row[4]["verdict"] = line[10:].strip().split(" -- ", 1) + [""], row[4]["verdict"] + 1
        row[1], row[2] = w[0] or None, w[1]
    if line.startswith("- decider:"):  # DECIDER FORMS: a row cites the date the Architect decided the theme
        m, row[4]["decider"] = re.fullmatch(r"- decider:\s*architect (\d{4}-\d{2}-\d{2})\s*", line), row[4]["decider"] + 1
        row[3] = m.group(1) if m else None
    return []


def two_themes(rel, T):
    seen = collections.defaultdict(list)
    for t, v in T.items():
        for i in dict.fromkeys(v[0]):
            seen[i].append(t)
    return ["%s: row %s in two themes: %s" % (rel, i, ", ".join(ts)) for i, ts in seen.items() if len(ts) > 1] + [
        "%s: theme %s has two %s lines" % (rel, t, k) for t, v in T.items() for k in sorted(v[4]) if v[4][k] > 1]  # N1, AR-27


def theme_findings(ctx, where, r, carrier, tid, date):
    """A theme decider never reads green on an unknown: file, theme, listing, verdict and parts known, the row's verdict
    equal to the theme's CURRENT word by the THEMES table (`split`: among its parts' verdicts)."""
    T = ctx.theme(carrier)[0]
    if T is None:
        return ["%s: no themes file for %s" % (where, carrier)]
    if tid not in T:
        return ["%s: theme %s not in %s-themes.md" % (where, tid, carrier)]
    ids, word, words, decided, seen = T[tid]
    if max(seen.values(), default=0) > 1:  # N1: the themes file is red once; a row is never judged on one reading of two
        return []
    parts = set(PART.findall(words)) if word == "split" else {word}
    if r["id"] not in ids:  # silent in the card: the refusing way, a row cites only a theme that lists it
        return ["%s: row %s is not listed in theme %s" % (where, r["id"], tid)]
    if not word:
        return ["%s: theme %s has no verdict" % (where, tid)]
    if decided != date:  # AR-27: an unknown theme decider never reads green
        return ["%s: theme %s has no architect <date> decider" % (where, tid) if decided is None else
                "%s: theme %s is decided %s: the row says %s" % (where, tid, decided, date)]
    if len(parts) < 2 and word == "split":
        return ["%s: theme %s: split names one part" % (where, tid)]
    waits = r["verdict"] == "not-found" and re.match(r"theme %s( -> |: )" % re.escape(tid), r["note"])  # THEMES: waiting
    ok = waits or r["verdict"] in {THEME_WORD.get(p) for p in parts}
    return [] if ok else ["%s: theme %s is now %s: re-migrate the row" % (where, tid, word)]


def decider_findings(ctx, where, r, carrier):
    d, m = r["decider"], DECIDER.fullmatch(r["decider"])
    if not m:
        return ["%s: decider %r is in no form %s" % (where, d, DECIDER_DOOR)]
    if m.group(2) and not ctx.spec_key(m.group(2)):
        return ["%s: decider spec %s does not resolve" % (where, m.group(2))]
    if m.group(6) and not words.resolve_id(ctx.root, m.group(6)):
        return ["%s: decider %s does not resolve" % (where, m.group(6))]
    bad = theme_findings(ctx, where, r, carrier, m.group(5), m.group(3)) if m.group(5) else []
    if bad:
        return bad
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
    out += ["%s: %s holds a line reference %s: cite the section, keep the quote" % (where, k, t)  # D-5.5
            for k in COLS for _, t in refs.line_ref_tokens(r[k], ctx.aliases)]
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
    b = L["head"].get("blocks", "")
    ids, bad = expand(b)
    out = ["%s: blocks %s: range not ascending in one series" % (rel, t) for t in bad]
    if "none" in cards_of(b.split(" -- ")[0]) and not re.fullmatch(r"none -- \S.*", b):  # N4, F3: `none -- <why>` whole
        out.append("%s: blocks none needs -- <why>" % rel)
    return out + ["%s: blocks %s: no such card or headed twice" % (rel, i) for i in ids if not card_once(ctx, i)]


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


def rows_of(items):
    """(ledger, line, head, row dict) of every 12-cell row."""
    return [(rel, n, L["head"], dict(zip(COLS, c))) for rel, L in items for n, _, c in L["rows"] if len(c) == len(COLS)]


def same_findings(items):
    """ROW FORM, SAME THING IN SEVERAL FILES (K19): `same as <id>` names a row of the same carrier, with an equal verdict,
    that is itself no `same as` row (one hop AT green, a chain of two red)."""
    rows, out = {}, []
    for _, _, h, r in rows_of(items):
        rows.setdefault((h.get("carrier"), r["id"]), r)
    for rel, n, h, r in rows_of(items):
        m = re.match(r"same as\b[:,]?\s*(\S*)", r["note"])  # N2: `same as: XX-1` names XX-1; `same as:` names none
        tok = m.group(1).rstrip(".,;:") if m else ""
        if m and not ROW_ID.fullmatch(tok):  # K19: a missing id is red, never a plain row
            out.append("%s:%d: same as names no row id" % (rel, n))
            continue
        t = rows.get((h.get("carrier"), tok)) if m else r
        why = ("no such row in carrier %s" % h.get("carrier") if t is None else "it is itself a same as row: one hop"
               if t is not r and t["note"].startswith("same as") else "verdict %s differs from its %s" % (r["verdict"],
               t["verdict"]) if t["verdict"] != r["verdict"] else None)
        out += ["%s:%d: same as %s: %s" % (rel, n, m.group(1), why)] if why else []
    return out


def is_ledger(name):
    """D-5.7: every `.md` but a themes file and the closed NOT_LEDGERS list; never skipped by a name pattern."""
    return name.endswith(".md") and not name.endswith("-themes.md") and name not in NOT_LEDGERS


def ledgers(root):
    folder = os.path.join(root, DIR)
    if not os.path.isdir(folder):
        raise Cannot("%s: ledger folder absent" % DIR)
    names = sorted(f for f in os.listdir(folder) if is_ledger(f))
    return [("%s/%s" % (DIR, f), parse(ratchets.text_file(root, "%s/%s" % (DIR, f)))) for f in names]


def folder_findings(root, items):
    """D-5.7: the carry folder holds ledgers, `<carrier>-themes.md` files and the NOT_LEDGERS names only."""
    carriers, out = {L["head"].get("carrier") for _, L in items}, []
    for f in sorted(os.listdir(os.path.join(root, DIR))):
        if f.endswith("-themes.md") and f[:-len("-themes.md")] not in carriers:
            out.append("%s/%s: themes file names no carrier" % (DIR, f))
        elif not (f.endswith(".md") and os.path.isfile(os.path.join(root, DIR, f))):
            out.append("%s/%s: the carry folder holds ledgers and <carrier>-themes.md only" % (DIR, f))
    return out


def rule_findings(ctx, items):
    """D-5.2 (b), line to row: every carry id of every tracked rule file has a carried row whose where names its section."""
    rows = collections.defaultdict(list)
    for _, L in items:
        for _, _, c in L["rows"]:
            rows[c[0]].append(dict(zip(COLS, c)) if len(c) == len(COLS) else None)
    out = []
    for rel in ctx.rules.set:
        ids, above = guarded(rel, ctx.rules.carry_ids, rel)
        out += ["%s: carry line above the first heading" % rel] if above else []
        for place, t in ids:
            if not re.fullmatch(r"[A-Z]{2,3}-\d+", t):
                out.append("%s: carry token %s is no row id" % (place, t))
            elif t not in rows:
                out.append("%s: carry id %s is in no ledger" % (place, t))
            elif not any(r and r["verdict"] in CARRIED and place in homes_of(r["where"]) for r in rows[t]):
                out.append("%s: carry id %s has no carried row naming this section" % (place, t))
    return out


def off_line(ctx, items):
    """D-5.2 (a), D-11: a carried row whose id stands on no carry line of a resolving rule-file home is counted, never red."""
    on = collections.defaultdict(set)
    for rel in ctx.rules.set:
        for place, t in ctx.rules.carry_ids(rel)[0]:
            on[place].add(t)
    n, per = 0, collections.Counter()
    for _, L in items:
        for _, _, c in L["rows"]:
            r = dict(zip(COLS, c)) if len(c) == len(COLS) else {}
            homes = [h for h in homes_of(r.get("where", "")) if "::" in h and r["verdict"] in CARRIED and not ctx.rules.miss(h)]
            per.update(h for h in homes if r["id"] not in on[h])
            n += any(r["id"] not in on[h] for h in homes)
    return ["rows not on a carry: line: %d (%s)" % (n, "; ".join("%s %d" % kv for kv in sorted(per.items())))] if n else []


def guarded(rel, fn, *args):
    """D-6: nothing uncaught -- an exception while judging one file is exit 2 naming that file."""
    try:
        return fn(*args)
    except Cannot:
        raise
    except Exception as e:
        raise Cannot("%s: %s: %s" % (rel, type(e).__name__, e))


def base_findings(root, base, items):
    """Every row id at the base is present at head in a ledger of the same carrier (a row moved between parts is not gone)."""
    now = {}
    for _, L in items:
        now.setdefault(L["head"].get("carrier"), set()).update(c[0] for _, _, c in L["rows"])
    out = []
    for rel, old in ledgers_at(root, base):
        gone = [c[0] for _, _, c in old["rows"] if c[0] not in now.get(old["head"].get("carrier"), set())]
        out += ["%s: row %s present at the base is gone" % (rel, i) for i in gone]
    if out:  # as worklist.py base_check: one door after them all, inside the last finding, so the count stays
        out[-1] += "\n" + worklist.BASE_DOOR
    return out


def ledgers_at(root, base):
    ls = ratchets.git(root, "ls-tree", "--name-only", base, DIR + "/")
    return [(rel, parse(refs.at_base(root, base, rel).decode("utf-8", "replace")))
            for rel in ratchets.text_of(ls).split("\n") if is_ledger(rel.rsplit("/", 1)[-1])]


def own_root(L, src):
    """The ledger's head `root:` names the source root (normalised absolute paths; case-insensitive on Windows)."""
    norm = lambda d: os.path.normcase(os.path.abspath(d))  # noqa: E731
    return bool(L["head"].get("root")) and norm(L["head"]["root"]) == norm(src)


def source_findings(root, items, src):
    """check (4), local: every heading of a frozen `.md` file is a row's section or a no-mechanism line (`- <file> ::
    <section> -- <why>`, a `(files)` group line covers its glob's files whole); a frozen file whose blob at the source
    root's HEAD differs from its freeze line is moved; a ledger's globs at its source commit take exactly its frozen files."""
    out, notes = [], []
    for rel, L in items:
        if not own_root(L, src):  # one --source-root serves the ledgers whose head `root:` names it
            notes.append("source not judged: %s root %s is not the source root" % (rel, L["head"].get("root")))
            continue
        sha, froze = L["head"].get("source commit"), dict(p for p in L["freeze"] or [] if p[0] != "-")
        at, now = glob_files(src, sha, L["globs"]), glob_files(src, "HEAD", L["globs"]) or {}
        if at is None:
            raise Cannot("%s: source commit %s unknown in %s" % (rel, sha, src))
        out += ["%s: %s: source moved since freeze: raise source commit, then freeze" % (rel, p) for p, s in froze.items() if p in at and now.get(p) != s]
        out += ["%s: %s: frozen files differ from the globs at the source commit: re-freeze" % (rel, p)
                for p in sorted(set(at) ^ set(froze))]
        out += heading_findings(root, rel, L, src, [p for p in froze if p.endswith(".md") and p in at])
    return out, notes


def heading_findings(root, rel, L, src, paths):
    nomech = re.findall(r"^- (\S.*?) :: (.+?) -- ", ratchets.text_file(root, rel), re.M)
    have, out = {(r["source"], r["section"]) for _, _, _, r in rows_of([(rel, L)])} | set(nomech), []
    for p in (p for p in paths if not any(s.startswith("(files)") and refs.glob_match(g, p) for g, s in nomech)):
        # AR-27: `./` reads the path relative to a subfolder source root; an unread file is never a file with no headings
        show = subprocess.run(["git", "-C", src, "show", "%s:./%s" % (L["head"].get("source commit"), p)], capture_output=True)
        if show.returncode:
            raise Cannot("%s: git show failed in %s: %s" % (p, src, (show.stderr.decode("utf-8", "replace") or " ").splitlines()[0]))
        heads = [w.place.split("::", 1)[1] for w in rule_cuts.walk(p, ratchets.text_of(show)) if w.kind == "heading"]
        out += ['%s: heading "%s" of %s has no row or no-mechanism line' % (rel, h, p) for h in heads if (p, h) not in have]
    return out


def notes_of(ctx, items):
    rows = [r for _, _, _, r in rows_of(items)]
    out = [TOPIC] if ctx.topics is None else []
    n = sum(r["topic"] == "-" for r in rows)
    out += ["topic not set: %d rows" % n] if n else []
    if any(r["proof"].startswith("advice -- ") for r in rows):
        out.append("advice content needs review: pages_check verifies index coverage and page structure only")
    return out + (["rule files not judged: none tracked"] if not ctx.rules.set else []) + off_line(ctx, items)


def check(root, base=None, final=False, source_root=None):
    items = ledgers(root)
    if final and not items:
        raise Cannot("--final with no ledger: unknown is never zero")
    ctx, out = Ctx(root), folder_findings(root, items)
    for rel, L in items:
        out += guarded(rel, ledger_findings, ctx, rel, L)
        if final:
            out += ["%s:%d: not-found row %s under --final" % (rel, n, c[0]) for n, _, c in L["rows"]
                    if len(c) > 5 and c[5] == "not-found"]
    out += id_findings(items) + rule_findings(ctx, items) + same_findings(items)
    out += [x for c in sorted({L["head"].get("carrier") for _, L in items} - {None}) for x in ctx.theme(c)[1]]
    if base:
        out += base_findings(root, base, items)
    if source_root:
        red, notes = source_findings(root, items, source_root)
        return out + red, notes_of(ctx, items) + notes + [UNION]
    return out, notes_of(ctx, items) + ["headings not judged: no source root", UNION]


def card_rows(items, card):
    """([(carrier, row dict)] naming card in where, [(rel, L)] open ledgers blocking it, [why: rows not in the 12-cell form
    and stray table lines that hold the card token]); a malformed line is never read as no row (the gate errs toward refusing)."""
    tok = re.compile(r"(?<![\w-])%s(?![\w-])" % re.escape(card))
    hit, bad = [], []
    for rel, L in items:
        bad += ["line %d of %s is not a row and names %s; door: fix the line (B15)" % (n, rel, card)
                for n, _, line in L["strays"] if tok.search(line)]
        for _, line, c in L["rows"]:
            if len(c) != len(COLS) and tok.search(line):
                bad.append("row %s not in the card form; door: migrate (B15)" % c[0])
            elif len(c) == len(COLS) and card in homes_of(c[6]):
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
    out += ["blocked: %s: %s, or --carry-skip" % (card, why) for why in bad]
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
        text = ratchets.text_file(".", handback)
        out = ["no carry line in the hand-back: %s" % r["id"] for _, r in hit if not re.search(
            r"^carry: %s\b" % re.escape(r["id"]), text, re.M)]
    elif not out:
        print("carry: %s -- %s" % (card, ", ".join(r["id"] for _, r in hit) or "none"))
    for line in out:
        print(line)
    return 1 if out and not critic else 0


def deferred(cards, items):
    """FIDELITY (K20): rows naming a card whose heading is followed by `- status: deferred` or `- status: withdrawn`."""
    return ["  %s: %s (%s)" % (r["id"], c, r["verdict"]) for _, _, _, r in rows_of(items) for c in homes_of(r["where"])
            if cards.get(c, {}).get("status") in ("deferred", "withdrawn")]


def dropped_view(root, items):
    """K9: dropped rows by topic with reason and decider, then `proof waived`, `deferred card`, `waits-owner`."""
    tops, rows = collections.defaultdict(list), rows_of(items)
    for _, _, _, r in rows:
        if r["verdict"] == "dropped":
            tops["topic not set" if r["topic"] == "-" else r["topic"]].append("  %s: %s | %s" % (r["id"], r["note"], r["decider"]))
    out = [TOPIC] if Ctx.load_topics(root) is None else []
    for t in sorted(tops):
        out += [t + ":"] + tops[t]
    out += ["proof waived:"] + ["  %s: %s | %s" % (r["id"], r["proof"], r["decider"]) for _, _, _, r in rows
                                if r["proof"].startswith("none -- ")]
    return out + ["deferred card:"] + deferred(refs.card_index(root), items) + ["waits-owner:"] + [
        "  %s: %s | %s" % (r["id"], r["note"], r["decider"]) for _, _, _, r in rows if r["verdict"] == "waits-owner"]


def waiting_view(root, items):
    """WORLDS: cards x open carriers from the heads' `blocks:` (an un-inventoried carrier is unknown, never "no rows")."""
    by = collections.defaultdict(list)
    for _, L in items:
        for c in blocked_ids(L["head"].get("blocks", "")) if L["head"].get("state") == "open" else []:
            by[c] += [L["head"].get("carrier")] if L["head"].get("carrier") not in by[c] else []
    return ["%s: %s" % (c, ", ".join(v)) for c, v in sorted(by.items())] + ["deferred card:"] + deferred(
        refs.card_index(root), items)


def unplaced_view(root, items):
    return ["%s (%s): %s" % (r["id"], h.get("carrier"), r["what"]) for _, _, h, r in rows_of(items)
            if r["verdict"] == "not-found" and r["where"] == "none"]


def built_of(root, dirs=None):
    """F161 (a): built = a card heading `refs.py cards` does not list `not built`; a card with no code-kind owns is unjudged."""
    nb, nj = refs.card_states(root, dirs=dirs)
    return set(refs.card_index(root)) - set(nb) - set(nj), set(nj)


def late_view(root, items, since):
    """K15, LATE: open rows whose where names a built card, one group per card; with --since, carried rows added since that
    ref (absent there from every ledger of their carrier) whose card was built at it (its tree by `git archive`)."""
    built, nj = built_of(root)
    late, seen = collections.defaultdict(list), set()
    for _, _, _, r in rows_of(items):
        for c in homes_of(r["where"]) if r["verdict"] in ("not-found", "waits-owner") else []:
            late[c] += [r["id"]] if c in built else []
            seen |= {c} & nj
    out = ["late: %s -- %s" % (c, ", ".join(v)) for c, v in sorted(late.items()) if v] if built else ["none built"]
    out += late_since(root, items, since, seen) if since else ["added after acceptance not judged: no --since"]
    return out + (["state not judged: " + ", ".join(sorted(seen))] if seen else [])


def late_since(root, items, since, seen):
    old, late = collections.defaultdict(set), collections.defaultdict(list)
    dirs = refs.card_dirs(root, str)  # the live list judges both trees: a commit older than the data file holds none
    try:  # AR-9: a refusal from the tree at the ref names the ref, never reads as the live file's
        sha = ratchets.base_of(root, since)
        if not sha:
            raise Cannot("not a commit here")
        for _, L in ledgers_at(root, sha):
            old[L["head"].get("carrier")].update(c[0] for _, _, c in L["rows"])
        with tempfile.TemporaryDirectory() as tmp:
            tarfile.open(fileobj=io.BytesIO(ratchets.git(root, "archive", sha).stdout)).extractall(tmp, filter="data")
            built, nj = built_of(tmp, dirs)
    except Cannot as e:
        raise Cannot("--since %s: %s" % (since, e))
    for _, _, h, r in rows_of(items):
        for c in homes_of(r["where"]) if r["verdict"] in CARRIED and r["id"] not in old[h.get("carrier")] else []:
            late[c] += [r["id"]] if c in built else []
            seen |= {c} & nj
    return ["late since %s: %s -- %s" % (since, c, ", ".join(v)) for c, v in sorted(late.items()) if v]


VIEWS = {"dropped": dropped_view, "waiting": waiting_view, "unplaced": unplaced_view}


def glob_files(src, ref, globs):
    """{path: blob sha[:12]} of the files at ref in src that the globs take (`!<glob>` excludes); None for an unknown ref."""
    r = subprocess.run(["git", "-C", src, "ls-tree", "-r", ref], capture_output=True) if ref else None
    if r is None or r.returncode:
        return None
    out = {}
    for ln in r.stdout.decode("utf-8", "replace").splitlines():
        meta, path = ln.split("\t", 1)
        hit = any(fnmatch.fnmatch(path, g) or refs.glob_match(g, path) for g in globs if not g.startswith("!"))
        if hit and not any(refs.glob_match(g[1:], path) for g in globs if g.startswith("!")):
            out[path] = meta.split()[2][:12]
    return out


def freeze_cmd(root, rel, source_root):
    text = ratchets.text_file(root, rel)
    L = parse(text)
    sha = L["head"].get("source commit")
    got = glob_files(source_root, sha, L["globs"])
    if got is None:
        raise Cannot("%s: source commit %s unknown in %s" % (rel, sha, source_root))
    files = ["- %s %s" % kv for kv in got.items()]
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
    c.add_argument("--source-root")
    for v in VIEWS:
        sub.add_parser(v)
    sub.add_parser("late").add_argument("--since")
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
        if a.cmd in VIEWS or a.cmd == "late":
            out = late_view(root, ledgers(root), a.since) if a.cmd == "late" else VIEWS[a.cmd](root, ledgers(root))
            print("\n".join(out or ["none"]))
            return 0
        red, notes = check(root, ratchets.base_of(root, a.base), a.final, a.source_root)
    except (Cannot, OSError) as e:  # an absent or unreadable file is exit 2 too
        print("cannot judge: %s" % e)
        return 2
    for line in notes + red:
        print(line)
    print("carry: %s" % ("red, %d findings" % len(red) if red else "green"))
    return 1 if red else 0


if __name__ == "__main__":
    sys.exit(ratchets.guarded(main))  # a name the console cannot show never ends the run
