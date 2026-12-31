# card: C1-4
"""Print a dispatch's header lines checked, or check a header already written (cards C1-4, B5).

dispatch.py [--root D] new --role R [--task T] --given P... --owns P... --non-goals X --handoff X --edges X --dod CMD
                           --siblings X [--docs X] [--test X] [--unknowns X] [--otherwise X] [--memory X] [--session S] [--seed-from D] [--worktree-base D] [--card C] [--carry-skip R]
                                                        issue the id (no --task), check the header and the owns, write one
                                                        `prepare` line; exit 0 only when check passes and the line is written
dispatch.py [--root D] header <task>                    print again the header `new` stored for the task (writes nothing, no id):
                                                        logs/journal/headers/<task>.txt, a cache of this machine, never committed
dispatch.py [--root D] form                             print forge/COORDINATOR.md, Dispatch form, then REQUIREMENTS (budget.py: at the move)
dispatch.py [--root D] check <file | ->                 one line `missing: <name>` per absent line; else ok
dispatch.py [--root D] context [--all] --owns P...      print the context lines alone (facts, never a verdict; --all lifts the caps)
`new` prints `context:` lines after the header when it has owns: mechanism paths, readers outside the owns, rule lines, sibling exits.
`new` of a task with earlier non-tooling rejects prints a `retry:` line and the evidence page's repeated-failure section (facts, no refusal),
and after a reject of cause spec two `retry:` lines quoting forge/COORDINATOR.md by section.
`new` prints after the header the role's own section of forge/project/ROLES.md, at most ROLE_MAX bytes (no page or no section: no line).
`new` with owns prints one `ci jobs:` line naming the built local jobs of forge/ci-jobs.json its DoD does not name, with the one ci.py command
that runs them against main (a fact, no refusal).
`new` adds the project's own words from the module of the key `dispatch_module`: a text of the `duties:` line after the cloud words and
fact lines; a fault of that module is one line, never a refusal.
`new --work L-n | "none -- <why>"` ties the task to the card it moves (field `work` of the prepare line). Where the root's work list holds
a live queued card the flag is owed, or the task's earlier value; a card that is absent, held, done or dropped is refused (exit 2).
`new` of a designer needs --memory (exit 2 without a sound one, with both forms, the search command and BRIEF_MINIMUM); the header holds it
as `memory line:`.
--non-goals, --edges, --siblings and --test take several values and may be repeated: values and their lines are joined by `; ` (F2 of 28.12.2026). A repeat of a single-value flag (ONCE) is refused, exit 2.
`new` of a builder with no --docs whose owns hold product code prints one `docs line:` naming the pages the map named by the key `docs_data` gives
them and the owns it has no page for, or, for any owns, why that file could not be used (no refusal).

`new`, `check` and `context` take the project's names from the keys of KEYS_OF (forge/project/project.json): a broken one is exit 2 with its
name; `form`, `header` and `new --help` read no key.

owns: repo-relative, or absolute inside the root or inside a linked worktree of its repository; the line stores them repo-relative
(held_by compares them across worktrees); --worktree-base D prints them in the header as D/<issued id>/<path> (t-2133 F1: the id
is issued from the main checkout, then the worktree is added there).
Exit: 0 ok, 1 something missing or repeated, an owns path outside the root and its worktrees or held by another prepared task
(B14: a refusal writes nothing), 2 unknown role, a newline in a single-value flag, no session id or a file that cannot be read. Lines inside fences or after > are no header lines.
Card B18 (d) paths: a given word that is absolute or holds a slash must exist (a given keeps its whole text when that exists, else its
first word is judged; URLs and prose with no slash print `not a path, not checked`), an owns path must exist or end ` (new)`; more
than 200 path entries is a refusal. (e) held owns: a path inside another open task's owns (per role, of its newest prepare that names any) refuses `new`; a path last written by a closed task whose
branch w/<task> is not in main only prints `note: ... (closed, not in main)` naming the latest such task, and a path a newer prepare dropped prints a note
naming its open task, never a refusal; open dispatches with no owns print `held owns: <n> open dispatches
carry no owns`. (f) the `duties:` line is printed by `new`; a header without it is `missing: duties`.
`check` gates nothing. The caps line reads forge/caps.json (card B5), a JSON array of rows with role,
tokens_warn, tokens_stop, wall_warn_s, wall_stop_s; absent, malformed or with no worker row -> `caps: missing`; a role
without its row -> the strictest worker row and a note (reader: hooks/budget.py; not loadable -> `caps: missing` naming it).
"""
import argparse
import ast
import contextlib
import functools
import importlib.util
import io
import itertools
import json
import os
import re
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import journal, project  # noqa: E401, E402 -- one lock, one writer, one state reader; the one reader of the project data file
import ratchets  # noqa: E402 -- is_test, the tree's names, the one json reader

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
ROLES = ("scout", "builder", "critic", "designer")
NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "docs", "test", "carry", "duties", "unknowns", "otherwise", "memory line")
PATHS = ("given", "owns")
# the single-value flags of `new` whose repeat is refused: argparse's own store silently kept the last
ONCE = ("role", "task", "handoff", "dod", "docs", "card", "carry-skip", "worktree-base", "session", "seed-from", "work", "memory")
FLAGS_MAX = 5  # ready `--work` flags in the refusal of a launch that names no card
# retro sweep F2: a second value of these was an argparse error, a repeated flag silently kept the last
JOINED = ("non_goals", "edges", "siblings", "test")
CAP = 200  # card B18 (d): path entries judged per dispatch; more is a refusal with a door, never a false ok
NEW = re.compile(r"\s+\(new\)$")  # an owns path that does not exist yet is marked so
# L-655BVV: a coordinator refused for a path on its own working branch read `mark it (new)` as "the file must be new";
# what the mark means stood only in the requirements print, so the refusal says it too
NEW_MEANS = "a new file, or one that lives only on another branch or worktree"
# card B18 (f), H35/H40: told at every dispatch, never hooked or counted
DUTIES = ("one verification run after your last edit, its output in your hand-back; you never run journal.py with accept or "
          "reject -- your verdict goes in your handoff")
# L-518LOQ: 19.12.2026, a designer drafted a node on an unmeasured property and the escalation came a round later
DUTY_UNKNOWNS = ("; a node that rests on an `unknowns:` property is drafted as its measuring step and stops there until the "
                 "measurement's file is in given")
# L-100: journal.py::beyond reached complexity 24 over crap_limit 20 unseen until the pre-push crap job (02.12.2026)
CRAP_CLAUSE = ("; report the complexity of every function you touched from python -B forge/tools/crap_ratchet.py --local --list, "
               "none above crap_limit; CI adds coverage: c * c * (1 - covered)^3 + c above crap_limit is red there (c the complexity); "
               "a test covers a function by running this checkout's own file, in pytest or in a child that keeps its environment "
               "and ends by itself, never a scratch copy")
# calibration 1 finding 1: 37 of 94 mechanism-path commits carried no axis line, 12 of them builders'
MECH_CLAUSE = ("; a commit on a mechanism path carries `axis 1: covered | queued | n/a <why>` or "
               "`axes: not a mechanism (<why>)`, and `tier: builder`")
# four builders of 24.12.2026 signed by a Co-Authored-By line typed into the dispatch prose while their own reminder named another model
SIGN_CLAUSE = ("; sign a commit with every attribution line your own session's host gave you (its system reminder), as it stands, "
               "and with none when it gave none; never copy one from the dispatch")
ORDER_ASK = "what comes first, what if two come at once, what if one never comes"  # the critic's clause, the minimum, the builder's line
ROLE_CLAUSES = {
    # 5666bce8, bd3b7f8f, 9cf18f42: states of a file left out, "who else orders this row" not asked
    "designer": ("; for each file, store or answer a node reads or writes the edges name its states (absent, empty, cut, busy, gone between "
                 "two calls); for each row, word or text a node orders you say who else writes or orders the same, a person included"),
    # 1e5c3234, 024e3060: pre-commit refused a verdict's probe value and a secret variable's name; "exact" with no condition
    "critic": ("; in the verdict mask a probe value shaped like a secret and name the AWS secret key variable in words, not by its literal name "
               "(pre-commit refuses both); a count or a match you call exact carries the condition under which it is; "
               # calibration 4: silent orders of events cost spec rejects; no verdict of five gave the builder's check in words
               "on a plan or a spec walk the order of events: " + ORDER_ASK + "; "
               "on a diff the Tests line says in words whether the builder's check would have shown the claimed effect failing"),
    # 9cf18f42, de1888d4: one side of a boundary untested; a process of another session stopped
    "builder": ("; a limit or condition you add on outside input has a test row on each side of it, a row over the test budget reported as not "
                "written; stop only a process you started, by its pid; "
               "hand back three lines: the effect you claim, the least check that could refute it, what it leaves unproven")}
# retro sweep F10: the cloud host's environment was typed into each dispatch by hand
CLOUD_CLAUSE = ("; cloud host: every python, git commit and git push command starts with PATH=$HOME/.forge-venv312/bin:$PATH "
                "(forge/CLOUD.md)")
CLOUD_UNKNOWN = ("; whether this is a cloud host is not judged (forge/hooks/session_start.py not loadable): on one, forge/CLOUD.md gives the "
                 "prefix of every command")
SESSION_START = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "hooks", "session_start.py")
ENVWORD = re.compile(r"[A-Za-z_]\w*=")  # a segment's leading word (foreign_write.parse's own test)
FOREIGN = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "hooks", "foreign_write.py")
HEAD = re.compile(r"^(%s):(.*)$" % "|".join(re.escape(n) for n in NAMES))
TICKS = re.compile(r"`[^`\n]+`")
WIDE = 2  # whole test files in one pytest run (no -k, no ::) that make it wide; t-9167 ran 2 for 807 s
PYTEST = re.compile(r"\bpytest\b([^;&|]*)")
TAIL = "`.,;:)]"  # trailing set of the word and of its cut, written once (t-9118 W3: `C:/x/spec.md;#h` was refused)
KEY = re.compile(r"^[A-Za-z0-9_-]+:(\s|$)")  # a drive path (C:/x) has a slash after its colon, so it is no key


# the one place that takes the project's keys; no other command here reads any
KEYS_OF = {"new": ("product_root", "product_rules", "docs_data", "code", "measure_root", "carry_ledgers", "chat_language", "dispatch_module", "results"),
           "check": ("product_root", "product_rules", "carry_ledgers"),
           "context": ("product_root", "product_rules", "code", "measure_root")}
TASK_WORD = re.compile(r"[A-Za-z0-9_-]{1,64}")  # a task word usable as a file name: no slash or dot, so no way out of the folder
ORDER_WORDS = ("first", "before", "after", "while", "until", "then", "order", "twice", "at once", "never comes")
ORDER = re.compile(r"\b(?:%s)\b" % "|".join(ORDER_WORDS), re.I)
# a minimum, never a limit (the owner's word of 30.12.2026); the one copy
BRIEF_MINIMUM = (
    "a designer's brief holds at least, in any order and form (a minimum, never a limit; only --memory is checked):",
    "  - the goal and its measure",
    "  - the facts with their commands",
    "  - the memory line, the same text as --memory: what the search found, or `not searched: <why>`",
    "  - the readers of every touched file",
    "  - the forks already ruled",
    "  - the order of events: " + ORDER_ASK,
    "  - the edges with their invariants",
    "  - the non-goals",
)
# what a first `new` trips on, told before the attempt (`form`, `new --help`); each line is what the code does (the edges line: advice, nothing counts), its number a constant's
# every line here is ASCII and under 200 characters: test_dispatch_paths.py refuses another
REQUIREMENTS = (
    "requirements of `dispatch.py new` (`not judged`: `new` does not check it):",
    "- every dispatch needs --session <id> (or FORGE_SESSION), --non-goals, --handoff, --edges, --dod and --siblings",
    "- --non-goals, --edges, --siblings, --test take several values and lines, joined by `; `; others hold no newline",
    "- given once, a repeat is refused: " + ", ".join("--" + f for f in ONCE),
    "- new work goes without --task (the id is issued); --task <id> only repeats a task already prepared or dispatched",
    "- where the work list holds a live card: --work <card id> or \"none -- <why>\"; with --task the earlier value is kept",
    "- an owns path absent under --root (%s) ends ` (new)`" % NEW_MEANS,
    "- a given entry that is absolute or holds a slash must exist (outside the checkout: its absolute path); `path::symbol` is legal",
    "- a builder needs --test, at least one --owns, and, where the project keeps carry ledgers, --card <id> or --carry-skip \"<reason>\"",
    "- a designer, and a builder owning paths of the product, needs --otherwise `<choice> -> <what happens>` or `none -- <why>`",
    "- a builder owning paths of the product or forge/tools/ names changed values by --changes <name>... (absent: a fact line)",
    "- a designer needs --memory and --unknowns `<property> | <how to measure>` or `none -- <why>`; the least a brief holds: `new --help`",
    "- a builder owning product code (the map of the key docs_data, code) names --docs; absent: a fact line",
    "- not judged: a result that is a text takes --test \"none -- a text\" and the --dod of .claude/skills/text-result/SKILL.md, sending",
    "- not judged: state a defect class by its cause, not by its symptom",
    "- not judged: state what is protected as a rule with its allowed error direction, never as a list of forms; "
    "it also covers text that an earlier step of ours changed",
    "- not judged: work that rests on another branch names that branch and its commit",
    "- not judged: for a stop, a hold or a state this change sets, the edges say what lifts it, who does it and what then goes on",
    "- outside input takes --input <kind>; the kinds are the keys of forge/batteries.json",
    "- the header prints once (`dispatch.py header <task>` prints it again); its lines go into the launch text itself: "
    "a pointer to a file with them counts in retro.py as no header",
    "- a builder header: at most 18 edges, advice `new` does not count (19 to 21 cut two builders at their cap): "
    "split by owns or seams first; send no new edge to a running builder",
    "- not judged: write no attribution line (Co-Authored-By and the like) in it: the builder's duties line rules it",
    "- journal.py: --note at most %d characters; --event reject needs --cause, --event accept --by, and after a builder --run" % journal.NOTE_MAX,
    "- journal.py: a builder's task with a card also needs --done <ids> or --left \"<what is left, at most %d>\"" % journal.LEFT_MAX,
)
BUDGET = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "hooks", "budget.py")


@functools.lru_cache(maxsize=None)
def hook(path, name):
    """A hook module loaded by path once per process (keyed by path, so a test's other path loads anew): an exec per call cost
    2.61 s over one session's 550 Bash results in retro.py (t-9578 R2). A failed load raises and is not cached."""
    spec = importlib.util.spec_from_file_location(name, path)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def caps_line(root, role):
    """The caps line is budget.py's (card B5, t-2027 F10): the hook and the header print one text from one reader and one
    usability test (t-2032 N3). The hook is loaded by path (its dependency on hio.py rides along), so dispatch.py never imports
    the hook at import time; a hook that cannot be loaded, for any reason (a SyntaxError included), names itself (t-2032 N6)."""
    try:
        mod = hook(BUDGET, "forge_hooks_budget")
        # the key stays `caps:` (check parses it); the value says `limits` so it is not read as usage (t-2110)
        return mod.caps_line(root, role).replace("limits:", "caps: limits", 1)
    except (Exception, SystemExit):  # noqa: BLE001 -- the header is printed either way, the cause named
        return "caps: missing -- forge/hooks/budget.py not loadable (B5)"


def worktrees(root):
    """root and every linked worktree of its repository (git worktree list); a root outside a repository has only itself.
    Any other git failure says `worktrees not read: <why>` (t-2133 N4: an unknown is never a silent narrowing to the root)."""
    blocks, why = journal.worktree_blocks(root)  # the one reader of the list (L-50)
    if blocks is None and journal.NO_REPO not in why:
        print("worktrees not read: %s" % why)
    return [root] + [b["worktree"].strip() for b in blocks or [] if "worktree" in b]


def rel_owns(bases, path):
    """An owns path in its repo-relative form (forward slashes): given relative, or absolute inside one of bases; else None.
    The longest base wins: a worktree nested inside the root is its own base, not a root subfolder (t-2133 N3)."""
    if not os.path.isabs(path):
        q = os.path.normpath(path).replace(os.sep, "/")
        return None if q == ".." or q.startswith("../") else q
    base = max((b for b in bases if inside(b, path)), key=lambda b: len(os.path.abspath(b)), default=None)
    return None if base is None else os.path.relpath(path, base).replace(os.sep, "/")


def inside(root, path):
    if not os.path.isabs(path):
        return False
    try:
        r, q = os.path.normcase(os.path.abspath(root)), os.path.normcase(os.path.abspath(path))
        return os.path.commonpath([r, q]) == r
    except ValueError:
        return False


FENCE = re.compile(r"^\s*(`{3,}|~{3,})(.*)$")  # a fence marker, indented or not


def unfenced(text):
    """The lines outside code blocks. A block is closed only by its own character, at least as long, nothing after it (review
    t-1947, N1); an unclosed one leaves the rest unread: a missing line is reported, never a false ok."""
    fence = None
    for ln in text.splitlines():
        f = FENCE.match(ln)
        if fence is None and f:
            fence = f.group(1)
        elif fence is None:
            yield ln
        elif f and f.group(1).startswith(fence) and not f.group(2).strip():
            fence = None


def parse(text):
    """Return ({name: (inline value, [path lines])}, [repeated names]). Fenced and > quoted lines are no header lines
    (R11-f); the first of a repeated name stays; a key-shaped line ends a path block, any other line joins it."""
    out, rep, cur = {}, [], None
    for ln in unfenced(text):
        if ln.startswith(">"):
            continue
        m = HEAD.match(ln)
        if m:
            cur = m.group(1)
            if cur in out:
                rep.append(cur)
                cur = None
            else:
                out[cur] = (m.group(2).strip(), [])
        elif KEY.match(ln):
            cur = None
        elif cur in PATHS and ln.strip():
            out[cur][1].append(ln.strip())
    return out, rep


def carry_problems(v, root, ledgers):
    """B15: `carry: <card> -- <row ids> | none | skipped: <reason>`; the row ids must stand in a ledger (a hand-typed id is no id)."""
    if re.fullmatch(r"skipped -- \S.*", v):  # a builder dispatch with no card (a class fix, a records task): the Lead's word alone
        return []
    m = re.fullmatch(r"(\S+) -- (none|skipped: \S.*|[A-Z]{2,3}-\d+(?:, [A-Z]{2,3}-\d+)*)", v)
    if not m:
        return ["carry: not `<card> -- <row ids> | none | skipped: <reason>`"]
    ids = re.findall(r"[A-Z]{2,3}-\d+", m.group(2))
    if not ids or ledgers is None:  # a project with no ledgers: the form is judged, no id is looked up
        return []
    try:
        import carry
        known = {c[0] for _, L in carry.ledgers(root) for _, _, c in L["rows"]}
    except Exception as e:  # noqa: BLE001 -- a ledger that cannot be read is named, never passed
        return ["carry: ledgers unreadable: %s" % e]
    return ["carry: row id %s is in no ledger" % i for i in ids if i not in known]


def entries(h, n):
    return ([h[n][0]] if h[n][0] else []) + h[n][1]


def entry(raw):
    """(text, new) of one given/owns entry: the whole text, unwrapped from the ONE pair of backticks `new` puts round every entry
    that holds a space (t-9118 F1: the card's K4 example `C:/x/spec.md -- the frame` was judged as a path and refused); new = the
    entry ends with ` (new)`, outside or inside the pair, which the text never carries. A given takes its first word in judge()."""
    t, n1 = NEW.subn("", raw.strip())
    if len(t) > 1 and t[0] == t[-1] == "`":
        t = t[1:-1]
    t, n2 = NEW.subn("", t)
    return t, bool(n1 or n2)


def on_product(path, own, inside_only=False):
    """Is path the product's? A parent folder counts, `.` too; inside_only: only what stands below product_root, never the folder itself."""
    root = own["product_root"]
    if root is None:
        return False
    return NEW.sub("", path).startswith(root + "/") if inside_only else path == "." or related(path, root)


def otherwise_problems(h, role, bases, own):
    """A designer's header, and a builder's that writes the product, says what happens in a case each choice does not name."""
    owns = [rel_owns(bases, NEW.sub("", o.strip().strip("`"))) for o in h.get("owns", ("", []))[1]]
    if role != "designer" and not (role == "builder" and any(o and on_product(o, own) for o in owns)):
        return []
    got = [x.strip() for x in h.get("otherwise", ("", []))[0].split("; ")]
    if all(re.fullmatch(r"(?!none\s*->)[^-\s].*?->\s*\S.*|none -- \S.*", x, re.I) for x in got):
        return []
    rules = own["product_rules"]
    return ["missing: otherwise -- name each choice the work holds (a list of words, a fork of the workflow, a state of the environment or of a "
            "tool, an answer of the person, a fault) as `<choice> -> <what happens in a case it does not name>`, e.g. `kinds of a fault -> kept "
            "in the agent's word, shown as other`: the case is kept, shown and carried on%s; "
            "or `none -- <why>`, and `no project reads it` is no reason: a project meets every case; entries are parted by `; `, so an entry holds none"
            % (" (%s, Every choice has an otherwise)" % rules if rules else "")]


def problems(n, h, role, bases, root, own):
    """The problem lines of header name n (empty when it is fine); bases: worktrees(root), read once by the caller (t-2133 N4);
    root: the ledgers the `carry:` row ids are judged against (card B15); own: the project's keys."""
    if n == "otherwise":
        return otherwise_problems(h, role, bases, own)
    if n not in h:
        return ["missing: " + n] if role == {"test": "builder", "carry": "builder", "unknowns": "designer", "docs": None, "memory line": None}.get(n, role) else []
    v, paths = h[n]
    if n == "carry":
        return carry_problems(v, root, own["carry_ledgers"])
    if n not in PATHS:
        return value_problems(n, v)
    paths = entries(h, n)
    bad = ["missing: owns"] if n == "owns" and role == "builder" and not paths else []
    paths = [entry(p)[0] for p in paths]
    return bad + ["owns path not inside the root or a linked worktree of it: %s -- a path of this repository: write it repo-relative; a file outside it: file://%s (new), not checked and held only against other file:// entries"
                  % (p, os.path.abspath(os.path.join(root, p)).replace(os.sep, "/")) for p in paths
                  if n == "owns" and "://" not in p and rel_owns(bases, p) is None]


def value_problems(n, v):
    """The problem line of a one-line name (empty value; a DoD with no backticked command). Taken out of problems at the
    B15/B18 merge seam (t-2123): the two cards' branches together passed complexity 15."""
    if not v or (n == "DoD" and not TICKS.search(v)):
        return ["missing: %s" % n + (" (no backticked command)" if n == "DoD" and v else "")]
    return []


def reach(h, root, bases):
    """(notes, bad) of card B18 (d): a given word that is absolute or holds a slash must exist, an owns path must exist or be marked
    (new); the owns path is judged under root (a worktree is cut from it). Past CAP entries nothing is judged: a refusal."""
    es = [(n, raw) for n in PATHS if n in h for raw in entries(h, n)]
    if len(es) > CAP:
        return [], ["paths not checked: %d over %d -- own the directory, or split the dispatch" % (len(es), CAP)]
    notes, bad = [], []
    for n, raw in es:
        r = judge(n, raw, root, bases)
        if r:
            (notes if r[0] else bad).append(r[1])
    return notes, bad


def candidate(t):
    """The path a given names when its whole text is no path: a leading backticked span's inner text (card (d) `as its backticked
    text`; t-9118 N2: `` `C:/x/journal.py` -- the writer `` was judged with its ticks), else the first word; trailing `,;:` go
    (N3: `docs/RULES.md;` of s-2119h was refused while the file exists). Only trailing: `C:/x` keeps its drive colon. The first
    word also loses wrapping ticks, `(` `[` and the trailing `.,;:)]` of refs.py words_of (N7: `(C:/x/spec.md)` and the
    hand-written `` `C:/x/y` and `z` ``, whose outer ticks entry() takes for one pair, were refused while the file exists).
    Returns (word, cut): the span and the word strip one set (t-9118 W2: `` `(C:/x/spec.md)` x `` was refused), and the cut at
    `::` or `#` as words_of does is written once (the rule files prescribe `path::symbol` givens; s-9118j was refused).
    Known limit (review r6 W4): a file whose own name ends in a character of TAIL cannot be given with a cut -- give it uncut."""
    m = TICKS.match(t)
    w = (m.group(0)[1:-1] if m else (t.split() or [""])[0]).lstrip("`([").rstrip(TAIL)
    return w, re.split(r"::|#", w)[0].rstrip(TAIL)


def judge(n, raw, root, bases):
    """(is_note, line) for one entry, or None when it is fine. A given keeps its whole text when that exists under root, else its
    first whitespace-free word is the candidate (prose after a path is allowed); an owns entry keeps its whole text. Readings in
    one order, the first that exists wins: the whole text, the word uncut (t-9118 W1: a file named `h#a.md` before prose), the
    word cut at `::` or `#` -- and the cut passes only as a FILE (N9: `C:/x/dir#gone.md` passed on the folder `dir`); a missing
    given is named by its uncut word."""
    p, new = entry(raw)
    w = c = p
    if n == "given" and not os.path.exists(os.path.join(root, p)):
        w, c = candidate(p)
    if "://" in c or (n == "given" and not (os.path.isabs(c) or "/" in c or "\\" in c)):
        return True, "not a path, not checked: %s" % raw
    if n == "given":
        return None if os.path.exists(os.path.join(root, w)) or os.path.isfile(os.path.join(root, c)) else \
            (False, "given missing: %s -- a file that stands only on another branch or worktree: its absolute path there; "
             "else prose without a slash" % w)
    rel = rel_owns(bases, p)
    if not new and rel is not None and not os.path.exists(os.path.join(root, rel)):
        return False, "owns missing: %s (mark it (new)): the mark means absent under --root -- %s" % (p, NEW_MEANS)
    return None


def read_keys(root, cmd):
    """The keys `cmd` reads, or None with the reader's text printed: a tool stops on a broken key, never judges with a guess."""
    try:
        return project.read(root, KEYS_OF[cmd])
    except project.Broken as exc:
        print(exc)
        return None


def check(text, root, bases=None, own=None):
    own = read_keys(root, "check") if own is None else own
    if own is None:
        return 2
    h, rep = parse(text)
    role = h.get("role", ("", []))[0]
    bases = worktrees(root) if bases is None else bases
    unknown = bool(role) and role not in ROLES  # L-464WAS: named with the missing parts, exit 2 still beats 1
    bad = ["unknown role %r; roles: %s" % (role, ", ".join(ROLES))] * unknown + ["repeated: " + n for n in rep]
    for n in NAMES:
        bad += problems(n, h, role, bases, root, own)
    notes, gone = reach(h, root, bases)
    bad += gone
    print("\n".join(notes + bad + ([] if bad else ["ok"])))
    return 2 if unknown else 1 if bad else 0


def carry_line(a):
    """The `carry:` line of a dispatch (card B15), printed by carry.py rows --card; never typed. A refusal comes back as its
    own text (no `carry:` prefix) and `new` exits 1; the Lead's informed pass is --carry-skip."""
    if a.project["carry_ledgers"] is None:  # carry.py is the ledgers' tool: with none it is not run, and a builder owes no flag
        why = a.carry_skip or "this project keeps no carry ledgers"
        if a.card:
            return "carry: %s -- skipped: %s" % (a.card, why)
        return "carry: skipped -- %s" % why if a.carry_skip or a.role == "builder" else None
    if not a.card:
        return "carry: skipped -- %s" % a.carry_skip if a.carry_skip else None
    if a.carry_skip:
        return "carry: %s -- skipped: %s" % (a.card, a.carry_skip)
    r = subprocess.run([sys.executable, "-B", os.path.join(os.path.dirname(os.path.abspath(__file__)), "carry.py"), "--root",
                        a.root, "rows", "--card", a.card], capture_output=True)
    return (r.stdout + r.stderr).decode("utf-8", "replace").strip() or "carry: %s refused" % a.card


def related(p, q):
    """Equal, inside or containing, by path components (t-1974 F3 (ii): forge/tools2/x.py is not inside forge/tools); ` (new)` stripped."""
    p, q = (os.path.normcase(os.path.normpath(NEW.sub("", x.strip().strip("`")))).split(os.sep) for x in (p, q))
    n = min(len(p), len(q))
    return p[:n] == q[:n]


def in_main(root, task):
    """True when branch w/<task> is held back (exists, not an ancestor of main), False when it is free (absent, or in main), else the
    reason text (`held owns not judged: git failed: <first line>`), said inside a closed task's note. The ancestor test is journal.branch_in_main (L-61). A root with no repository has no branch (as journal.linked_worktree reads it)."""
    ref = "refs/heads/w/%s" % task
    out, why = journal.git_text(root, ["rev-parse", "--verify", "-q", ref])
    if out is None:
        return False if journal.NO_REPO in why or why == "git exit 1" else "held owns not judged: git failed: %s" % (why.splitlines() or [""])[0]
    if not out.strip():
        return False
    inside, why = journal.branch_in_main(root, ref)
    return "held owns not judged: git failed: %s" % (why.splitlines() or [""])[0] if inside is None else not inside


def collect(entries, task):
    """(live, closed, dropped) owns of the tasks other than `task`, {task: [owns]}. live = per role, the owns of the newest prepare
    line since the last close that names any (L-658BVJ); a line with no role, or an empty one, supersedes nothing and is superseded by
    nothing. dropped = the earlier lists a newer line of the same role superseded. closed = live and dropped at an accept or reject
    (t-9118 N1). An owns field that is not a list, while its task is open, is the refusal text (an unknown never reads as free; a closed task's unknown blocks nobody)."""
    held, closed, dropped, bad = {}, {}, {}, set()
    for n, e in enumerate(entries):
        o = e[4] or {}
        t = o.get("task")
        if not t or t == task:
            continue
        if o.get("event") in journal.CLOSING:
            if t in held:  # t-9118 N1: a path once written stays noted until w/<t> is in main, whatever a later prepare owns
                closed[t] = closed.pop(t, []) + dropped.pop(t, []) + sum(held.pop(t).values(), [])  # re-inserted: the dict order is the order of the close lines
                bad.discard(t)  # an unknown of a finished task blocks nobody
        elif o.get("event") == "prepare":
            q = o.get("owns", [])
            if not isinstance(q, list) or not all(isinstance(x, str) for x in q):
                bad.add(t)
                q = []
            roles = held.setdefault(t, {})
            if q:  # no owns names none, so it narrows none
                key = n if o.get("role") in (None, "") else str(o.get("role"))  # an int key is met by no other line
                if key in roles:
                    dropped[t] = dropped.pop(t, []) + roles[key]  # re-inserted: of the tasks that dropped the path, the note names the one whose header was superseded last
                roles[key] = q
    live = {t: sum(roles.values(), []) for t, roles in held.items()}
    return "held owns not judged: journal incomplete" if bad else (live, closed, dropped)


def landed(root, task):
    """The fact line a `held:` refusal gains when a commit of main names the holder (t-10944IMT: its work stood in main while its
    accept line lay in a journal of an unmerged branch); "" when none does or git cannot say: a hint never opens or breaks the hold.
    The id stands alone (journal.TID's bounds): t-2 is not named by t-20 or t-2ABC, so no plain substring search."""
    if not TASK_WORD.fullmatch(task):
        return ""
    args = ["log", "--no-show-signature", "-1", "--extended-regexp", "--format=%h %s", "--grep=(^|[^A-Za-z0-9-])%s($|[^A-Za-z0-9])" % task]
    # local main lags origin's in a checkout that only pushes; two calls, since one naming both refs fails when either is absent
    for ref in ("refs/heads/main", "refs/remotes/origin/main"):
        out = (journal.git_text(root, args + [ref])[0] or "").strip()
        if out:
            return ("\nfact: main names %s in %s. If that commit is its work, its close line may live in a journal not merged here (another "
                    "session's branch): land that branch's journal (git fetch origin <branch>; git merge), or accept %s here naming that "
                    "commit (B14 rule 6). If it only mentions %s (a dispatch record, a review), the task may still be running: the hold "
                    "stands" % (task, out, task, task))
    return ""


def judge_held(groups, owns, root):
    """The refusal line for the first path of owns held by a task of groups ((state, {task: owns}) pairs), else None; a path of a closed
    task whose branch w/<task> is not in main prints one note naming the latest such task (B18 (e)); a path of a dropped group prints
    a note with no branch asked (L-658BVJ); a note is never a refusal."""
    door = " -- accept or reject %s if it is done or dead (B14 rule 6), or narrow your owns; an open task holds the owns of the newest header of each role that names any"
    note = None
    for state, group in groups:
        for t, qs in group.items():
            p = next((NEW.sub("", x) for x in owns for q in qs if related(x, q)), None)
            if state == "dropped":  # no git asked: the builder may not have committed yet
                note = note if p is None else ("note: %s was in an earlier header of %s (open), a newer header of the same role dropped it: "
                                               "w/%s or its worktree may hold newer bytes than main; look there before you edit it" % (p, t, t))
                continue
            held = p is not None and (state == "open" or in_main(root, t))
            if held and state == "open":
                return "held: %s by %s (open)%s%s" % (p, t, door % t, landed(root, t))
            note = "note: %s was last written by %s (closed, %s): its branch w/%s may hold newer bytes than main" % (
                p, t, held if isinstance(held, str) else "not in main", t) if held else note  # a git unknown is said, never a refusal
    print(note) if note else None  # a finished task's files are free, so this only notes and never refuses; the latest closed one is named
    return None


def held_by(entries, task, owns, root):
    """The refusal line for the first path of owns held by ANOTHER task, else None (collect, judge_held); an owns field that is not
    a list, while its task is open, is `not judged`. Open dispatches with no owns hold nothing, said once (card B18 (e) edge, t-9118 F7)."""
    got = collect(entries, task)
    if isinstance(got, str):
        return got
    live, closed, dropped = got
    bare = sum(1 for qs in live.values() if not qs)
    if bare:
        print("held owns: %d open dispatches carry no owns" % bare)
    return judge_held((("open", live), ("closed", closed), ("dropped", dropped)), owns, root)


def earlier_work(root, task, role):
    """The `work` of the task's newest prepare line that holds one, else None. A role whose accept owes a word (journal.ASKED) takes
    its own newest value, else a card another role named: the `none` of a reviewer is no word on the builder's card."""
    got = [(o.get("role"), str(o["work"])) for o in (e[4] or {} for e in journal.load(root)[0])
           if o.get("task") == task and o.get("event") == "prepare" and o.get("work")]
    if role in journal.ASKED:
        got = [x for x in got if x[0] in journal.ASKED] or [x for x in got if x[1].split(" ")[0] != "none"]
    return got[-1][1] if got else None


def held_by_word(rec):
    """True when the entry that last changed the state cites a word, the owner or the pane: then the owner is asked before an open."""
    moves = [h for h in rec.get("history", []) if h.get("from") != h.get("to") and "field" not in h]
    note = str(moves[-1].get("note", "")) if moves else ""
    return bool(re.search(r"(?<![A-Za-z0-9-])%s|\bpane\b|\bowner\b" % journal.id_form("W"), note))


def card_problems(given, records, kept=False):
    """Why the typed or, `kept`, the earlier `--work` value may not be written, with its doors."""
    if given.split(" ")[0] == "none":
        return [] if re.fullmatch(r"none -- \S.*", given) else ["--work `none` needs a reason: `none -- <why>`"]
    rec = next((r for r in records if r["id"] == given), None)
    if rec is None:
        return ["--work %s: no such card; worklist.py list names them" % given]
    if rec["state"] not in ("held", "done", "dropped"):
        return []
    ask = "ask the owner first, then " if rec["state"] == "held" and held_by_word(rec) else ""
    return ["--work %s%s: the card is %s; %sworklist.py set %s --state open, or name another card, or --work \"none -- <why>\"" % (
        given, " (the task's earlier value)" if kept else "", rec["state"], ask, given)]


def missing_work(root, records):
    """(problems, ready flags) of a launch with no card where a live queued card stands: the flags of cards in work, else of open
    ones. They are printed below the refusal: words.refusal_text puts each problem on one line."""
    import worklist  # late, here and in work_of: worklist.py imports journal.py and this module is loaded by hooks
    from words import CLOSED
    if all(r["state"] in CLOSED for r in records):  # an empty list needs no rows file
        return [], ""
    try:
        rank = worklist.queue_rank(records, worklist.load_rows(root))
    except worklist.Refuse as exc:
        return [str(exc)], ""
    live = sorted((r for r in records if r["id"] in rank), key=lambda r: rank[r["id"]])
    if not live:
        return [], ""
    shown = [r for r in live if r["state"] == "in_work"] or [r for r in live if r["state"] == "open"]
    flags = "".join("\n      --work %s   %s" % (r["id"], r.get("title_ru") or " ".join(r["text"].split())[:80]) for r in shown[:FLAGS_MAX])
    return ['missing: work -- name the card this task moves, or --work "none -- <why>"'], flags


def work_of(a):
    """(the `work` of the prepare line, problems, ready flags). No list in the root: no flag is asked and no field written."""
    import worklist
    data, _, err = worklist.read_now(a.root)
    if data is None:
        return None, [err] if err else [], ""
    typed = getattr(a, "work", None)
    given = earlier_work(a.root, a.task, a.role) if typed is None and a.task else typed
    if given is None:
        return (None, *missing_work(a.root, data["records"]))
    return given, card_problems(given, data["records"], typed is None), ""


def form_problems(a):
    """The problems (a list) of the flags of `new`, every one of the call (L-464WAS, the model of worklist.py's L-458WAS)."""
    bad = [] if a.role in ROLES else ["unknown role %r; roles: %s" % (a.role, ", ".join(ROLES))]
    flags = {"task": a.task, "handoff": a.handoff, "dod": a.dod, "docs": getattr(a, "docs", None), "worktree-base": a.worktree_base,
             "carry-skip": getattr(a, "carry_skip", None), "work": getattr(a, "work", None), "memory": getattr(a, "memory", None)}
    bad += ["--%s holds a newline; a one-line value takes none" % f
            for f, v in list(flags.items()) + [("given", " ".join(a.given)), ("owns", " ".join(a.owns))] if v and re.search(r"[\r\n]", v)]
    bad += ["--%s holds a newline; an entry is one line" % f for f in ("unknowns", "otherwise", "changes") if any(re.search(r"[\r\n]", x) for x in getattr(a, f, None) or [])]
    bad += unknowns_problems(a) + battery_problems(a)
    for step in (lambda: journal.session_id(a.session), lambda: journal.main_root(a.root)):
        try:
            step()
        except journal.Refused as exc:  # the root is judged though the session refused
            bad.append(str(exc))
    a.work, problems, a.flags = work_of(a)
    return bad + problems


def unknowns_problems(a):
    """L-518LOQ item 3: a designer dispatch names the unmeasured properties its nodes rest on, or `none -- <why>`."""
    if a.role != "designer":
        return []
    got = [u.strip() for u in getattr(a, "unknowns", None) or [] if u.strip()]
    if not got:
        return ["missing: unknowns -- name each unmeasured property as `<property> | <how to measure>`, or `none -- <why>`"]
    none = bool(re.match(r"none\b", got[0], re.I)) and not any("|" in u for u in got)
    return ["--unknowns `none` needs a reason: `none -- <why>`"] if none and not re.fullmatch(r"none -- \S.*", got[0], re.I) else []


def memory_text(a):
    """(line, sound) of --memory. The word goes before `not searched`: the draft carries the line and journal.py::memory_verdict looks
    for the word at the start of a line; forge/CLOUD.md asks for that form."""
    text = (getattr(a, "memory", None) or "").strip()
    body = text.removeprefix(MEMORY_WORD).strip()
    if re.match(r"not searched\b", body, re.I):
        return MEMORY_WORD + " " + body, bool(re.match(r"not searched:\s*\S", body, re.I))
    return text, text.startswith(MEMORY_WORD) and bool(body)


def memory_rows(a):
    line = memory_text(a)[0]
    return ["memory line: " + line] if line else []


def memory_problems(a):  # a designer is not launched with no word on what was already said
    if a.role != "designer" or memory_text(a)[1]:
        return []
    lang, both = a.project["chat_language"], 'find --ru "<term>; <term>" --en "<term>; <term>"'
    command, label = {"ru": (both, "<ru> / <en> -- <found | ничего>"),
                      "en": ('find --ru none --en "<term>; <term>"', "none / <en> -- <found | nothing>")}.get(
        lang, (both + "` (--ru takes the terms in the chat language, %s)" % lang, "<%s> / <en> -- <found | nothing>" % lang))
    tick = "" if command.endswith(")") else "`"  # the note of another language stands after the command's backtick
    head = "--memory is neither of its two forms" if (a.memory or "").strip() else "missing: memory"
    return ['%s -- before the draft the LEAD runs `python -B forge/tools/memory.py %s%s and gives what it found as --memory "%s %s", '
            'or --memory "%s not searched: <why>"; the same line stands in the brief\'s facts' % (head, command, tick, MEMORY_WORD, label, MEMORY_WORD)]


def header_gaps(a, bases):
    """What `check` would say of the header at the next attempt, so a designer's call hears it all at once; unknowns_problems has
    already said `unknowns` in better words."""
    a.module_duty, task = "", "(not issued: refused)"
    h = parse(header(a, task, owns_forms(a, task, bases)[0], a.dod, None))[0]
    return [p for n in NAMES if n != "unknowns" for p in problems(n, h, a.role, bases, a.root, a.project)] + reach(h, a.root, bases)[1]


def refused_text(a, bad, soft, bases):
    designer = a.role == "designer" and a.project
    text = refusal_text(bad + soft + (header_gaps(a, bases) if designer else [])) + a.flags
    return "\n".join([text, *BRIEF_MINIMUM]) if designer else text


def catalogue(root):
    """(kinds, None) of forge/batteries.json, or (None, why): item 2 reads it for `new` and prints a line when it cannot."""
    text, why = read_text(root, BATTERIES)
    try:
        data = json.loads(text) if text is not None else None
    except ValueError as exc:
        return None, "not JSON: %s" % exc
    return (data, None) if isinstance(data, dict) else (None, why or "not an object of kinds")


def input_kinds(a):  # test_dispatch_line builds a namespace with no input (F1); a repeat counts once
    return list(dict.fromkeys(getattr(a, "input", None) or []))


def battery_problems(a):
    """The refusal of a kind the catalogue does not know, naming the known kinds; an unreadable catalogue refuses nothing."""
    kinds = input_kinds(a)
    data, _ = catalogue(a.root) if kinds else (None, None)
    return ["--input %r is no known kind; known kinds: %s" % (k, ", ".join(data)) for k in kinds if data is not None and k not in data]


def battery_lines(a):
    kinds = input_kinds(a)
    if not kinds:
        return []
    data, why = catalogue(a.root)
    if data is None:
        return ["battery: catalogue unreadable: %s" % why]
    out = []
    for k in kinds:
        rows = data[k].get("rows") if isinstance(data.get(k), dict) else None
        if isinstance(rows, list) and all(isinstance(r, str) for r in rows):
            out += ["battery: %s: %s" % (k, r) for r in rows] or ["battery: %s: no rows" % k]
        else:  # F2: a hand-grown catalogue row of the wrong type is said, never iterated (a string would print per character)
            out.append("battery: catalogue unreadable: %s: rows not a list of texts" % k)
    return out + [BATTERY_TAIL]


def refusal_text(items):
    from words import refusal_text as text  # late, as journal.py does: the one all-problems-at-once text (L-458WAS)
    return text(items)


def joined(values):
    """The one line of a repeatable text flag: its values and their lines joined by `; `, blank pieces dropped."""
    return "; ".join(p for v in values for p in re.split(r"\s*[\r\n]\s*", v) if p.strip())


def on_cloud():
    """session_start.py's own reading of CLOUD_HOSTS. A hook that cannot be loaded, for any reason: None, which
    cloud_clause says (caps_line's rule), never a crash."""
    try:
        return bool(hook(SESSION_START, "forge_hooks_session_start").cloud_text(os.environ)[0])
    except (Exception, SystemExit):  # as caps_line: the header is printed either way
        return None


def cloud_clause():
    cloud = on_cloud()
    return CLOUD_UNKNOWN if cloud is None else CLOUD_CLAUSE if cloud else ""


def one_line(text):
    """A text of the project's module that may stand in a printed line; no text, a line break or a lone surrogate raises."""
    ("" + text).encode()
    if text and text.splitlines() != [text]:
        raise ValueError("a line break in %r" % text)
    return text


def project_words(a, dod, rels):
    """(duty text, fact lines) of the project's own module (key dispatch_module), loaded from --root; no module: nothing.
    It is code of that tree and runs with the caller's rights. A fault of it, at load, in a call or in what it gives back, is one
    line and `new` goes on as with none: a project's words never refuse a dispatch. What it prints goes to stderr, no launch text;
    the output of a child process it starts is its own to capture: uncaptured, it stands above the header."""
    rel = a.project["dispatch_module"]
    if rel is None:
        return "", []
    try:
        with contextlib.redirect_stdout(sys.stderr):
            mod = hook(os.path.join(a.root, rel), "forge_project_dispatch")
            # copies: facts() gets the owns as given, whatever duty() does to its list
            duty, facts = mod.duty(a.role, a.root, list(rels), on_cloud()), mod.facts(a.role, a.root, dod, list(rels))
        return one_line(duty), [one_line(x) for x in [] + facts]  # `[] +`: a bare text is a fault, not a line per character
    except (Exception, SystemExit) as exc:  # as caps_line: the header is printed either way
        return "", ["dispatch module not used: %s: %r" % (rel, exc)]


def duties(a, owns, rels):
    return ("duties: " + DUTIES + (CRAP_CLAUSE if a.role == "builder" and any(code_owns(q, a.project["code"]) for q in owns) else "")
            + (MECH_CLAUSE if a.role == "builder" and on_mechanism(rels or owns, a.root, a.project) else "")
            + (DUTY_UNKNOWNS if a.role == "designer" else "")
            + ROLE_CLAUSES.get(a.role, "")
            + cloud_clause() + a.module_duty
            + (SIGN_CLAUSE if a.role == "builder" else ""))


def header(a, task, owns, dod, carry, rels=None):  # rels: the repo-relative owns when `owns` is printed under a worktree base
    rows = ["task: %s" % task, "role: %s" % a.role, caps_line(a.root, a.role)]
    for n, paths in (("given", a.given), ("owns", owns)):
        rows += ["%s:" % n] + ["`%s`" % q if " " in q else q for q in paths]
    rows += ["non-goals: %s" % (a.non_goals or ""), "handoff: %s" % (a.handoff or ""), "edges: %s" % (a.edges or ""),
             "DoD: %s" % (dod or ""), "siblings: %s" % (a.siblings or "")]
    if a.test or a.role == "builder":
        rows.append("test: %s" % (a.test or ""))
    if carry:
        rows.append(carry)
    if getattr(a, "unknowns", None):
        rows.append("unknowns: " + "; ".join(u.strip() for u in a.unknowns))
    if getattr(a, "otherwise", None):
        rows.append("otherwise: " + "; ".join(x.strip().replace(";", ",") for x in a.otherwise))
    rows += memory_rows(a)
    if (getattr(a, "docs", None) or "").strip():
        rows.append("docs: " + a.docs.strip())
    rows.append(duties(a, owns, rels))
    return "\n".join(rows) + "\n"


def on_mechanism(rels, root, own):
    """Calibration 1 finding 1: a builder owning a mechanism path is told its commit line. Any failure: no clause, never a crash."""
    try:
        got = mechanism_paths(rels, root, own).replace(" (size_ratchet.MECH not read)", "")
    except Exception:  # noqa: BLE001 -- the header is still printed
        return False
    return got != "none"


def owns_forms(a, task, bases):
    """(rels, shown) of the owns flags: repo-relative as stored, and as the header prints them (under --worktree-base when given)."""
    got = [rel_owns(bases, p) for p in a.owns]
    rels = [g or p for g, p in zip(got, a.owns)]  # an unresolvable path stays as given: check names it
    base = (a.worktree_base or "").rstrip("/\\").replace("\\", "/")
    return rels, ["%s/%s/%s" % (base, task, g) if base and g else r for g, r in zip(got, rels)]


def clash_of(loaded, task, rels, root):
    """The held-owns verdict of `new` (prepared's held block): None when free, else the refusal text."""
    if not loaded[2]:
        print("held owns: no journal")  # nothing can hold a path
        return None
    return "held owns not judged: journal incomplete" if loaded[1] else held_by(loaded[0], task, rels, root)


def wide(text):
    """L-95 item 1: one warning per pytest run in a backticked span of text that is wide: no path, a directory or WIDE whole files."""
    out = []
    for run in [r for span in TICKS.findall(text or "") for r in PYTEST.findall(span.strip("`"))]:
        words = [w.strip("\"'").replace("\\", "/") for w in run.split()]
        files = [w for w in words if re.search(r"\.py($|::)", w)]
        dirs = [w for w in words if not w.startswith("-") and w not in files and ("/" in w or w in (".", ".."))]
        whole = [f for f in files if "::" not in f]
        many = len(whole) >= WIDE and not any(w.startswith("-k") for w in words)
        why = "a directory" if dirs else "no path" if not files else "%d whole files" % len(whole) if many else ""
        out += ["warning: wide test run (%s): `pytest%s` -- narrow it by -k (an expression that the rows "
                "this task adds match too), :: or fewer files (CLAUDE.md Worker duties); nothing is refused" % (why, run.rstrip())] if why else []
    return out


def code_owns(path, code):
    """L-100: an owned .py of the crap_ratchet scope: the code rows with the word ratchet."""
    q = NEW.sub("", path).replace("\\", "/")
    # F3: the scope is those paths (leading root or a /root/ segment) minus their tests, never a second list
    in_root = any(q.startswith(r + "/") or "/" + r + "/" in q for r in project.paths(code, "ratchet"))
    return q.endswith(".py") and in_root and not ratchets.is_test(q)


def foreign_write():
    """forge/hooks/foreign_write.py, the repo's one shell reader (events, parse, positional); retro.py reads it here too (t-9578 R2)."""
    return hook(FOREIGN, "forge_hooks_foreign_write")


def env_prefix(run):
    """F4: a segment of the command whose leading word is VAR=value; the shell split is foreign_write.events (quotes honoured)."""
    return any(ev[0] == "seg" and ev[1] and ENVWORD.match(ev[1][0]) for ev in foreign_write().events(run))


ENV_DOORS = (("FORGE_BASE", "--base"), ("FORGE_CI_LOCAL", "ci.py --local, crap_ratchet.py --local"))  # L-101, L-461WAS: by variable


def env_door(names):
    """The flags replacing the env prefix words in names, by variable (F13: no tool-name special case)."""
    return ", ".join(flag for var, flag in ENV_DOORS if var in names) or None


def envs(text):
    """L-101: one warning for the FIRST backticked DoD command (journal.dod_command) that starts a segment with VAR=value: cmd.exe on
    Windows exits 1 on it (t-9188). No DoD or no backtick: no warning."""
    out = []
    run = journal.dod_command(text) if "`" in (text or "") else ""
    if run and env_prefix(run):
        # F2: only a segment's leading VAR= words count, never the same text as an argument or inside a longer name
        flag = env_door({w.split("=", 1)[0] for ev in foreign_write().events(run) if ev[0] == "seg"
                         for w in itertools.takewhile(ENVWORD.match, ev[1])})
        door = " use the tool's own flag (%s)" % flag if flag else " use the tool's own flag when it has one"
        out.append("warning: environment prefix VAR=value in `%s` fails under cmd.exe on Windows;%s -- nothing is refused" % (run, door))
    return out


MECHANISM = ("CLAUDE.md", "AGENTS.md", ".claude/agents/", ".claude/skills/", "forge/*.md", "forge/project/*.md", "forge/tools/",
             "forge/hooks/", ".github/workflows/")  # the Cost of a mechanism list of COORDINATOR (t-9233: one definition); product_rules joins it
READER_ROOTS = ("forge/", ".claude/", ".github/", "CLAUDE.md", "AGENTS.md")  # product_root and the paths of `code` join them (is_reader)
# records name everything, depend on nothing
RECORDS = ("forge/specs/", "forge/owner-words.yaml", "forge/forge-words.yaml", "forge/worklist.yaml", "logs/journal/")
HEAD_FORMS = ((".py", "docstring"), ("#!", "comments"))  # a suffix (starts with `.`) or first bytes; a `.md` has none
READ_MAX, CUT = 1 << 20, 200
SHOWN = {"readers": 10, "invariants": 8, "exits": 20, "lines": 60, "jobs": 20}
RULE, EXIT, EXITN = re.compile(r"\b(never|always|only)\b|\bexit:?\s+\d", re.I), re.compile(r"\bExit:"), re.compile(r"\bexit:?\s+\d", re.I)


def read_text(root, rel):  # (text, None) or (None, reason): the one byte reader of the context lines
    p = os.path.join(root, rel)
    if not os.path.exists(p) or os.path.isdir(p) or os.path.getsize(p) > READ_MAX:
        return None, "absent, not read" if not os.path.exists(p) else "a directory, not read" if os.path.isdir(p) else "over 1 MiB, not read"
    try:
        # the one binary-suffix predicate (L-423PKP); a non-UTF-8 file is still "not text"
        return (None, "not text, not read") if ratchets.is_binary(rel) else (open(p, "rb").read().decode("utf-8-sig"), None)
    except (OSError, ValueError):
        return None, "not text, not read"


EVIDENCE = ".claude/skills/evidence/SKILL.md"
RETRY_HEAD = "## After a second failure of the same kind"
RETRY_MAX = 14
SPEC_LINE = 'retry: %d of cause spec -- forge/COORDINATOR.md, %s: "%s"'
SPEC_RULES = (("Delegation and roles", ("A spec that changes the meaning of a field, condition or gate has",
                                        "its text read by a critic as a plan (a spec edit between attempts is a spec like any other)")),
              ("Escalation and delegation", ("After two rejects with `failure_class: spec` in the reject note on one task the spec was "
                                             "wrong, not the work: the card goes back to the designer for a re-spec under its own task id",
                                             "not to another fix round")),
              ("Dispatch form", ("A statement for code that reads a language it does not own",
                                 "states a model of that language and the invariant with its allowed error direction",
                                 "A list of commands, forms or marks gives test rows, never the statement")))  # quoted, never restated: test_spec_quotes_stand_in_coordinator guards the pieces
PAGE, FORM = "forge/COORDINATOR.md", "## Dispatch form"
CI_RUN = "python -B forge/tools/ci.py --local --head HEAD"  # L-461WAS: no env prefix (L-101); base: ci.py's default
CI_LINE = ("ci jobs: %d of %d built local jobs of forge/ci-jobs.json are not named in the DoD: %s -- CI runs every job on every "
           "pull request (ci.py has no path filter); all of them against origin/main: `%s` (a fact, nothing is refused)")
BATTERIES = "forge/batteries.json"
BATTERY_TAIL = ("battery: each row above is a table row of the test, or named not applicable with why, for every reader of that input "
                "in the owns, listed in the first round; a review that finds a missed edge of this kind names the row to add to "
                "forge/batteries.json")
CHANGE_PATHS = ("forge/tools/",)  # beside the product
CI_TAKES = ("--base", "--head", "--base-fallback", "--only", "--list", "--github-output")  # ci.py options that take a value
PY_TAKES = ("-W", "-X")  # python's options that take the next word (t-9578 R3)
SHELL_VAR = re.compile(r"""(?<![\w$])([A-Za-z_]\w*)=(?:"([^"]*)"|'([^']*)'|([^\s;&"']+))""")  # NAME=value of a command text
PY_ENDS = ("-m", "-c")  # a module or code runs, no script: the search ends (t-9581 R3-residual)


def section(root, rel, head):  # the one section reader: (nonblank lines under head indented, why or None, lines before head if it is the one and last `## `, else 0)
    text, why = read_text(root, rel)
    if text is None:
        return [], "%s %s" % (rel, why), 0
    rows = [l.rstrip() for l in text.splitlines()]
    body = itertools.takewhile(lambda l: not l.startswith("## "), rows[rows.index(head) + 1:] if head in rows else [])
    body, n = ["  " + l for l in body if l.strip()], rows.count(head)
    why = None if body and n == 1 else 'heading "%s" stands %d times in %s' % (head, n, rel) if body else 'no section "%s" in %s' % (head, rel)
    return body, why, rows.index(head) if n == 1 and [l for l in rows if l.startswith("## ")][-1:] == [head] else 0


ROLE_PAGE, ROLE_MAX = "forge/project/ROLES.md", 6000  # the project's own rules per role; the cap is in bytes of the section as printed


def role_lines(root, role):
    """The role's section of ROLE_PAGE, indented so that no line of it reads as a header line. No page, no section: nothing; a
    heading that differs in case or spaces alone is named, or its rules would be lost unseen."""
    head = "## " + role
    body, why, _ = section(root, ROLE_PAGE, head)
    if not os.path.exists(os.path.join(root, ROLE_PAGE)):
        return []
    text = read_text(root, ROLE_PAGE)[0]
    near = [x for x in unfenced(text or "") if x.rstrip() != head and x.casefold().split() == head.split()]
    lost = ['role rules: not printed: %s: write "%s" as "%s"' % (ROLE_PAGE, near[0], head)] if near else []
    if not body:
        return lost or (["role rules: not printed: " + why] if text is None else [])
    kept = body[:sum(n <= ROLE_MAX for n in itertools.accumulate(len(x.encode()) + 1 for x in body))]
    out = ['role rules: %s, "%s" -- the project\'s own rules for this role, a part of the launch text' % (ROLE_PAGE, head)] + kept
    if len(kept) < len(body):
        out.append('  [cut: %d more lines, read "%s" in %s]' % (len(body) - len(kept), head, ROLE_PAGE))
    if why:  # the heading stands twice: the first section was printed
        out.append("  (%s)" % why)
    if sum(bool(FENCE.match(x)) for x in kept) % 2:  # a `## ` line inside a code block ends a section
        out.append('  (a code block stands open here: read "%s" in %s)' % (head, ROLE_PAGE))
    return out + lost


RESULT_SKILL = ".claude/skills/text-result/SKILL.md"


def result_lines(root, kinds, paths, part):
    """For paths where a kind of texts stands: a line with the page that judges each kind, then `part` of the skill page, once."""
    out = []
    for kind in kinds:
        if any(related(p, kind["path"]) and NEW.sub("", p) != kind["page"] for p in paths):
            text, why = read_text(root, kind["page"])
            why = why or ("" if text.strip() else "empty")
            out.append("text result: %s (%s) is judged by %s" % (kind["kind"], kind["path"], kind["page"])
                       + (" -- %s: go by `edges:` and say so" % why if why else ""))
    if out:
        body, why, _ = section(root, RESULT_SKILL, "## " + part)
        out += body or ["  rule not printed: " + why]
    return out


def retry_rule(root):  # the page's repeated-failure section as indented lines, or one `rule not printed` line
    kept, why, _ = section(root, EVIDENCE, RETRY_HEAD)
    if not kept:
        return ["  rule not printed: " + why]
    return kept[:RETRY_MAX] + (["  [cut: %d more lines, read %s]" % (len(kept) - RETRY_MAX, EVIDENCE)] if len(kept) > RETRY_MAX else [])


def form_text(root):  # (the Dispatch form section and REQUIREMENTS, True) or (the `rule not printed` line, False): for `form` and budget.py
    body, why, _ = section(root, PAGE, FORM)
    return ("rule not printed: " + why, False) if why else ("\n".join(body + list(REQUIREMENTS)), True)


def retry_lines(root, entries, task):  # t-10313WAS: facts on a re-prepare of a rejected task; tooling rejects are no attempt
    causes = [r[2] for r in journal.scan(entries).get(task, {}).get("rej", []) if r[2] != "tooling"]
    if not causes:
        return []
    return ["retry: %d earlier reject(s) of this task (causes: %s) -- before another attempt of the same kind read the rule below, from %s"
            % (len(causes), ", ".join(map(str, causes)), EVIDENCE)] + retry_rule(root) + spec_line(causes)


def spec_line(causes):  # L-460WAS: the COORDINATOR rule on an amended statement, by the count of cause spec (a fact, never a verdict)
    n = sum(1 for c in causes if c == "spec")
    rows = (SPEC_RULES[0 if n == 1 else 1], SPEC_RULES[2])  # L-653BVV: how the statement is written, at every spec retry
    return [SPEC_LINE % (n, place, " ... ".join(pieces)) for place, pieces in rows] if n else []


def job_key(command):  # the words of a job command that name it in a DoD: no python, no -B, nothing from the first {token}
    words = command.split()
    while words and words[0] in ("python", "python3", "-B"):
        words = words[1:]
    return " ".join(itertools.takewhile(lambda w: "{" not in w, words))


def python_run(fw, words):  # (script or None, words after it) of the first python run in a segment's words, or None; one road for retro.py::store_tools and ci_args (L-460WAS F3)
    # python at ANY word, as fw.parse reads a head there, so a `timeout 600`/`env`/`nohup` wrapper hides no run (t-9581 B2)
    cmd = next((c for c in (fw.parse(words[n:], "", False) for n in range(len(words))) if c and re.fullmatch(r"py(?:thon\S*)?", c.head)), None)
    if not cmd:
        return None
    args = cmd.args
    e = next((i for i, w in enumerate(args) if w in PY_ENDS), len(args))
    script = (fw.positional(args[:e], takes=PY_TAKES)[:1] or [None])[0]
    return script, (args[args.index(script) + 1:] if script else [])


def script_args(span, name):  # per run of the script `name` in one command text, the words after it
    fw = foreign_write()
    for ev in fw.events(span):
        run = python_run(fw, ev[1]) if ev[0] == "seg" else None
        if run and run[0] and run[0].replace("\\", "/").rsplit("/", 1)[-1] == name:
            yield run[1]


def ci_args(span):  # per ci.py run of one DoD span
    return script_args(span, "ci.py")


def runs_new(command):  # L-631EVD, for budget.py: the shell command RUNS `dispatch.py ... new`, not merely names it
    fw, text = foreign_write(), command.replace("\\\n", " ").replace("\\", "/")
    known = {}  # `D="python ... dispatch.py new"; $D --role x` (t-10923EVD N1); a value is cut, or a self-reference grows without end (t-10924EVD F1)
    put = lambda m: known.get(m[1] or m[2], m[0])
    for name, *values in SHELL_VAR.findall(text):
        value = fw.USE.sub(put, "".join(values).replace("\n", " "))
        if "dispatch.py" in value:
            known[name] = value[:500]
    text = fw.USE.sub(put, text)
    return any(fw.positional(rest, takes=("--root",))[:1] == ["new"] for rest in script_args(text, "dispatch.py"))


def ci_named(spans, rows):  # (every, ids): a ci.py run with no --only names every job, `check` and `matrix` run none, else the LAST --only through ci.expand
    import ci  # late, as in ci_lines
    every, ids = False, []
    for rest in (r for span in spans for r in ci_args(span)):
        if fw_first(rest) in ("check", "matrix"):
            continue
        only = [w[7:] if w.startswith("--only=") else rest[i + 1] for i, w in enumerate(rest)
                if w.startswith("--only=") or (w == "--only" and i + 1 < len(rest))]
        got = ci.expand(rows, only[-1]) if only else ([], [])  # a group or `a,b` names its rows; an unknown or empty word stays raw, nothing is refused
        every, ids = every or not only, ids + got[0] + got[1]
    return every, ids


def fw_first(args):
    return (foreign_write().positional(args, takes=CI_TAKES)[:1] or [None])[0]


def ci_lines(root, dod, owns):  # L-460WAS: the built local jobs the DoD does not name; owns decides, any role (a fact, nothing is refused)
    if not owns:
        return []
    import ci  # late, as size_ratchet in mechanism_paths: a module-level import after sys.path.insert would need a suppress word
    try:
        rows = ci.jobs(root)
    except ci.Refuse as exc:
        return ["ci jobs not printed: %s" % exc]
    loaded, rows = rows, [r for r in rows if r["state"] == "built" and ci.runs_locally(r)]
    spans = [t.strip("`").replace("\\", "/") for t in TICKS.findall(dod or "")]
    every, ids = ci_named(spans, loaded)
    flat = " ".join(" ".join(spans).split())
    keys = {r["id"]: job_key(r["command"]) for r in rows}  # an empty key never names a job
    left = [] if every else [i for i, k in keys.items() if i not in ids and not (k and k in flat)]
    return [CI_LINE % (len(left), len(rows), ", ".join(capped(left, "jobs", False, "and %d more")), CI_RUN)] if left else []


def with_ci_run(a, dod):  # L-625EVD: a builder's DoD with no ci.py run gets the local one, after the span journal.py::dod_command compares
    spans = [t.strip("`").replace("\\", "/") for t in TICKS.findall(dod or "")]
    if a.role != "builder" or not (a.owns and dod) or any(True for span in spans for _ in ci_args(span)):
        return dod
    import ci  # late, as in ci_lines
    try:
        ci.jobs(a.root)
    except ci.Refuse:  # ci_lines names it
        return dod
    return "%s; `%s` once after the commit (the checks a push runs, no test set: not the wide local run the worker rule forbids)" % (dod, CI_RUN)


def changes_given(a, rels, bases):  # the repo-relative paths whose files count 0: the owns and every given that is a path
    out = [NEW.sub("", r) for r in rels]
    for raw in a.given:
        w = candidate(entry(raw)[0])[1]
        r = rel_owns(bases, w) if w and ("/" in w or os.path.isabs(w)) else None
        out += [r] if r else []
    return out


def is_reader(name, own):
    """Is name a file that may depend on another: under READER_ROOTS, the product or a code path. Under measure_root only a path
    longer than it counts, since runs are data. Paths are compared by parts: `shop` does not cover `shop2/x`."""
    if name.startswith(READER_ROOTS):
        return True
    runs = own["measure_root"]
    roots = [p for p in [own["product_root"]] + [row["path"] for row in own["code"]] if p is not None]
    if runs is not None and name.startswith(runs + "/"):
        roots = [p for p in roots if p.startswith(runs + "/")]
    return any(name == p or name.startswith(p + "/") for p in roots)


def changes_texts(a, rels, bases):  # {path: casefolded text} of the files that may name a changed value (not owns, not given, no records)
    skip = changes_given(a, rels, bases)
    cands = [n for n in ratchets.tree_names(a.root, "HEAD") if is_reader(n, a.project) and not n.startswith(RECORDS + ("forge/archive/",))
             and not any(related(n, s) for s in skip)]
    return {n: (read_text(a.root, n)[0] or "").casefold() for n in cands}


def changes_lines(a, rels, bases):
    """L-518LOQ item 1: per changed text, the files outside owns and given that name it (literal, casefold); facts, nothing refused."""
    plan, seen = [], set()
    for raw in a.changes:
        t = raw.strip()
        if not t or len(t) < 3:
            plan.append((None, "changes: empty text, skipped" if not t else "changes: %s: too short to search, name a longer text" % t))
        elif t.casefold() not in seen:
            seen.add(t.casefold())
            plan.append((t, None))
    try:
        texts = changes_texts(a, rels, bases) if seen else {}
    except (ratchets.Refuse, OSError, ValueError) as exc:  # an unreadable tree or file is said, the rest of the dispatch still prints
        return ["changes not searched: %s" % exc]
    out = []
    for t, line in plan:
        got = [] if t is None else sorted(n for n, x in texts.items() if t.casefold() in x)
        names = ": " + ", ".join(capped(got, "readers", False, "and %d more")) if got else ""
        out.append(line or "changes: %s: %d outside owns and given%s" % (t, len(got), names))
    return out


def none_named(a, rels):  # a builder owning the product or forge/tools/ names no changed value: one line, nothing refused
    own = any(NEW.sub("", r).startswith(CHANGE_PATHS) or on_product(r, a.project, inside_only=True) for r in rels)
    return ["changes: none named -- name each changed value, name or text with --changes (COORDINATOR Dispatch form, checklist (3))"] \
        if a.role == "builder" and own and not a.changes else []


def ci_only_lines(a, dod, rels):  # L-105: a builder of the product names in its DoD the jobs the list marks in_dod, or one line each
    if a.role != "builder" or not any(on_product(r, a.project, inside_only=True) for r in rels):
        return []
    import ci  # late, as in ci_lines
    try:
        rows = ci.jobs(a.root)
    except ci.Refuse as exc:
        return ["ci-only not printed: %s" % exc]
    spans = [t.strip("`").replace("\\", "/") for t in TICKS.findall(dod or "")]
    flat, ids = " ".join(" ".join(spans).split()), ci_named([x for x in spans if "--local" not in x], rows)[1]  # S2: `ci.py --only <id>` names a job; N2: not under --local, ci.py skips a local-false row there

    def named(row):
        key = job_key(row["command"])
        # a key may be the prefix of its sibling: the word must end there
        return row["id"] in ids or bool(key) and re.search(re.escape(key) + r"(?![\w-])", flat)

    return ["ci-only: %s `%s` runs on CI only (local false): name it in the DoD" % (r["id"], r["command"])
            for r in rows if r.get("in_dod") and not ci.runs_locally(r) and not named(r)]  # a local one: `ci.py --local` runs it, or the `ci jobs:` line names it


def unknowns_lines(a):  # S1: an entry that is neither `<property> | <how>` nor `none -- <why>` passes, named as a fact
    return ["unknowns: %s: no `| <how to measure>`" % u for u in (x.strip() for x in getattr(a, "unknowns", None) or [])
            if u and not re.search(r"\S\s*\|\s*\S", u) and not re.match(r"none -- \S", u, re.I)] if a.role == "designer" else []


MEMORY_WORD = "Память:"  # opens the draft's memory note; journal.py looks for it at the return


def memory_lines(a):  # after a designer's issued header, before the launch
    if a.role != "designer":
        return []
    return ["the draft carries the text of `memory line:` above at the start of a line of its own (journal.py looks for `%s` there at the return)"
            % MEMORY_WORD, *BRIEF_MINIMUM]


def order_lines(a):  # the words looked for are named, so an order said otherwise costs one line, never a refusal
    if a.role != "builder" or not (a.edges or "").strip() or ORDER.search(a.edges):
        return []
    return ["order of events: the edges hold none of the words %s -- do they say %s? (a fact, nothing is refused)" % (", ".join(ORDER_WORDS), ORDER_ASK)]


def product_owns(root, rels, code):  # [(path, directory flag)] of the owns that are product code; code: what product_docs.code_of gives
    import product_docs  # late, as ci in ci_lines
    owns = [(q, os.path.isdir(os.path.join(root, q))) for q in (NEW.sub("", r) for r in rels)]
    return [(q, d) for q, d in owns if product_docs.on_code(q + "/" * d, code)
            or d and any(r.startswith(q + "/") and product_docs.on_code(r, code) for r in code[0])]  # a folder that holds a root holds product code


def result_paths(a, rels, bases):
    """The paths a text's rules are looked up by: a builder's owns; a critic's given, read whole first as judge() reads it."""
    if a.role != "critic":
        return rels if a.role == "builder" else []
    raws = [entry(g)[0] for g in a.given]
    return [r for r in (rel_owns(bases, g if os.path.exists(os.path.join(a.root, g)) else candidate(g)[1]) for g in raws) if r]


def docs_lines(a, rels):  # L-686DJU: t-11169JHC changed product code and no page, its dispatch had no docs: line; a fact, nothing refused
    data = a.project["docs_data"]
    if data is None or a.role != "builder" or not rels or (getattr(a, "docs", None) or "").strip():
        return []
    import product_docs  # late, as ci in ci_lines
    try:
        code = product_docs.code_of(ratchets.read_json(os.path.join(a.root, data), data))
    except ratchets.Refuse as exc:
        return ["docs line: not judged by %s: %s" % (data, exc)]
    owns = product_owns(a.root, rels, code)
    if not owns:
        return []
    hits = [[q for q, d in owns if any(hit(q, p, d) for p in paths)] for paths, _ in code[2]]
    due = dict.fromkeys(page for got, (_, pages) in zip(hits, code[2]) if got for page in pages)
    bare = [q for q, _ in owns if not any(q in got for got in hits)]
    parts = ["%s maps these owns to: %s" % (data, ", ".join(due))] if due else []
    parts += ["no page mapped for: " + ", ".join(bare)] if bare else []
    return ['docs line: not given -- %s; write --docs "<page> -- <what changes on it>" or "none -- <why>"' % "; ".join(parts)]


def fact_lines(a, dod, rels, bases):
    return (memory_lines(a) + changes_lines(a, rels, bases) + none_named(a, rels) + battery_lines(a) + unknowns_lines(a) + ci_only_lines(a, dod, rels)
            + docs_lines(a, rels) + order_lines(a))


def hit(q, e, isdir):  # `.` matches every entry; a `/` entry is a prefix; a file a glob of equal depth, a directory an entry's literal head
    import size_ratchet; return q == "." or (e.endswith("/") and q.startswith(e)) or (e.split("*")[0].startswith(q + "/") if isdir else  # late, as in mechanism_paths (L-134)
                                                                 not e.endswith("/") and size_ratchet.glob(q, e))


def mechanism_lists(root, own):
    """(MECHANISM with the product's rule page, MECH, the tail that says what was not read). own None: journal.py and
    calibration.py give no keys and must not stop on a broken data file, so the general lists stand."""
    tail = ""
    if own is None:
        try:
            own = project.read(root, ("product_rules", "code"), out=lambda _: None)
        except project.Broken:
            tail = " (project keys not read)"
    rules = own["product_rules"] if own else None
    try:
        import size_ratchet
        mech = size_ratchet.mech_globs(own["code"]) if own else size_ratchet.FORGE_MECH
    except Exception:  # noqa: BLE001 -- MECHANISM alone, said once
        mech, tail = (), " (size_ratchet.MECH not read)"
    return MECHANISM + ((rules,) if rules else ()), mech, tail


def mechanism_paths(paths, root, own=None):  # the paths on MECHANISM or size_ratchet.MECH, not under RECORDS, each with its list: a fact
    general, mech, tail = mechanism_lists(root, own)
    out = []
    for raw in paths:
        q = NEW.sub("", raw.strip())
        d = q == "." or os.path.isdir(os.path.join(root, q))
        got = [n for n, es in (("MECHANISM", general), ("MECH", mech)) if any(hit(q, e, d) for e in es)]
        out += ["%s (%s)" % (raw.strip(), ", ".join(got))] if got and not q.startswith(RECORDS) else []
    return (", ".join(out) or "none") + tail


def head_lines(root, rel):  # the head text of a file as lines, or one reason string
    text, why = (None, "new, no file yet") if NEW.search(rel) else read_text(root, rel)
    form = next((f for k, f in HEAD_FORMS if text is not None and (rel.endswith(k) if k[0] == "." else text.startswith(k))), None)
    if text is None or form is None:
        return why or "no head form"
    try:
        got = ast.get_docstring(ast.parse(text)) if form == "docstring" else "\n".join(
            re.sub(r"^# ?", "", x) for x in itertools.takewhile(lambda x: x.startswith("#"), text.splitlines()[1:]))
    except SyntaxError as exc:
        return "not parsed: %s" % str(exc).splitlines()[0]
    return got.splitlines() if got and got.strip() else "no head text"


def capped(items, key, all_, more):
    n = len(items) if all_ else SHOWN[key]
    return items[:n] + ([more % (len(items) - n)] if len(items) > n else [])


def cut(x, all_):
    import trim; return trim.cut(x.strip(), None if all_ else CUT)


def invariant_lines(root, rels, all_):
    out = []
    for r in rels:
        head = head_lines(root, r)
        hits = [cut(x, all_) for x in head if RULE.search(x)] if isinstance(head, list) else []
        got = capped(hits, "invariants", all_, "and %d more") if hits else [head if isinstance(head, str) else "none in its head"]
        out += ["invariants: %s: %s" % (NEW.sub("", r), x) for x in got]
    return out


def reader_lines(root, rels, names, all_, own):  # per owned path: the files outside the owns that name it (count whole, names capped)
    bare = [NEW.sub("", r) for r in rels]
    cands = [] if "." in bare else [n for n in names if is_reader(n, own) and not n.startswith(RECORDS) and not any(related(n, r) for r in bare)]
    texts, out = {n: read_text(root, n)[0] for n in cands}, []
    for r in bare:
        base = os.path.basename(r)
        term = r if os.path.isdir(os.path.join(root, r)) or any(os.path.basename(n) == base and n != r for n in names) else base
        pat = re.compile(r"(?<![A-Za-z0-9_-])%s(?![A-Za-z0-9_])" % re.escape(term), re.I)
        got = sorted(n for n in cands if texts[n] is not None and pat.search(texts[n]))
        out += ["readers: %s: %d outside owns%s" % (r, len(got), ": " + ", ".join(capped(got, "readers", all_, "and %d more")) if got else "")]
    unread = [n for n in cands if texts[n] is None]
    return out + (["readers: %d files not read (absent, binary, not UTF-8 or over 1 MiB): %s" % (len(unread), unread[0])] if unread else [])


def exit_lines(root, rels, names, all_):  # per folder of the owns: the exit line of each sibling of a kind an owned file there has
    bare, out = [NEW.sub("", r) for r in rels], []
    for folder in dict.fromkeys(os.path.dirname(b) for b in bare):
        kinds = {os.path.splitext(b)[1] for b in bare if os.path.dirname(b) == folder}
        found = []
        for s in sorted(n for n in names if os.path.dirname(n) == folder and os.path.splitext(n)[1] in kinds and n not in bare):
            head = head_lines(root, s)
            line = next((x for rx in (EXIT, EXITN) for x in (head if isinstance(head, list) else []) if rx.search(x)), None)
            found += ["exits: %s: %s" % (s, cut(line, all_))] if line else []
        out += capped(found, "exits", all_, "exits: %s/: and %%d more" % folder)
    return out


def context_lines(root, owns, bases, own, all_=False):
    """Facts a worker misses (t-9233: T2-1, T4-2, T5-3, T9-1): mechanism, readers, rule lines, sibling exits; names from HEAD, bytes from disk."""
    rels, pre = [], []
    for raw in owns:
        e, new = entry(raw)
        r = rel_owns(bases, e)
        (pre if r is None else rels).append("context: %s: not inside the root, not read" % raw if r is None else r + (" (new)" if new else ""))
    try:
        names, why = ratchets.tree_names(root, "HEAD"), ""
    except Exception as exc:  # noqa: BLE001 -- Refuse or OSError: said, the rest still prints
        names, why = None, "readers not listed: %s" % exc
    sha = (journal.git_text(root, ["rev-parse", "--short=8", "HEAD"])[0] or "not read").strip()
    body = pre + ["mechanism: " + mechanism_paths(rels, root, own)] + ([why] if names is None else reader_lines(root, rels, names, all_, own))
    body += invariant_lines(root, rels, all_) + ([] if names is None else exit_lines(root, rels, names, all_))
    flag = "" if os.path.normcase(os.path.abspath(root)) == os.path.normcase(os.path.abspath(ROOT)) else "--root %s " % ('"%s"' % root if " " in root else root)
    shown = body if all_ else body[:SHOWN["lines"]]
    shown += [] if shown == body else ["context: %d more lines -- python -B forge/tools/dispatch.py %scontext --all --owns %s" % (
        len(body) - len(shown), flag, " ".join('"%s"' % r if " " in r else r for r in rels))]
    return ["context: facts code found for the owns at HEAD %s (names from HEAD, bytes from the working tree), never a verdict "
            "(scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH, less RECORDS)" % sha] + shown


def context_of(a, bases):
    try:  # none with no owns (no tree read); a failure is one line, never a refusal
        return context_lines(a.root, a.owns, bases, a.project) if a.owns else []
    except Exception as exc:  # noqa: BLE001 -- the dispatch goes on as without it
        return ["context not printed: %r" % exc]


def prepared(a, loaded, carry, bases, ctx, said):
    """Run under the journal lock: issue the id, print the header, check it and the owns; write the `prepare` line on success."""
    if loaded[1]:
        print("judged on an incomplete journal: %s" % "; ".join(loaded[1]))
    try:
        task, extra = (a.task, {}) if a.task else journal.issue(a.root, a.seed_from, loaded, a.session)
    except journal.Refused as exc:
        print(exc)
        return 2
    dod, (rels, shown) = a.dod, owns_forms(a, task, bases)
    buf = io.StringIO()  # L-90: the diagnostics are held until the verdict, so a refused call never shows an id as issued
    head = header(a, task, shown, dod, carry, rels)
    code = clash = None
    try:
        with contextlib.redirect_stdout(buf):
            print(head, end="")
            first = ["first step: read the files under given: in one message"] if len(a.given) > 1 else []
            for line in first + role_lines(a.root, a.role) + result_lines(a.root, a.project["results"], result_paths(a, rels, bases), a.role) + list(ctx) + retry_lines(a.root, loaded[0], task) + ci_lines(a.root, dod, a.owns) + fact_lines(a, dod, rels, bases) + said:
                print(line)
            for line in envs(dod):
                print(line)
            if a.role == "builder":
                for line in wide("%s %s" % (dod or "", a.test or "")):
                    print(line)
            code = check(header(a, task, rels, dod, carry), a.root, bases, a.project)  # one git worktree list per new (t-2133 N4)
            clash = clash_of(loaded, task, rels, a.root)
            if clash:
                print(clash)
    finally:  # F4: an exception in check or clash_of still shows the buffered diagnostics, id hidden, before the traceback
        out = buf.getvalue()
        if code is None or code or clash:  # F1: rebuild the header (--worktree-base puts the id in every owns line), never replace a string
            out = header(a, "(not issued: refused)", rels, dod, carry) + out[len(head):]
        print(out, end="")
    if code or clash:
        return code or 1
    ns = argparse.Namespace(root=a.root, event="prepare", note="prepared: %s %s" % (a.role, task), task=a.task, by="dispatch",
                            session=a.session, role=a.role, owns=rels, dod=dod, work=a.work)
    code = journal.write(ns, held=True, issued=(task, extra))
    if code == 0:
        store_header(a.root, task, head)
    return code


def header_path(root, task):
    return os.path.join(journal.jdir(root), "headers", task + ".txt") if TASK_WORD.fullmatch(task) else None


def store_header(root, task, text):
    """The reprint cache, written after the prepare line: a failure is one line and never changes the exit of `new`."""
    path = header_path(root, task)
    if path is None:
        print("header not stored: %r is no task id" % task)
        return
    try:
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path + ".tmp", "wb") as fh:
            fh.write(text.encode("utf-8"))
        os.replace(path + ".tmp", path)
    except (OSError, ValueError) as exc:
        for stale in (path, path + ".tmp"):  # an earlier header of this task must not be reprinted as this one
            with contextlib.suppress(OSError):
                os.remove(stale)
        kept = "; an older header of %s is still stored, do not reprint it" % task if os.path.exists(path) else ""
        print("header not stored: %s%s" % (exc, kept))


def show_header(root, task):
    """`header <task>`: the stored bytes (exit 0), no file (1), a word that is no task id (2); reads one file, takes no lock."""
    path = header_path(root, task)
    if path is None:
        print("%r is no task id (A-Z, a-z, 0-9, _ and -, at most 64)" % task)
        return 2
    try:
        with open(path, "rb") as fh:
            data = fh.read()
    except OSError as exc:
        print("no stored header for %s at %s (%s); it is stored under the root that ran new: try --root <that checkout>; else door: "
              "dispatch.py new --task %s with the same arguments (it writes one more prepare line)" % (task, path, exc.strerror, task))
        return 1
    sys.stdout.flush()
    sys.stdout.buffer.write(data)
    return 0


def new(a):
    bad = form_problems(a)  # L-464WAS: the flags, the owns and the card are judged together; exit 2 beats exit 1
    try:
        a.project = project.read(a.root, KEYS_OF["new"])
    except project.Broken as exc:  # named beside the other problems of the call (L-464WAS); exit 2
        a.project = None
        bad += str(exc).split("\n")
    if a.project:  # the ask needs chat_language
        bad += memory_problems(a)
    carry = carry_line(a) if a.project else None  # card B15: produced, or refused, before the journal is touched (a refusal writes nothing)
    soft = [carry] if carry and not carry.startswith("carry:") else []
    bases = worktrees(a.root)  # one git worktree list per new (t-2133 N4); the context is built before the lock is taken
    # L-138, F3 (AR-9): an empty entry, ./, x/.. and the root itself store '.', the whole repo: never legal
    if any(not o.strip() for o in a.owns) or any(r == "." for r in owns_forms(a, "", bases)[0]):
        soft.append("--owns holds an empty entry; give a path or leave --owns out")
    if a.dod and not TICKS.search(a.dod):  # before the refusal: header_gaps would call a plain DoD missing
        a.dod = "`%s`" % a.dod
    if bad or soft:
        print(refused_text(a, bad, soft, bases))
        return 2 if bad else 1
    ctx = context_of(a, bases)
    a.dod = with_ci_run(a, a.dod)
    a.module_duty, said = project_words(a, a.dod, owns_forms(a, "", bases)[0])  # before the lock: a module that hangs holds no other session
    lock = os.path.join(journal.jdir(a.root), ".lock")
    os.makedirs(os.path.dirname(lock), exist_ok=True)
    fd = journal.take_lock(lock)  # one lock from the id to the line: two requests for one area cannot both win
    if fd is None:
        print("journal busy: %s held for over %d s, nothing written" % (lock, journal.LOCK_WAIT_S))
        return 1
    try:
        return prepared(a, journal.load(a.root), carry, bases, ctx, said)
    finally:
        journal.release_lock(fd)


class Once(argparse.Action):
    """Store, refusing a second use of the flag (argparse exits 2)."""

    def __call__(self, parser, namespace, values, option_string=None):
        if getattr(namespace, self.dest) is not None:
            parser.error("%s given twice; it takes one value" % option_string)
        setattr(namespace, self.dest, values)


def show_context(a):
    """`context`: the context lines alone; with no --owns nothing is read."""
    if not a.owns:
        print("context: no --owns")
        return 2
    own = read_keys(a.root, "context")
    if own is None:
        return 2
    print("\n".join(context_lines(a.root, a.owns, worktrees(a.root), own, a.all)))
    return 0


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--root", default=ROOT)
    sub = p.add_subparsers(dest="cmd", required=True)
    n = sub.add_parser("new", epilog="\n".join(REQUIREMENTS + BRIEF_MINIMUM), formatter_class=argparse.RawDescriptionHelpFormatter)
    n.add_argument("--role", required=True, action=Once, help="one of: " + ", ".join(ROLES))
    for f in ONCE[1:]:
        n.add_argument("--" + f, action=Once)
    for f in JOINED:
        n.add_argument("--" + f.replace("_", "-"), nargs="+", action="extend")
    for f in ("changes", "input", "unknowns", "otherwise"):
        n.add_argument("--" + f, nargs="*", default=[], action="extend")
    for f in PATHS:
        n.add_argument("--" + f, nargs="*", default=[], action="extend")  # a flag given twice keeps both (t-9753JGZ: the last one used to win)
    sub.add_parser("form")
    sub.add_parser("header").add_argument("task")
    c = sub.add_parser("check")
    c.add_argument("file")
    x = sub.add_parser("context")
    x.add_argument("--all", action="store_true")
    x.add_argument("--owns", nargs="*", default=[])
    a = p.parse_args(argv)
    if a.cmd == "new":
        for f in JOINED:  # once, here: every later reader of a.edges and its like gets the one line
            if getattr(a, f) is not None:
                setattr(a, f, joined(getattr(a, f)))
        return new(a)
    if a.cmd == "form":
        print(form_text(a.root)[0])
        return 0
    if a.cmd == "header":
        return show_header(a.root, a.task)
    if a.cmd == "context":
        return show_context(a)
    try:
        text = sys.stdin.buffer.read() if a.file == "-" else open(a.file, "rb").read()
    except OSError:
        print("cannot read %s" % a.file)
        return 2
    return check(text.decode("utf-8", "replace"), a.root)


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main())
