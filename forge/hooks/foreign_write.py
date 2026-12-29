# card: C1-5
# hook: PreToolUse
"""PreToolUse hook (cards C1-5, B9): refuses a write under a root of the key protected_roots in forge/project/project.json.

foreign_write.py [--root D]   the tool call JSON arrives on the input; D (default: this repository) holds the data file.
Judged: file_path and notebook_path of Write, Edit, MultiEdit, NotebookEdit; the command of Bash and PowerShell, where only
paths the hook can read (literal, or through a variable set in the same command: Variables below) in a named write position
count (redirects, tee, cp/install/rsync destination, mv, rm, sed -i, git outside its read list, the PowerShell write
cmdlets...). Other tools pass. Exit 2 refuses; every case the hook cannot judge (input,
the roots key, its own error, a bad argument) exits 0 with one stderr line "foreign_write not checked: <why>". A refusal
journals one line that ends `; caller: <agent_id or main>`; a main-checkout refusal may name, in one more stderr line, a -C,
--git-dir, --work-tree (or GIT_DIR, GIT_WORK_TREE) or cd value that holds a variable the hook cannot read, a backtick or `~`;
a crash and a refusal with no session id journal nothing (stderr only; B17 owns the policy).
Card B11: a shell command that invokes worklist.py `owner-set` with `--by pane` is refused (the pane's own call is a plugin
process, never an agent tool call, so this hook never sees it); the `--word W-<n>` twin passes. Literal commands only: a
script file or a variable holding the flag errs GREEN (residual, as the Bash paths).
Cuts: none of its own (a path or command is judged whole). A shell line continuation (an ODD run of unquoted backslashes, in
PowerShell backticks, before a line end) joins the lines; an even run is literal text and the line end separates; inside
quotes nothing joins. The same character escapes a quote character on an odd run only.
Variables (L-642XKW; Bash only, PowerShell `$S = ...` is not read; the process environment is never read): the walker
`tracks` keeps the names set in the command so far, by the order of the text. A segment of nothing but NAME=value sets each
name, left to right, each value read with the names set before it; the NAME=value arguments of `export` set theirs, each
value read with the names as they stood before the segment. In a word of a later segment `$NAME` and `${NAME}` become the
value; nothing else of the `$` family is read, nor a `$` right after a backslash. A name becomes unread by any other segment
that holds the word NAME (after `export` too), a word starting with NAME=, NAME+= or NAME[, or an option of one
dash and letters that ends in the name (`printf -vNAME`; so `-am` makes `m` unread too, never `--root=$NAME`);
by a value that holds `$`, a backtick, whitespace or one of `*?[`, starts with `~` or ends in a backslash;
by an array `NAME=(`; by a segment in a pipe or ended by `&`; and, for the later prefixes of one command, by an earlier one
(`S=/x GIT_DIR=$S/.git git ...`). A parenthesis scopes the names. An unread name stays in its word as written, so the word is
unusable, as any word the hook cannot read. A read value may be wrong. Either way, by quotes, which `tokens` drops: a variable in single
quotes (`'$S'`, which the shell leaves as text), a name glued to a quoted piece (`"$S"x`, read as `$Sx`), a quoted word that
looks like an assignment (`"S=/x"`), an empty value outside quotes, which is no word for the shell and an empty word for the
hook (`E=; git $E commit`), a backslash outside quotes, which the shell drops and the hook keeps (`S=C:\\dir`, as in a
literal path). Either way, by the order of the text: a value set in a branch or a loop body that did
not run (`false && S=/x`); a function body, read where it stands and not where it is called; a loop body, read once, so a
value set at its end is not seen at its start. Either way, by a change the walker does not see: a function, `eval`, `source`,
`((S=1))`, `${S:=/x}`, a name that stands in a variable (`read $N`), an attribute (`declare -n`,
`readonly`), a name the shell sets itself (`PWD`, `OLDPWD`), an `IFS` that splits the value.
Either way, by another shell: a name set in a list a later `&` sends off (`S=/x && true & cd $S`), on its own line in a group
or loop that stands in a pipe, on either side of it, or between backticks. Green: a folder in the variable that
does not exist when `cd` runs, joined by `;` (the track where that `cd` fails still refuses, with the door that says to join
by `&&`). Red, as with the literal path: under a protected root a git command outside the read list (`git -C $R branch
--show-current`, `fetch`), and a write after `cd $R; ...; cd -`, `cd $OLDPWD` or `popd`, which the base does not follow (the
main-checkout rule the same, from a worktree through `cd $M; ...; cd -`). Red: `S=/x # note`, then `cd $S`: the reading that
takes a comment for text sees a command after it.
Residuals, named: a symlink, junction, `~`, a variable the hook cannot read, a script, an alias or an indirect write errs
GREEN; so do a UNC admin share (//host/C$) and an 8.3 short name (they are not resolved); so does an agent editing the data file or a live hook (the
acceptance diff is the net); so do git path arguments other than the work tree, git-dir, clone/init/worktree add targets
and --separate-git-dir (e.g. worktree move, archive -o, diff --output, format-patch -o, bundle create, submodule add); so
do Bash ANSI-C quoting (the dollar-quote $'...'), an abbreviated long option (git --sep=) and a value-taking option missing
from the arity lists (git init --ref-format, git clone --template / -u and the rest of clone -h value options; the target
is misread). The hook is protection against an agent's accidental write, not against an adversary.
Card B14 rule 3, the main checkout (the directory whose git-dir is its git-common-dir; a linked worktree passes everything): the
tree is the last `-C` of the git command, else the `( cd D && ... )` subshell, else the input cwd; a named --work-tree/--git-dir
(also GIT_WORK_TREE=/GIT_DIR=, an earlier `export`) is judged in its place, both by git_target. A cd may fail, so the command
is judged in two shells (tracks): where every cd works, and where each cd to an absent directory fails, unless `&&` ties the
command to that cd. A tree not there yet is judged by its nearest existing directory, a path pattern (`cd ../m*`) as itself; a
tree in no repository passes. (a) on a
tree with any status path: stash (but list, show), reset --hard, checkout/restore of `.`, `:/`, a glob or a directory, clean
(but -n); (b) always: switch, checkout of a commit, checkout -b/-B/--detach/--orphan; (c) always: add -A/-u/of a broad path,
commit with no `--` path or `-- .`. A refusal prints the command, its letter and its door; `git status` failing refuses (a).
The rule covers only these subcommands: `reset HEAD~1`, `branch -f`, `update-ref` pass. Indirect forms (a script, an alias,
`sh -c`, `git checkout -`) pass: a named residual, as the Bash paths. Residuals of this rule that err green: a variable
the hook cannot read (`cd $R`, `git -C $R`), `reset --hard HEAD~1` on a clean main, a cd to an existing directory that is skipped or fails
(`false && cd P; git commit`, `rm -rf P/d; cd P/d; git commit`, a cd in a function body), a symlink made by the
same call, a wrapper head (`command cd M`, `time cd M`), a shell word before the command (`{ cd M; git commit; }`, `if cd M; then`, `{ git commit; }`,
`! git commit`, `if true; then git commit; fi`), a compound command before `&` (`cd P && { true; } & git commit`), a cd in
backticks, `pushd +N`, `popd +N`, a heredoc word with a backslash (`<<\\EOF`) or a `<<` in `$((1<<2))` or `((1<<2))`: what
follows is not read; an empty `<()`, which takes the next word for its target; from outside main, `cd M`, then two cds to absent
directories of which one works, then `cd -`; a `)` of a `case` pattern, which closes the subshell for the walker
(`(cd M; case a in a) git commit;; esac)`); checkout of a commit in a path pattern (`cd ../m* && git checkout side`). Residuals that err red:
from main, a `-C` to a variable the hook cannot read (`git -C $R commit`); scratch commands after a cd to a directory the call creates, joined by `;` or newlines (not `&&`); a repository created inside main by the same call; a literal absent directory with `*?[{` in its
name; a commit elsewhere after `cd M` and a `cd -` or popd back (the base does not follow them); from main, a cd to a variable
the hook cannot read (`cd $T && git commit`) or behind a shell word (`do cd P`).
Every command that holds a `#` is judged twice, by this rule and by the protected roots alike (readings): with comments
skipped and with their text read, and either one refuses. So `# don't` alone hides nothing after it; a command that both
readings get wrong (`# don't`, a new line, then `[[ a =~ (a| #b) ]]; git commit`) still passes.
So does a commit from main after a comment whose own cd both readings take for a command: a backtick in the comment after
an odd one (``echo '`' # `; cd P``), or `\\${` before it (`echo \\${ # ; cd P`).
The cost, red: a real comment after a cd from the main checkout (`cd <worktree> # note`, then the commit) is refused, as before
the card. So is a git command in main whose comment holds a broad path or a `;` and a commit (`git add a.py # not .`).
A protected root named only inside a comment (`rm x # <root>`) is refused, as before the card.
"""
import os
import posixpath
import re
import sys
from collections import namedtuple

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from hio import io as HIO  # noqa: E402
from budget import SHELLS  # noqa: E402  (the one copy, B17)

DOOR = ("a protected root is written by the person only; the list changes by a reviewed commit of "
        "the key protected_roots in forge/project/project.json")
MAIN_DOORS = {"a": "make a byte copy or commit first; or name your files: git restore -- <file>",
              "b": "the main checkout stays on main; work in your linked worktree: git worktree add <dir> -b w/<task>",
              "c": "name your files: git add <file>...; git commit -m <msg> -- <file>...; a merge or cherry-pick with its "
                   "conflicts resolved is concluded by git merge --continue or git cherry-pick --continue (git takes no path "
                   "list there)"}
STATUS_DOOR = "run git status; retry on a clean tree"
CD = ("cd", "set-location", "sl", "pushd")
SHELL_CD, BACK = CD + ("push-location", "chdir"), ("popd", "pop-location")  # the shell track only, never CD
CD_DOOR = "if an earlier cd fails, this command runs in the main checkout: join them by &&, or use git -C <dir>"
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


path_form = HIO.path_form  # F3 (bugs-1208b): the one copy lives in _io.py, budget.norm uses it too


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


def comment_end(cmd, i, have, ps, plain):
    """The index of the last character of the comment that starts at cmd[i] outside quotes, or None. `#` where a word would
    start runs to its line end (Bash, inside backticks: to the closing one): not inside a word (have), after an escaped
    character (`\\ #`), or inside `${...}` (`${x%% #*}`). PowerShell's `<#` runs to its `#>`. A doubt reads the text;
    plain (readings) reads it all."""
    if plain:
        return None
    if ps and cmd.startswith("<#", i):
        end = cmd.find("#>", i + 2)
        return len(cmd) - 1 if end < 0 else end + 1
    after_escaped = cmd[i - 1:i] not in ("", "\n") and escaped(cmd, i - 1, "`" if ps else "\\")  # a joined line is no word
    if cmd[i] != "#" or have or after_escaped or IN_BRACES.search(cmd, 0, i):
        return None
    ticked = not ps and cmd.count("`", 0, i) % 2
    end = re.compile("[\n`]" if ticked else "\n").search(cmd, i)
    return (end.start() if end else len(cmd)) - 1


def tokens(cmd, ps=False, plain=False):
    """Words ("w", text) and operators ("op", text): ; && || | & ( ) > >> >| >& < and a newline (as ;). Quotes are removed,
    a backslash outside them stays (Windows paths), a heredoc body and a comment are skipped, an fd prefix of a redirect is dropped. An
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
        elif (end := comment_end(cmd, i, have, ps, plain)) is not None:
            i = end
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


def readings(cmd):
    """The values of `plain` a guard judges cmd by: every command that holds a `#` is judged with comments skipped and with
    their text read, and either one refuses."""
    return (False, True) if "#" in cmd else (False,)


def events(cmd, ps=False, plain=False):
    """("(",), (")",) and ("seg", words, redirect targets, the operator that ended it) in command order. An operator right
    after a `)` ends no segment, so the `)` event carries it: (")", op)."""
    ev, words, reds, red = [], [], [], None

    def end(op=""):
        nonlocal words, reds
        if words or reds:
            ev.append(("seg", words, reds, op))
        elif ev and ev[-1] == (")",):
            ev[-1] = (")", op)
        words, reds = [], []

    for kind, t in tokens(cmd, ps, plain):
        if kind == "op" and t in (">", ">>", ">&"):
            red = t
        elif kind == "op" and t.startswith("<"):
            red = "<"
        elif kind == "op":
            end(t)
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


def long_opt(args, name):
    """The value of a long option given as `name=V` or `name V`, or None."""
    for i, a in enumerate(args):
        if a == name and i + 1 < len(args):
            return args[i + 1]
        if a.startswith(name + "="):
            return a.split("=", 1)[1]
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
    """The leading options of a git command: (tree after the -C chain, {--git-dir, --work-tree: raw value, "lead": every
    (name, value) of the chain, for unread_line}, index of the subcommand)."""
    tree, i = path_form(cwd) if cwd else cwd, 0
    raw = {"--git-dir": env.get("GIT_DIR"), "--work-tree": env.get("GIT_WORK_TREE"), "lead": []}
    while i < len(args) and args[i].startswith("-"):
        name, _, val = args[i].partition("=")
        if args[i] in ("-C", "-c", "--git-dir", "--work-tree") and i + 1 < len(args):
            name, val, i = args[i], args[i + 1], i + 1
        raw["lead"].append((name, val))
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


Target = namedtuple("Target", "tree gd wt i")  # the chain's tree, the named git dir and work tree (None: not named), sub index


def git_target(args, cwd, env=None):
    """The ONE target-tree resolver, in git's order (t-1984 N2, measured): the -C chain first, each -C against the tree the
    previous one gave; then --git-dir/--work-tree (= or space form; an option beats its GIT_DIR=/GIT_WORK_TREE= variable)
    resolve against the tree the chain gave. Case is kept (path_form): main_rule hands these paths to git (t-2134 F5)."""
    tree, raw, i = git_chain(args, cwd, env or {})
    gd, wt = [path_form(raw[k], tree) if usable(raw[k]) else None for k in ("--git-dir", "--work-tree")]
    return Target(tree, gd, wt, i)


def git_writes(args, cwd, env=None):
    """The trees a git command writes, or [] for a read command, from git_target. BOTH places git writes are judged: the work
    tree (else the chain's tree) and the git-dir (else the chain's tree, where git finds it; measured: `git -C A
    --work-tree=B commit` moves A's HEAD). Clone writes its destination and a given work tree; the paths of init <dir>,
    worktree add <path> and --separate-git-dir (clone, init) are judged too (t-1985 N8, N9)."""
    tree, gd, wt, i = git_target(args, cwd, env)
    gd, wt = gd and gd.lower(), wt and wt.lower()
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
IN_BRACES = re.compile(r"\$\{[^}\n'\"]*\Z")  # an open `${` before the point: a `#` there is an operator, no comment
ASSIGN = re.compile(r"[A-Za-z_]\w*=")  # a VAR= word: ONE pattern for parse's prefixes and walk's export (bugs-1208b N5)
USE = re.compile(r"(?<!\\)\$(?:([A-Za-z_]\w*)|\{([A-Za-z_]\w*)\})", re.A)  # `$NAME`, `${NAME}`; an escaped `$` is text
NAMED = re.compile(r"([A-Za-z_]\w*)(?:\+?=|\[|\Z)", re.A)  # a word that names NAME or may set it
GLUED = re.compile(r"-([A-Za-z]\w*)(?:\[|\Z)", re.A)  # one dash, letters, perhaps a name at the end: `-vS`, `-raS[0]`
UNFIT = re.compile(r"[$`\s*?\[]|\A~|\\\Z")  # a value the shell would still change: its name is unread


def read_word(word, names):
    return USE.sub(lambda m: names.get(m.group(1) or m.group(2), m.group(0)), word)


def read_words(words, names):
    """The words of a segment read. A leading NAME=value sees the ones before it (Bash: `A=1 B=$A cmd`), so a name an
    earlier one sets stays unread there; the command's own words see the names as they stood."""
    lead = next((i for i, w in enumerate(words) if not ASSIGN.match(w)), len(words))
    own, out = dict(names), []
    for w in words[:lead]:
        out.append(read_word(w, own))
        own.pop(w.partition("=")[0], None)
    return out + [read_word(w, names) for w in words[lead:]]


def names_it(word, name):
    """The word is the name, may set it, or is an option with the name glued to it (`printf -vS`)."""
    m, g = NAMED.match(word), GLUED.match(word)
    return bool(m and m.group(1) == name or g and g.group(1) != name and g.group(1).endswith(name))


def learn(names, words, op, piped):
    """The names after a segment of raw words ended by op (the module's Variables). Only a segment of nothing but
    NAME=value, or `export`, sets; every other mention forgets, so no list of commands is needed. piped or `&`: another
    shell ran it; a last word `NAME=` before `(` is an array."""
    export = words[:1] == ["export"]
    args = words[1:] if export else words
    here = not (piped or op == "&" or op == "(" and words[-1:] and words[-1].endswith("="))
    sets = [w for w in args if ASSIGN.match(w)] if here and (export or all(map(ASSIGN.match, args))) else []
    new = dict(names)
    for k in [k for k in new if any(names_it(w, k) for w in args if w not in sets)]:
        del new[k]
    for w in sets:
        k, _, v = w.partition("=")
        v = read_word(v, names if export else new)
        if UNFIT.search(v):
            new.pop(k, None)
        else:
            new[k] = v
    return new


def parse(words, cwd, ps, env=None):
    """A segment's words -> Cmd, or None when only VAR= assignments are left. env: what an earlier `export` of the line set
    (bugs-1208b N2); the segment's VAR= prefixes override it. A wrapper head (`env`, `timeout`...) is not read: only the plain form is judged.
    Residual: `set -a`, `declare -x`, PowerShell `$env:X=`."""
    env = dict(env or {})
    while words and ASSIGN.match(words[0]):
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


Shell = namedtuple("Shell", "at old stack")  # where a shell stands, where `cd -` goes, pushd's directories
# ok: the shell when every cd works; fail: when each cd to an absent directory fails; held: `&&` ties what follows to such a
# cd, so fail runs nothing; start: the Track at the head of the `&&`/`||` list; op: the operator just before
Track = namedtuple("Track", "ok fail held start op")


def cd_to(s, c):
    """The directory a cd names from s, or None (none named, a variable the hook cannot read, `~`)."""
    a = positional(c.args)
    return path_form(a[-1], s.at) if a and usable(a[-1]) and c.args[-1] != "-" else None


def pop(s, c, real):
    """popd, Pop-Location and Bash's bare pushd (which swaps the two top entries). `popd -n` drops the entry and stays."""
    if not s.stack:
        return s
    kept = s.stack[:-1] + ((s.at,) if c.head.startswith("push") else ())
    if "-n" in c.args or real and not os.path.isdir(s.stack[-1]):
        return s._replace(stack=kept)
    return Shell(s.stack[-1], s.at, kept)


def move(s, c, real):
    """Shell s after the cd, pushd or popd c; real: one to an absent directory fails."""
    push = c.head.startswith("push")
    if c.head in BACK or push and not c.args and not c.ps:
        return pop(s, c, real)
    pushed = s.stack + (s.at,) if push else s.stack
    if c.args[-1:] == ["-"]:
        return Shell(s.old, s.at, pushed)
    if push and not c.args:  # PowerShell: Push-Location alone remembers
        return s._replace(stack=pushed)
    to = cd_to(s, c)
    if "-n" in c.args:  # `pushd -n D` stacks D and stays
        return s._replace(stack=s.stack + (to,)) if push and to else s
    if to is None or real and not os.path.isdir(to):
        return s
    return Shell(to, s.at, pushed)


def join(t, op):
    """Track t past operator op: `&` ran the whole list in another shell; `&&` and `|` keep the hold, any other ends it."""
    if op in ("", "(", ")"):  # the command goes on
        return t
    t = t.start if op == "&" else t
    t = t._replace(held=t.held and op in ("&&", "|"), op=op)
    return t if op in ("&&", "||", "|") else t._replace(start=t)


def step(t, c, op):
    """The track after command c, ended by operator op."""
    if c and c.head in SHELL_CD + BACK and "|" not in (op, t.op):  # a pipe moves no shell
        to = cd_to(t.fail, c) if c.head in SHELL_CD else None
        held = t.held or to is not None and not os.path.isdir(to) and op == "&&" and t.op != "||"
        t = t._replace(ok=move(t.ok, c, False), fail=t.fail if t.held else move(t.fail, c, True), held=held)
    return join(t, op)


def walk(cmd, cwd, ps, plain=False):
    """Every segment in command order as (parsed Cmd or None, redirect targets, base dir); tracks() without the shell track."""
    return (x[:2] + x[3:] for x in tracks(cmd, cwd, ps, plain))


def tracks(cmd, cwd, ps, plain=False):
    """Every segment in command order as (parsed Cmd or None, redirect targets, shell track, base dir), words and targets
    with the command's own variables read (Bash; the module's Variables); `cd` moves the base, a parenthesis scopes both. The ONE walker of targets() and the main-checkout rule. An `export VAR=V`
    holds for the later segments of the line, scoped by a parenthesis as cwd is (bugs-1208b N2: `export GIT_DIR=X; git ...`
    named a repository unseen)."""
    stack, env, names, here = [], {}, {}, Shell(cwd, cwd, ())
    sh = join(Track(here, here, False, None, ""), ";")
    for ev in events(cmd, ps, plain):
        if ev[0] == "(":
            stack.append((cwd, env, names, sh))
            sh = join(sh._replace(fail=sh.ok if sh.held else sh.fail), ";")  # a held subshell runs only where ok stands
        elif ev[0] == ")":
            cwd, env, names, sh = stack.pop() if stack else (cwd, env, names, sh)
            sh = join(sh, ev[1] if len(ev) > 1 else "")
        else:
            c = parse(read_words(ev[1], names), cwd, ps, env)
            yield c, [read_word(w, names) for w in ev[2]], sh, cwd
            if not ps:
                names = learn(names, ev[1], ev[3], "|" in (ev[3], sh.op))
            sh = step(sh, c, ev[3])
            if c and c.head in CD:
                cwd = new_cwd(c)
            if c and c.head == "export":
                env = dict(env, **dict(a.split("=", 1) for a in c.args if ASSIGN.match(a)))


def targets(cmd, cwd, ps):
    """Every normalised write target of a shell command."""
    out = []
    for c, reds, base in (x for plain in readings(cmd) for x in walk(cmd, cwd, ps, plain)):
        out += [norm(r, base) for r in reds if usable(r)]
        if c and c.head not in CD:
            out += judge_cmd(c)
    return out


def usable(p):
    """A variable the hook cannot read, or `~`, is not resolved: errs green (named residual)."""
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
    """Return (normalised roots, why, note): why is the fault of the key protected_roots or of the whole data file, note the
    one line for faults of other keys. An empty list is no fault: the project protects nothing."""
    try:
        values, faults, note = HIO.project_keys(root, ("protected_roots",))
    except Exception as exc:  # project.py itself fails: said, and codex_hook.py goes on to the budget
        return [], "forge/tools/project.py: %r" % exc, ""
    if faults:
        return [], faults["protected_roots"], ""
    return [norm(r) for r in values["protected_roots"]], None, note


def broad(p, tree):
    """A pathspec that is more than named files: `.`, `:/`, a glob or an existing directory."""
    return bool(p) and (p in (".", ":/") or any(g in p for g in "*?[") or os.path.isdir(os.path.join(tree, p)) or os.path.isdir(
        path_form(p, tree)))  # `..` out of a tree the call has yet to create


def commit_word(tree, word):
    """True when git resolves the word as a commit (checkout then moves the branch)."""
    import secret_scan as ss  # late: its git() is the one git runner of the hooks, and most calls need none
    try:
        ss.git(existing_dir(tree), "rev-parse", "--verify", "--quiet", word + "^{commit}")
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
    paths = [p for p in rest[rest.index("--") + 1:] if p] if "--" in rest else []  # `-- $E`, E empty: no list
    return "c" if not paths or any(broad(p, tree) for p in paths) else None


def clean_letter(rest, tree):
    """(a) for clean but a dry run."""
    return None if any(a == "--dry-run" or re.fullmatch(r"-[A-Za-z]*n[A-Za-z]*", a) for a in rest) else "a"


# git subcommand -> (rest, tree) -> the letter of rule 3 it falls under (a: only on a dirty tree), or None
LETTERS = {"switch": lambda rest, tree: "b", "checkout": checkout_letter, "restore": restore_letter, "add": add_letter,
           "commit": commit_letter, "clean": clean_letter, "reset": lambda rest, tree: "a" if "--hard" in rest else None,
           "stash": lambda rest, tree: None if rest[:1] in (["list"], ["show"]) else "a"}


def existing_dir(tree):
    """tree when it is a directory, else its nearest existing ancestor, as a real path (the call may create tree: L-642XKW)."""
    while not os.path.isdir(tree) and os.path.dirname(tree) != tree:
        tree = os.path.dirname(tree)
    return os.path.realpath(tree)


def other_repository(tree, main):
    """True when tree's toplevel is a repository other than the main checkout (L-78: a clone under the session scratchpad
    passed the old `git-dir == common-dir` test and met the rule meant for the main checkout). Any doubt (no main, toplevel
    unknown) is False: the rule keeps judging."""
    import secret_scan as ss
    try:
        top = ss.toplevel(tree)
    except ss.Cannot:
        return False
    same = lambda p: os.path.normcase(os.path.realpath(p))  # noqa: E731
    return bool(main) and same(top) != same(main)


def main_refusal(sub, rest, tree, root=None):
    """B14 rule 3: (letter, door, git's error or "") when the main-checkout rule refuses `git <sub> <rest>` in tree, else None.
    With the main checkout known, the repository is that of existing_dir(tree), and a directory in no repository is not it;
    any other git failure there, or an unknown main, is judged as the main checkout, naming the error. Residuals that err
    green: a variable the hook cannot read (`cd $R`, `git -C $R`), `reset --hard HEAD~1` on a clean main (letter (a) reads dirt only), a cd to an
    existing directory that is skipped or fails, a symlink made by the same call, a wrapper head or shell word, and the rest the
    module docstring names. Residuals that err red: from main, scratch
    commands joined by `;` or newlines; a repository created inside main by the same call; the rest as the module docstring."""
    letter = LETTERS.get(sub, lambda *_: None)(rest, tree)
    if not letter:
        return None
    known = HIO.main_checkout(root)[0] if root else None
    pattern = not os.path.isdir(tree) and any(g in tree for g in "*?[{")  # `cd m*`: the shell knows where, the hook does not
    at = existing_dir(tree) if known and not pattern else tree
    main, why = HIO.is_main_checkout(at)
    if not main or known and (HIO.tool_module("journal").NO_REPO in why or other_repository(at, known)):
        return None
    if letter == "a":
        import secret_scan as ss
        try:
            if not HIO.dirty_paths(ss.git, at):
                return None
        except ss.Cannot as exc:
            return letter, STATUS_DOOR, str(exc)
    return letter, MAIN_DOORS[letter], why


def changed_line(tree, top=12):
    """L-625EVD: what `git status --short` lists in the judged tree, so the caller names its files without one more call; names,
    never a command (a command built here has to know the cd, the options and the index state: t-10919EVD F2-F6). "" when
    nothing is listed or on any error: the refusal stands without it."""
    args = ["--no-optional-locks", "-c", "core.quotepath=off", "-c", "color.status=false", "status", "--short", "--no-branch", "-uall"]
    try:  # no optional locks: a status killed at 5 s would leave .git/index.lock (t-10922EVD F1)
        out = HIO.tool_module("journal").git_text(tree, args, 5)[0]
    except Exception:  # a hint never opens the guard
        return ""
    rows = (out or "").splitlines()
    more = " | and %d more" % (len(rows) - top) if len(rows) > top else ""
    return "changed in %s (git status --short), not only yours: %s%s" % (tree, " | ".join(rows[:top]), more) if rows else ""


def refusal_at(c, place, root):
    """(letter, door, error, existing directory) for the first tree of git command c, run in place, that main_refusal refuses."""
    t = git_target(c.args, place, c.env)
    if t.i >= len(c.args) or c.args[t.i] not in LETTERS:  # N6: no letter, no journal call
        return None
    for tree in judged_trees(t):
        r = main_refusal(c.args[t.i], c.args[t.i + 1:], tree, root)
        if r:
            return r + (existing_dir(tree),)
    return None


def main_rule(payload, root=None):
    """B14 rule 3 (root: the hook's checkout; a tree in another repository is not its main checkout, L-78): (command, letter, door, error, tree) of the first git command of a shell call that it refuses, else None. Each is judged at walk's
    base, in the shell where every cd works and, unless held, where the absent ones fail: a failed cd never opens main."""
    ti, cwd = payload.get("tool_input"), payload.get("cwd")
    cmd = ti.get("command") if isinstance(ti, dict) else None
    if payload.get("tool_name") not in SHELLS or not isinstance(cmd, str):
        return None
    cwd, ps = cwd if isinstance(cwd, str) else "", payload["tool_name"] == "PowerShell"
    for c, _, shell, base in (x for plain in readings(cmd) for x in tracks(cmd, cwd, ps, plain)):
        if not c or c.head != "git":
            continue
        base = base or os.getcwd()
        works = (base, shell.ok.at or os.getcwd())
        for place in dict.fromkeys(works + (() if shell.held else (shell.fail.at or os.getcwd(),))):
            r = refusal_at(c, place, root)
            if r:
                door = CD_DOOR if place not in works and not os.path.isdir(base) else r[1]  # only the track refuses: say why
                return ("git " + " ".join(c.args), r[0], door) + r[2:]
    return None


def judged_trees(t):
    """The checkouts whose state a git command changes, from git_target, the places git_writes judges (bugs-1208b R1, N1: a
    named main checkout was judged by the cwd clone or worktree): the work tree (else the chain's tree) and the checkout of
    the git dir (else the chain's tree). A git dir `<X>/.git` is X's checkout (measured: git answers no toplevel inside a git
    dir); any other (bare, worktrees/<w>, separate) is judged as itself: is_main_checkout reads it, the rest errs to refusing
    (AR-27). A work tree in no repository (journal's NO_REPO), apart from the git dir, is judged by the git dir alone (bugs-1208b
    N3: `--work-tree=<plain dir> add -A` from a worktree writes that dir and the worktree's index, never main)."""
    gd = posixpath.dirname(t.gd) if t.gd and posixpath.basename(t.gd).lower() == ".git" else t.gd
    work, gd = t.wt or t.tree, gd or t.tree
    if work != gd and HIO.tool_module("journal").NO_REPO in HIO.is_main_checkout(work)[1]:  # an unknown keeps both (AR-27)
        return [gd]
    return list(dict.fromkeys([work, gd]))


PANE_DOOR = "the owner presses the control in the pane, or tells the Lead, who writes it with her W-id"


def pane_road(payload):
    """B11: True when a shell command of the payload runs worklist.py owner-set --by pane (its literal words)."""
    ti = payload.get("tool_input")
    cmd = ti.get("command") if isinstance(ti, dict) else None
    if payload.get("tool_name") not in SHELLS or not isinstance(cmd, str):
        return False
    ps = payload["tool_name"] == "PowerShell"
    for ev in (x for plain in readings(cmd) for x in events(cmd, ps, plain)):
        c = None if ev[0] in "()" else parse(ev[1], "", ps)
        a = c.args if c else []
        by = [x for i, x in enumerate(a) if x == "--by=pane" or (a[i - 1:i] == ["--by"] and x == "pane")]
        if c and "owner-set" in a and by and any(posixpath.basename(x.replace("\\", "/")).lower() == "worklist.py" for x in a):
            return True
    return False


def unread_value(v, ps):
    """A value the shell fills in and the hook does not: a variable, a leading ~ or (Bash only) a backtick."""
    return "$" in v or v.startswith("~") or not ps and "`" in v


def unread(payload, refused):
    """(option, value) the hook did not read for the refused command `git ...`: its first such leading -C, else --git-dir or
    --work-tree, else the last cd with a path before it, when that path is unread and no absolute -C follows; else None."""
    cmd, ps = payload["tool_input"]["command"], payload["tool_name"] == "PowerShell"
    for plain in readings(cmd):
        cd = None
        for c, *_ in tracks(cmd, "", ps, plain):
            a = positional(c.args) if c and c.head in SHELL_CD else []
            if a:  # a later literal cd names the place: silence, not a wrong cause
                cd = ("cd", a[-1]) if unread_value(a[-1], ps) else None
            if c and c.head == "git" and "git " + " ".join(c.args) == refused:
                tree, raw, _ = git_chain(c.args, "", c.env)
                if re.match(r"[A-Za-z]:(/|$)|/", tree):  # an absolute -C names the place: the cd did not matter
                    cd = None
                named = [x for x in raw["lead"] if x[0] == "-C"] + [("--git-dir (GIT_DIR)", raw["--git-dir"]),
                                                                    ("--work-tree (GIT_WORK_TREE)", raw["--work-tree"])]
                return next((x for x in named if x[1] and unread_value(x[1], ps)), cd)
    return None


def unread_line(payload, refused, tree):
    """342d3ce6: `git -C "$WT" commit` met the general door, and the caller concluded the hook had read its cwd. "" when
    every value was read, and on any error: it is built after the verdict and never opens the guard."""
    try:
        got = unread(payload, refused)
        if not got:
            return ""
        name, word = got[0], " ".join(got[1].split())[:120]
        what = "the -C value %s (a variable, a backtick or ~)" % word if name == "-C" else "the value %s of %s" % (word, name)
        return "the hook does not read %s; the command was judged in %s: write the path itself" % (what, tree)
    except Exception:  # a hint never opens the guard
        return ""


def caller(payload):
    """The tail that names who was refused (fc15f60e: three refusals could not be told apart). agent_id is outside input:
    one line, short enough for the note, and a value that is no string is unknown, never `main`."""
    a = payload.get("agent_id")
    if a is None or a == "":
        return "; caller: main"
    return "; caller: " + (re.sub(r"[^A-Za-z0-9_-]", "?", a)[:36] if isinstance(a, str) else "?")


def refuse(payload, root, what, door, *more):
    """One refusal: the stderr line, the lines of `more` that are not empty (stderr only), the journal note. Exit 2."""
    who = caller(payload)
    for line in ("foreign_write: refused %s%s" % (what, who),) + more:
        if line:
            print(line, file=sys.stderr)
    HIO.journal(root, "refuse", "foreign_write", payload.get("session_id"), "foreign_write: " + door + who)
    return 2


def body(payload, note, root):
    if isinstance(payload, dict) and pane_road(payload):
        return refuse(payload, root, "worklist.py owner-set --by pane: %s" % PANE_DOOR, PANE_DOOR)
    r = main_rule(payload, root) if isinstance(payload, dict) else None
    if r:
        what = "`%s` in the main checkout, rule (%s): %s%s" % (r[0], r[1], r[2], "; git: " + r[3] if r[3] else "")
        # the changed names are not journaled: the note names the door alone
        return refuse(payload, root, what, "main checkout (%s): %s" % r[1:3], unread_line(payload, r[0], r[4]),
                      changed_line(r[4]) if r[1] == "c" else "")
    roots, why, data_note = load_roots(root)
    if payload is None or why:
        print("foreign_write not checked: %s" % (why or note), file=sys.stderr)
        return 0
    if data_note:
        print("foreign_write: " + data_note, file=sys.stderr)
    v = judge(payload, roots)
    if v[0] == "skip":
        print("foreign_write not checked: %s" % v[1], file=sys.stderr)
    if v[0] != "refuse":
        return 0
    return refuse(payload, root, "%s under protected root %s: %s" % (v[1], v[2], DOOR), DOOR)


def run(v, n, argv):
    return HIO.run_root("foreign_write", __doc__, os.path.dirname(os.path.dirname(HERE)), argv, lambda root: body(v, n, root))


if __name__ == "__main__":
    sys.exit(HIO.guard(lambda v, n: run(v, n, sys.argv[1:]), "warn", "json", HIO.arg_root(os.path.dirname(os.path.dirname(HERE)), sys.argv[1:])))
