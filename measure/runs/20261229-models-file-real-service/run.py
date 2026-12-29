# card: L-737ZSB
"""One session of claude -p over the gateway, its roles on two named services of forge/project/models.json; the forge's own role files.
Usage: run.py <scratch folder> <forge checkout> <port> <name=url=variable of the first service> <the same of the second> <lead id> <scout id> <builder id>
A second service that names the first one's variable gets a variable of its own with the same value."""
import json, os, shutil, subprocess, sys, time
R, FORGE, PORT, ONE, TWO, LEAD, SCOUT, BUILD = sys.argv[1:9]
keep = ("PATH", "SYSTEMROOT", "SYSTEMDRIVE", "COMSPEC", "PATHEXT", "TEMP", "TMP", "WINDIR", "PROGRAMFILES", "PROGRAMDATA")
base = {k: v for k, v in os.environ.items() if k.upper() in keep}
home, proj, glog = os.path.join(R, "home").replace("/", "\\"), os.path.join(R, "proj"), os.path.join(R, "gw-%s.jsonl" % time.strftime("%H%M%S"))
base.update(HOME=home, USERPROFILE=home, APPDATA=home + "\\ad", LOCALAPPDATA=home + "\\lad", CLAUDE_CONFIG_DIR=home + "\\cfg",
            CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC="1", DISABLE_AUTOUPDATER="1", CLAUDE_CODE_GIT_BASH_PATH="C:\\Program Files\\Git\\bin\\bash.exe")
shutil.rmtree(proj, ignore_errors=True)
os.makedirs(home, exist_ok=True)
for folder in (".claude/agents", ".codex"):
    shutil.copytree(os.path.join(FORGE, folder), os.path.join(proj, folder))
json.dump({"model": "opus"}, open(os.path.join(proj, ".claude", "settings.json"), "w"))
open(os.path.join(proj, "fact.txt"), "w").write("The kennel holds 41 dogs.\n")
rows = [x.split("=") for x in (ONE, TWO)]
keys = {rows[0][2]: os.environ[rows[0][2]]}
if rows[1][2] == rows[0][2]:
    rows[1][2] = "SECOND_" + rows[0][2]
    keys[rows[1][2]] = keys[rows[0][2]]
else:
    keys[rows[1][2]] = os.environ[rows[1][2]]
here = json.load(open(os.path.join(FORGE, "forge/project/models.json")))
here.update(in_use="api", services={n: {"upstream": u, "key_env": k} for n, u, k in rows},
            api=dict(lead=LEAD, architect=LEAD, critic=LEAD, designer=LEAD, builder=BUILD, scout=SCOUT))
os.makedirs(os.path.join(proj, "forge/project"))
json.dump(here, open(os.path.join(proj, "forge/project/models.json"), "w"), indent=2)
tool = lambda name, *a: [sys.executable, "-B", os.path.join(FORGE, "forge/tools", name), *a]
for word in ("apply", "check"):
    r = subprocess.run(tool("models.py", word, "--root", proj), capture_output=True, text=True); print("models.py", word, "exit", r.returncode); print(r.stdout + r.stderr)
gw = subprocess.Popen(tool("chat_gateway.py", "serve", "--port", PORT, "--models", proj, "--log", glog), env=dict(base, **keys))
try:
    subprocess.run(tool("chat_gateway.py", "ready", "--port", PORT), check=True)
    env = dict(base, ANTHROPIC_BASE_URL="http://127.0.0.1:" + PORT, ANTHROPIC_AUTH_TOKEN="gateway-local", ANTHROPIC_DEFAULT_HAIKU_MODEL=SCOUT)
    task = ("Do two steps with the Agent tool, one after the other. 1: start the agent `scout` with the prompt: Read fact.txt in this folder and say how many dogs. "
            "2: start the agent `builder` with the prompt: Write the file out.txt in this folder, one line, the number of dogs that the scout named. Then say done.")
    t = time.time()
    r = subprocess.run([os.path.expanduser("~/.local/bin/claude.exe"), "-p", task, "--allowedTools", "Agent,Task,Read,Write", "--max-turns", "12"],
                       env=env, cwd=proj, capture_output=True, text=True, encoding="utf-8", stdin=subprocess.DEVNULL, timeout=400)
    print("session exit", r.returncode, "seconds", round(time.time() - t)); print((r.stdout + r.stderr)[:600])
    out = os.path.join(proj, "out.txt")
    print("out.txt:", open(out).read().strip() if os.path.exists(out) else "absent")
finally:
    gw.kill()
lines = open(glog, encoding="utf-8").read().splitlines()
for x in map(json.loads, lines):
    if "model" in x: print({k: x[k] for k in ("model", "served", "status", "error", "tools_called") if k in x})
print("a key in the log:", sum(v in l for l in lines for v in keys.values()))
