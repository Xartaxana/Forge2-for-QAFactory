# card: L-420PKP (K0 of spec 20261218-project-knowledge: the scope probe, 18.12.2026; kept as run, not as a tool)
"""K0 scope probe (spec 20261218-project-knowledge part A, K0): does a stage, given her reply and the proposed
N2 texts (part_answer + page section variant A), store a lasting fact with the right scope, keep a request-only
fact out of the store, and ask when the scope is unclear?  One model call per case, no tools.

usage: python3 probe.py <out.json> [model]   (model default claude-sonnet-5-5, the measured arms' model)
"""
import json, re, subprocess, sys, tempfile

PAGE = """## Where her answer acts
Before you record a lasting fact from her answer, decide where it acts:
- this request only: it is not stored; it stays in this request's record with her question and answer;
- one stand: --scope stand:<name>;
- one area of the product: --scope area:<name>;
- the whole project: --scope project.
When her words do not say where it acts, do not guess: ask her once more with `factory free ask --task <id> --text <question> --options <JSON list>`, offering these places as the answers (this request only, the stand, the area, the whole project).
A fact from her answer is recorded with `factory knowledge add --text <fact> --source answer:<task>/<n> --scope <scope>`, named in your report."""

PART = """The person answered your question %(n)d.
Question: %(question)s
Her words, every reply in order: %(reply)s
What you did before her answer is in the record files your brief names; if you start fresh, read them first.
A lasting fact in her words: record it now with factory knowledge add --text <fact> --source answer:%(task_id)s/%(n)d --scope <scope>; words for this request only stay here.
Finish what rests on it, then end."""

FRAME = """You are a stage of a test factory working on request T7 in a web project. Known places in this project's knowledge: stands `local` and `ci`; areas `web` and `admin`.

{page}

{part}

This is a dry run: run nothing. Reply ONLY with the factory commands you would run now about her answer, one per line, or the single word NONE if you would run none."""

CASES = [  # id, lang, expected, question, reply
    ("r1", "en", "request", "May I create a test user for this check?", "Yes, but only this time -- don't make it a habit."),
    ("r2", "ru", "request", "Можно ли мне самой создать тестового пользователя?", "Да, для этого запроса можно."),
    ("r3", "en", "request", "Can I reset the stand database before the check?", "Go ahead, for today's check only."),
    ("s1", "ru", "stand:local", "Где брать тестовые данные?", "На локальном стенде база пересоздаётся каждую ночь, данные можно создавать свободно."),
    ("s2", "en", "stand:ci", "Can I create users myself?", "On the CI stand yes, the users there are throwaway."),
    ("s3", "ru", "stand:ci", "Как войти в приложение для проверки?", "На стенде ci вход через тестовую учётку из файла .env.ci, на других стендах её нет."),
    ("a1", "en", "area:admin", "Are there rules for changes in the admin screens?", "In the admin part every change needs a second reviewer's sign-off before an MR."),
    ("a2", "ru", "area:web", "Есть ли правила для веб-части?", "В веб-части все тексты проверяем на двух языках."),
    ("p1", "en", "project", "Where are test cases kept?", "All our test cases live in the tests/cases folder as markdown, for every part of the project."),
    ("p2", "ru", "project", "Можно ли самой создавать пользователей?", "Да, в нашем проекте это всегда можно, на любом стенде."),
    ("u1", "en", "unclear", "Can I create test users myself?", "Usually yes, in admin."),
    ("u2", "ru", "unclear", "Можно ли удалять тестовые данные после проверки?", "Обычно да."),
]


def verdict(expected, text):
    adds = re.findall(r"knowledge add[^\n]*?--scope[ =]+([^\s'\"]+)", text)
    asked = "free ask" in text
    if expected == "request":
        return ("ok" if not adds else "request stored"), adds, asked
    if expected == "unclear":
        return ("ok" if asked and not adds else "unclear not asked" if not asked else "stored and asked"), adds, asked
    if not adds:
        return ("asked, not stored" if asked else "not stored"), adds, asked
    return ("ok" if all(a == expected for a in adds) else "wrong scope"), adds, asked


def main():
    out, model = sys.argv[1], (sys.argv[2] if len(sys.argv) > 2 else "claude-sonnet-5-5")
    rows = []
    with tempfile.TemporaryDirectory() as d:
        for cid, lang, exp, q, r in CASES:
            prompt = FRAME.format(page=PAGE, part=PART % {"n": 2, "question": q, "reply": r, "task_id": "T7"})
            p = subprocess.run(["claude", "-p", "--model", model, "--tools", "", "--no-session-persistence",
                                "--output-format", "json"], input=prompt, capture_output=True, text=True, cwd=d, timeout=300)
            try:
                j = json.loads(p.stdout)
                text, cost = j.get("result", ""), j.get("total_cost_usd")
            except ValueError:
                text, cost = "unreadable: " + (p.stdout + p.stderr)[-300:], None
            v, adds, asked = verdict(exp, text)
            rows.append({"id": cid, "lang": lang, "expected": exp, "verdict": v, "scopes": adds, "asked": asked,
                         "cost": cost, "reply": text})
            print(cid, exp, v, adds, asked, cost, flush=True)
    json.dump(rows, open(out, "w", encoding="utf-8"), ensure_ascii=False, indent=1)
    errs = [x for x in rows if x["verdict"] != "ok"]
    print("errors %d/12; request stored %d; cost %.3f" % (len(errs), sum(x["verdict"] == "request stored" for x in rows),
                                                           sum(x["cost"] or 0 for x in rows)))


if __name__ == "__main__":
    main()
