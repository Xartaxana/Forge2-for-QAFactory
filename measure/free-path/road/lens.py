#!/usr/bin/env python3
# card: L-467LOQ (a one-off probe of the free-request road spike)
"""Spike, version 4 of the free-request road: second testers, each with a fresh context and one craft page.

After a first tester's run, code (not the first tester) starts one second tester per page given. Each gets the
person's request, the first tester's results and ONE craft page whole, and makes that page's looks on the running
product where the results do not show them made. Nothing in the brief names a product, a feature or a defect.

  lens.py --from <arm dir of a finished run> --to <new arm dir> --repo <forge repo> --pages manual-pass deep-look ...

The finished run is copied, never changed; road traces of an earlier mock (.road/, CLAUDE.md) are removed from the
copy. Second testers run one after another on the one stand. Rows: <to>/lens/rows.jsonl, raw: <to>/lens/<page>.jsonl.
"""
import argparse
import importlib
import json
import os
import shutil
import subprocess
import sys
import time

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "tools"))
arm = importlib.import_module("arm")  # the card launch's own reading of the recorded harness (L-653CWD)

BRIEF = """You are a second tester on a task that another tester has just finished. You bring one way of looking, set out in one page of tested craft, and you look where the first tester's work does not show that look made.

## The request the first tester got (the person's words; its stand, its rules and its limits hold for you too)

%(request)s

## The first tester's results

`out/report.md`, `out/bugs/`, `out/evidence/` and `out/questions.md` in this folder. Read them first. Do not edit them.

## Your page of craft

%(page)s

## What you do

1. For this request, make the looks this page asks for on the running product yourself: each one the first tester's results do not show made, with evidence. A look the results already prove is not repeated.
2. What the page asks is performed, not answered: a line of the page counts only with what you did and what you saw.
3. Write `out/second/%(id)s.md`, one row per look: what you did, what you saw, the evidence file under `out/second/evidence/`, and what it is: a defect (with the expected behaviour and where the expectation comes from: a written requirement, plain logic, or what a person can perceive), a question for the product owner, or clean. A look that found nothing is one line naming what was tried. End with what you left unlooked and why.
4. Your final message: the new findings in plain words, each with its evidence file, or the words "nothing new" with what you tried.

You write nothing outside `out/second/`, change nothing in `../MyBooks`, and push nothing.
"""

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--from", dest="src", required=True)
    ap.add_argument("--to", required=True)
    ap.add_argument("--repo", required=True)
    ap.add_argument("--pages", nargs="+", required=True)
    ap.add_argument("--model", default="claude-sonnet-5-5")
    ap.add_argument("--brief", choices=["second", "stage", "stage-nolist", "stage-bare", "k", "k-second"], default="second",
                    help="stage: the stage mock's checker brief (stages.py CHECK) as its first checker, on the same finished work; "
                         "stage-nolist: the same without the list of unmade looks (its item 4); "
                         "stage-bare: the same without the task record pointer, earlier checkers, knowledge and time, the list kept; "
                         "k: the second tester's own brief made universal (results named by code from the work record, output in the task record); "
                         "k-second: k in the place of the second checker, the first checker's file kept and named as in the chain")
    a = ap.parse_args()
    prep = json.load(open(os.path.join(a.src, "prepare.json"), encoding="utf-8"))
    try:
        arm.recorded_argv(prep, prep["harness"])  # a gone install refuses here, before any file of this run
    except arm.Refuse as exc:
        print("refused: %s" % exc)
        return 2
    if not os.path.isdir(a.to):
        shutil.copytree(a.src, a.to, symlinks=True)
    work = os.path.join(a.to, os.path.basename(prep["work"]))
    shutil.rmtree(os.path.join(work, ".road"), ignore_errors=True)
    if os.path.isfile(os.path.join(work, "CLAUDE.md")) and ".road/road" in open(os.path.join(work, "CLAUDE.md"), encoding="utf-8").read():
        os.remove(os.path.join(work, "CLAUDE.md"))
    reset = os.path.join(a.to, "reset-stand.sh")
    request = open(os.path.join(a.src, "prompt.md"), encoding="utf-8").read()
    index = json.load(open(os.path.join(a.repo, "factory", "data", "craft-pages.yaml"), encoding="utf-8"))
    files = {p["id"]: p["file"] for p in index["pages"]}
    os.makedirs(os.path.join(a.to, "lens"), exist_ok=True)
    env = {k: v for k, v in os.environ.items() if k not in ("AWS_ACCESS_KEY_ID", "AWS_SECRET_" + "ACCESS_KEY", "CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_CODE_MESSAGING_SOCKET")}
    if a.brief != "second":
        sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
        import stages
        rows = json.load(open(os.path.join(a.repo, "measure", "free-path", "road", "knowledge.json"), encoding="utf-8"))
        knowledge = "\n".join("- " + k for k in rows) or "- nothing yet"
        if a.brief == "k-second":  # the first checker's file stays, the second checker's own is removed
            for name in ("2.md", "2.json"):
                if os.path.isfile(os.path.join(work, ".task", "checks", name)):
                    os.remove(os.path.join(work, ".task", "checks", name))
        else:
            shutil.rmtree(os.path.join(work, ".task", "checks"), ignore_errors=True)  # the position of the first checker
            os.makedirs(os.path.join(work, ".task", "checks"))
    for pid in a.pages:
        ids = pid.split("+")  # `a+b+c`: one second tester holding several pages (the page-count probe)
        page = "\n\n".join(("### Page %s\n\n" % x if len(ids) > 1 else "") + open(os.path.join(a.repo, files[x]), encoding="utf-8").read() for x in ids)
        pid = "_".join(ids)
        brief = BRIEF % {"request": request, "page": page, "id": pid}
        if a.brief != "second":
            check = stages.CHECK
            if a.brief == "stage-nolist":
                head, rest = check.split("\n4. Write `.task/checks/%(id)s.json`", 1)
                check = head + "%(takeover)s\nYour final message:" + rest.split("%(takeover)s\nYour final message:", 1)[1]
            if a.brief == "stage-bare":
                for cut in (", and the first tester's own account `.task/work.json`", ):
                    assert cut in check
                    check = check.replace(cut, "")
                for a0, a1 in (("\nCheckers before you:", "\n## What this project already knows"), ("## What this project already knows", "## Your pages of craft"),
                               ("## Time", "## What you do")):
                    h, r0 = check.split(a0, 1)
                    check = h + ("\n" if a0.startswith("\n") else "") + a1 + r0.split(a1, 1)[1]
            if a.brief in ("k", "k-second"):
                check = stages.CHECK_K
            results = stages.results_of(work)
            if a.brief == "k-second":
                results += " and the findings of the second tester before you, `.task/checks/1.md`"
            brief = check % {"results": results, "request": request, "page": page, "id": "2" if a.brief == "k-second" else "1", "knowledge": knowledge, "takeover": "",
                                    "minutes": stages.STAGE_MINUTES, "earlier": "none"}
        subprocess.run(["bash", reset], cwd=work, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, check=False)
        # a road arm's --settings points at the removed mock's hooks (r2-check: every second tester was blocked by them)
        argv = arm.recorded_argv(prep, [x for x in prep["harness"] if x != "--settings" and not str(x).endswith(".json")])
        argv += ["--model", a.model, "--mcp-config", prep["mcp_config"]]
        raw = os.path.join(a.to, "lens", pid + ".jsonl")
        t0 = time.time()
        with open(raw, "wb") as out:
            run = subprocess.run(argv, input=brief.encode("utf-8"), stdout=out, stderr=subprocess.PIPE, cwd=work, env=env, timeout=1800)
        row = {"page": pid, "brief": a.brief, "wall_s": round(time.time() - t0, 1), "exit": run.returncode, "brief_bytes": len(brief.encode("utf-8"))}
        for line in open(raw, encoding="utf-8", errors="replace"):
            try:
                d = json.loads(line)
            except ValueError:
                continue
            if d.get("type") == "result":
                row.update(result_s=round((d.get("duration_ms") or 0) / 1000, 1), turns=d.get("num_turns"), cost=d.get("total_cost_usd"),
                           final=(d.get("result") or "")[:1500])
        with open(os.path.join(a.to, "lens", "rows.jsonl"), "a", encoding="utf-8") as fh:
            fh.write(json.dumps(row, ensure_ascii=False) + "\n")
        print(json.dumps({k: v for k, v in row.items() if k != "final"}))
    return 0


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")  # a refusal names a path the console code page may not hold
    sys.exit(main())
