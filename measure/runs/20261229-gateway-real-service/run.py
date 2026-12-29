# card: L-705ZSB
"""One session of claude -p over the gateway to a real service: the Lead, a scout and a builder, each on its own model.
Usage: python -B run.py <scratch folder> <chat_gateway.py> <upstream url> <name of the key's variable> <lead id> <scout id> <builder id>"""
import json, os, subprocess, sys, time
R, GW, URL, KEY, LEAD, SCOUT, BUILD = sys.argv[1:8]
keep = ("PATH", "SYSTEMROOT", "SYSTEMDRIVE", "COMSPEC", "PATHEXT", "TEMP", "TMP", "WINDIR", "PROGRAMFILES", "PROGRAMDATA")
base = {k: v for k, v in os.environ.items() if k.upper() in keep}
home = os.path.join(R, "home").replace("/", "\\")
base.update(HOME=home, USERPROFILE=home, APPDATA=home + "\\ad", LOCALAPPDATA=home + "\\lad", CLAUDE_CONFIG_DIR=home + "\\cfg",
            CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC="1", DISABLE_AUTOUPDATER="1", CLAUDE_CODE_GIT_BASH_PATH="C:\\Program Files\\Git\\bin\\bash.exe")
proj, glog = os.path.join(R, "proj"), os.path.join(R, "gw-%s.jsonl" % time.strftime("%H%M%S"))
agents = os.path.join(proj, ".claude", "agents")
open(os.path.join(proj, "fact.txt"), "w").write("The kennel holds 41 dogs.\n")
for name, tools, text, model in (("scout", "Read", "You read a file and answer in one line.", "haiku"), ("builder", "Read, Write", "You write the file you are asked for.", "sonnet")):
    open(os.path.join(agents, name + ".md"), "w").write("---\nname: %s\ndescription: %s\ntools: %s\nmodel: %s\n---\n%s\n" % (name, text, tools, model, text))
out = os.path.join(proj, "out.txt")
if os.path.exists(out): os.remove(out)
gw = subprocess.Popen([sys.executable, "-B", GW, "serve", "--port", "8994", "--upstream", URL, "--key-env", KEY, "--log", glog], env=dict(base, **{KEY: os.environ[KEY]}))
try:
    time.sleep(3)
    env = dict(base, ANTHROPIC_BASE_URL="http://127.0.0.1:8994", ANTHROPIC_AUTH_TOKEN="gateway-local", ANTHROPIC_DEFAULT_OPUS_MODEL=LEAD,
               ANTHROPIC_DEFAULT_HAIKU_MODEL=SCOUT, ANTHROPIC_DEFAULT_SONNET_MODEL=BUILD)
    task = ("Do two steps with the Agent tool, one after the other. 1: start the agent `scout` with the prompt: Read fact.txt in this folder and say how many dogs. "
            "2: start the agent `builder` with the prompt: Write the file out.txt in this folder, one line, the number of dogs that the scout named. Then say done.")
    t = time.time()
    r = subprocess.run([r"C:\Users\i_mas\.local\bin\claude.exe", "-p", task, "--model", "opus", "--allowedTools", "Agent,Task,Read,Write", "--max-turns", "12"],
                       env=env, cwd=proj, capture_output=True, text=True, encoding="utf-8", stdin=subprocess.DEVNULL, timeout=400)
    print("exit", r.returncode, "seconds", round(time.time() - t)); print((r.stdout + r.stderr)[:600])
    print("out.txt:", open(out).read().strip() if os.path.exists(out) else "absent")
finally:
    gw.kill()
rows = [json.loads(x) for x in open(glog, encoding="utf-8")]
for x in rows: print({k: x[k] for k in x if k in ("model", "served", "status", "stop", "in", "out", "usage", "error", "tools")} or list(x))
print("the key in the log:", sum(os.environ[KEY] in l for l in open(glog, encoding="utf-8")))
