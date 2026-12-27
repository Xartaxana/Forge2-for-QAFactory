# card: L-646CWD
# Makes tests-both.txt in each outcome folder: every test's result on the two builds and, for a red one, the head of its error.
# A mechanical extract of tests-seeded.txt and tests-unseeded.txt, no judgment. Usage: python -B thin_tests_both.py (from the repository root)
import io, os, re
RES = "measure/runs/20261226-story-thin-3"; JUDGE = "C:/QAFactory/mybooks-judge-thin-3"
ANSI = re.compile("\x1b" + r"\[[0-9;]*m")
ROW = re.compile(r"^\s+(\S+)\s+(\d+) \[chromium\] \u203a (\S+:\d+:\d+) \u203a (.*?)(?: \([\d.]+m?s\))?\s*$")
HEAD = re.compile(r"^\s+(\d+)\) \[chromium\] \u203a (\S+:\d+:\d+) \u203a (.*?)\s*$")


def read(path):
    lines = [ANSI.sub("", l.rstrip("\n")) for l in io.open(path, encoding="utf-8", errors="replace")]
    status, order, errors, cur = {}, [], {}, None
    for l in lines:
        m = ROW.match(l)
        if m and m.group(1) != "-":
            key = (m.group(3).replace("\\", "/"), m.group(4).strip())
            n = sum(1 for k in order if k[:2] == key) + 1
            order.append(key + (n,)); status[key + (n,)] = "green" if m.group(1) in ("ok", "\u2713") else "red"; cur = None
            continue
        h = HEAD.match(l)
        if h:
            key = (h.group(2).replace("\\", "/"), h.group(3).strip())
            n = sum(1 for k in errors if k[:2] == key) + 1
            cur = key + (n,); errors[cur] = []
            continue
        if re.match(r"^\s+\d+ (failed|passed|flaky|skipped|did not run)", l):
            cur = None
        if cur is not None:
            if l.strip().startswith(("attachment #", "Error Context:")):
                cur = None
            elif l.strip() and len(errors[cur]) < 14:
                errors[cur].append(l.rstrip()[:220])
    return status, order, errors


for letter in "abcd":
    s, so, se = read("%s/outcome-%s/tests-seeded.txt" % (RES, letter)); u, uo, ue = read("%s/outcome-%s/tests-unseeded.txt" % (RES, letter))
    keys = list(so) + [k for k in uo if k not in s]
    out = ["# Every test of this outcome on the two builds (an extract of tests-seeded.txt and tests-unseeded.txt; the full outputs are beside this file)",
           "tests: %d; red on the seeded build: %d; red on the unseeded build: %d; red on both: %d" % (
               len(keys), sum(v == "red" for v in s.values()), sum(v == "red" for v in u.values()), sum(1 for k in keys if s.get(k) == "red" and u.get(k) == "red")),
           "", "| # | test | seeded | unseeded |", "|---|---|---|---|"]
    for i, k in enumerate(keys, 1):
        out.append("| %d | %s \u203a %s%s | %s | %s |" % (i, k[0], k[1], " (case %d)" % k[2] if k[2] > 1 else "", s.get(k, "not run"), u.get(k, "not run")))
    out += ["", "# The head of each error, by test number", ""]
    for i, k in enumerate(keys, 1):
        for name, st, er in (("seeded", s, se), ("unseeded", u, ue)):
            if st.get(k) == "red":
                same = name == "unseeded" and s.get(k) == "red" and er.get(k) and er.get(k) == se.get(k)
                out += ["## %d, %s build: %s \u203a %s" % (i, name, k[0], k[1])] + (["(the same lines as on the seeded build)"] if same else er.get(k) or ["(no error block found in the output)"]) + [""]
    text = "\n".join(out) + "\n"
    for base in (RES, JUDGE):
        io.open("%s/outcome-%s/tests-both.txt" % (base, letter), "w", encoding="utf-8", newline="\n").write(text)
    print("outcome-%s: %d tests, seeded red %d, unseeded red %d, both %d, error blocks %d + %d, %d bytes" % (
        letter, len(keys), sum(v == "red" for v in s.values()), sum(v == "red" for v in u.values()), sum(1 for k in keys if s.get(k) == "red" and u.get(k) == "red"), len(se), len(ue), len(text)))
