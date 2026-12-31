# card: B13
"""References by key (B13; amended by B15, B16, B20): `check` reads the scanned rule texts for keys that must resolve exactly
once (card ids, `plan <h>` keys, `L-<n>`), line references that must not exist, the card line of every code file, AGENTS.md
as pointers only (B16 class 4) and the backticked paths of the rule files (B20 class 5). `cards` prints the cards no code file
names yet, never red. An `allow` row of refs.json names one file, or a glob of files (* ? [, `**` crosses folders, read
over the tracked files); it allows its own token there and is stale when it meets no finding. `legacy <file> --base <ref>` prints the `refs.json` legacy row of an edited spec copy.
Outside the forge's home (the key forge_home) `check` judges what the project has begun: see something_to_judge and owes_card.
The base of `check` is read as every base job reads it: --base, else FORGE_BASE (ci.py), through ratchets.base_of.
Exit: 0 green, 1 red, 2 cannot judge (refs.json, SOURCES.md, plan copy, a file's encoding, no card headings at home, work list, a
dead scanner, a key of the project data file).
Importable: line_ref_tokens(text) (B11's add/repeat/set refuse a line reference by this one pattern), card_headings,
card_states(root) -> (not built, not judged), cards_not_built(root) (B15's `late`) and record_hints(root, rel, ids) (worklist.py's
stderr hints after a write)."""
import argparse
import fnmatch
import hashlib
import json
import os
import re
import subprocess
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import project
import ties
import ratchets  # noqa: E402  B20's one allow-list judge, one refusal, one file reader, one base reader
import words  # noqa: E402  B3's plan resolver: the one resolver of plan keys
import journal  # noqa: E402  N2: the one id grammar (id_form)

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
Cannot = ratchets.Refuse  # a verdict cannot be given: exit 2, never green
NUM = r"\d+(?:-\d+)?(?:,\d+)*"
URL = re.compile(r"[A-Za-z][\w+.-]*://[^\s)>\]`]*")  # a scheme URL carries a port, not a line
FILE_REF = re.compile(r"(?<![\w./\\-])[\w./\\-]*?[\w-]\.[A-Za-z]\w*:" + NUM + r"(?!\w)")
# the number has at most two digits: "plan 1234 bytes" and "plan 40,000 bytes" are counts, no key (retro sweep F5)
PLAN_KEY = re.compile(r"(?<![\w.-])plan (\d{1,2}[^\W\d_]?(?:\.\d+)?)(?![\w:]|\.\d|,\d{3}(?!\d))")
# an id-like token (starts like an id), judged by journal.id_form("L"): a malformed one is red, not skipped (N2)
L_TOKEN = r"L-[0-9][A-Za-z0-9]*"  # the one text of the L token shape: LIST_ID (cites) and Forms.both (card lines) read it (review t-9742 F2)
LIST_ID = re.compile(r"(?<![\w-])" + L_TOKEN + r"(?![\w-])")
# the one door text of an unresolved L id: the malformed, cannot-resolve and card-line refusals all read it (review t-9748 A)
DOOR = "(door: add the record or an allow row in forge/refs.json, or in its twin in forge/project for the project's own files and records%s)" % words.OFF_BRANCH
L_DOOR = words.id_expect("L") + ", or fix the token " + DOOR  # the expectation text is words.py's: one text for the same defect (t-9764JGZ)
# one door per family of the id refusals below (L-162JGZ, re-review t-9748 D): a heading family, a plan-key family, a status family
HEAD_DOOR = "(door: give the id exactly one heading under forge/specs, or an allow row in forge/refs.json, or in its twin in forge/project for the project's own files and records)"
PLAN_DOOR = "(door: cite a plan key that stands exactly once in the plan copy, or an allow row in forge/refs.json, or in its twin in forge/project for the project's own files and records)"
REWORD = "; or reword so that the number does not follow the word plan"
STATUS_DOOR = "(door: keep one `- status:` line per card; delete or move the second)"
OWNS = re.compile(r"^- owns\b[^:]*:(.*)")  # `- owns:` and `- owns (inside accepted cards):` (t-2104 F5)
POINTER = re.compile(r"^- `[^`]+`(: .*)?$")
KEYS = ("forge_home", "project_files", "code", "plan_page")
SKIP_DIRS = {".git", "__pycache__", "node_modules", ".venv"}
# slimming pass 3 (archive scope): a built card moved to forge/archive keeps resolving by its one heading there; the archive is never scanned
HEAD_FILE = re.compile(r"forge/(specs/[^/]+|archive/.+)\.md")


class Forms:
    """The card id form, read from the `card_id` row of refs.json (`A<n> | B<n> | C<d>-<n>`): one source for the heading, the
    word and the card line (t-2104 F6: the form had been hard-coded three times, the row never read)."""

    def __init__(self, row):
        alts = [a.strip() for a in str(row or "").split("|")]
        if not all(re.fullmatch(r"(?:[A-Za-z]|<n>|<d>|-)+", a) and "<" in a for a in alts):
            raise Cannot("forge/refs.json card_id: not alternatives of `X<n>` / `X<d>-<n>`: %r" % (row,))
        one = "|".join(a.replace("<n>", r"\d+").replace("<d>", r"\d") for a in alts)
        self.heading = re.compile(r"^### (%s) " % one)
        self.word = re.compile(r"(?<![\w./\\:-])(%s)(?!\w|-\d|\.\w)" % one)
        # the ids may be followed by a remark: ci.yml (`C1-6 (amended by B8). ...`) and older files already end the line that way
        # t-9713 (f): a probe or one-off file waiting on a work-list record names it `L-<n>` instead of a card
        both = one + "|" + L_TOKEN
        self.line = re.compile(r"card:\s*((?:%s)(?:\s*,\s*(?:%s))*)(?:\s*$|\s*[(;.:]|\s+--)" % (both, both))


def glob_match(glob, rel):
    """A glob against a path that may not exist yet (an owns path, a cited name): fnmatch, under any folder."""
    g = glob[3:] if glob.startswith("**/") else glob
    return fnmatch.fnmatchcase(rel, g) or fnmatch.fnmatchcase(rel, "*/" + g)


def spec_aliases(root):
    """Aliases of the spec files that exist, read from forge/specs/ (t-2104 F3): `plan`, `spec`, `part4b-2` for each file
    `...-plan.md`, `...-spec.md`, `...-spec-part4b-2.md`."""
    out = set()
    folder = os.path.join(root, "forge", "specs")
    for name in os.listdir(folder) if os.path.isdir(folder) else ():
        m = re.search(r"-(plan|spec)\.md$", name) or re.search(r"-spec-(part[\w-]+)\.md$", name)
        if m:
            out.add(m.group(1))
    return out


def all_aliases(root, cfg):
    return sorted(spec_aliases(root) | set(cfg["line_ref_aliases"]), key=lambda a: (-len(a), a))


def line_ref_tokens(text, aliases=None):
    """[(line number, token)] of line references: `<alias>:<n>` and `<name>.<ext>:<n>` (with -n and ,n); scheme URLs skipped.
    No aliases given: those of this repository (spec files present plus refs.json line_ref_aliases)."""
    aliases = aliases if aliases is not None else all_aliases(ROOT, load_cfg(ROOT))
    alias = re.compile(r"(?<![\w.:/\\-])(?:%s):%s(?!\w)" % ("|".join(re.escape(a) for a in aliases), NUM))
    out = []
    for n, line in enumerate(text.split("\n"), 1):
        line = URL.sub(lambda m: " " * len(m.group(0)), line)
        out += [(n, m.group(0)) for rx in (alias, FILE_REF) for m in rx.finditer(line)]
    return out


def norm(p):
    return p.replace("\\", "/")


def tracked(root):
    """B20 wants TRACKED files (git ls-files), which ratchets.files_of (a disk glob) is not; the walk is the no-git fallback."""
    got = ratchets.tracked(root)
    if got is not None:
        return [x for x in got if os.path.isfile(os.path.join(root, x))]
    print("refs: git ls-files unavailable, walked the tree", file=sys.stderr)  # N5: git absent used to raise, then walked silently
    out = []
    for d, dirs, names in os.walk(root):
        dirs[:] = [x for x in dirs if x not in SKIP_DIRS]
        out += [norm(os.path.relpath(os.path.join(d, n), root)) for n in names]
    return sorted(out)


def matching(root, rels, patterns):
    """The tracked files among the files_of(patterns) disk glob."""
    return sorted(set(ratchets.files_of(root, patterns)) & set(rels))


def strict(rel, raw):
    try:
        return raw.decode("utf-8")
    except UnicodeDecodeError:
        raise Cannot("%s: not UTF-8, an unread file is never clean" % rel)


def allow_key(row):
    return (row["file"], row["token"])


def allow_sites(root, rels, rows, found):
    """[((file, token), message)] as ratchets.judge_list reads them against the allow rows: a finding a glob row covers counts
    under the row's own (glob, token), and under its (file, token) too only when an exact row holds that, so neither row is
    stale. A `file` naming a tracked file is that file alone, whatever signs it holds."""
    exact = {allow_key(r) for r in rows}
    globs = [(allow_key(r), set(matching(root, rels, [r["file"]]))) for r in rows
             if set("*?[") & set(str(r["file"])) and r["file"] not in rels]
    sites = []
    for rel, tok, _kind, _line, msg in found:
        covering = [key for key, files in globs if key[1] == tok and rel in files]
        own = [(rel, tok)] if (rel, tok) in exact or not covering else []
        sites += [(key, msg) for key in own + covering]
    return sites


def load_cfg(root):
    cfg = ratchets.table(root, "forge/refs.json")
    if not isinstance(cfg, dict):
        raise Cannot("forge/refs.json malformed: not an object")
    for k, default in (("scan", []), ("code_kinds", []), ("line_ref_aliases", []), ("line_ok", []),
                       ("allow", []), ("legacy", []), ("local_roots", []), ("path_scan", []), ("path_suffixes", [])):
        cfg.setdefault(k, default)
    if "card_id" not in cfg:
        raise Cannot("forge/refs.json: no card_id row")
    for row in cfg["allow"]:
        ratchets.row_key(allow_key, row, "forge/refs.json allow row")
    return cfg


def card_headings(root, rels, forms):
    """{card id: [card files holding its `### <id> ` heading]} across forge/specs/*.md and forge/archive (card_index's files)."""
    return {k: v["files"] for k, v in card_index(root, rels, forms).items()}


def header_cols(cells):
    low = [c.lower() for c in cells]
    name = next((i for i, c in enumerate(low) if c in ("file", "path")), None)
    return (name, low.index("sha256")) if name is not None and "sha256" in low else ()


def source_row(src, line, cells, cols):
    m = re.match(r"\S+", cells[cols[0]]) if len(cells) > max(cols) else None
    if not m or not re.fullmatch(r"[0-9a-f]{64}", cells[cols[1]]):
        raise Cannot("%s: table row does not parse: %s" % (src, line.strip()[:80]))
    return m.group(0), cells[cols[1]]


def table_rows(src, text):
    """[(path cell, sha256)] of the tables of one SOURCES.md. L-55: every line between a table's first and last row is
    accounted for: a blank line ends the table, a non-blank line without a pipe inside it and a row under a header
    header_cols does not know (including a headerless first line, one row too) are Cannot naming the row, never skipped (the class closed in carry.py)."""
    cols, rows, inside = None, [], False
    for line in text.split("\n"):
        if not line.strip():
            cols, inside = None, False
            continue
        if not line.strip().startswith("|"):
            if inside:
                raise Cannot("%s: line inside a table does not start with a pipe: %s" % (src, line.strip()[:80]))
            continue
        cells = [c.strip() for c in line.strip().strip("|").split("|")]
        if not inside:
            cols, inside = header_cols(cells), True
            if not cols:  # F5 (AR-27): a first line that is no header is a data row or a foreign table: never read as a header
                raise Cannot("%s: first line of a table is no file/sha256 header: %s" % (src, line.strip()[:80]))
        elif set("".join(cells)) <= set("-: "):
            continue
        else:
            rows.append(source_row(src, line, cells, cols))
    if not rows:
        raise Cannot("%s: no table of path and sha256 rows" % src)
    return rows


def parse_sources(root, rels):
    """{repo-relative copy: recorded sha256} from every SOURCES.md table."""
    out = {}
    for src in [r for r in rels if r.rsplit("/", 1)[-1] == "SOURCES.md"]:
        for name, sha in table_rows(src, ratchets.text_file(root, src)):
            here = norm(os.path.normpath(os.path.join(os.path.dirname(src), name)))
            out[here if here in rels else norm(name)] = sha
    return out


def code_files(root, cfg, rels):
    """{tracked code file: its comment leader}; the first code_kinds row that matches wins."""
    out = {}
    for row in cfg["code_kinds"]:
        for rel in matching(root, rels, [row["glob"]]):
            out.setdefault(rel, row["comment"])
    return out


def card_ids_of(text, comment, forms):
    """The ids of the card line within the first 3 lines, or None."""
    for line in text.split("\n")[:3]:
        s = line.strip()
        m = forms.line.match(s[len(comment):].strip()) if s.startswith(comment) else None
        if m:
            return [x.strip() for x in m.group(1).split(",")]
    return None


def card_line_findings(rel, text, comment, heads, forms, list_has=lambda i: False):
    """[(rel, token, kind, line, message)]; the token is what an allow row names: the id, or `card line` when none is named.
    An `L-<n>` id is judged by the work list (list_has(id)), a card id by its heading."""
    if not text.strip():
        return []  # an empty file is exempt
    ids = card_ids_of(text, comment, forms)
    if ids is None:
        loose = re.search(r"%s\s*card:\s*([^\s,;(]+)" % re.escape(comment), "\n".join(text.split("\n")[:3]))
        tok = loose.group(1) if loose else "card line"
        return [(rel, tok, "cardline", 0, "%s: no `%s card: <id>` line in the first 3 lines%s" % (
            rel, comment, " (it names %s)" % tok if loose else ""))]
    bad = [i for i in ids if i.startswith("L-") and not re.fullmatch(journal.id_form("L"), i)]
    lists = [i for i in ids if i.startswith("L-") and i not in bad and not list_has(i)]
    return [(rel, i, "cardline", 0, "%s: card line names %s: malformed id; %s" % (rel, i, L_DOOR)) for i in bad] + [
        (rel, i, "cardline", 0, "%s: card line names %s: not in the work list; %s" % (rel, i, DOOR)) for i in lists] + [
        (rel, i, "cardline", 0, "%s: card line names %s: %s" % (
            rel, i, ("no heading" if i not in heads else "headings in " + ", ".join(heads[i])) + "; " + HEAD_DOOR))
        for i in ids if heads and not i.startswith("L-") and len(heads.get(i, [])) != 1]


def list_ids(root):
    """L-<n> ids the work list holds, or None when B11 is not built or the list is absent; unreadable -> Cannot."""
    tool = os.path.join(root, "forge", "tools", "worklist.py")
    if not os.path.isfile(tool) or not os.path.isfile(os.path.join(root, "forge", "worklist.yaml")):
        return None
    r = subprocess.run([sys.executable, "-B", tool, "ids"], capture_output=True, cwd=root)
    if r.returncode != 0:
        raise Cannot("forge/worklist.yaml unreadable: worklist.py ids exit %d" % r.returncode)
    # whole lines, never findall: findall turned a listed tagged id into its plain prefix (N2)
    return {ln.strip() for ln in r.stdout.decode("utf-8", "replace").split("\n")
            if re.fullmatch(journal.id_form("L"), ln.strip())}


class Ctx:
    def __init__(self, root, cfg, heads, forms, home=True, notes=None, plan=None):
        self.root, self.cfg, self.heads, self.forms = root, cfg, heads, forms
        self.home, self.notes = home, [] if notes is None else notes
        self.ids, self.plan = "unread", plan
        self.aliases = all_aliases(root, cfg)

    def line_ok(self, token):
        name = norm(token.rsplit(":", 1)[0])
        return any(glob_match(row["glob"], name) for row in self.cfg["line_ok"])

    def list_has(self, rid):
        if self.ids == "unread":
            self.ids = list_ids(self.root)
        return self.ids is not None and rid in self.ids


def key_findings(ctx, rel, text):
    """[(kind, token, line number, message)] of keys and line references in one scanned text; kind line|card|plan|list."""
    out = [("line", tok, n, "line reference " + tok) for n, tok in line_ref_tokens(text, ctx.aliases)]
    for n, line in enumerate(text.split("\n"), 1):
        line = URL.sub(" ", line)
        if ctx.forms.heading.match(line):
            continue  # the heading itself is the target, not a citation
        for m in ctx.forms.word.finditer(line):
            k = m.group(1)
            got = ctx.heads.get(k, [])
            if ctx.heads and len(got) != 1:  # no heading at all: the project has no card yet
                out.append(("card", k, n, "card id %s %s" % (k, ("has no heading" if not got else "has headings in " + ", ".join(got)) + "; " + HEAD_DOOR)))
        for m in PLAN_KEY.finditer(line):
            ok = words.plan_key_ok(ctx.root, m.group(1), ctx.plan)
            if ctx.plan is None:
                note = "plan keys not judged: this project keeps no plan page"
                ctx.notes += [] if note in ctx.notes else [note]
            elif ok is None:
                raise Cannot("plan page %s unreadable: cannot judge `plan %s` in %s" % (ctx.plan, m.group(1), rel))
            elif not ok:
                out.append(("plan", m.group(0), n, "plan key `%s` does not resolve exactly once; %s" % (m.group(0), PLAN_DOOR)))
        for m in LIST_ID.finditer(line):
            if not re.fullmatch(journal.id_form("L"), m.group(0)):
                out.append(("list", m.group(0), n, "malformed id %s; %s" % (m.group(0), L_DOOR)))
            elif not ctx.list_has(m.group(0)):
                out.append(("list", m.group(0), n, "cannot resolve %s: %s; %s" % (
                    m.group(0), "no work list" if ctx.ids is None else "not in the list", DOOR)))
    return out


def legacy_kind(kind):
    return kind in ("line", "card")


def path_exists(p, rels):
    p = norm(p).rstrip("/")
    return p in rels or any(r.startswith(p + "/") for r in rels)


def agents_findings(ctx, rels):
    """B16 class 4: AGENTS.md is a heading and pointer lines only; every backticked path exists. At the forge's home alone:
    elsewhere the page holds the project's own text beside the pointers."""
    if not ctx.home:
        return [], ["AGENTS.md not judged: a page of the project"]
    if "CLAUDE.md" not in rels:
        return [], ["AGENTS.md not judged: no CLAUDE.md (C1-1)"]
    if "AGENTS.md" not in rels:
        return ["AGENTS.md: absent (C1-1 landed, B16 class 4)"], []
    red = []
    for n, line in enumerate(ratchets.text_file(ctx.root, "AGENTS.md").split("\n"), 1):
        if not line.strip() or line.startswith("#"):
            continue
        if not POINTER.match(line):
            red.append("AGENTS.md:%d: AGENTS.md holds text, not a pointer" % n)
            continue
        red += ["AGENTS.md:%d: pointer path does not exist: %s" % (n, p)
                for p in re.findall(r"`([^`]+)`", line) if not path_exists(p, rels)]
    return red, []


class PathJudge:
    """B20 class 5: one word of a backticked token that looks like a path names a tracked path (or a basename)."""

    def __init__(self, ctx, rels):
        self.fold = (lambda s: s.lower()) if os.name == "nt" else (lambda s: s)
        self.tracked = {self.fold(r) for r in rels}
        self.bases = {self.fold(r.rsplit("/", 1)[-1]) for r in rels}
        self.roots = [self.fold(norm(r)).rstrip("/") for r in [ctx.root] + list(ctx.cfg["local_roots"])]
        self.suffixes = tuple(ctx.cfg["path_suffixes"])

    def word(self, w, cut=""):
        """None (fine or not a path), ("note", why) or ("red", why); cut = the uncut word when w was cut at `::` or `#`."""
        f = self.fold(norm(w))
        if re.match(r"[A-Za-z]:/|/|~", f):
            top = next((r for r in self.roots if f.startswith(r + "/")), None)
            if top is None:
                return "note", "not judged: outside the repository: %s" % w
            f = f[len(top) + 1:]
        if "/" in f:
            f = f.rstrip("/")
            folder = f not in self.tracked and any(r.startswith(f + "/") for r in self.tracked)
            # AR-27: a folder before a cut proves nothing about what follows it (`forge/tools#gone.md` was green)
            ok, w = (not cut, cut or w) if folder else (f in self.tracked, w)
        else:
            ok = f in self.bases
        return None if ok else ("red", "path does not name a tracked file: %s (door: write the path, or an allow row)" % w)

    def path_like(self, w):
        # a regex escape such as backslash-b is not a path (N3: scout.md:8 gave a false note)
        return bool(w) and not re.match(r"\\[A-Za-z]", w) and not re.search(r"[<>*{]", w) and ("/" in w or "\\" in w or w.endswith(self.suffixes))


def words_of(text):
    """(line number, word, the uncut word or "") for every word of every backticked token, cut at its first `::` or `#`;
    flat, so the caller nests less."""
    for n, line in enumerate(text.split("\n"), 1):
        for tok in re.findall(r"`([^`\n]+)`", line):
            for x in tok.split():
                parts = re.split(r"::|#", x)
                yield n, parts[0].rstrip(".,;:)"), x.rstrip(".,;:)") if len(parts) > 1 else ""


def path_findings(judge, rel, text):
    """([(rel, word, kind, line, message)] red, [notes])."""
    red, notes = [], []
    for n, w, uncut in words_of(text):
        got = judge.word(w, uncut) if judge.path_like(w) else None
        if got and got[0] == "note":
            notes.append("%s:%d: %s" % (rel, n, got[1]))
        elif got:
            red.append((rel, w, "path", n, "%s:%d: %s" % (rel, n, got[1])))
    return red, notes


def named_judge(name, sites, rows, scanned, msgs):
    """N4: a dead scanner names which list it judged (`allow` or `legacy`)."""
    try:
        return ratchets.judge_list(sites, rows, allow_key, scanned, scanned, msgs.append,
                                   door="; door: with every fault mended, delete the rows by hand" if scanned else "")
    except Cannot as e:
        raise Cannot("%s list: %s" % (name, e))


def at_base(root, base, rel):
    r = ratchets.git(root, "show", "%s:%s" % (base, rel))
    return r.stdout if r.returncode == 0 else None


def held_tokens(text, ctx):
    return {t for _, t in line_ref_tokens(text, ctx.aliases)} | {m.group(1) for m in ctx.forms.word.finditer(text)}


def base_findings(ctx, base, notes):
    """`check --base`: a legacy row only shrinks (AR-20)."""
    root, red = ctx.root, []
    doc = ratchets.table(root, "forge/refs.json", base, notes.append, project.TREE)
    try:
        old = {r["file"]: set(r["tokens"]) for r in doc.get("legacy", [])} if doc else {}
    except (KeyError, TypeError, AttributeError):
        raise Cannot("forge/refs.json at %s is malformed" % base)
    for row in ctx.cfg["legacy"]:
        f, toks = row["file"], set(row["tokens"])
        if f in old:
            red += ["%s: legacy row gains token %s against %s" % (f, t, base) for t in sorted(toks - old[f])]
        else:
            raw = at_base(root, base, f)
            held = held_tokens(strict(f, raw), ctx) if raw is not None else set()
            red += ["%s: new legacy row lists %s, which the bytes at %s do not hold" % (f, t, base) for t in sorted(toks - held)]
    # one door, inside the last finding, so the count stays
    return red[:-1] + [last + "\n" + ratchets.ci.BASE_DOOR for last in red[-1:]] if doc is not None else red  # S4: born, no door


def sources_status(root, rels):
    status = {}
    for rel, sha in parse_sources(root, rels).items():
        if rel in rels:
            status[rel] = "frozen" if hashlib.sha256(ratchets.raw_of(root, rel)).hexdigest() == sha else "edited"
    return status


def pinned_sources(root):
    """The repo-relative copies pinned by a SOURCES.md row: the one reader (parse_sources), for the carrier exemption."""
    return {rel for rel in parse_sources(root, tracked(root))}


def words_findings(ctx):
    """L-56: a file-and-line reference in a record of the owner-words store is red, naming the record id. A `carrier` token is
    exempt only into a pinned SOURCES row or outside the repository (words.carrier_exempt); 169 of 373 carriers hold `file:line`."""
    if not os.path.isfile(os.path.join(ctx.root, words.REG)):
        return []
    halves, err = words.read_halves(ctx.root)
    if err:
        raise Cannot(err)
    pinned = pinned_sources(ctx.root)
    # a shipped record is history outside the home; each finding names the registry the record stands in
    places = [(words.REG, halves.own)] + ([(words.FORGE_REG, halves.forge)] if ctx.home else [])
    return ["%s: %s: %s: line reference %s%s" % (rel, r.get("id"), k, tok, words.twin_note(k, tok, ctx.root))
            for rel, records in places for r in records
            for k, tok in words.line_refs(r, ctx.root, pinned, lambda t: line_ref_tokens(t, ctx.aliases))]


def has_record(root):
    """A line of the work list or a record of the project's registry: either shows the project has begun."""
    if os.path.isfile(os.path.join(root, words.REG)):
        records, err = words.read_half(root, words.REG)
        if err:
            raise Cannot(err)
        if records:
            return True
    return bool(list_ids(root))


def something_to_judge(root, own, heads, notes):
    """False outside the home with no card and no record; notes name what is left out; no card at home is no verdict."""
    if heads and own["forge_home"]:
        return True
    if own["forge_home"]:
        raise Cannot("forge/specs/ and forge/archive hold no card heading: never green on no data")
    if not heads and not has_record(root):
        notes.append("no cards yet: not judged")
        return False
    if not heads:
        notes.append("no cards yet: card ids not judged")
    if not project.paths(own["code"], "refs"):
        notes.append("card lines not judged: no code row with the word refs")
    return True


def shipped(own, rel):
    """Outside the home, a file of the forge: a card id, a plan key and an L id there are another project's history."""
    return not own["forge_home"] and project.covers(ties.GENERAL, rel) and words.general(rel, own)


def owes_card(own, rel):
    """At home every code file owes a card line; outside only the project's own under a `code` row with the word refs, since
    a shipped file's card is another project's."""
    if own["forge_home"]:
        return True
    # `**` also stands for no part, so a row that names one file holds that file
    return not shipped(own, rel) and project.covers([p + "/**" for p in project.paths(own["code"], "refs")], rel)


def file_hits(ctx, own, rel, text):
    """key_findings of one scanned text as check keeps them: outside the home a file of the forge is judged for lines alone."""
    hits = key_findings(ctx, rel, text)
    if shipped(own, rel) and any(h[0] != "line" for h in hits):
        hits = [h for h in hits if h[0] == "line"]
        ctx.notes.append("%s: keys not judged: a file of the forge (a page of your own: name it in project_files)" % rel)
    return hits


def scan_findings(ctx, own, scan, status, legacy):
    """(found, seen, red): every finding of the scanned texts before any allow row; the old tokens of each edited copy; the
    edited copies that hold tokens and have no legacy row (red, with their door)."""
    found, seen, red = [], {}, []
    for rel in scan:
        hits = file_hits(ctx, own, rel, ratchets.text_file(ctx.root, rel))
        if status.get(rel) == "edited":
            seen[rel] = {h[1] for h in hits if legacy_kind(h[0])}
            if seen[rel] and rel not in legacy:
                red.append("%s: copy edited and no legacy row; run: python -B forge/tools/refs.py legacy %s --base <ref>" % (rel, rel))
                continue
        found += [(rel, tok, kind, n, msg) for kind, tok, n, msg in hits]
    return found, seen, red


def judged_reds(ctx, found, open_ids, status, legacy):
    """The messages of the findings no allow row, no line_ok target and no legacy token covers."""
    red = []
    for rel, tok, kind, n, msg in found:
        edited = status.get(rel) == "edited"
        if (rel, tok) not in open_ids or (kind == "line" and ctx.line_ok(tok)):
            continue
        if edited and legacy_kind(kind) and tok in legacy.get(rel, ()):
            continue
        pre = "new " if edited and kind == "line" else "unresolved id: " if edited and kind == "card" else ""
        red.append(msg if kind in ("path", "cardline") else "%s:%d: %s%s" % (rel, n, pre, msg))
    return red


def allow_reds(ctx, rels, found, status, legacy, scanned, msgs):
    """The reds left of `found` after the allow rows; msgs gets the stale and reasonless rows."""
    rows = ctx.cfg["allow"]
    # B20: ONE rule for every allow list (ratchets.judge_list): a dead scanner is exit 2 before stale, then stale, then no reason
    open_sites, _, _ = named_judge("allow", allow_sites(ctx.root, rels, rows, found), rows, scanned, msgs)
    return judged_reds(ctx, found, {s[0] for s in open_sites}, status, legacy)


def begun(root):
    """(ctx, own, tracked files, notes) as check starts; ctx None when the project has nothing to judge."""
    cfg, notes = load_cfg(root), []
    own = ratchets.settings(root, KEYS, notes.append)
    forms = Forms(cfg["card_id"])
    rels = tracked(root)
    heads = card_headings(root, rels, forms)
    if not something_to_judge(root, own, heads, notes):
        return None, own, rels, notes
    return Ctx(root, cfg, heads, forms, own["forge_home"], notes, own["plan_page"]), own, rels, notes


def record_hints(root, rel, ids):
    """[(record id, message)]: what check would say of these records of the work list `rel`, each on its stored line."""
    root = os.path.abspath(root)
    ctx, own, rels, _ = begun(root)
    if ctx is None or rel not in matching(root, rels, [row["glob"] for row in ctx.cfg["scan"]]):
        return []
    lines = enumerate(ratchets.text_file(root, rel).split("\n"), 1)
    at = {json.loads(s.rstrip(","))["id"]: (n, s) for n, s in lines if s.startswith("  {")}
    out = []
    for rid in ids:
        n, line = at[rid]
        found = [(rel, tok, kind, n, msg) for kind, tok, _, msg in file_hits(ctx, own, rel, line)]
        if found:  # none is no dead scanner: one record is not the scope
            reds = allow_reds(ctx, rels, found, {}, {}, 1, [])  # stale rows are check's to say
            out += [(rid, m + REWORD if m.endswith(PLAN_DOOR) else m) for m in reds]
    return out


def check(root, base=None):
    """base: a commit already resolved by ratchets.base_of (--base, else FORGE_BASE as ci.py passes it), or None."""
    ctx, own, rels, notes = begun(root)
    if ctx is None:
        return None, notes
    cfg = ctx.cfg
    status = sources_status(root, rels)
    legacy = {r["file"]: set(r["tokens"]) for r in cfg["legacy"]}
    scan = [r for r in matching(root, rels, [row["glob"] for row in cfg["scan"]]) if status.get(r) != "frozen"]
    found, seen, red = scan_findings(ctx, own, scan, status, legacy)
    red += status_findings(root, rels, ctx.forms) + words_findings(ctx)
    for rel, comment in code_files(root, cfg, rels).items():
        if status.get(rel) != "frozen" and owes_card(own, rel):
            found += card_line_findings(rel, ratchets.text_file(root, rel), comment, ctx.heads, ctx.forms, ctx.list_has)
    a_red, a_notes = agents_findings(ctx, rels)
    red += a_red
    notes += a_notes
    judge = PathJudge(ctx, rels)
    for rel in matching(root, rels, cfg["path_scan"]):
        p_red, p_notes = path_findings(judge, rel, ratchets.text_file(root, rel))
        found, notes = found + p_red, notes + p_notes
    msgs = []
    red += allow_reds(ctx, rels, found, status, legacy, len(scan), msgs)
    rows = [{"file": r["file"], "token": t, "reason": r.get("reason", "")} for r in cfg["legacy"] for t in r["tokens"]]
    old = [((r, t), "") for r in seen for t in seen[r]]
    named_judge("legacy", old, rows, len(seen), msgs)
    red += msgs
    if base:
        red += base_findings(ctx, base, notes)
    else:
        notes.append("legacy rows not judged against a base")
    return red, notes


def strip_local(p, cfg):
    for lr in cfg["local_roots"]:
        top = norm(lr).rstrip("/") + "/"
        if p.startswith(top):
            return p[len(top):]
    return p


def spec_owns(root, rels, cfg):
    """{card id: [owned paths]} from each card's `- owns ...:` line (the `(inside accepted cards)` forms too)."""
    out, forms = {}, Forms(cfg["card_id"])
    for rel in [r for r in rels if HEAD_FILE.fullmatch(r)]:  # the same files as card_index: an archived built card keeps its owns (review t-9922)
        for cid, own in owns_lines(ratchets.text_file(root, rel), forms):
            paths = [norm(p.strip("`;.")) for p in re.split(r"[,\s]+", own) if "/" in p or "." in p]
            out.setdefault(cid, []).extend(strip_local(p, cfg) for p in paths)
    return out


def owns_lines(text, forms):
    """(card id, owns text) for each `- owns ...:` line under a card heading; a plain heading ends the card."""
    cur = None
    for line in text.split("\n"):
        m, own = forms.heading.match(line), OWNS.match(line)
        if m:
            cur = m.group(1)
        elif line.startswith("#"):
            cur = None
        elif cur and own:
            yield cur, own.group(1)


def card_dirs(root, out=print):
    """The folders whose owns make a card one with code: the `code` rows with the word refs."""
    return tuple(p + "/" for p in project.paths(ratchets.settings(root, ("code",), out)["code"], "refs"))


def card_states(root, cfg=None, dirs=None):
    """B15's `late` input: (not built, not judged). Not built: a card whose owns name a code-kind path or a folder under
    dirs (card_dirs of root) and that no code file names. Not judged: every other card with a heading (no code owns: its state is unknown,
    never `built`, never `not built`)."""
    cfg = cfg or load_cfg(root)
    forms, rels = Forms(cfg["card_id"]), tracked(root)
    named, own = set(), None
    if os.path.isfile(os.path.join(root, project.REL)):  # carry reads a tree older than the data file: nothing is shipped there
        own = ratchets.settings(root, ("forge_home", "project_files"), str)
    for rel, comment in code_files(root, cfg, rels).items():
        if own and shipped(own, rel):
            continue  # a shipped file's card is another project's: no evidence that ours is built
        named |= set(card_ids_of(ratchets.text_file(root, rel), comment, forms) or ())
    kinds = [row["glob"] for row in cfg["code_kinds"]]
    dirs = card_dirs(root) if dirs is None else dirs
    code = lambda p: p.startswith(dirs) or any(glob_match(g, p) for g in kinds)
    owners = {c for c, ps in spec_owns(root, rels, cfg).items() if any(code(p) for p in ps)}
    order = lambda c: [int(x) for x in re.findall(r"\d+", c)]
    return sorted(owners - named, key=order), sorted(set(card_headings(root, rels, forms)) - owners, key=order)


def cards_not_built(root, cfg=None):
    return card_states(root, cfg)[0]


def card_index(root, rels=None, forms=None):
    """B15's resolver (import, never a copy): {card id: {"files": [card files (forge/specs, forge/archive) with its heading], "keys": its `- keys:`
    lines joined by one space in file order, or None, "status": the word of its FIRST `- status:` line or None,
    "status_files": [the card file of each `- status:` line]}}; a second status line is red in check (status_findings).
    A heading twice shows as two files; a section ends at the next `#` line."""
    forms = forms or Forms(load_cfg(root)["card_id"])
    rels, out, cur = tracked(root) if rels is None else rels, {}, None
    for rel in (r for r in rels if HEAD_FILE.fullmatch(r)):
        for line in ratchets.text_file(root, rel).split("\n"):
            m = forms.heading.match(line)
            if m:
                cur = out.setdefault(m.group(1), {"files": [], "keys": None, "status": None, "status_files": []})
                cur["files"].append(rel)
            elif line.startswith("#"):
                cur = None
            elif cur is not None and line.startswith("- keys:"):
                cur["keys"] = " ".join(filter(None, (cur["keys"], line)))  # C4-1 has two keys lines: both are its keys
            elif cur is not None and line.startswith("- status:"):  # AR-27: the first line stays the one read; a second is red
                cur["status_files"].append(rel)
                cur["status"] = cur["status"] if len(cur["status_files"]) > 1 else (line[9:].split() + [None])[0]
    return out


def status_findings(root, rels, forms):
    """AR-27 (review t-2123 part 2 r2, the status analog of two keys lines): a card with two `- status:` lines is red once,
    naming the file of its second line; an ambiguous card never lets one reading pass in silence."""
    return ["%s: card %s has two status lines; %s" % (c["status_files"][1], k, STATUS_DOOR) for k, c in card_index(root, rels, forms).items()
            if len(c["status_files"]) > 1]


def legacy_row(root, rel, base):
    cfg = load_cfg(root)
    raw = at_base(root, base, rel)
    if raw is None:
        raise Cannot("%s absent at %s" % (rel, base))
    forms = Forms(cfg["card_id"])
    ctx = Ctx(root, cfg, card_headings(root, tracked(root), forms), forms)
    return {"file": rel, "tokens": sorted({f[1] for f in key_findings(ctx, rel, strict(rel, raw)) if legacy_kind(f[0])})}


def main(argv=None):
    ap = argparse.ArgumentParser(prog="refs.py")
    ap.add_argument("--root")
    sub = ap.add_subparsers(dest="cmd", required=True)
    sub.add_parser("check").add_argument("--base")
    sub.add_parser("cards")
    lg = sub.add_parser("legacy")
    lg.add_argument("file")
    lg.add_argument("--base", required=True)
    a = ap.parse_args(argv)
    root = os.path.abspath(ratchets.root_of(a))
    try:
        if a.cmd == "cards":
            ids = cards_not_built(root)
            print("not built: " + (", ".join(ids) if ids else "none"))
            return 0
        if a.cmd == "legacy":
            print(json.dumps(legacy_row(root, norm(a.file), ratchets.base_of(root, a.base)), ensure_ascii=False))
            return 0
        red, notes = check(root, ratchets.base_of(root, a.base))
    except Cannot as e:
        print("cannot judge: %s" % e)
        return 2
    for line in notes + (red or []):
        print(line)
    if red is None:  # nothing to judge is never shown as green
        return 0
    print("refs: %s" % ("red, %d findings" % len(red) if red else "green"))
    return 1 if red else 0


if __name__ == "__main__":
    sys.exit(ratchets.guarded(main))  # a name the console cannot show never ends the run
