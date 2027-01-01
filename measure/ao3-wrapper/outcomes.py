# card: L-745CWD
"""The judge's blind copies of one pass: outcomes.py --res <results folder> <judge folder> <letter>=<arm dir> ...

Spec 20261229-second-project-run 4.4; twin of measure/runs/20261226-story-thin-3/tools/thin_outcomes3.py, whose words and
record-number rule are read here. Exit 0; 1: a copy still holds a masked word, named; 2: refused."""
import argparse
import json
import os
import posixpath
import re
import shutil
import subprocess
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
PICTURES = (".png", ".jpg", ".jpeg", ".webp", ".gif")
OWN = ("stages.jsonl", "ceilings.jsonl", "index.md", "knowledge.md", "onboard.json", "baseline.json",
       "record.yaml", "plan.json", "work.json", "save.json",
       "knowledge.yaml", "reply.md", "install.json", "opened.jsonl", "journal.jsonl")  # the factory's record: no evidence, tells the arm
CODE = (".kt", ".java", ".kts", ".py", ".js", ".mjs", ".cjs", ".ts")  # here `factory` is a name of the code: kept, and the file is named at the end
SCRIPTS = (".sh", ".py", ".js", ".mjs", ".cjs", ".ts", ".ps1", ".bat", ".cmd", ".kts")
SKIP = (".light-factory/", ".claude/", "task/", "build/")
IDS = ["CHK", "EVD", "TST", "LNK", "FND", "ASM", "ADP", "TGT", "UND", "REQ", "SRC", "DEL", "RUN", "CASE", "RES", "RED"]
HEAD = r"(?:(?<![A-Za-z])|(?<=\\[nrt]))"  # where a record number may begin: not after a letter, but after the \n of raw JSON
ID = r"(?:(?:%s)-\d+(?:\.\d+)?|R\d+)" % "|".join(IDS)
item = lambda m: "item%d-%s" % ((IDS + ["R"]).index((m[1] or m[2]).upper()) + 1, m[3]) if m.re.groups == 3 else "item1-" + m[2]
NAME = (re.compile(r"(?i)%s(?:(%s|(?-i:R))-?|(%s)-)(\d+)(?=[\w.%%+/-]*\.[a-z])" % (HEAD, "|".join(IDS[:9]), "|".join(IDS[9:]))), item)
RUNS = r"ao3-(?:free|request|story|onboard)(?:-nf)?(?:-depth)?-\d+"
WORD = (re.compile(r"(?<!\w\.)(?i:\bfactory(\.exe)?\b)(?!\s*=\s*\{)"), "tool")
SUBS = [(re.compile(r"(?i)[a-z]--QAFactory-ao3-runs-%s-(?:free-factory|free)" % RUNS), "run-folder"),
        (re.compile(r"(?i)(?:C:|/c)[/\\]+QAFactory[/\\]+ao3-runs[/\\]+%s[/\\]+(?:free\+factory|free)" % RUNS), "<run>"),
        (re.compile(RUNS), "run"), (re.compile(r"free\+factory"), "arm"), (re.compile(r"\br-[0-9a-f]{8}\b"), "r-xxxxxxxx"),
        (re.compile(r"/?qa-(?:story|factory|collect)"), "command"), (re.compile(r"\.light-factory"), ".work"),
        (re.compile(r"(?i)light[ -]factory"), "tool"), WORD, NAME,
        # a bracket that holds record numbers only goes whole; an empty call bracket of code stays as it is
        (re.compile(r"\(\s*%s(?:\s*[,;]\s*%s)*\s*\)" % (ID, ID)), ""), (re.compile(HEAD + ID + r"\b"), ""),
        (re.compile("(?i)" + HEAD + r"(chk)-?(\d+)"), item)]
# what may not stand in a copy; wider than SUBS, so `factory_log` in a name or a text is named rather than passed
LEFT = (re.compile(r"(?i:(?<![a-z])(?<!\w\.)factory(?![a-z])(?!\s*=\s*\{)|light.?factory|qa-(?:story|factory)|ao3-(?:free|request|story|onboard)(?:-nf)?(?:-depth)?-\d|ao3-runs|\brecord\.yaml\b|story-record/)"),
        re.compile(r"%s(?:(?:%s)-\d|(?i:%s)-?\d|R\d+(?![A-Za-z0-9]))" % (HEAD, "|".join(IDS), "|".join(IDS[:9]))))
# a place under the factory's folder as a text names it, with whatever path stands before it
NAMED = re.compile(r"(?:[^\s'\"`()\[\]<>|,;]*[/\\])?\.light-factory(?:[/\\]+[^\s'\"`()\[\]<>|,;:#/\\]+)+")


class Refuse(Exception):
    """Exit 2: nothing is judged from a half-read pass."""


def scrub(text, code=False):
    for rx, to in SUBS:
        if not (code and rx is WORD[0]):
            text = rx.sub(to, text)
    return text


def read(path):
    return Path(path).read_text(encoding="utf-8", errors="replace")


def text_of(path):
    """A file's text whatever its ending; None: nothing this script can mask (a picture, an archive, UTF-16)."""
    data = Path(path).read_bytes()
    return None if b"\0" in data or str(path).lower().endswith(PICTURES) else data.decode("utf-8", "replace")


def write(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    Path(path).write_text(text, encoding="utf-8", newline="\n")


def git(work, *args):
    done = subprocess.run(["git", "-C", work, *args], capture_output=True)
    if done.returncode:
        raise Refuse("git %s in %s: %s" % (args[0], work, done.stderr.decode("utf-8", "replace").strip()))
    return done.stdout.decode("utf-8", "replace")


def arm_record(folder):
    try:
        rec = json.loads(read(os.path.join(folder, "prepare.json")))
        return rec["run"], rec["work"], rec["clones"]["ao3-wrapper"]["head"]
    except (OSError, ValueError, KeyError, TypeError) as exc:
        raise Refuse("%s: no usable prepare.json (%s)" % (folder, type(exc).__name__))


def outcome_files(work, head):
    """(every file the run changed or made, those of them that are new)."""
    changed = git(work, "diff", "--name-only", "-z", head).split("\0")
    added = git(work, "diff", "--name-only", "--diff-filter=A", "-z", head).split("\0")
    untracked = git(work, "ls-files", "-z", "--others", "--exclude-standard").split("\0")
    keep = lambda names: sorted(f for f in set(names) if f and not f.startswith(SKIP) and os.path.isfile(os.path.join(work, f)))
    return keep(changed + untracked), set(keep(added + untracked))


def copy_outcome(work, files, out):
    """The files into `out`, masked; a file under .light-factory/ that a copied text names goes to evidence-more/ and the text
    names that place."""
    moved, queue, made = {}, list(files), set()

    def point(m):
        found = m[0].rstrip(".")
        rel = posixpath.normpath(found[found.index(".light-factory"):].replace("\\", "/"))
        if "/evidence/" not in rel and (posixpath.basename(rel) in OWN and rel.count("/") < 4 or re.match(r"\.light-factory/(?:factory|free/[^/]+/pages)/", rel)):
            return "(a record of the tool)" + m[0][len(found):]
        if not (rel.startswith(".light-factory/") and os.path.isfile(os.path.join(work, rel))):  # `..` must not leave the folder
            return m[0]
        if rel not in moved:
            moved[rel] = "evidence-more/%d-%s" % (len(moved) + 1, posixpath.basename(rel))
            queue.append(rel)
        return moved[rel] + m[0][len(found):]

    for rel in queue:  # grows while it is walked: an evidence file may name another
        src, dst = os.path.join(work, rel), os.path.join(out, scrub(moved.get(rel, rel)))
        if dst.lower() in made:
            raise Refuse("two files become one name %s" % dst)
        made.add(dst.lower())
        text = text_of(src)
        if text is not None:
            write(dst, scrub(NAMED.sub(point, text), rel.lower().endswith(CODE)))
        else:
            os.makedirs(os.path.dirname(dst), exist_ok=True)
            shutil.copyfile(src, dst)
    return len(queue)


def copy_results(res, run, out):
    """What the operator's test runs left in <res>/tests-<run>/, masked, into tests-run/."""
    src = Path(res, "tests-" + run)
    files = sorted(p for p in src.rglob("*") if p.is_file())
    for path in files:
        dst, text = os.path.join(out, "tests-run", scrub(path.relative_to(src).as_posix())), text_of(path)
        if text is not None:
            write(dst, scrub(text, code=True))  # test names as the code has them
        else:
            os.makedirs(os.path.dirname(dst), exist_ok=True)
            shutil.copyfile(path, dst)
    return len(files)


def reply_text(res, cell):
    name = cell.strip("`")
    for folder in (res, REPO, REPO / "measure" / "ao3-wrapper" / "answers"):
        if name and os.path.isfile(os.path.join(folder, name)):
            return read(os.path.join(folder, name)).strip()
    raise Refuse("questions.md: no reply file `%s`" % name)


def questions(res, run):
    """questions-asked.md of one run: the product questions of its lines, each with the reply sent and whose it is."""
    try:
        lines = read(os.path.join(res, "questions.md")).split("\n")
    except OSError:
        raise Refuse("%s: no questions.md" % res)
    out = ["# Questions this outcome asked, and the replies it was given", "",
           "`owner`: the product owner's own words. `operator`: the operator's answer from the product's logic; it is NOT the owner's yes.", ""]
    n = 0
    for line in lines:
        cells = [c.strip() for c in line.strip().strip("|").split("|")]
        if cells[0] != run:
            continue
        if len(cells) != 8:
            raise Refuse("questions.md: a line of %s has %d columns, not 8: a `|` inside a cell?" % (run, len(cells)))
        stage, asked, who, reply = cells[2], cells[3], cells[4], cells[5]
        if "factory" in stage + os.path.basename(reply.strip("`")):  # a stop, or the factory's own question
            continue
        if who not in ("owner", "operator"):
            raise Refuse("questions.md: a line of %s says `%s`, not owner or operator" % (run, who))
        n += 1
        out += ["## %d. %s" % (n, asked), "answered by: " + who, "", reply_text(res, reply), ""]
    return scrub("\n".join(out + ([] if n else ["none"]))) + "\n"


def changed_lines(work, head, rel):
    lines = set()
    for m in re.finditer(r"(?m)^@@ -\S+ \+(\d+)(?:,(\d+))? @@", git(work, "diff", "-U0", head, "--", rel)):
        lines.update(range(int(m[1]), int(m[1]) + max(int(m[2] or 1), 1)))
    return lines


def test_places(rel, lines, touched):
    """`file:line name` of each @Test of a file that is new (`touched` None) or has a changed, nonblank line before the next."""
    marks = [i for i, line in enumerate(lines) if re.match(r"\s*@Test\b", line)]
    found = []
    for start, end in zip(marks, marks[1:] + [len(lines)]):
        if touched is not None and not any(start < n <= end and lines[n - 1].strip() for n in touched):
            continue
        for i in range(start, end):
            named = re.search(r"\bfun\s+(`[^`]+`|\w+)", lines[i])
            if named:
                found.append("%s:%d %s" % (rel, i + 1, named[1]))
                break
    return found


def tests_of(work, head, files, new):
    found = []
    for rel in files:
        if rel.startswith(("app/src/test/", "app/src/androidTest/")) and rel.endswith((".kt", ".java")):
            touched = None if rel in new else changed_lines(work, head, rel)
            found += test_places(rel, read(os.path.join(work, rel)).split("\n"), touched)
        elif rel in new and not rel.startswith("app/") and rel.lower().endswith(SCRIPTS):
            found.append("%s:1 script" % rel)
    return scrub("\n".join(found or ["none written"]), code=True) + "\n"


def still_masked(judge):
    """Every copy whose name, or whose text, still holds a masked word."""
    named = []
    for path in sorted(p for p in judge.rglob("*") if p.is_file()):
        rel = path.relative_to(judge).as_posix()
        text = text_of(path)
        unread = text is None and not rel.lower().endswith(PICTURES)
        if unread or any(rx.search(t) for rx in LEFT for t in (rel, text or "")):
            named.append(rel)
    return named


def plan(a):
    """Everything read before anything is written: [(letter, run, work, files, new, head, questions)]."""
    judge = Path(a.judge).resolve()
    if judge == REPO or REPO in judge.parents:
        raise Refuse("judge folder %s is inside the repository" % judge)
    if judge.exists() and (not judge.is_dir() or any(judge.iterdir())):
        raise Refuse("judge folder %s is not an empty folder" % judge)
    outcomes = []
    for given in a.arms:
        letter, _, folder = given.partition("=")
        if not re.fullmatch("[a-z]", letter) or letter in [o[0] for o in outcomes]:
            raise Refuse("`%s`: write <letter>=<arm dir>, each letter once" % given)
        run, work, head = arm_record(folder)
        files, new = outcome_files(work, head)
        outcomes.append((letter, run, work, files, new, head, questions(a.res, run)))
    return judge, outcomes


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--res", required=True)
    ap.add_argument("judge")
    ap.add_argument("arms", nargs="+")
    a = ap.parse_args(argv)
    try:
        judge, outcomes = plan(a)
        for letter, run, work, files, new, head, asked in outcomes:
            out = str(judge / ("outcome-" + letter))
            count = copy_outcome(work, files, out)
            write(os.path.join(out, "questions-asked.md"), asked)
            write(os.path.join(out, "tests.txt"), tests_of(work, head, files, new))
            print("outcome-%s: %d files, %d results of its tests" % (letter, count, copy_results(a.res, run, out)))
    except Refuse as exc:
        print("refused: %s" % exc)
        return 2
    write(os.path.join(a.res, "arms.txt"), "# which outcome is which run: not for the judge until the quality rows are written\n"
          + "".join("outcome-%s = %s\n" % (o[0], o[1]) for o in outcomes))
    named = still_masked(judge)
    print("files still holding a masked word:", len(named), *named, sep="\n")
    return 1 if named else 0


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main(sys.argv[1:]))
