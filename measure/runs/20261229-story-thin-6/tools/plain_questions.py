# card: L-698CWD
"""plain_questions.py <results folder> <judge's folder>: takes the words of a story's stops and the factory's own question out of questions-answers.md of every outcome."""
import io, re, sys
CUT = [(re.compile(r"(?m)^\**(?:Factory question \d+:|Вопрос фабрики № \d+:)\**\s*(?:keep|undo)\s*$"), ""),
       (re.compile(r"\**(?:Factory question )?\d+\.?\** What changed in your repository.*?keep or undo\.\s*"), ""),
       (re.compile(r"\s*(?:What changed in your repository.*?keep or undo\.)\s*"), " "),
       (re.compile(r"(?i)\**\d*\.?\**\s*Is this what the story is about\?[^.]*?\.\s*Beside it, the open questions:\s*"), ""),
       (re.compile(r"\bgo_on\.\s*"), ""), (re.compile(r"Yes, this is what the story is about\.\s*"), ""),
       (re.compile(r"\**The factory's list: is this what the story is about\?\**"), "The list of expectations:"),
       (re.compile(r"Yes, this is the right set of checks(, with one correction:|\.)"), lambda m: "One correction:" if "with" in m[1] else ""),
       (re.compile(r"Put the answers[^.]*?(?:check plan|testing)\."), "Go on."),
       (re.compile(r"\(\s*[,\s]*\)\s*"), "")]
for base in sys.argv[1:3]:
    for letter in "bcd":
        p = "%s/outcome-%s/questions-answers.md" % (base, letter)
        t = io.open(p, encoding="utf-8").read()
        for rx, to in CUT:
            t = rx.sub(to, t)
        io.open(p, "w", encoding="utf-8", newline="\n").write(re.sub(r"\n{3,}", "\n\n", t))
