# card: L-739ZSB
"""The token counts of this computer sent to a private repository the person names, and those of the other computers fetched.

spend_share.py [--root D]                          count this computer, send, fetch; no page
spend_share.py [--root D] [--memory D] --page      the same, then the page, whatever the sending gave
With no setting.json in `~/.forge/spend` nothing is read and nothing leaves the computer. The counts go to the branch forge-spend,
through a clone `shared/` that can be thrown away, and only to an https repository that does not answer without a login: that is
asked again before each send. A call in the clone always names it, so git never climbs to a repository above the home folder.
On a cloud host the host signs every request, so there gh is asked for the repository's visibility; all cloud sessions are one device.
Exit: 0 done, or no setting; 2 the page was refused (spend.py's line); 3 not shared, one line on stderr (with --page the page is written).
"""
import argparse
import contextlib
import datetime
import glob
import json
import os
import random
import re
import secrets
import shutil
import stat
import subprocess
import sys
import time

TOOLS = os.path.dirname(os.path.abspath(__file__))
sys.path[:0] = [TOOLS]
import child  # the one run of a program to its end or a cap
import journal  # git_rc: the one runner of git
import memory  # the writer of a whole file and the refusal
import spend_counts  # the home folder, its locks and the sound counts files

REF = "refs/heads/forge-spend"  # a branch of its own: the repository can serve other private things
ADDRESS = r"https://[^/@?#\s]+/([^@?#\s]+)"  # group 1: the path, which an ssh address of the same repository ends with
ROUNDS, PAUSE = 4, (1, 3)
WAIT, NET_WAIT, DAY_S = 600, 120, 86400  # seconds: the lock and all rounds together; one call; the age a start tells of
QUIET = {"GIT_TERMINAL_PROMPT": "0", "GIT_ASKPASS": "", "GCM_INTERACTIVE": "never", "LC_ALL": "C"}  # no call asks a person
LOCAL = {"GIT_CONFIG_GLOBAL": os.devnull, "GIT_CONFIG_NOSYSTEM": "1"}  # no ignore list, format or signing of the person
NET = ("http.lowSpeedLimit=1000", "http.lowSpeedTime=30", "push.gpgSign=false")
COMMAND = "python -B forge/tools/spend_share.py"
ELSEWHERE = ("your git settings send %s to another address: nothing was sent. Look at url.*.insteadOf, url.*.pushInsteadOf, "
             "remote.*.url and remote.*.pushurl in git config --global --list")
PUBLIC = "%s is public: nothing was sent. Make it private, or name another in %s"
UNKNOWN = "cannot tell whether %s is private: nothing was sent (%s); %s"
AGAIN = "the next run tries again"
ATTACH = "if this session has not attached it: add_repo tool, access push, then run again"  # on a cloud host
SHUT = "git cannot open %s: it does not exist, or this computer has no login for it. Run once by hand: git ls-remote %s"
NOT_OURS = "the branch forge-spend of %s holds other files: nothing was sent. Name another repository in %s"
TAKEN = 'the name %s is taken by another computer, or by this one before %s was removed: write another "device" in %s'


class Fault(Exception):
    """A call in the clone failed: the clone is thrown away once, then the run tells it."""


def setting_file():
    return os.path.join(spend_counts.home(), "setting.json")


def read_setting(file):
    """(address, its path, device name asked or None); memory.Refuse says what is wrong, never printing an address."""
    got, wrong = spend_counts.load(file), None
    asked = got.get("device") if isinstance(got, dict) else None
    if not isinstance(got, dict):
        wrong = "it is not a JSON object that can be read"
    elif not isinstance(got.get("repository"), str):
        wrong = '"repository" is absent or no text'
    elif asked is not None and not (isinstance(asked, str) and spend_counts.DEVICE.fullmatch(asked)):
        wrong = '"device" must be 1 to 40 letters, digits, - or _'
    if wrong:
        raise memory.Refuse('%s must hold {"repository": "https://...", "device": "laptop"}: %s' % (file, wrong))
    found = re.fullmatch(ADDRESS, got["repository"])
    if not found:
        raise memory.Refuse("the repository in %s must be an https address with no name or password in it" % file)
    return got["repository"], found.group(1), asked


def same_place(got, url, path):
    """Whether where git would go is the named address, or an ssh address of the same path (never a drive or a helper)."""
    if got == url:
        return True
    ssh = got.startswith("ssh://") or "://" not in got and "::" not in got and re.match(r"[^/\\:]{2,}:", got)
    return bool(ssh) and got.endswith(("/" + path, ":" + path))


def said(why):
    """git's words on one line."""
    if why.startswith("Command "):  # the runner's words for its time-out are the whole command
        return "git gave no answer in time"
    return "; ".join(why.splitlines())


def answer(code, words):
    """What git's exit and words say of a call that carried no login."""
    if code == 0:
        return "public"
    return "private" if "could not read Username" in words else "unknown"


def on_cloud():
    """Whether this is a cloud host, by the rows of the start's hook; a hook that cannot be loaded: not one."""
    try:
        import session_start  # late: the start's hook imports this module
        return bool(session_start.cloud_text(os.environ)[0])
    except Exception:  # off a cloud host git is asked, which on one says public: nothing is sent
        return False


def host_says(url, timeout):
    """(verdict, gh's words) on a cloud host, whose proxy signs git's requests: an answer with no login proves nothing there."""
    found = re.fullmatch(r"https://github\.com/(.+)", url)
    if not found:
        return "unknown", "only a repository on github.com can be asked about here"
    # the host is named: GH_HOST would ask another one about a repository of the same path
    argv = ["gh", "api", "--hostname", "github.com", "repos/" + found.group(1).removesuffix(".git"), "-q", ".visibility"]
    code, out, capped = child.run_child(argv, dict(os.environ), "", timeout, err=subprocess.STDOUT)
    if capped or code is None:
        return "unknown", "gh gave no answer in time" if capped else "gh cannot be started"
    words = "; ".join(out.decode("utf-8", "replace").strip().splitlines())
    verdict = {"private": "private", "public": "public", "internal": "public"}.get(words) if code == 0 else None
    return verdict or "unknown", words or "gh exit %d" % code


def visible(url, timeout=NET_WAIT):
    """(verdict, words): `url` asked with no login, from the home folder, so neither a stored one nor .netrc answers; on a
    cloud host, what gh says of it."""
    if on_cloud():
        return host_says(url, timeout)
    home = spend_counts.home()
    argv = [part for pair in NET + ("credential.helper=",) for part in ("-c", pair)]
    env = dict(QUIET, GIT_CONFIG_GLOBAL=os.devnull, HOME=home)
    rc, _, why = journal.git_rc(home, argv + ["ls-remote", url, "HEAD"], timeout, env=env)
    return answer(rc, said(why)), said(why)


def drop(path):
    def writable(call, name, _):  # git's objects are read-only, which stops a removal on Windows
        os.chmod(name, stat.S_IWRITE)
        call(name)

    if os.path.isdir(path):
        shutil.rmtree(path, onexc=writable)


class Clone:
    """The disposable clone `shared/` of one repository. A second use names its own branch, folder and `check_held`."""
    ref, folder = REF, "shared"

    def __init__(self, home, url, path, deadline):
        self.home, self.url, self.path, self.deadline = home, url, path, deadline
        self.shared = os.path.join(home, self.folder)

    def left(self):
        return max(1, min(NET_WAIT, self.deadline - time.monotonic()))

    def git(self, *args, network=False, person=False, ok=(0,)):
        """(code or None, stdout, words) of a call in the clone; with `network` or `person` the person's git config answers."""
        pairs = ("core.autocrlf=false", "core.hooksPath=" + os.path.join(self.home, "no-hooks"), "user.name=forge",
                 "user.email=forge@localhost") + (NET if network else ())
        argv = ["--git-dir=" + os.path.join(self.shared, ".git"), "--work-tree=" + self.shared]
        argv += [part for pair in pairs for part in ("-c", pair)] + list(args)
        env = dict(QUIET, **({} if network or person else LOCAL))
        rc, out, why = journal.git_rc(self.shared, argv, self.left() if network else NET_WAIT, ok, env)
        return rc, out, said(why)

    def must(self, *args, **how):
        rc, out, why = self.git(*args, **how)
        if rc is None:
            raise Fault(why)
        return rc, out

    def init(self):
        os.makedirs(self.shared, exist_ok=True)
        if not os.path.isdir(os.path.join(self.shared, ".git")):
            self.must("init", "-q")

    def check_address(self):
        """Refuses unless git, with the person's config, would go where the setting says, to fetch and to push. The remote is
        named by the address itself: `push <address>` obeys the settings of a remote of that name."""
        self.init()
        self.must("config", "remote.%s.url" % self.url, self.url)
        for flags in ((), ("--push",)):
            got = self.must("remote", "get-url", "--all", *flags, self.url, person=True)[1].splitlines()
            if not got or not all(same_place(one, self.url, self.path) for one in got):
                raise memory.Refuse(ELSEWHERE % self.url)

    def check(self):
        self.check_address()
        verdict, words = visible(self.url, self.left())
        if verdict == "public":
            raise memory.Refuse(PUBLIC % (self.url, setting_file()))
        if verdict != "private":
            raise memory.Refuse(UNKNOWN % (self.url, words, ATTACH if on_cloud() else AGAIN))

    def check_held(self, held):
        """Refuses a branch that holds a file this tool did not put there."""
        if not all("/" in name and name.split("/")[0] + "/device.json" in held for name in held):
            raise memory.Refuse(NOT_OURS % (self.url, setting_file()))

    def take(self):
        """The clone made equal to the branch, or empty when there is none yet; whether there is one."""
        rc, out, _ = self.git("ls-remote", self.url, self.ref, network=True)
        if rc is None:
            raise memory.Refuse(SHUT % (self.url, self.url))
        if not out.strip():
            drop(self.shared)  # a shallow clone of another repository cannot be pushed into an empty one
            self.init()
            return False
        self.must("fetch", "-q", "--depth", "1", self.url, self.ref, network=True)
        held = set(self.must("ls-tree", "-r", "-z", "--name-only", "FETCH_HEAD")[1].split("\0")) - {""}
        self.check_held(held)
        self.must("reset", "-q", "--hard", "FETCH_HEAD")
        self.must("clean", "-ffdxq")  # a stray file is never staged
        return True

    def send(self, name, mine):
        """(counts files copied, None or git's words on a refused push): this computer's folder committed and pushed."""
        folder = os.path.join(self.shared, name)
        card = os.path.join(folder, "device.json")
        if os.path.exists(card):
            got = spend_counts.load(card)
            if not isinstance(got, dict) or got.get("computer") != mine:
                raise memory.Refuse(TAKEN % (name, self.home, setting_file()))
        os.makedirs(folder, exist_ok=True)
        copied = copy_own(self.home, folder)
        if not memory.write_atomic(card, json.dumps({"at": utc_now(), "computer": mine})):
            raise Fault("device.json is not written")
        self.must("add", "-A", "-f", "--", name)
        if self.must("diff", "--cached", "--quiet", ok=(0, 1))[0]:  # nothing to commit is no fault
            self.must("commit", "-q", "-m", "counts")
        rc, _, why = self.git("push", "-q", self.url, "HEAD:" + self.ref, network=True)
        return copied, None if rc is not None else why


def utc_now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()


def copy_own(home, folder):
    """Each sound file of own/ that says something new, written into the device's folder; their number. Nothing is deleted."""
    latest, copied, cloud = spend_counts.tomorrow(), 0, on_cloud()
    for file in sorted(glob.glob(os.path.join(glob.escape(home), "own", "*", "*.json"))):
        session, record = spend_counts.read_counts(file, latest)
        to = os.path.join(folder, os.path.basename(os.path.dirname(file)), session + ".json")
        if record is None or spend_counts.load(to) == record:
            continue
        if cloud and spend_counts.tokens(spend_counts.read_counts(to, latest)[1]) > spend_counts.tokens(record):
            continue  # a machine made anew may hold only a part of the transcript
        os.makedirs(os.path.dirname(to), exist_ok=True)
        if not memory.write_atomic(to, json.dumps(record, ensure_ascii=False, separators=(",", ":"))):
            raise OSError("%s is not written" % to)
        copied += 1
    return copied


def computer(home):
    """This computer's own 16 hex digits, made once: whose folder a device's name is. All cloud sessions are one, `cloud`:
    each has a new machine, and with a number of its own the second would be refused."""
    if on_cloud():
        return "cloud"
    path = os.path.join(home, "computer")
    with contextlib.suppress(OSError, UnicodeDecodeError):
        with open(path, encoding="utf-8") as fh:
            got = fh.read().strip()
        if re.fullmatch(r"[0-9a-f]{16}", got):
            return got
    got = secrets.token_hex(8)
    if not memory.write_atomic(path, got):
        raise memory.Refuse("%s cannot be used (%s is not written)" % (home, path))
    return got


def rounds(clone, name, mine):
    """Rounds until a push lands, the clone rebuilt once on a fault of it; the number of counts files sent."""
    pushes, rebuilt = 0, False
    while True:
        try:
            clone.check()
            clone.take()
            copied, failed = clone.send(name, mine)
        except (Fault, OSError) as exc:
            if rebuilt:
                raise memory.Refuse("git failed in %s (%s)" % (clone.shared, exc))
            rebuilt = True
            with contextlib.suppress(OSError):
                drop(os.path.join(clone.shared, ".git"))  # a stale index.lock goes with it
            continue
        if failed is None:
            return copied
        pushes += 1
        if pushes == ROUNDS or time.monotonic() >= clone.deadline:
            raise memory.Refuse("the push failed %d times (%s)" % (pushes, failed))
        time.sleep(random.uniform(*PAUSE))  # another computer pushed first: two must not meet again


def last_run(home):
    """(time of the last good send or None, why the last run did not send) of last-run.json."""
    got = spend_counts.load(os.path.join(home, "last-run.json"))
    got = got if isinstance(got, dict) else {}
    return tuple(got[key] if isinstance(got.get(key), str) else empty for key, empty in (("sent", None), ("why", "")))


def share(root):
    """Count this computer, send, fetch, and say what was sent; memory.Refuse says why not."""
    url, path, asked = read_setting(setting_file())
    home = spend_counts.folder(root)
    import spend  # late: the session's start reads this module and must not load the page's
    spend.count(root)
    deadline = time.monotonic() + WAIT
    held = spend_counts.lock(home, "share.lock", WAIT)
    if held is None:
        raise memory.Refuse("another run holds %s" % os.path.join(home, "share.lock"))
    sent, why = last_run(home)[0], ""
    try:
        name = spend_counts.device_name(asked)
        copied = rounds(Clone(home, url, path, deadline), name, computer(home))
        sent = utc_now()
        others = sorted(set(spend_counts.shared(home, name, set(), spend_counts.tomorrow())[2]) - {name})
        print("sent: %d files; other devices: %s" % (copied, ", ".join(others) or "none"), flush=True)
    except memory.Refuse as exc:
        why = str(exc)
        raise
    finally:
        memory.write_atomic(os.path.join(home, "last-run.json"), json.dumps({"sent": sent, "why": why}))
        journal.release_lock(held)


def at_session_start(root):
    """The line of a session's start, "" when all is well and on a cloud host; it asks no git and no network."""
    del root  # the one call of a start's tool notes passes it
    file = setting_file()
    if not os.path.exists(file) or on_cloud():  # every cloud session begins with no last send: its close sends
        return ""
    try:
        read_setting(file)
    except memory.Refuse:
        return ("spend: %s cannot be read, counts are not sent" % file)[:200]
    sent, why = last_run(spend_counts.home())
    try:
        age = time.time() - datetime.datetime.fromisoformat(sent.replace("Z", "+00:00")).timestamp()
    except (AttributeError, ValueError, OverflowError, OSError):
        return "spend: the counts of this computer were never sent -- " + COMMAND
    if 0 <= age <= DAY_S:
        return ""
    line = "spend: the counts of this computer were last sent %d days ago%%s -- %s" % (max(0, age // DAY_S), COMMAND)
    room = 200 - len(line % "") - len(" ()")
    return line % (" (%s)" % why[:room] if why else "")


def main(argv=None):
    ap = argparse.ArgumentParser(prog="spend_share.py", description="Send the token counts to your private repository.")
    ap.add_argument("--root", default=os.path.dirname(os.path.dirname(TOOLS)))
    ap.add_argument("--memory")
    ap.add_argument("--page", action="store_true")
    a = ap.parse_args(argv)
    code = 0
    if os.path.exists(setting_file()):
        try:
            share(a.root)
        except memory.Refuse as exc:
            print("spend: not shared: %s" % "; ".join(str(exc).splitlines()), file=sys.stderr, flush=True)
            code = 3
    elif not a.page:
        print("not shared: no setting at %s" % setting_file())
    if a.page:
        import spend
        if spend.main(["--root", a.root] + (["--memory", a.memory] if a.memory else [])):
            code = 2
    return code


if __name__ == "__main__":
    for stream in (sys.stdout, sys.stderr):
        stream.reconfigure(errors="backslashreplace")  # a path or a device may have a name the console cannot show
    sys.exit(main())
