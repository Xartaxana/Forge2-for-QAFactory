# card: L-698CWD
# The fifth pass's copy: her words are read from `her word ...` in questions.md alone, and the stops' lines of this pass are cut.
# Usage: python -B judge_questions.py <results folder> <judge's folder> <letter>=<run>...   (from the repository root, after thin_outcomes3.py)
# thin_outcomes3.py leaves out every line of questions.md that a stop of the tool carries, and a story puts its product questions beside such a stop.
# This writes questions-answers.md of a story from the replies as sent: the product questions and corrections, without the stop, the keep and the standing word.
import io, re, sys
RES, JUDGE = sys.argv[1:3]
HEAD = ["# Questions this outcome asked, and the answers it was given", "",
        "`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.", ""]
DROP = re.compile(r"^(Yes, go on|With (that|these)[^:]*: Yes, go on|Question \d+ of the factory: keep)")
NUM = re.compile(r"\b(?:REQ|FND|CHK|SRC|ASM)-\d+(?:\.\d+)?\b(?:(?:, | and )(?:REQ|FND)-\d+)*")
for pair in sys.argv[3:]:
    letter, run = pair.split("=")
    out, n = list(HEAD), 0
    for l in io.open(RES + "/questions.md", encoding="utf-8"):
        c = [x.strip() for x in l.strip().strip("|").split("|")]
        if c[0] != run:
            continue
        f = c[5].split(" ")[0].strip("`")
        if f.startswith(("measure/mybooks/answers/factory-", "none")):
            continue
        body = [NUM.sub("", x).replace("- :", "-").replace("- , ", "- ").rstrip() for x in io.open(RES + "/" + f, encoding="utf-8").read().splitlines() if not DROP.match(x)]
        body = [re.sub(r"(Yes|yes), this is (what the story is about|the right set of checks)", "Yes, the list is right", re.sub(r"\bthe story\b", "the task", x)) for x in body]
        body = re.sub(r"\n{3,}", "\n\n", "\n".join(body)).strip()
        if not body:
            continue
        beside = [re.sub(r"\d+\. (What changed in your repository.*?keep or undo\.|Is this (what the story is about|the right set of checks)\?)", "", q) for q in c[3].split(" // ")]
        beside = [NUM.sub("", re.sub(r"^Beside it(: no other question\.|:|, a question of the report with no number of the factory's:)", "", q)).strip(" :") for q in beside]
        beside = [q for q in beside if q] + (["corrections the person made to the list of expectations"] if "corrections to the list" in io.open(RES + "/" + f, encoding="utf-8").read() else [])
        n += 1
        words = sorted(set(re.findall(r"(?:her word,?|agrees with her) `([\w-]+)\.md`", c[4])))
        out += ["## %d. %s" % (n, " / ".join(beside)),
                "who answered: " + ("HER WORD where the answer repeats these files of the answers table: " + ", ".join(w + ".md" for w in words) + "; the rest: operator" if words else "operator"), "", body, ""]
    for base in (RES, JUDGE):
        io.open("%s/outcome-%s/questions-answers.md" % (base, letter), "w", encoding="utf-8", newline="\n").write("\n".join(out))
    print("outcome-%s: %d groups of questions" % (letter, n))
