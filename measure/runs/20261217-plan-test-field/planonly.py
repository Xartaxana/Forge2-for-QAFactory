#!/usr/bin/env python3
# card: L-497LOQ (N2.1 of spec 20261217-plan-test-field)
"""N2.1 of spec 20261217-plan-test-field: the factory planner alone on route-set requests.

planonly.py <out.json> <id> [<id> ...]
Per request: arm.py prepare (fresh run dir rs-<id>), `factory free start` in the work dir with the arm's env, wait until
the free_plan gate passes or returns twice (cap 600 s), read plan.json and the rows, stop the runner processes whose
cwd is the work dir. Never touches the key or seed answers.
"""
import json, os, signal, subprocess, sys, time, glob

REPO = "/home/user/Forge2-for-QAFactory"
SET = json.load(open(os.path.join(REPO, "measure/free-path/route-set/set.json")))["items"]


def env_base():
    e = dict(os.environ)
    for k in ("AWS_ACCESS_KEY_ID", "AWS_SECRET_" + "ACCESS_KEY", "CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_CODE_MESSAGING_SOCKET"):
        e.pop(k, None)
    e["ANTHROPIC_MODEL"] = "claude-sonnet-5-5"
    return e


def procs_in(work):
    out = []
    for p in glob.glob("/proc/[0-9]*"):
        try:
            if os.path.realpath(os.readlink(p + "/cwd")).startswith(work):
                out.append(int(p.split("/")[-1]))
        except OSError:
            pass
    return out


def one(item):
    rid = "rs-" + item["id"]
    run = subprocess.run([sys.executable, "-B", "measure/tools/arm.py", "prepare", "--project", "measure/free-path/U3/card-n7.yaml",
                          "--arm", "free+factory", "--run", rid, "--seed", "measure/free-path/U3/seed"],
                         cwd=REPO, env=env_base(), capture_output=True, text=True)
    if run.returncode:
        return {"id": item["id"], "error": "prepare: " + run.stdout[-300:] + run.stderr[-300:]}
    prep = json.load(open("/home/user/mybooks-runs/%s/free+factory/prepare.json" % rid))
    work = prep["work"]
    req = os.path.join(work, ".light-factory", "request.md")
    with open(req, "w", encoding="utf-8") as fh:
        fh.write(item["request"] + "\n")
    env = env_base()
    env.update(FACTORY_SAFE_COPY=work, FACTORY_TRUST_SHA256=prep.get("install_digest", ""), FACTORY_MODE="comparison")
    t0 = time.time()
    st = subprocess.run([".light-factory/factory/bin/linux-amd64/factory", "free", "start", "--request-file", ".light-factory/request.md"],
                        cwd=work, env=env, capture_output=True, text=True)
    row = {"id": item["id"], "label": item["route"], "start_exit": st.returncode, "start_tail": st.stdout[-200:]}
    gates, sessions = [], []
    rows_path = None
    while time.time() - t0 < 600:
        found = glob.glob(os.path.join(work, ".light-factory/free/r-*/stages.jsonl"))
        if found:
            rows_path = found[0]
            gates, sessions = [], []
            for l in open(rows_path):
                r = json.loads(l)
                if r.get("stage") == "free_plan" and r.get("kind") == "gate":
                    gates.append(r.get("problems"))
                if r.get("stage") == "free_plan" and r.get("kind") == "stage_session":
                    sessions.append((r["session"], float(r["cost"])))
                if r.get("kind") in ("dead_end",):
                    gates.append(["DEAD_END"])
            if gates and (not gates[-1] or len(gates) >= 2):
                break
        time.sleep(5)
    for pid in procs_in(work):
        try:
            os.kill(pid, signal.SIGTERM)
        except OSError:
            pass
    row["seconds"] = round(time.time() - t0)
    row["gates"] = gates
    cost = {}
    for s, c in sessions:
        cost[s] = max(cost.get(s, 0), c)
    row["plan_cost"] = round(sum(cost.values()), 3)
    if rows_path:
        try:
            p = json.load(open(os.path.join(os.path.dirname(rows_path), "plan.json")))
            row.update(route=p.get("route"), tests_product=p.get("tests_product", "ABSENT"),
                       executor_pages=p.get("executor_pages"),
                       groups=[c.get("pages") if isinstance(c, dict) else c for c in (p.get("checks") or [])])
        except (OSError, ValueError) as e:
            row["plan_error"] = str(e)
    return row


def main():
    out, ids = sys.argv[1], sys.argv[2:]
    items = [i for i in SET if i["id"] in ids]
    res = []
    for it in items:
        res.append(one(it))
        print(json.dumps(res[-1]), flush=True)
        json.dump(res, open(out, "w"), indent=1)


main()
