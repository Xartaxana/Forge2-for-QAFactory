# card: C1-5
# hook: PreToolUse
"""PreToolUse hook (cards C1-5, B9): refuses a write under a root of forge/hooks/protected-roots.json.

foreign_write.py [--root D]   the tool call JSON arrives on the input; D (default: this repository) holds the roots file.
Judged: file_path and notebook_path of Write, Edit, MultiEdit, NotebookEdit; the command of Bash and PowerShell, where only
LITERAL paths in a named write position count (redirects, tee, cp/install/rsync destination, mv, rm, sed -i, git outside
its read list, the PowerShell write cmdlets...). Other tools pass. Exit 2 refuses; every case the hook cannot judge (input,
roots file, its own error, a bad argument) exits 0 with one stderr line "foreign_write not checked: <why>". A refusal
journals one line; a crash and a refusal with no session id journal nothing (stderr only; B17 owns the policy).
Card B11: a shell command that invokes worklist.py `owner-set` with `--by pane` is refused (the pane's own call is a plugin
process, never an agent tool call, so this hook never sees it); the `--word W-<n>` twin passes. Literal commands only: a
script file or a variable holding the flag errs GREEN (residual, as the Bash paths).
Cuts: none of its own (a path or command is judged whole). A shell line continuation (an ODD run of unquoted backslashes, in
PowerShell backticks, before a line end) joins the lines; an even run is literal text and the line end separates; inside
quotes nothing joins. The same character escapes a quote character on an odd run only.
Residuals, named: a symlink, junction, `~`, a variable, a script, an alias or an indirect write errs GREEN; so do a UNC admin
share (//host/C$) and an 8.3 short name (they are not resolved); so does an agent editing the roots file or a live hook (the
acceptance diff is the net); so do git path arguments other than the work tree, git-dir, clone/init/worktree add targets
and --separate-git-dir (e.g. worktree move, archive -o, diff --output, format-patch -o, bundle create, submodule add); so
do Bash ANSI-C quoting (the dollar-quote $'...'), an abbreviated long option (git --sep=) and a value-taking option missing
from the arity lists (git init --ref-format, git clone --template / -u and the rest of clone -h value options; the target
is misread). The hook is protection against an agent's accidental write, not against an adversary.
Card B14 rule 3, the main checkout (the directory whose git-dir is its git-common-dir; a linked worktree passes everything): the
target tree is the last `-C` of the git command, else the `( cd D && ... )` subshell, else the input cwd. (a) on a tree with any
status path: stash (but list, show), reset --hard, checkout/restore of `.`, `:/`, a glob or a directory, clean (but -n); (b)
always: switch, checkout of a commit, checkout -b/-B/--detach/--orphan; (c) always: add -A/-u/of a broad path, commit with no `--`
path or `-- .`. A refusal prints the command, its letter and its door; `git status` failing refuses (a). Indirect forms (a script,
an alias, `sh -c`, `--git-dir`, `--work-tree`, `git checkout -`) pass: a named residual, as the Bash paths.
"""
import json
import os
import posixpath
import re
import sys
from collections import namedtuple

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from hio import io as HIO  # noqa: E402
from budget import SHELLS  # noqa: E402  (the one copy, B17)
import secret_scan as ss  # noqa: E402  (its git() is the one git runner of the hooks)

DOOR = ("a protected root is written by the person only; the list changes by a reviewed commit of "
        "forge/hooks/protected-roots.json")
MAIN_DOORS = {"a": "make a byte copy or commit first; or name your files: git restore -- <file>",
              "b": "the main checkout stays on main; work in your linked worktree: git worktree add <dir> -b w/<task>",
              "c": "name your files: git add <file>...; git commit -m <msg> -- <file>..."}
STATUS_DOOR = "run git status; retry on a clean tree"
CD = ("cd", "set-location", "sl", "pushd")
FILE_TOOLS = ("Write", "Edit", "MultiEdit", "NotebookEdit")
GIT_READ = ("status", "log", "show", "diff", "rev-parse", "ls-files", "ls-tree", "cat-file", "grep", "rev-list",
            "merge-base", "blame", "describe", "for-each-ref", "shortlog")
EVERY = ("rm", "rmdir", "mkdir", "touch", "unlink", "ln", "tee", "truncate")
PS_FIRST = ("set-content", "sc", "add-content", "ac", "out-file", "clear-content", "clc", "new-item", "ni", "remove-item",
            "ri", "rm", "del", "erase", "rd", "rmdir", "rename-item", "rni", "ren", "md", "mkdir")
PS_COPY, PS_MOVE = ("copy-item", "cpi", "cp", "copy"), ("move-item", "mi", "mv", "move")
PS_PATH = ("path", "literalpath", "filepath", "destination", "pspath", "lp")
PS_VALUE = ("value", "encoding", "itemtype", "type", "stream", "filter", "include", "exclude", "width", "newname",
            "name", "delimiter", "inputobject")


def norm(p, cwd=""):
    """path_form folded to lower case: the form in which targets are compared to roots."""
    return path_form(p, cwd).lower()


def path_form(p, cwd=""):
    """Unify slashes, drop a leading //?/ or //./ (//?/UNC/ -> //), drop trailing dots and spaces of each component (Win32
    does), MSYS /c/x -> c:/x, collapse ..; a relative path resolves against cwd. Case is kept: a base that reaches a git
    call must still name the directory on a case-sensitive disk (t-2134 F5)."""
    p = re.sub(r"^//[?.]/(UNC/)?", lambda m: "//" if m.group(1) else "", p.replace("\\", "/"), flags=re.I)
    p = "/".join(c if c in (".", "..") else c.rstrip(". ") for c in p.split("/"))
    p = re.sub(r"^/([A-Za-z])(?=/|$)", r"\1:", p)
    if cwd and not re.match(r"[A-Za-z]:/|/", p):
        p = path_form(cwd) + "/" + p
    return posixpath.normpath(p)


def under(t, root):
    """A root covers itself and what lies under it, by whole components."""
    return t == root or t.startswith(root.rstrip("/") + "/")


def eol(cmd, i):
    """The length of the line end at cmd[i]: 2 for CRLF, 1 for LF, else 0."""
    return 2 if cmd.startswith("\r\n", i) else int(cmd.startswith("\n", i))


def escaped(cmd, i, cont):
    """True when an odd run of cont directly precedes cmd[i] (a cont or a quote), so cmd[i] is literal text. A run holds no
    quote, so it shares cmd[i]'s quote state; the walk is bounded by the run."""
    j = i
    while j > 0 and cmd[j - 1] == cont:
        j -= 1
    return (i - j) % 2 == 1


def skip_heredocs(cmd, i, hd):
    """i is the newline that ends a line with heredocs hd: return the index of the last newline of their bodies."""
    for d, dash in hd:
        while i + 1 < len(cmd):
            j = cmd.find("\n", i + 1)
            j = len(cmd) if j < 0 else j
            line, i = cmd[i + 1:j], j
            if line.rstrip("\r").lstrip("\t" if dash else "") == d:
                break
    return i


def in_quote(cmd, i, q, buf, cont):
    """One character inside quote q: (buf, q) after it. Quotes are removed from the word; an odd run escapes a closing
    double quote (t-1985 N7: ps: backtick, never backslash)."""
    c = cmd[i]
    if c != q:
        return buf + c, q
    if q == '"' and escaped(cmd, i, cont):
        return buf[:-1] + c, q
    return buf, None


def op_at(cmd, i):
    """The operator that starts at cmd[i] (a character of ;|&()<>): the longest of the two- and three-character forms."""
    for two in (">>", ">|", ">&", "&>>", "&>", "&&", "||", "<<<", "<<-", "<<"):
        if cmd.startswith(two, i):
            return two
    return cmd[i]


def tokens(cmd, ps=False):
    """Words ("w", text) and operators ("op", text): ; && || | & ( ) > >> >| >& < and a newline (as ;). Quotes are removed,
    a backslash outside them stays (Windows paths), a heredoc body is skipped, an fd prefix of a redirect is dropped. An
    unquoted backslash (ps: backtick) directly before LF or CRLF joins the lines unless it is itself escaped (t-1984 N1:
    `\\`+LF is a literal backslash, then a new command); at the end of the command it is dropped. The same character
    escapes a quote (inside double quotes: only `"`) on an odd run only (t-1985 N7)."""
    out, buf, have, q, i, hd, want = [], "", False, None, 0, [], False
    cont = "`" if ps else "\\"

    def flush():
        nonlocal buf, have, want
        if have:
            out.append(("w", buf))
            if want:
                hd.append((buf, out[-2][1] == "<<-"))
            want = False
        buf, have = "", False

    while i < len(cmd):
        c = cmd[i]
        if q:
            buf, q = in_quote(cmd, i, q, buf, cont)
        elif c in "'\"" and not escaped(cmd, i, cont):  # an escaped quote outside quotes is a literal (Bash it\'s)
            q, have = c, True
        elif c == cont and eol(cmd, i + 1) and escaped(cmd, i, cont):
            buf, have = buf + c, True
        elif c == cont and eol(cmd, i + 1):
            i += eol(cmd, i + 1)
        elif c in " \t\r":
            flush()
        elif c == "\n":
            flush()
            out.append(("op", ";"))
            i, hd = skip_heredocs(cmd, i, hd), []
        elif c in ";|&()<>":
            if c == ">" and have and buf.isdigit():
                buf, have = "", False
            flush()
            op = op_at(cmd, i)
            i += len(op) - 1
            out.append(("op", ">" if op in ("&>", "&>>", ">|") else op))
            want = op in ("<<", "<<-")
        else:
            buf, have = buf + c, True
        i += 1
    flush()
    return out


def events(cmd, ps=False):
    """("(",), (")",) and ("seg", words, redirect targets) in command order."""
    ev, words, reds, red = [], [], [], None

    def end():
        nonlocal words, reds
        if words or reds:
            ev.append(("seg", words, reds))
        words, reds = [], []

    for kind, t in tokens(cmd, ps):
        if kind == "op" and t in (">", ">>", ">&"):
            red = t
        elif kind == "op" and t.startswith("<"):
            red = "<"
        elif kind == "op":
            end()
            if t in "()":
                ev.append((t,))
        elif red:
            if red == "<" or (red == ">&" and re.fullmatch(r"\d+|-", t)):
                pass
            else:
                reds.append(t)
            red = None
        else:
            words.append(t)
    end()
    return ev


def positional(args, takes=()):
    out, i = [], 0
    while i < len(args):
        if args[i] == "--":
            return out + args[i + 1:]
        if args[i] in takes:
            i += 1
        elif not args[i].startswith("-"):
            out.append(args[i])
        i += 1
    return out


def dest_opt(args):
    """cp/install/rsync/mv -t or --target-directory, each in the = and space forms (t-1986 D1, R4)."""
    return long_opt(args, "-t") or long_opt(args, "--target-directory")


def long_hits(word, longs):
    """The long names of longs the `--word` stands for, as getopt_long (and git) read it: a full name is itself, else every
    name it is a prefix of (t-9123 r3 N7: one name is that option, several are each read)."""
    return [word] if word in longs else [n for n in longs if n.startswith(word)]


def long_opt(args, name):
    """The value of an option given as `name=V` or `name V`, or None; a long name may be shortened (t-9123 r3 N7 sibling:
    `cp --targ=<root>/ x` hid its target)."""
    for i, a in enumerate(args):
        key, eq, val = a.partition("=")
        if key == name or (name.startswith("--") and len(key) > 2 and long_hits(key, (name,))):
            if eq:
                return val
            if i + 1 < len(args):
                return args[i + 1]
    return None


def ps_paths(head, args):
    """PowerShell write cmdlets: -Path/-LiteralPath/-FilePath/-Destination values, else the first positional (Copy-Item:
    the destination; Move-Item: both). A comma list is several paths."""
    named, pos, dest, i = [], [], None, 0
    while i < len(args):
        a = args[i]
        nm, _, val = a[1:].partition(":") if a.startswith("-") and len(a) > 1 else ("", "", "")
        if nm.lower() in PS_PATH + PS_VALUE:
            val = val or (args[i + 1] if i + 1 < len(args) else "")
            i += 0 if a[1:].count(":") else 1
            if nm.lower() == "destination":
                dest = val
            elif nm.lower() in PS_PATH:
                named.append(val)
        elif not a.startswith("-"):
            pos.append(a)
        i += 1
    if head in PS_COPY:
        return [dest] if dest else (pos[1:2] if not named else pos[:1])
    if head in PS_MOVE:
        return [x for x in named + ([dest] if dest else []) + pos][:2]
    return [p for x in (named or pos[:1]) for p in x.split(",")]


def git_chain(args, cwd, env):
    """The leading options of a git command: (tree after the -C chain, {--git-dir, --work-tree: raw value}, index of the
    subcommand)."""
    tree, i = path_form(cwd) if cwd else cwd, 0
    raw = {"--git-dir": env.get("GIT_DIR"), "--work-tree": env.get("GIT_WORK_TREE")}
    while i < len(args) and args[i].startswith("-"):
        name, _, val = args[i].partition("=")
        if args[i] in ("-C", "-c", "--git-dir", "--work-tree") and i + 1 < len(args):
            name, val, i = args[i], args[i + 1], i + 1
        if name == "-C" and usable(val):
            tree = path_form(val, tree)
        elif name in raw:
            raw[name] = val
        i += 1
    return tree, raw, i


def clone_targets(rest, tree, named, wt):
    """What `git clone` writes: its destination, a --separate-git-dir and a given work tree."""
    p = positional(rest, ("-b", "--branch", "--depth", "-o", "--origin", "--reference", "-c", "--config", "-j",
                          "--separate-git-dir"))
    dest = p[1:2] or [re.sub(r"(\.git)?/*$", "", x).rsplit("/", 1)[-1].rsplit(":", 1)[-1] for x in p[:1]]
    return sorted({norm(x, tree) for x in dest} | {norm(x, tree) for x in named if usable(x)} | ({wt} if wt else set()))


def more_named(sub, rest):
    """The path an init <dir> or a worktree add <path> names (t-1985 N8, N9)."""
    if sub == "init":
        return positional(rest, ("-b", "--initial-branch", "--template", "--separate-git-dir", "--object-format"))[:1]
    if sub == "worktree" and rest[:1] == ["add"]:
        return positional(rest[1:], ("-b", "-B", "--reason"))[:1]
    return []


def git_reads(sub, rest):
    """True for a git subcommand that writes no tree."""
    return sub in GIT_READ or (sub == "config" and any(a.startswith("--get") for a in rest)) or (
        sub == "worktree" and rest[:1] == ["list"]) or (sub == "remote" and "-v" in rest)


def git_writes(args, cwd, env=None):
    """The trees a git command writes, or [] for a read command. The ONE target-tree resolver, in git's order (t-1984 N2,
    measured): the -C chain first, each -C against the tree the previous one gave; then --git-dir/--work-tree (= or space
    form; an option beats its GIT_DIR=/GIT_WORK_TREE= prefix assignment) resolve against the tree the chain gave. BOTH places
    git writes are judged: the work tree (else the chain's tree) and the git-dir (else the chain's tree, where git finds it;
    measured: `git -C A --work-tree=B commit` moves A's HEAD). Clone writes its destination and a given work tree; the
    paths of init <dir>, worktree add <path> and --separate-git-dir (clone, init) are judged too (t-1985 N8, N9)."""
    tree, raw, i = git_chain(args, cwd, env or {})
    gd, wt = [norm(raw[k], tree) if usable(raw[k]) else None for k in ("--git-dir", "--work-tree")]
    if i >= len(args):
        return []
    sub, rest = args[i], args[i + 1:]
    named = [long_opt(rest, "--separate-git-dir")] if sub in ("clone", "init") else []  # t-1985 N9: named write targets
    if sub == "clone":  # it ignores GIT_DIR but writes a work tree (t-1985 N8, measured)
        return clone_targets(rest, tree, named, wt)
    named += more_named(sub, rest)
    return [] if git_reads(sub, rest) else sorted({wt or norm(tree), gd or norm(tree)} | {norm(x, tree) for x in named if usable(x)})


def value_options(head):
    """The options of a write command that take a value (their value is no path)."""
    if head in ("cp", "install", "mv", "rsync", "mkdir"):
        return ("-m", "-o", "-g", "-S", "-t")
    return ("-s", "-r", "--size", "--reference") if head == "truncate" else ()


def inplace_paths(args):
    """sed/perl in place: the files after the script (the first positional, unless -e/-f gave it)."""
    script = any(a in ("-e", "-f", "--expression", "--file") for a in args)
    return positional(args, ("-e", "-f", "--expression", "--file"))[0 if script else 1:]


def writes(head, args, ps):
    """The literal path words the command head writes (relative ones are resolved by the caller)."""
    if ps and head in PS_FIRST + PS_COPY + PS_MOVE:
        return ps_paths(head, args)
    p = positional(args, value_options(head))
    if head in EVERY:
        return p
    if head in ("chmod", "chown", "chgrp"):
        return p[1:]
    if head in ("cp", "install", "rsync"):
        t = dest_opt(args)
        return [t] if t else (p if head == "install" and "-d" in args else p[-1:])
    if head == "mv":
        return p + ([dest_opt(args)] if dest_opt(args) else [])
    if head in ("sed", "perl") and any(re.match(r"-[A-Za-z]*i", a) or a == "--in-place" for a in args):
        return inplace_paths(args)
    if head == "dd":
        return [a[3:] for a in args if a.startswith("of=")]
    return []


Cmd = namedtuple("Cmd", "head args cwd ps env")  # ONE parsed command: head word, its arguments, base dir, shell, VAR= prefixes


def parse(words, cwd, ps):
    """A segment's words -> Cmd, or None when only VAR= assignments are left."""
    env = {}
    while words and re.match(r"[A-Za-z_]\w*=", words[0]):
        k, _, env[k] = words[0].partition("=")
        words = words[1:]
    if not words:
        return None
    head = re.sub(r"\.exe$", "", posixpath.basename(words[0].replace("\\", "/")).lower())
    return Cmd(head, words[1:], cwd, ps, env)


def rule_git(c):
    """A git command: the tree the target-tree resolver gives (None: not a git command)."""
    return git_writes(c.args, c.cwd, c.env) if c.head == "git" else None


def rule_writes(c):
    """Any other command: its literal write-position paths."""
    return [norm(w, c.cwd) for w in writes(c.head, c.args, c.ps) if usable(w)]


# Ordered rule functions over ONE parsed command: the first that returns a list (not None) judges it. B11 adds its rules
# in front of these.
RULES = (rule_git, rule_writes)


def judge_cmd(c):
    for rule in RULES:
        got = rule(c)
        if got is not None:
            return got
    return []


def new_cwd(c):
    """The base after a `cd`: an unusable or `-` argument leaves it."""
    a = positional(c.args)
    return path_form(a[-1], c.cwd) if a and usable(a[-1]) and a[-1] != "-" else c.cwd


def walk(cmd, cwd, ps):
    """Every segment in command order as (parsed Cmd or None, redirect targets, base dir); `cd` moves the base, a parenthesis
    scopes it; a wrapper is looked through (DEEP head: too many). The ONE walker of targets() and the main-checkout rule."""
    stack = []
    for ev in events(cmd, ps):
        if ev[0] == "(":
            stack.append(cwd)
        elif ev[0] == ")":
            cwd = stack.pop() if stack else cwd
        else:
            cs, deep = look_through(parse(ev[1], cwd, ps))  # a wrapper never hides a command from either rule (t-9123 F2)
            for c in [Cmd(DEEP, [], cwd, ps, {})] if deep else cs:  # one per reading of an unknown option (B19)
                yield c, ev[2], cwd
            c = cs[0] if cs else None
            if c and c.head in CD:
                cwd = new_cwd(c)


def targets(cmd, cwd, ps):
    """Every normalised write target of a shell command."""
    out = []
    for c, reds, base in walk(cmd, cwd, ps):
        out += [norm(r, base) for r in reds if usable(r)]
        if c and c.head not in CD:
            out += judge_cmd(c)
    return out


def usable(p):
    """A variable or `~` is not resolved: errs green (named residual)."""
    return bool(p) and "$" not in p and not p.startswith("~")


def judge(payload, roots):
    """Return ("pass",), ("skip", why) or ("refuse", target, root)."""
    if not isinstance(payload, dict) or not isinstance(payload.get("tool_name"), str):
        return ("skip", "no tool_name in the input")
    tool, ti, cwd = payload["tool_name"], payload.get("tool_input"), payload.get("cwd")
    cwd = cwd if isinstance(cwd, str) else ""
    if tool not in FILE_TOOLS + SHELLS:
        return ("pass",)
    if not isinstance(ti, dict):
        return ("skip", "no tool_input")
    if tool in SHELLS:
        cmd = ti.get("command")
        ts = targets(cmd, cwd, tool == "PowerShell") if isinstance(cmd, str) and cmd.strip() else None
    else:
        ts = [norm(ti[k], cwd) for k in ("file_path", "notebook_path") if isinstance(ti.get(k), str) and ti[k]] or None
    if ts is None:
        return ("skip", "no path or command in tool_input")
    for t in ts:
        for r in roots:
            if under(t, r):
                return ("refuse", t, r)
    return ("pass",)


def load_roots(root):
    """Return (normalised roots, why): why is set for an absent, unreadable, empty or non-absolute list."""
    p = os.path.join(root, "forge", "hooks", "protected-roots.json")
    try:
        with open(p, encoding="utf-8") as fh:
            roots = json.load(fh).get("roots")
    except (OSError, ValueError, AttributeError) as exc:
        return [], "roots file %s: %s" % (p, exc)
    if not isinstance(roots, list) or not roots or not all(
            isinstance(r, str) and re.match(r"[A-Za-z]:[/\\]|/", r) for r in roots):
        return [], "roots file %s: needs a non-empty list of absolute roots" % p
    return [norm(r) for r in roots], None


def broad(p, tree):
    """A pathspec that is more than named files: `.`, `:/`, a glob or an existing directory."""
    return p in (".", ":/") or any(g in p for g in "*?[") or os.path.isdir(os.path.join(tree, p))


def commit_word(tree, word):
    """True when git resolves the word as a commit (checkout then moves the branch)."""
    try:
        ss.git(tree, "rev-parse", "--verify", "--quiet", word + "^{commit}")
    except ss.Cannot:
        return False
    return True


def checkout_letter(rest, tree):
    """(b) for a branch move, (a) for a broad pathspec, else None."""
    cut = rest.index("--") if "--" in rest else len(rest)
    words = positional(rest[:cut])
    flags = any(re.fullmatch(r"-[bB].*|--detach|--orphan.*", a) for a in rest[:cut])
    if flags or (cut == len(rest) and words[:1] and commit_word(tree, words[0])):
        return "b"
    return "a" if any(broad(p, tree) for p in (rest[cut + 1:] or (words if cut == len(rest) else []))) else None


def restore_letter(rest, tree):
    """(a) for a broad pathspec, unless `--staged` leaves the working copy alone."""
    staged = ("--staged" in rest or "-S" in rest) and not any(a in ("--worktree", "-W") for a in rest)
    return None if staged or not any(broad(p, tree) for p in positional(rest, ("-s", "--source"))) else "a"


def add_letter(rest, tree):
    """(c) for add -A/-u or a broad path."""
    every = any(re.fullmatch(r"-[A-Za-z]*[Au][A-Za-z]*|--all|--update", a) for a in rest)
    return "c" if every or any(broad(p, tree) for p in positional(rest)) else None


def commit_letter(rest, tree):
    """(c) for a commit with no `--` path list or a broad one."""
    paths = rest[rest.index("--") + 1:] if "--" in rest else []
    return "c" if not paths or any(broad(p, tree) for p in paths) else None


def clean_letter(rest, tree):
    """(a) for clean but a dry run."""
    return None if any(a == "--dry-run" or re.fullmatch(r"-[A-Za-z]*n[A-Za-z]*", a) for a in rest) else "a"


# git subcommand -> (rest, tree) -> the letter of rule 3 it falls under (a: only on a dirty tree), or None
LETTERS = {"switch": lambda rest, tree: "b", "checkout": checkout_letter, "restore": restore_letter, "add": add_letter,
           "commit": commit_letter, "clean": clean_letter, "reset": lambda rest, tree: "a" if "--hard" in rest else None,
           "stash": lambda rest, tree: None if rest[:1] in (["list"], ["show"]) else "a"}


def main_refusal(sub, rest, tree):
    """B14 rule 3: (letter, door, git's error or "") when the main-checkout rule refuses `git <sub> <rest>` in tree, else None.
    A tree git cannot read is judged as the main checkout, naming the error (git cannot run there either)."""
    letter = LETTERS.get(sub, lambda *_: None)(rest, tree)
    if not letter:
        return None
    main, why = HIO.is_main_checkout(tree)
    if not main:
        return None
    if letter == "a":
        try:
            if not HIO.dirty_paths(ss.git, tree):
                return None
        except ss.Cannot as exc:
            return letter, STATUS_DOOR, str(exc)
    return letter, MAIN_DOORS[letter], why


# B14 rule 3 clause (B19, t-1973 F15, FH-6116/6117): the wrappers a first word may be, with the options that take a value
WRAP_MAX = 8
WRAPPERS = {"env": ("-u", "--unset", "-C", "--chdir", "-S", "--split-string"), "nohup": (), "exec": ("-a",),
            "nice": ("-n", "--adjustment"), "timeout": ("-s", "--signal", "-k", "--kill-after"),
            "stdbuf": ("-i", "-o", "-e", "--input", "--output", "--error"),
            "xargs": ("-I", "-n", "-P", "-L", "-d", "-E", "-s", "-a", "--max-args", "--max-procs", "--max-lines", "--max-chars",
                      "--arg-file", "--delimiter", "--eof"), "builtin": (), "command": (),
            "time": ("-f", "--format", "-o", "--output")}
MAIN_DOORS["w"] = "run the git command without wrappers"
DEEP = "\0wrappers"  # the head of the Cmd that walk() yields for a stack deeper than WRAP_MAX


READ_MAX = 8  # readings of one shell segment that look_through keeps; more is DEEP
# options known to take no value (an option in neither tuple is unknown and read both ways)
NOVAL = {"env": ("-", "-i", "--ignore-environment", "-0", "--null", "-v", "--debug"),
         "timeout": ("--foreground", "--preserve-status", "-v", "--verbose"),
         "xargs": ("-0", "-r", "-t", "-p", "-x", "--null", "--no-run-if-empty", "--verbose", "--interactive", "--exit", "--open-tty"),
         "time": ("-p", "-v", "-a", "--append", "--portability", "--verbose"), "command": ("-p", "-v", "-V"), "exec": ("-c", "-l")}


def long_read(head, a, i):
    """The readings [(long name, its value, words used)] of the `--word` or `--word=value` a[i], read as getopt_long reads it
    (t-9123 N7: `env --spl='git clean -fd'` ran the split string): a full name of head's tables is that option, a prefix of
    one name is that option, a prefix of several is each of them; a prefix of none is unknown (None), but its `=value` form
    is one word."""
    vs, name, eq, val = WRAPPERS[head], *a[i].partition("=")
    longs = [n for n in vs + NOVAL.get(head, ()) if n.startswith("--")]
    hits = long_hits(name, longs)
    if not hits:
        return [(name, val, 1)] if eq else None
    return [(n, val, 1) if eq or n not in vs else (n, a[i + 1] if i + 1 < len(a) else "", 2) for n in hits]


def opt_read(head, a, i):
    """The readings [(option name, its value, words used)] of the option word a[i] when WRAPPERS or NOVAL knows it, else None.
    A long word is long_read's. A short cluster is read as getopt does (t-9123 N1: `env -iS 'git clean -fd'`): letters
    that take no value are dropped, the first value-taking letter takes the rest of the word or, when nothing follows, the
    next word; a cluster holding an unknown letter is an unknown option."""
    w, vs, nv = a[i], WRAPPERS[head], NOVAL.get(head, ())
    if w.startswith("--"):
        return long_read(head, a, i)
    if w in vs:
        return [(w, a[i + 1] if i + 1 < len(a) else "", 2)]
    if w in nv or len(w) < 2:
        return [(w, "", 1)] if w in nv else None
    for k in range(1, len(w)):
        o = "-" + w[k]
        if o in vs:
            return [(o, w[k + 1:], 1) if w[k + 1:] else (o, a[i + 1] if i + 1 < len(a) else "", 2)]
        if o not in nv:
            return None
    return [(w, "", 1)]


def env_effect(c, name, val, cwd, split):
    """(base, env -S words) after one option of c: env's -C/--chdir moves the base, -S/--split-string gives the command's words;
    any other option leaves both. Split from scan to keep it under complexity 15 (t-9123 N2)."""
    if c.head == "env" and name in ("-S", "--split-string"):
        split = [t for k, t in tokens(val, c.ps) if k == "w"]
    if c.head == "env" and name in ("-C", "--chdir") and usable(val):
        cwd = path_form(val, cwd)
    return cwd, split


def scan(c, a, i, cwd, split):
    """The readings [(index of the wrapped command's first word, base, env -S words)] of c's option words. An unknown option
    forks into 'no value' and 'one value', each read on (t-9123 N2: a second unknown is no longer DEEP by itself); a state
    met twice is read once, so the readings stay as many as the distinct states, never one per path."""
    todo, seen, out = [(i, cwd, split)], set(), []
    while todo:
        i, cwd, split = todo.pop(0)
        if (i, cwd, tuple(split)) in seen:
            continue
        seen.add((i, cwd, tuple(split)))
        got = opt_read(c.head, a, i) if i < len(a) and a[i].startswith("-") and a[i] != "--" else False
        if got is None:
            todo += [(i + 1, cwd, split), (i + 2, cwd, split)]
        elif got:
            todo += [(i + g[2],) + env_effect(c, g[0], g[1], cwd, split) for g in got]  # several: an ambiguous prefix (N7)
        else:
            r = (i + (a[i:i + 1] == ["--"]) + (c.head == "timeout"), cwd, split)
            out += [r] if r not in out else []
    return out


def unwrap(c):
    """The Cmds one wrapper head may run, one per reading of its options."""
    return [parse(split + c.args[i:], cwd, c.ps) for i, cwd, split in scan(c, c.args, 0, c.cwd, [])]


def leaves(c):
    """(the commands of every reading of c, looked through with no bound, True when one is git): the bound branch of
    look_through. t-9123 N2: the DEEP refusal stands only where some reading runs git; N6: with none, the commands still go
    to targets() and judge (a write behind nine `nohup` was passed). Every state is visited once, so the walk ends."""
    todo, seen, out = [c], set(), []
    while todo:
        x = todo.pop()
        key = x and (x.head, tuple(x.args), tuple(x.env.items()), x.cwd)  # cwd: a write's path is read against it
        if not x or key in seen:
            continue
        seen.add(key)
        if x.head in WRAPPERS:
            todo += unwrap(x)
        else:
            out.append(x)
    return out, any(x.head == "git" for x in out)


def look_through(c):
    """([the commands a wrapper may run], False), looked through up to WRAP_MAX nested heads: option words and their values
    skipped, `env`'s NAME=value words left to parse(), `timeout`'s duration skipped; env's -S/--split-string value is the
    command's words and its -C/--chdir value the base it runs in (t-9123 F2: a wrapper may only ADD refusals). An option in
    neither WRAPPERS nor NOVAL has two readings (no value / one value) and BOTH are returned, so every caller judges both
    (B19, t-9123 F2 residual); past READ_MAX readings or past WRAP_MAX heads ([], True) when some reading reaches git (errs
    toward refusing, like an unreadable status), else (every command of every reading, False): a line that runs no git is
    never refused by the wrapper clause (t-9123 N2), and its writes are still judged (N6)."""
    layer, out, n = [c], [], 0
    while True:
        wrap = [x for x in layer if x and x.head in WRAPPERS]
        out += [x for x in layer if x not in wrap]
        if not wrap:
            return [x for x in out if x] or [None], False
        layer = [r for x in wrap for r in unwrap(x)]
        if n == WRAP_MAX or len(out) + len(layer) > READ_MAX:
            cs, git = leaves(c)
            return ([], True) if git else (cs or [None], False)
        n += 1


def git_refusal(c, base):
    """B14 rule 3 for one command: main_refusal's tuple when c is a git command it refuses, else None."""
    tree, _, i = git_chain(c.args, base or os.getcwd(), {}) if c and c.head == "git" else ("", 0, 0)
    return main_refusal(c.args[i], c.args[i + 1:], tree) if tree and i < len(c.args) else None


def main_rule(payload):
    """B14 rule 3: (command, letter, door, error) of the first git command of a shell call that it refuses, else None."""
    ti, cwd = payload.get("tool_input"), payload.get("cwd")
    cmd = ti.get("command") if isinstance(ti, dict) else None
    if payload.get("tool_name") not in SHELLS or not isinstance(cmd, str):
        return None
    for c, _, base in walk(cmd, cwd if isinstance(cwd, str) else "", payload["tool_name"] == "PowerShell"):
        deep = bool(c) and c.head == DEEP
        r = ("w", MAIN_DOORS["w"], "") if deep else git_refusal(c, c.cwd if c else base)  # c.cwd: env -C moved it
        if r:
            return (cmd.strip()[:120] if deep else "git " + " ".join(c.args),) + r
    return None


PANE_DOOR = "the owner presses the control in the pane, or tells the Lead, who writes it with her W-id"


def pane_road(payload):
    """B11: True when a shell command of the payload runs worklist.py owner-set --by pane (its literal words)."""
    ti = payload.get("tool_input")
    cmd = ti.get("command") if isinstance(ti, dict) else None
    if payload.get("tool_name") not in SHELLS or not isinstance(cmd, str):
        return False
    ps = payload["tool_name"] == "PowerShell"
    for ev in events(cmd, ps):
        c = None if ev[0] in "()" else parse(ev[1], "", ps)
        a = c.args if c else []
        by = [x for i, x in enumerate(a) if x == "--by=pane" or (a[i - 1:i] == ["--by"] and x == "pane")]
        if c and "owner-set" in a and by and any(posixpath.basename(x.replace("\\", "/")).lower() == "worklist.py" for x in a):
            return True
    return False


def body(payload, note, root):
    if isinstance(payload, dict) and pane_road(payload):
        print("foreign_write: refused worklist.py owner-set --by pane: %s" % PANE_DOOR, file=sys.stderr)
        HIO.journal(root, "refuse", "foreign_write", payload.get("session_id"), "foreign_write: " + PANE_DOOR)
        return 2
    r = main_rule(payload) if isinstance(payload, dict) else None
    if r:
        print("foreign_write: refused `%s` in the main checkout, rule (%s): %s%s" % (r[0], r[1], r[2], "; git: " + r[3] if r[3] else ""),
              file=sys.stderr)
        HIO.journal(root, "refuse", "foreign_write", payload.get("session_id"), "foreign_write: main checkout (%s): %s" % r[1:3])
        return 2
    roots, why = load_roots(root)
    if payload is None or why:
        print("foreign_write not checked: %s" % (why or note), file=sys.stderr)
        return 0
    v = judge(payload, roots)
    if v[0] == "skip":
        print("foreign_write not checked: %s" % v[1], file=sys.stderr)
    if v[0] != "refuse":
        return 0
    print("foreign_write: refused %s under protected root %s: %s" % (v[1], v[2], DOOR), file=sys.stderr)
    HIO.journal(root, "refuse", "foreign_write", payload.get("session_id"), "foreign_write: " + DOOR)
    return 2


def run(v, n, argv):
    return HIO.run_root("foreign_write", __doc__, os.path.dirname(os.path.dirname(HERE)), argv, lambda root: body(v, n, root))


if __name__ == "__main__":
    sys.exit(HIO.guard(lambda v, n: run(v, n, sys.argv[1:]), "warn", "json", HIO.arg_root(os.path.dirname(os.path.dirname(HERE)), sys.argv[1:])))
