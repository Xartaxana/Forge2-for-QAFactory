# card: L-705ZSB
"""U1, U2: a session with no --model whose settings.json names an id with a slash; which ids reach the service. Usage: run.py <folder> <chat_gateway.py>"""
import json, os, subprocess, sys, time
R, GW = sys.argv[1:3]
keep = ("PATH", "SYSTEMROOT", "SYSTEMDRIVE", "COMSPEC", "PATHEXT", "TEMP", "TMP", "WINDIR", "PROGRAMFILES", "PROGRAMDATA")
base = {k: v for k, v in os.environ.items() if k.upper() in keep}
home = os.path.join(R, "home").replace("/", "\\")
base.update(HOME=home, USERPROFILE=home, APPDATA=home + "\\ad", LOCALAPPDATA=home + "\\lad", CLAUDE_CONFIG_DIR=home + "\\cfg", DISABLE_AUTOUPDATER="1",
            CLAUDE_CODE_GIT_BASH_PATH="C:\\Program Files\\Git\\bin\\bash.exe")
up, glog, proj = os.path.join(R, "up.jsonl"), os.path.join(R, "gw.jsonl"), os.path.join(R, "proj")
json.dump({"model": "svc-a/lead-1"}, open(os.path.join(proj, ".claude", "settings.json"), "w"))
stub = subprocess.Popen([sys.executable, "-B", os.path.join(R, "stub.py"), "8991", up])
gw = subprocess.Popen([sys.executable, "-B", GW, "serve", "--port", "8992", "--upstream", "http://127.0.0.1:8991/v1", "--key-env", "UPSTREAM_KEY", "--log", glog], env=dict(base, UPSTREAM_KEY="local-stand-in-0000"))
try:
    time.sleep(3)
    env = dict(base, ANTHROPIC_BASE_URL="http://127.0.0.1:8992", ANTHROPIC_AUTH_TOKEN="gateway-local")
    for name, extra, role in (("settings a slash id, scout an exact id", {}, "svc-b/small-1"), ("the same, no nonessential traffic", {"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "1"}, "svc-b/small-1"),
                              ("the same, haiku mapped", {"ANTHROPIC_DEFAULT_HAIKU_MODEL": "svc-b/small-1"}, "svc-b/small-1")):
        open(os.path.join(proj, ".claude", "agents", "scout.md"), "w").write("---\nname: scout\ndescription: looks\ntools: Read\nmodel: %s\n---\nYou look.\n" % role)
        n = sum(1 for _ in open(up)) if os.path.exists(up) else 0
        r = subprocess.run([r"C:\Users\i_mas\.local\bin\claude.exe", "-p", "GO-SPAWN please", "--allowedTools", "Agent,Task,Read"], env=dict(env, **extra), cwd=proj,
                           capture_output=True, text=True, encoding="utf-8", stdin=subprocess.DEVNULL, timeout=120)
        print("%-40s exit %d %r" % (name, r.returncode, (r.stdout + r.stderr)[:160]))
        for x in [json.loads(x) for x in open(up)][n:]: print("    upstream got", x)
finally:
    gw.kill(); stub.kill()
