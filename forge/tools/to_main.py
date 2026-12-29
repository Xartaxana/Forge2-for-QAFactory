# card: L-709CWD
"""Lands an accepted branch: push, pull request, the checks of that very commit, merge, tidying. The coordinator runs it
from the main checkout, in the background: to_main.py w/<task> [--title T] [--wait SECONDS, 1..3600, 1800 by default].

Green: every check main asks for (where that is not read, `all-green`) has a run, every listed run is completed, a run of a
required name ended success, every other one success, neutral or skipped. No flag passes a check, a hook, an accept or a
conflict; this tool writes no accept and merges nothing by a judgment of its own.

Exit: 0 landed. 1 red, nothing merged. 2 refused, this call sent nothing out. 3 not merged, or not known whether it merged;
what was sent stands and the same call goes on from there (a crash is 3 too: Python's own 1 would read as red).
4 landed, something left (a `left:` line each).

Not judged, the named residuals: hand-made content inside a merge commit is under no accept (the CI row `landing` judges
kept sides); main can move between the last look and the host's merge, and an administrator's merge is then perhaps let
through one commit behind (the run on main is the net); a returned task whose branch has moved on or is deleted is not seen
under another task's accepted head."""
import argparse
import json
import os
import re
import subprocess
import sys
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import cardfacts
import child
import journal

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
POLL_S, LOOK_S, LOOKS = 30, 5, 5  # between two looks of the wait; between and how many looks after the merge call
GH_CAP, PUSH_CAP, NET_S, REMOVE_S = 60, 1800, 60, 600
LIMIT = 1000  # pull requests a list call may give; a full list is a cut one
QUIET = {"GH_PROMPT_DISABLED": "1", "GH_NO_UPDATE_NOTIFIER": "1", "GIT_TERMINAL_PROMPT": "0"}  # a prompt would hang to the cap
ADDRESS = re.compile(r"^(?:[a-z+]+://)?(?:[^/@]*@)?github\.com[:/]([\w.-]+)/([\w.-]+?)(?:\.git)?/?$", re.IGNORECASE)
MARK = "landed-by: forge/tools/to_main.py"
VIEW = "state,isDraft,headRefOid,baseRefName,mergeable,title"
RUN_JQ = ".check_runs[] | {name, status, conclusion, html_url} | tojson"
AGAIN = "fix what the words name, then call again"
LATER = "call later; no run at all: see the pull request's page"


class Stop(Exception):
    """Nothing more is done. code None: 2 while this call has sent nothing out, else 3; line replaces the first line."""

    def __init__(self, why, door=AGAIN, code=None, line=None):
        super().__init__(why)
        self.why, self.door, self.code, self.line = why, door, code, line


def say(text):
    for line in str(text).splitlines() or [""]:
        print("to_main: " + line, flush=True)


def call(argv, cap, text=""):
    """(exit code, output with stderr); None when the program cannot start; a cut at the cap is never exit 0."""
    code, out, capped = child.run_child(argv, dict(os.environ, **QUIET), text, cap, err=subprocess.STDOUT)
    words = out.decode("utf-8", "replace").strip()
    if code is None:
        return None, "%s cannot be started" % argv[0]
    return (-1, "%s\ncut at its cap of %d s" % (words, cap)) if capped else (code, words)


def data(args, fields, kind=dict):
    """(answer, "") of a gh data call, or (None, its words): never an empty answer for one that was not read. kind dict: one
    object; list: one array of objects; None: an object a line, none at all is an answer."""
    code, words = call(["gh"] + args, GH_CAP)
    if code != 0:
        return None, words or "gh exit %s" % code
    try:
        got = [json.loads(x) for x in words.splitlines() if "{" in x or x.startswith("[")]  # a run glued to a warning: not read
    except ValueError:
        return None, words
    answer = got if kind is None else got[0] if len(got) == 1 and isinstance(got[0], kind) else None
    rows = [answer] if isinstance(answer, dict) else answer
    if rows is None or not all(isinstance(r, dict) and set(fields) <= set(r) for r in rows):
        return None, words or "no answer"
    return answer, ""


def git(args, timeout=30, ok=(0,), door=AGAIN):
    """(exit code, output) of git in ROOT; Stop when git does not say."""
    rc, out, why = journal.git_rc(ROOT, args, timeout, ok, env=QUIET)
    if rc is None:
        raise Stop("git %s: %s" % (args[0], why), door)
    return rc, out


def ancestor(commit, of):
    """False too when git cannot say (a commit unknown here): every caller stops on False."""
    return journal.branch_in_main(ROOT, commit, main=of)[0] is True


def linked_tree(branch):
    """(the porcelain block of the linked worktree that holds the branch, or None; "") or (None, why)."""
    blocks, why = journal.worktree_blocks(ROOT)
    if blocks is None:
        return None, why
    return next((b for b in blocks[1:] if b.get("branch") == "refs/heads/" + branch), None), ""


class Land:
    def __init__(self, branch, title, wait):
        self.b, self.title, self.wait = branch, title, wait
        self.h = self.repo = ""
        self.number, self.sent, self.tasks, self.required, self.strict = None, False, [], [], None
        self.known = set()  # the journal lines of this checkout, which accepts() has judged

    def place(self):
        """Step 1, before any outward act: who calls, what lands, where to."""
        if journal.linked_worktree(ROOT)[0] != "main":
            raise Stop("%s is not the main checkout" % ROOT, journal.door(ROOT, "to_main"))
        name = "name a local branch `w/<task>`"
        if not self.b.startswith("w/"):
            raise Stop("%s is no w/ branch" % self.b, name)
        self.h = git(["show-ref", "--verify", "--hash", "refs/heads/" + self.b], door=name)[1].strip()
        url = git(["config", "--get", "remote.origin.url"], ok=(0, 1))[1].strip()
        found = ADDRESS.match(url)
        if not found:  # the address is never printed: it may hold a token
            raise Stop("origin is not on github.com", "land it by hand; this tool knows one host")
        self.repo = "%s/%s" % found.groups()
        git(["fetch", "origin", "main"], NET_S)

    def listed(self, args, fields):
        rows, words = data(["pr", "list", "--repo", self.repo, "--limit", str(LIMIT)] + args + ["--json", fields],
                           fields.split(","), list)
        if rows is None:
            absent = words == "gh cannot be started"
            raise Stop(words, "install GitHub's `gh`" if absent else "`gh auth login`, then call again")
        if len(rows) >= LIMIT:
            raise Stop("more than %d pull requests: a held one may be unseen" % (LIMIT - 1), "land it by hand")
        return rows

    def held(self, number, title):
        return Stop("pull request %s is a draft (%s): held" % (number, title),
                    "opened for its checks -> `gh pr ready %s`; kept back by the owner's word -> it stays" % number)

    def closed(self, number):
        return Stop("pull request %s is closed" % number, "when not closed on purpose: `gh pr reopen %s`" % number)

    def found(self):
        """True when this commit is merged already; else self.number is the open pull request, if there is one."""
        rows = self.listed(["--head", self.b, "--base", "main", "--state", "all"],
                           "number,state,isDraft,headRefOid,isCrossRepository,title")
        rows = sorted((r for r in rows if not r["isCrossRepository"]), key=lambda r: r["number"], reverse=True)
        odd = [r["state"] for r in rows if r["state"] not in ("OPEN", "MERGED", "CLOSED")]
        if odd:
            raise Stop("a pull request in state %s" % odd[0], "see the pull request's page")
        opened = [r for r in rows if r["state"] == "OPEN"]
        drafts = [r for r in opened if r["isDraft"]]
        if drafts:
            raise self.held(drafts[0]["number"], drafts[0]["title"])
        if opened:
            self.number = opened[0]["number"]
            return False
        merged = [r for r in rows if r["state"] == "MERGED" and r["headRefOid"] == self.h]
        if merged:
            self.number = merged[0]["number"]
            return True
        if rows and rows[0]["state"] == "CLOSED":
            raise self.closed(rows[0]["number"])
        return False

    def span(self):
        return set(git(["rev-list", self.h, "^refs/remotes/origin/main"])[1].split())

    def other_drafts(self):
        """A draft whose head comes with this branch would be merged along. Asked again right before the merge, as accepts."""
        span = self.span()
        for r in self.listed(["--state", "open"], "number,isDraft,headRefOid,title"):
            if r["isDraft"] and r["number"] != self.number and r["headRefOid"] in span:
                raise self.held(r["number"], r["title"])

    def accepts(self):
        """Every commit of the branch that is no record is under a sound accept. Asked again right before the merge: a
        defect_found may be written during the wait."""
        entries, bad, _ = journal.load(ROOT)
        if bad:
            raise Stop("; ".join(bad), "mend the named file")
        self.known = {e[3].strip() for e in entries}
        of = {}
        for e in entries:
            if (e[4] or {}).get("task"):
                of.setdefault(e[4]["task"], []).append(e)
        span = self.span()
        if not span:
            raise Stop("%s is in main already" % self.b, "nothing to land; the branch and its worktree are removed by hand")
        tasks = [cardfacts.task_of(t, lines) for t, lines in of.items()]
        carried = [t for t in tasks if t["head"] in span]
        for t in carried:
            late = [e for e in of[t["id"]] if e[4].get("event") == "defect_found" and e[0] >= t["accepts"][-1]["at"]]
            if late or not t["accepted"]:
                raise Stop("a later %s of %s" % ("defect_found" if late else "reject", t["id"]),
                           "have the fix accepted, then write a new accept of %s" % t["id"])
        self.unaccepted(journal.states(entries), span)
        if not carried:
            raise Stop("no accept of a task covers %s" % self.b,
                       "a task's work: have it accepted. The coordinator's own edits or records under no task: this tool has "
                       "no road for them, land them by hand; K27 asks the reason")
        self.bare(carried)
        self.tasks = carried

    def news(self):
        """A defect_found or a reject that another session's journal has brought to origin/main and this checkout not yet."""
        out = git(["grep", "-ahE", "--no-line-number", "--no-column", "--no-color", '"event": ?"(defect_found|reject)"',
                   "refs/remotes/origin/main", "--", ":(glob)logs/journal/*.jsonl"], ok=(0, 1))[1]
        try:
            lines = [json.loads(x) for x in out.split("\n") if x.strip() and x.strip() not in self.known]
        except ValueError as exc:
            raise Stop("a journal line of origin/main was not read: %s" % exc, "mend it in main")
        for t in self.tasks:
            late = [x for x in lines if x.get("task") == t["id"] and str(x.get("ts")) >= t["accepts"][-1]["at"]]
            if late:
                raise Stop("a later %s of %s in origin/main" % (late[-1]["event"], t["id"]),
                           "merge origin/main here, have the fix accepted, then write a new accept of %s" % t["id"])

    def unaccepted(self, states, span):
        """A task still running whose work comes along, under an accepted head too. Not journal.own_tip: it answers "" also
        when git cannot say and for a tip the local main holds, and both must stop here."""
        tips = git(["for-each-ref", "--format=%(objectname) %(refname:lstrip=3)", "refs/heads/w/"])[1]
        for tip, task in (x.split(" ", 1) for x in tips.splitlines()):
            if states.get(task) in ("open", "pending") and tip in span and tip != journal.cut_point(ROOT, task)[0]:
                raise Stop("%s is not accepted" % task, "accept or reject it")

    def bare(self, carried):
        """Stop on commits under no accept that touch more than records."""
        args = ["rev-list", "--no-merges", self.h, "^refs/remotes/origin/main"] + ["^" + t["head"] for t in carried]
        commits = [cardfacts.commit(sha, "", False, "") for sha in git(args)[1].split()]
        why = cardfacts.add_paths(ROOT, commits)
        if why:
            raise Stop("the paths of the commits were not read: %s" % why)
        loose = [c["sha"] for c in commits if not all(cardfacts.record_path(p) for p in c["paths"])]
        if not loose:
            return
        named = git(["log", "--no-walk=unsorted", "--format=%h %s"] + loose[:10])[1].strip()
        first = min(carried, key=lambda c: "w/" + c["id"] != self.b)  # the branch's own task before a joined one
        t, tree = first["id"], linked_tree("w/" + first["id"])[0]
        move = "`git -C %s merge --ff-only %s`" % (tree["worktree"], self.h) if tree else (
            "`git branch -f w/%s %s` (deleted: first `git branch w/%s %s`)" % (t, self.h, t, first["head"]))
        bring = "" if self.b == "w/" + t else "bring w/%s to the commit: %s; " % (t, move)
        raise Stop("%d commit(s) with no accept, beside %s:\n%s" % (len(loose), t, named),
                   bring + "then a new accept of %s on its check, with a critic's word where one is owed" % t)

    def checks(self):
        path = "repos/%s/branches/main/protection/required_status_checks" % self.repo
        got, words = data(["api", path], ("contexts", "strict"))
        if got and isinstance(got["contexts"], list) and got["contexts"]:
            self.required, self.strict = got["contexts"], got["strict"]
        else:
            self.required = ["all-green"]
            say("note: the checks main asks for were not read (%s): all-green is waited for" % (words or "none listed"))
        if self.strict is True and not ancestor("refs/remotes/origin/main", self.h):
            raise self.behind("main moved ahead of %s" % self.h[:9])

    def behind(self, why):
        return Stop(why, "merge origin/main into `%s` in its worktree, resolve, commit, call again" % self.b)

    def remote(self):
        """({ref: sha} of main and the branch on origin, "") or (None, why)."""
        rc, out, why = journal.git_rc(ROOT, ["ls-remote", "origin", "refs/heads/main", "refs/heads/" + self.b], NET_S, env=QUIET)
        if rc is None:
            return None, why
        return {ref: sha for sha, _, ref in (x.partition("\t") for x in out.splitlines())}, ""

    def push(self):
        ref = "refs/heads/" + self.b
        refs, why = self.remote()
        if refs is None:
            raise Stop("origin was not read: %s" % why)
        if refs.get(ref) == self.h:
            return
        tree, why = linked_tree(self.b)
        if why:
            raise Stop("the worktrees were not read: %s" % why)
        place = tree["worktree"] if tree and os.path.isdir(tree["worktree"]) else ROOT
        words = call(["git", "-C", place, "push", "origin", "%s:%s" % (self.h, ref)], PUSH_CAP)[1]
        refs, why = self.remote()
        if refs is None:
            raise Stop("not known whether the push arrived: %s" % why, code=3)
        if refs.get(ref) != self.h:
            raise Stop("the push did not arrive:\n" + "\n".join(words.splitlines()[-20:]), "fix what the lines above name")

    def open(self):
        self.sent = True
        if self.number:
            return
        subject = git(["log", "-1", "--no-merges", "--format=%s", self.h, "^refs/remotes/origin/main"])[1].strip()
        body = "Accepted: %s.\n" % ", ".join(t["id"] for t in self.tasks)
        code, words = call(["gh", "pr", "create", "--repo", self.repo, "--base", "main", "--head", self.b,
                            "--title", self.title or subject, "--body-file", "-"], GH_CAP, body)
        made = re.findall(r"^https://\S+/pull/(\d+)\s*$", words, re.MULTILINE)
        if code != 0 or not made:
            raise Stop("the pull request was not opened: %s" % words, "those words")
        self.number = int(made[-1])

    def view(self):
        args = ["pr", "view", str(self.number), "--repo", self.repo, "--json", VIEW]
        return data(args, VIEW.split(","))

    def landed(self, pr):
        """Whether a pull request, None when not read, is merged into main at this commit."""
        return bool(pr) and (pr["state"], pr["headRefOid"], pr["baseRefName"]) == ("MERGED", self.h, "main")

    def judged(self, pr):
        """"merged" or "open" of a pull request that was read; Stop on every state that ends the wait."""
        if self.landed(pr):
            return "merged"
        if pr["state"] == "CLOSED":
            raise self.closed(self.number)
        if pr["state"] != "OPEN":
            why = "pull request %s is %s into %s at %s" % (self.number, pr["state"], pr["baseRefName"], pr["headRefOid"])
            raise Stop(why, "see the pull request's page", line="pending: " + why)
        if pr["baseRefName"] != "main":
            raise Stop("pull request %s goes into %s, not into main" % (self.number, pr["baseRefName"]),
                       "changed by mistake: `gh pr edit %s --base main`" % self.number)
        if pr["isDraft"]:
            raise self.held(self.number, pr["title"])
        if pr["mergeable"] == "CONFLICTING":
            raise self.behind("pull request %s conflicts with main" % self.number)
        return "open"

    def moved(self, refs):
        """The Stop for a branch or a main that is no longer where this landing needs it, else None."""
        if refs.get("refs/heads/" + self.b) != self.h:
            return Stop("the branch %s moved on origin" % self.b, "`git fetch origin %s`: see whose commits those are" % self.b)
        if self.strict is True and not ancestor(refs.get("refs/heads/main", ""), self.h):
            return self.behind("main moved ahead of %s" % self.h[:9])
        return None

    def look(self):
        """One look: ("merged" | "green" | "wait", the title or the words, the runs that ended badly)."""
        pr, why = self.view()
        if pr is None:
            return "wait", "wait: " + why, []
        if self.judged(pr) == "merged":
            return "merged", "", []
        refs, why = self.remote()
        if refs is None:
            return "wait", "wait: " + why, []
        stop = self.moved(refs)
        if stop:
            if self.landed(self.view()[0]):
                return "merged", "", []  # another landed it, and may have removed the branch
            raise stop
        if pr["headRefOid"] != self.h:
            return "wait", "the pull request does not show the commit yet", []
        return self.runs(pr["title"])

    def runs(self, title):
        path = "repos/%s/commits/%s/check-runs?per_page=100" % (self.repo, self.h)
        runs, why = data(["api", path, "--paginate", "--jq", RUN_JQ], ("name", "status", "conclusion", "html_url"), None)
        if runs is None:
            return "wait", "wait: " + why, []
        ended = [r for r in runs if r["status"] == "completed"]
        bad = [r for r in ended if r["conclusion"] != "success" and (
            r["name"] in self.required or r["conclusion"] not in ("neutral", "skipped"))]
        missing = [n for n in self.required if n not in {r["name"] for r in runs}]
        if not runs:
            return "wait", "no check run yet", bad
        if len(ended) < len(runs):
            return "wait", "%d of %d ended" % (len(ended), len(runs)), bad
        if missing:
            return "wait", "no check named %s" % missing[0], bad
        return ("red", "", bad) if bad else ("green", title, bad)

    def waited(self):
        """("merged" | "green" | "red", the title, the bad runs); Stop when the cap passes first."""
        end, told = time.monotonic() + self.wait, None
        while True:
            verdict, words, bad = self.look()
            if verdict != "wait":
                return verdict, words, bad
            if words != told:
                say("waiting: " + words)
                told = words
            if time.monotonic() + POLL_S > end:
                if bad:
                    return "red", "", bad
                raise Stop(words, LATER)
            time.sleep(POLL_S)

    def merge(self, title):
        """How it landed, for the first line of tidy()."""
        try:
            self.other_drafts()
            self.accepts()
            git(["fetch", "origin", "main"], NET_S)
            self.news()
        except Stop as stop:
            if self.landed(self.view()[0]):  # another landed it meanwhile
                say("note: " + stop.why)  # a defect found since then is told too
                return "landed before this call"
            raise
        pr, why = self.view()
        if pr is None:
            raise Stop(why, LATER)
        if self.judged(pr) == "merged":
            return "landed before this call"
        said = call(["gh", "pr", "merge", str(self.number), "--repo", self.repo, "--merge", "--match-head-commit", self.h,
                     "--body-file", "-"], GH_CAP, "%s\n\n%s\n" % (title, MARK))[1]
        for n in range(LOOKS):  # the state decides, never the exit of the merge call
            if n:
                time.sleep(LOOK_S)
            pr = self.view()[0]
            if self.landed(pr):
                return "landed"
        state = "still open" if pr and pr["state"] == "OPEN" else pr and "%s into %s at %s" % (
            pr["state"], pr["baseRefName"], pr["headRefOid"])
        yet = "; the host may yet merge it" if state == "still open" else ""
        line = "pending: pull request %s is %s after the merge call: %s%s" % (self.number, state, said, yet)
        raise Stop(said, "those words", 3, line if pr else "not known whether it merged: %s" % said)

    def drop_remote(self):
        refs, why = self.remote()
        if refs is None:
            return "remote branch %s -- %s" % (self.b, why)
        at = refs.get("refs/heads/" + self.b)
        if at is None:
            return None
        if at != self.h:
            return "remote branch %s -- it stands at %s, not at the landed commit" % (self.b, at[:9])
        code, words = call(["git", "-C", ROOT, "push", "--force-with-lease=refs/heads/%s:%s" % (self.b, self.h),
                            "origin", "--delete", self.b], GH_CAP)  # forces nothing: refused when somebody pushed since
        if code != 0 and "refs/heads/" + self.b in (self.remote()[0] or refs):  # the host may have removed it meanwhile
            return "remote branch %s -- %s" % (self.b, words)
        say("removed: remote branch " + self.b)
        return None

    def drop_tree(self):
        tree, why = linked_tree(self.b)
        if tree is None:
            return "the worktree of %s -- %s" % (self.b, why) if why else None
        path = tree["worktree"]
        if tree.get("HEAD") != self.h:
            return "worktree %s -- its HEAD is not the landed commit" % path
        held = journal.nested_tree(ROOT, path)
        if held:
            return "worktree %s -- %s" % (path, held)
        out, why = journal.git_text(path, ["status", "--porcelain", "--ignored", "--untracked-files=normal"])
        if out is None:
            return "worktree %s -- %s" % (path, why)
        ignored = [x[3:] for x in out.splitlines() if x.startswith("!!")]
        named = "%d ignored paths with it: %s" % (len(ignored), ", ".join(ignored[:5]))
        if ignored:  # said before: git deletes them with the folder
            say("removing: worktree %s, %s" % (path, named))
        rc, _, why = journal.git_rc(ROOT, ["-c", "status.showUntrackedFiles=normal", "worktree", "remove", path], REMOVE_S)
        if rc is None:  # never with force: git keeps a changed, untracked or locked one
            return "worktree %s -- %s" % (path, why.splitlines()[0])
        say("removed: worktree %s (%s)" % (path, named))
        return None

    def tidy(self, how):
        """Step 5, also the whole work of a call after the merge."""
        say("%s: pull request %s, commit %s" % (how, self.number, self.h))
        rc, _, why = journal.git_rc(ROOT, ["fetch", "origin", "main"], NET_S, env=QUIET)
        if rc is None or not ancestor(self.h, "refs/remotes/origin/main"):
            left = ["nothing removed -- %s" % (why or "the commit is not in origin/main (squashed or rebased)")]
        else:
            left = [x for x in (self.drop_remote(), self.drop_tree()) if x]
        for x in left:
            say("left: " + x)
        say('owed: git -C "%s" merge origin/main' % ROOT)
        say('owed: git -C "%s" branch -d %s' % (ROOT, self.b))
        for card in sorted({t["card"] for t in self.tasks} - {""}):
            say("owed: python -B forge/tools/worklist.py show %s  (its state after the merge)" % card)
        return 4 if left else 0

    def run(self):
        self.place()
        if self.found():
            return self.tidy("landed before this call")
        self.other_drafts()
        self.accepts()
        self.news()
        say("carries: " + ", ".join(t["id"] for t in self.tasks))
        self.checks()
        self.push()
        self.open()
        verdict, title, bad = self.waited()
        if verdict == "red":
            say("red: %d check(s) of %s, nothing merged" % (len(bad), self.h))
            for r in bad:
                say("  %s: %s %s" % (r["name"], r["conclusion"], r["html_url"]))
            say("door: a real failure: fix it on %s, have the fix accepted; a cancelled run or a runner's fault: run it again "
                "on the host's page; then call again. This tool runs no job again" % self.b)
            return 1
        if verdict == "green":
            return self.tidy(self.merge(title))
        return self.tidy("landed before this call")


def main(argv=None):
    if hasattr(sys.stdout, "reconfigure"):
        sys.stdout.reconfigure(errors="replace")  # a subject the console cannot hold must not crash a landing half way
    ap = argparse.ArgumentParser(prog="to_main.py", description="land an accepted w/ branch")
    ap.add_argument("branch")
    ap.add_argument("--title")
    ap.add_argument("--wait", type=int, default=1800)
    a = ap.parse_args(argv)
    land = Land(a.branch, a.title, a.wait)
    try:
        if not 1 <= a.wait <= 3600:
            raise Stop("--wait %d is outside 1..3600" % a.wait, "call with a wait inside it")
        return land.run()
    except Stop as s:
        code = s.code or (3 if land.sent else 2)
        say(s.line or ("refused: %s" % s.why if code == 2 else "pending: %s; this call merged nothing" % s.why))
        say("door: " + s.door + ("; the same call goes on from here" if code == 3 else ""))
        return code
    except Exception as exc:  # Python's own exit for a traceback is 1, which here means red
        say("%s: %s" % (type(exc).__name__, exc))
        return 3


if __name__ == "__main__":
    sys.exit(main())
