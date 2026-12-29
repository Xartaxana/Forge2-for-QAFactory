# card: L-705ZSB
import json, os, subprocess, sys, time
R, GW = sys.argv[1], sys.argv[2]
keep = ("PATH", "SYSTEMROOT", "SYSTEMDRIVE", "COMSPEC", "PATHEXT", "TEMP", "TMP", "WINDIR", "PROGRAMFILES", "PROGRAMDATA")
base = {k: v for k, v in os.environ.items() if k.upper() in keep}
home = os.path.join(R, "home").replace("/", "\\")
base.update(HOME=home, USERPROFILE=home, APPDATA=home + "\\ad", LOCALAPPDATA=home + "\\lad", CLAUDE_CONFIG_DIR=home + "\\cfg",
            CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC="1", DISABLE_AUTOUPDATER="1", CLAUDE_CODE_GIT_BASH_PATH="C:\\Program Files\\Git\\bin\\bash.exe")
up, glog = os.path.join(R, "up.jsonl"), os.path.join(R, "gw.jsonl")
stub = subprocess.Popen([sys.executable, "-B", os.path.join(R, "stub.py"), "8991", up])
gw = subprocess.Popen([sys.executable, "-B", GW, "serve", "--port", "8992", "--upstream", "http://127.0.0.1:8991/v1", "--key-env", "UPSTREAM_KEY", "--log", glog],
                      env=dict(base, UPSTREAM_KEY="local-stand-in-0000"))
try:
    time.sleep(3)
    env = dict(base, ANTHROPIC_BASE_URL="http://127.0.0.1:8992", ANTHROPIC_AUTH_TOKEN="gateway-local")
    four = {"ANTHROPIC_DEFAULT_%s_MODEL" % k: "their-" + k.lower() for k in ("OPUS", "SONNET", "HAIKU", "FABLE")}
    for name, model, extra, role in (("four names, four ids; role haiku", "opus", four, "haiku"), ("four names, four ids; role sonnet", "opus", four, "sonnet"),
                                     ("role opus, session sonnet", "sonnet", four, "opus"), ("exact id in the role file", "their-lead", {}, "vendor-x/small-1"),
                                     ("exact id in the role file, names mapped", "opus", four, "vendor-x/small-1")):
        open(os.path.join(R, "proj", ".claude", "agents", "scout.md"), "w", encoding="utf-8").write("---\nname: scout\ndescription: looks\ntools: Read\nmodel: %s\n---\nYou look.\n" % role)
        n = sum(1 for _ in open(up)) if os.path.exists(up) else 0
        r = subprocess.run([r"C:\Users\i_mas\.local\bin\claude.exe", "-p", "GO-SPAWN please", "--model", model, "--allowedTools", "Agent,Task,Read"],
                           env=dict(env, **extra), cwd=os.path.join(R, "proj"), capture_output=True, text=True, encoding="utf-8", stdin=subprocess.DEVNULL, timeout=180)
        rows = [json.loads(x) for x in open(up)][n:] if os.path.exists(up) else []
        print("%-32s exit %d %r" % (name, r.returncode, (r.stdout + r.stderr)[:120]))
        for x in rows: print("    upstream got", x)
finally:
    gw.kill(); stub.kill()
