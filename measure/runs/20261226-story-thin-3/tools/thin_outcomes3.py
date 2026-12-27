# card: L-646CWD
# Builds the judge's folders of the thin pass: outcome-a..d, arm names and factory words taken out.
# Full copies (with images) go to JUDGE (outside the repository); the text subset goes to the repository's results folder.
# Usage: python -B thin_outcomes3.py   (run from the repository root, after both test passes); any pass: set THIN_RES, THIN_JUDGE, THIN_MAP
import io, json, os, re, shutil, subprocess

ROOT = "C:/QAFactory/" + "mybooks-" + "runs"
if len({bool(os.environ.get(x)) for x in ("THIN_RES", "THIN_JUDGE", "THIN_MAP")}) > 1:
    raise SystemExit("set all three of THIN_RES, THIN_JUDGE, THIN_MAP or none: the judge's folder is deleted")
RES = os.environ.get("THIN_RES") or "measure/runs/20261226-story-thin-3"      # the two variables point a trial build or another pass at other folders
JUDGE = os.environ.get("THIN_JUDGE") or "C:/QAFactory/mybooks-judge-thin-3"
# THIN_MAP: {"a": ["<run>", "<arm>"], ...}, letters a to d
MAP = json.loads(os.environ.get("THIN_MAP") or "null") or {"a": ("thin3-story-2", "free+factory"), "b": ("thin3-free-1", "free"), "c": ("thin3-request-1", "free+factory"), "d": ("thin3-story-1b", "free+factory")}
TEXT = (".md", ".txt", ".out", ".json", ".ts", ".mjs", ".js", ".py", ".log", ".yaml", ".yml", ".csv", ".html", ".xml", ".sh", ".cjs", ".cts", ".mts", ".tsx", ".jsx")
# the prefixes of factory/data/record-schema.yaml; BUG stays: every arm names its bug files so. The first nine are no word of a test's code, so they need no hyphen
IDS = ["CHK", "EVD", "TST", "LNK", "FND", "ASM", "ADP", "TGT", "UND", "REQ", "SRC", "DEL", "RUN", "CASE", "RES", "RED"]
# where a number may begin: not after a letter, but after the \n of a string in raw JSON
HEAD = r"(?:(?<![A-Za-z])|(?<=\\[nrt]))"
ID = r"(?:(?:%s)-\d+(?:\.\d+)?|R\d+)" % "|".join(IDS)
item = lambda m: "item%d-%s" % ((IDS + ["R"]).index((m[1] or m[2]).upper()) + 1, m[3]) if m.re.groups == 3 else "item1-" + m[2]
# a record number inside a file name: the file is renamed the same way as the texts that name it; the prefix's place keeps two files apart
NAME = (re.compile(r"(?i)%s(?:(%s|(?-i:R))-?|(%s)-)(\d+)(?=[\w.%%+/-]*\.[a-z])" % (HEAD, "|".join(IDS[:9]), "|".join(IDS[9:]))), item)
SUBS = [(re.compile(r"(?i)[a-z]--QAFactory-mybooks-runs-thin\d+-\w+-\d+[a-z]?-(free-factory|free)"), "<run>"), (re.compile(r"(?i)(C:|/c)[/\\]+QAFactory[/\\]+mybooks-runs[/\\]+(thin\d+-\w+-\d+[a-z]?|run)[/\\]+(free\+factory|free|arm)"), "<run>"), (re.compile(r"thin\d+-(story|free|request)-\d+[a-z]?"), "run"), (re.compile(r"(pass\d+|thin)-(story|free|request)-\d+"), "an earlier run"), (re.compile(r"free\+factory"), "arm"), (re.compile(r"\br-[0-9a-f]{8}\b"), "r-xxxxxxxx"),
        (re.compile(r"\.light-factory"), ".work"), (re.compile(r"(?i)light[ -]factory"), "tool"), (re.compile(r"(?i)\bfactory(\.exe)?\b"), "tool"),
        NAME,
        # a bracket that holds record numbers only goes whole; an empty call bracket of code stays as it is
        (re.compile(r"\(\s*%s(?:\s*[,;]\s*%s)*\s*\)" % (ID, ID)), ""), (re.compile(HEAD + ID + r"\b"), ""), (re.compile("(?i)" + HEAD + r"(chk)-?(\d+)"), item)]


def scrub(text):
    for rx, to in SUBS:
        text = rx.sub(to, text)
    return text


def put(src, dst):
    os.makedirs(os.path.dirname(dst), exist_ok=True)
    if src.lower().endswith(TEXT):
        raw = io.open(src, encoding="utf-8", errors="replace").read()
        io.open(dst, "w", encoding="utf-8", newline="\n").write(scrub(raw))
    else:
        shutil.copyfile(src, dst)


if os.path.isdir(JUDGE):
    shutil.rmtree(JUDGE)
count = {}
for letter, (run, arm) in MAP.items():
    d = "%s/%s/%s" % (ROOT, run, arm)
    prep = json.load(io.open(d + "/prepare.json", encoding="utf-8"))
    w = prep["work"].replace("\\", "/")
    head = prep["clones"]["test-automation-framework"]["head"]
    git = lambda *a: [x for x in subprocess.run(["git", "-C", w, *a], capture_output=True, text=True, encoding="utf-8").stdout.splitlines() if x]
    changed = sorted({*git("diff", "--name-only", head), *git("ls-files", "--others", "--exclude-standard")})
    tests = [f for f in changed if f.startswith(("tests/", "core/")) and os.path.isfile(w + "/" + f)]
    out = [os.path.relpath(os.path.join(r, f), w).replace("\\", "/") for r, _, fs in os.walk(w + "/out") for f in fs if "__pycache__" not in r]
    n = 0
    for f in [*out, *tests]:
        put(w + "/" + f, "%s/outcome-%s/%s" % (JUDGE, letter, NAME[0].sub(NAME[1], f))); n += 1
        keep = f in ("out/report.md", "out/questions.md") or f.startswith("out/bugs/") or (f.startswith("tests/") and f.endswith(".spec.ts"))
        if keep:
            put(w + "/" + f, "%s/outcome-%s/%s" % (RES, letter, f))
    for b in ("seeded", "unseeded"):
        t = "%s/outcome-%s/tests-%s.txt" % (RES, letter, b)
        if os.path.isfile(t):
            raw = scrub(io.open(t, encoding="utf-8", errors="replace").read()).replace(w, "<work>").replace(w.replace("/", "\\"), "<work>")
            io.open(t, "w", encoding="utf-8", newline="\n").write(raw)
            io.open("%s/outcome-%s/tests-%s.txt" % (JUDGE, letter, b), "w", encoding="utf-8", newline="\n").write(raw)
    count[letter] = (n, len(tests))
    print("outcome-%s: %d files to the judge's folder, %d test and helper files" % (letter, n, len(tests)))
io.open(RES + "/arms.txt", "w", encoding="utf-8", newline="\n").write(
    "# which outcome is which run (not for the judge until rows 1 to 7 and 11 are written)\n" + "".join("outcome-%s = %s (%s)\n" % (k, v[0], v[1]) for k, v in MAP.items())
    + "words replaced in every text file: run ids -> run; free+factory -> arm; r-<8 hex> -> r-xxxxxxxx; .light-factory -> .work; factory, light factory -> tool; record numbers (" + ", ".join(IDS) + ", R<n>) cut, in file names -> item<k>-<n>\n"
    + "the judge's folder with the images and all evidence: %s/ (on the owner's computer, not in the repository); the repository holds the answer, the bug files, the questions and the spec files\n" % JUDGE)

# the questions of each run with the answers given, without run, stage and times
rows = [[c.strip() for c in l.strip().strip("|").split("|")] for l in io.open(RES + "/questions.md", encoding="utf-8") if re.match(r"\| thin\d*-", l)]
for letter, (run, arm) in MAP.items():
    out = ["# Questions this outcome asked, and the answers it was given", "",
           "`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.", ""]
    n = 0
    for r in rows:
        if r[0] != run or r[4].startswith("not put to a person") or "factory" in r[2] + r[5].split("/")[-1] or "keep" in r[5]:
            continue
        n += 1
        out += ["## %d. %s" % (n, scrub(r[3])), "who answered: " + scrub(r[4]), ""]
        f = r[5].split(" ")[0].strip("`")
        f = f if f.startswith("measure/") else RES + "/" + f
        out += [scrub("\n\n".join(x for x in io.open(f, encoding="utf-8").read().strip().split("\n\n") if "\u0444\u0430\u0431\u0440\u0438\u043a" not in x.lower())) if os.path.isfile(f) else "(no file: %s)" % scrub(r[5]), ""]
    for base in (RES, JUDGE):
        io.open("%s/outcome-%s/questions-answers.md" % (base, letter), "w", encoding="utf-8", newline="\n").write("\n".join(out))
    print("outcome-%s: %d questions with answers" % (letter, n))
# row 11 (W-840CWD): quality-sample.txt per outcome, and framework/ beside the outcome folders
import zipfile, tempfile
def added_lines(w, head, f):
    if subprocess.run(["git", "-C", w, "cat-file", "-e", "%s:%s" % (head, f)], capture_output=True).returncode != 0:
        return None  # the file is new with the run: every test counts
    keep = set()
    for l in subprocess.run(["git", "-C", w, "diff", "-U0", head, "--", f], capture_output=True, text=True, encoding="utf-8").stdout.splitlines():
        m = re.match(r"@@ -\S+ \+(\d+)(?:,(\d+))? @@", l)
        if m:
            keep.update(range(int(m.group(1)), int(m.group(1)) + int(m.group(2) or 1)))
    return keep
for letter, (run, arm) in MAP.items():
    d = "%s/%s/%s" % (ROOT, run, arm)
    prep = json.load(io.open(d + "/prepare.json", encoding="utf-8"))
    w = prep["work"].replace("\\", "/"); head = prep["clones"]["test-automation-framework"]["head"]
    git = lambda *a: [x for x in subprocess.run(["git", "-C", w, *a], capture_output=True, text=True, encoding="utf-8").stdout.splitlines() if x]
    files = sorted(f for f in {*git("diff", "--name-only", head), *git("ls-files", "--others", "--exclude-standard")} if re.match(r"tests/.*\.spec\.ts$", f))
    places, old, listed, asis = {}, 0, {}, []
    if files:
        out = subprocess.run("npx playwright test %s --project=chromium --list" % " ".join(files), cwd=w, shell=True, capture_output=True, text=True, encoding="utf-8", errors="replace").stdout
        lines_of = {f: added_lines(w, head, f) for f in files}
        for l in out.splitlines():
            m = re.search(r"\[chromium\] \u203a (\S+?):(\d+):(\d+) \u203a (.*)", l)
            if not m:
                continue
            f = m.group(1).replace("\\", "/")
            f = f if f.startswith("tests/") else "tests/" + f.split("tests/", 1)[-1]
            listed.setdefault((f, int(m.group(2)), int(m.group(3))), []).append(m.group(4))
        # the runner may print lines of its compiled code, not of the file: the n-th place of a file is its n-th test call
        for f in files:
            mine = sorted(p for p in listed if p[0] == f)
            src = io.open("%s/%s" % (w, f), encoding="utf-8", errors="replace").read().splitlines()
            calls = [(i + 1, len(l) - len(l.lstrip()) + 1) for i, l in enumerate(src) if re.match(r"\s*test(\.(only|skip|fixme|fail|slow))?\(", l)]
            if len(calls) != len(mine):
                asis.append(f); calls = [(p[1], p[2]) for p in mine]
            for p, c in zip(mine, calls):
                if lines_of.get(f) is not None and c[0] not in lines_of[f]:
                    old += len(listed[p]); continue
                places[(f, c[0], c[1])] = listed[p]
    order = sorted(places); by_file = {}
    for p in order:
        by_file.setdefault(p[0], []).append(p)
    fs = sorted(by_file)
    if len(order) <= 20:
        pick = order
    elif len(fs) > 20:
        pick = [by_file[fs[i * len(fs) // 20]][0] for i in range(20)]
    else:
        first = [by_file[f][0] for f in fs]; others = [p for p in order if p not in first]; k = 20 - len(first)
        pick = sorted(first + [others[i * len(others) // k] for i in range(k)])
    if not order:
        body = ["none written"]
    else:
        body = ["code places the run wrote: %d in %d files (cases of one file:line:column are one place); in the sample: %d" % (len(order), len(fs), len(pick))]
        body += (["lines as the runner printed them, not the file's own, in: " + ", ".join(asis)] if asis else []) + [""]
        for p in pick:
            body.append(scrub("%s:%d:%d" % p))
            body += ["    " + scrub(x) for x in places[p]]
    for base in (RES, JUDGE):
        os.makedirs("%s/outcome-%s" % (base, letter), exist_ok=True)
        io.open("%s/outcome-%s/quality-sample.txt" % (base, letter), "w", encoding="utf-8", newline="\n").write("\n".join(body) + "\n")
    print("outcome-%s: sample %d of %d places in %d files; older than the run and left out: %d" % (letter, len(pick), len(order), len(fs), old))
run, arm = next(iter(MAP.values()))
prep = json.load(io.open("%s/%s/%s/prepare.json" % (ROOT, run, arm), encoding="utf-8"))
w = prep["work"].replace("\\", "/"); head = prep["clones"]["test-automation-framework"]["head"]
z = os.path.join(tempfile.mkdtemp(), "fw.zip")
subprocess.run(["git", "-C", w, "archive", "--format=zip", "-o", z, head], check=True)
with zipfile.ZipFile(z) as zf:
    names = [n for n in zf.namelist() if not n.startswith((".claude/", ".light-factory/")) and not n.endswith("/")]
    for n in names:
        dst = "%s/framework/%s" % (JUDGE, n); os.makedirs(os.path.dirname(dst), exist_ok=True)
        data = zf.read(n)
        if n.lower().endswith(TEXT):
            io.open(dst, "w", encoding="utf-8", newline="\n").write(scrub(data.decode("utf-8", errors="replace")))
        else:
            io.open(dst, "wb").write(data)
print("framework/: %d files of the commit before any run" % len(names))

left = []
WORD = re.compile(r"(?i)\bfactory\b|light.factory|thin\d*-(story|free|request)|pass\d+-(story|free|request)|mybooks-runs[/\\-]+run")
NUMBER = re.compile(r"%s(?:(?:%s)-\d|(?i:%s)-?\d|R\d+(?![A-Za-z0-9]))" % (HEAD, "|".join(IDS), "|".join(IDS[:9])))
for r, _, fs in os.walk(JUDGE):
    for f in fs:
        name = os.path.relpath(os.path.join(r, f), JUDGE).replace("\\", "/")
        text = io.open(os.path.join(r, f), encoding="utf-8", errors="replace").read() if f.lower().endswith(TEXT) else ""
        unread = name.startswith("outcome-") and not f.lower().endswith(TEXT + (".png", ".jpg", ".jpeg", ".webp", ".gif"))
        # a name the cuts would change differs from the texts that name it
        if unread or scrub(name) != name or any(x.search(t) for x in (WORD, NUMBER) for t in (name, text)):
            left.append(name + (" (not a text this script cuts: open it)" if unread else ""))
print("files still holding an arm word or a record number, or not cut:", len(left), *left, sep="\n")
raise SystemExit(1 if left else 0)
