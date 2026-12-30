# card: S11-1 (amends C0-4: the thin node of `launch --task`, the run row, the fingerprint with rules_bundle)
"""The one arm launcher (C0-4); built now as the thin node role-seeded sets need (S11-1, draft t-2037 F4 (a)).

arm.py launch --task <folder> --spec <launch.json> --out <dir> [--dry-run]
  Runs the spec's harness command once, cwd = <folder>, stdin empty, and prints ONE run row (JSON) on stdout; --dry-run
  runs only the version command and prints the row with its fingerprint, no harness session (seeded.py's reuse check).
  The spec (written by seeded.py from measure/seeded/arms.yaml `launch`): command, version_command, text_key, models_key,
  model, role, run, arm, and the fingerprint parts tree, task, rules_bundle. Placeholders in a command: {model}, {role}, {effort} (launch.effort),
  {task} (the folder's task.md text), {role_file} (the folder's role file, mechanism B).
arm.py compare <run.json> <run.json> [--allow FIELD]...   exit 0 comparable, 1 refused naming the differing field
  (a fingerprint field, or `harness_exe_version` when both rows hold one; one row without it adds `; harness version unknown: <row>`, 0).
  Equal fingerprints: the `harness` lists of the prepare.json beside each row are read; different ones are refused (1), a side
  with none prints `comparable; tool list unknown: <row>` (0).
Run row: run, arm, mode (comparison), fingerprint, start, end, wall_s, tokens (per model), status (`measured |
unmeasured: <why>`). A key matching cost|usd|price is dropped before anything is written (C0-4 K2). Raw stdout ->
<out>/raw.txt, the agent's text -> <out>/out.txt, the row -> <out>/run.json (all under copies_root).
Exit 0 a row printed (measured or not), 2 refused: spec or folder absent or malformed (the caller records `unmeasured`).
A spec may also carry `env` (name -> template, `{env:NAME|default}` resolved here), `unset` (names stripped from the examinee's
environment) and `endpoint` (a 64-hex digest of the checked gateway, in the fingerprint), all three or none; the key is never in
a spec. run_cmd's env is None for the version and judge calls: the parent's environment less GIT_*, the effort names, SECRETISH and SESSION_KEYS (Savant gateway N2).
arm.py collect --spec <launch.json> --out <dir>
  Reads <dir>/run.json and <dir>/raw.txt of a launch and writes ONE row to <dir>/collected.json (also the last stdout line):
  run, arm, mode, fingerprint, start, end, wall_s, status (from run.json), tokens (per model {in, out, cache_read, cache_write,
  cache_write_1h} or `unmeasured: <why>`; the usage shape is the spec's `shape`, from arms.yaml, never a table here), harness_cost ({amount, currency} or unmeasured; a check, never the price), price (or
  from/to), currency, rate_rows, agree, label, finding (price.compute, at the run's start date), trace. Every unknown is
  `unmeasured: <why>`, never 0. Exit 2: run.json or the spec unreadable or of another run, nothing written. Draft t-9121 N1.
arm.py launch --prepared <arm dir> [--dry-run]; arm.py answer --prepared <arm dir> --answer-file <file>
  C0-4 launch from prepare.json (thin pass, t-10352PGG): the card's harness list (+ --effort, --model, --mcp-config) runs in the work
  clone, prompt on stdin, env = arm_env of the parent env less EFFORT_ENV (+ FACTORY_MODE for free+factory only); reset-stand.sh is
  written in the arm dir beside a copy of the stand script (and status-stand.sh for a stand with no root); raw stdout bytes kept in <arm dir>/harness/; one run row (turns, tokens, harness_cost, env_dropped, trace, leak,
  outside) in run.json; an unknown is `unmeasured: <why>`, never 0; leak: paths <list|none>; phrases <list|none> (card leak_roots, leak_phrases).
  prepare records `harness_exe` and `harness_exe_version` (copied to run.json); launch and answer start that file, refused (2) when it is gone.
  --dry-run prints command, cwd and env names only. A second launch of the arm dir is refused; answer resumes the session with the file.
arm.py prepare --project <project.yaml> --arm free|free+factory --run <id> [--seed <folder with patch.diff>] [--dry-run]
  C0-4 prepare, thin pass (plan 20261215 decision 6): clones every card source into <copies_root>/<run>/<arm>/<name>, writes
  prepare.json beside them; --dry-run prints the plan and makes nothing. Exit 0, or 2 refused (no clone left). The other five arms: refused.
  A free+factory card gives `knowledge_store` (a knowledge.yaml file, relative to the card's folder): copied whole to <work>/.light-factory/knowledge.yaml;
  `knowledge` rows are refused (absent or [] is fine). `factory_mode` (comparison | live, default comparison) is the
  FACTORY_MODE the arm's factory runs in: live for the onboarding card, whose questions an operator answers.
  `stand.script` ending .ps1 is run through powershell, any other through bash.
  `example_env` (a yaml file of files, secret_keys, host_keys, relative to the card's folder): the matching tracked files of every
  clone lose their passwords and remote hosts before the one commit (D-124CWD); counts in prepare.json `example_env`, never a value.
  A card field code does not read is refused; `commit` (a source's pinned head) is compared. A stand with no `root` names
  `stand.reset_action` (seed | reset) and `stand.precheck_expect` (strings its status must print, exit 0). `env` (name ->
  template) is the harness's, resolved at launch; `mcp_config: none` passes no MCP file and needs --strict-mcp-config.
arm.py recount --prepared <arm dir>   the run row again from the kept files; its `money` prices every transcript of the work dir.
  A usage key arm.py does not list keeps the price: `money.not_priced` names it, and a `usage keys not priced:` line precedes the row.
  A spec holding `prepare` (the record path) makes collect re-read the sources and name `trace: source changed`.
"""
import argparse
import datetime
import fnmatch
import hashlib
import json
import os
import posixpath
import re
import shlex
import shutil
import subprocess
import sys
import tempfile
import time
from pathlib import Path
from urllib.parse import urlsplit

FORGE = os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "forge")
sys.path.insert(0, os.path.join(FORGE, "tools"))
sys.path.append(os.path.join(FORGE, "hooks"))
import chat_gateway  # local_why reads is_local, the one local-URL test (R1, W-357)
from hio import io as HIO  # genv: the one environment for a git child

MODE = "comparison"
WINDOWS = os.name == "nt"  # t-10796IMT: the leak scan and the harness's own space read Windows paths here; a test sets it on any OS
ENV_REF = re.compile(r"\{env:([A-Za-z_][A-Za-z0-9_]*)(?:\|([^}]*))?\}")
ENV_NAME = re.compile(r"[A-Za-z_][A-Za-z0-9_]*")
CREDENTIAL = re.compile(r"key|token|secret|passw|credential|auth", re.I)
ENDPOINT_FIELDS = ("env", "unset", "key", "hello")
SPEC_FIELDS = ("command", "version_command", "text_key", "models_key", "model", "role", "run", "arm", "tree", "task",
               "rules_bundle")
MONEY = re.compile(r"cost|usd|price", re.I)
ROLE_FILE = ".claude/agents/%s.md"
MONEY_KEEP = ("harness_cost", "price", "from", "to", "currency", "rate_rows", "agree")  # the one allow-list of a collected row (INV-3)
RAW_CAP = 16 * 2**20  # B12's chunk size; the largest of 96 real raw.txt is 13389 bytes
MAX_MODELS = 8
RUN_KEYS = ("run", "arm", "mode", "fingerprint", "start", "end", "wall_s", "status")
START = re.compile(r"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z", re.ASCII)
SPEEDS = ("standard", "fast")
NOT_BUILT = "not built (thin pass)"
ENTRY_MARK = "(light-factory entry)"  # the end of the entry line register --print prints (measured 15.12.2026)
PKG = ".light-factory"
# plan decision 4 names these three; a wider regex dropped GIT_CONFIG_KEY_n and broke git (t-10350PGG review F1)
SECRETISH = ("GH_TOKEN", "GITHUB_TOKEN", "CLOUDSDK_AUTH_ACCESS_TOKEN")
# the session's other credentials on a cloud host; the road scripts drop them too (measure/free-path/road)
SESSION_KEYS = ("AWS_ACCESS_KEY_ID", "AWS_SECRET_" + "ACCESS_KEY", "CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_CODE_MESSAGING_SOCKET")
# the names that aim a git child at the caller's repository; GIT_CONFIG_* stay (t-10350PGG F1)
GIT_AIM = ("GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE", "GIT_PREFIX")
ENV_KEEP = ("FACTORY_MODE",)
EFFORT_ENV = ("CLAUDE_CODE_EFFORT_LEVEL", "CLAUDE_EFFORT")  # W-363: the --effort flag is the only effort source
FENCE, COMMON = "```text", "Project knowledge: verify observations"  # the cut of `knowledge list` (spec F4)
COMMAND_MARK = "(light-factory command)"  # the last line of the command block register --print prints (entry command spec N2)
BLOCK_OPEN, BLOCK_CLOSE = ">>> command file", "<<< command file"
CELLS = ("prompt", "package", "entry_line", "command", "skills", "knowledge", "path")
# spec 20261212-c04-new-arms-spec section 2; the two rows of the thin pass, the rest wait (plan decision 6)
# stand_as is a column of the table but no fingerprint cell: both thin-pass arms run on the stand row `free` (AR-1 default)
ARMS = {"free": {**dict(zip(CELLS, ("free", "none", "none", "none", "n/a", "none", "free"))), "stand_as": "free"},
        "free+factory": {**dict(zip(CELLS, ("free", "installed", "placed", "placed", "kept", "given", "free"))), "stand_as": "free"}}
# the one project card form (L-642CWD): CARD_FIELDS code reads, CARD_DATA is the operator's; any other field is refused
CARD_FIELDS = ("name", "sources", "work", "seed_target", "commit", "copies_root", "model", "profile", "harness", "mcp_config", "leak_roots",
               "leak_phrases", "prompt_template", "prompt_values", "answers_dir", "truth_version", "factory_mode", "factory",
               "knowledge_store", "knowledge", "stand", "env", "example_env", "command")
CARD_DATA = ("schema", "story", "truth", "arm_order", "forbidden_hosts", "machine_notes")
FIELD_DOORS = {"source": "write `sources: [{name, path}]` and `work`", "allowed_tools": "name the tools in `harness` after --allowedTools"}
STAND_FIELDS = ("script", "root", "reset_action", "precheck_expect")
RESET_ACTIONS = ("seed", "reset")
OWN_ENV = ("CLAUDE_CONFIG_DIR", "HOME", "USERPROFILE", "TEMP", "TMP", "TMPDIR")  # the harness's own space is read from these
TRACE = "unchecked: no prepare record (C0-4 prepare owes the source re-read, after C0-2/C0-3)"
ABSENT = object()
# the harness usage shape is DATA (measure/seeded/arms.yaml `shapes`, copied into the spec by seeded.py, D-20 Q3 (b));
# SHAPE_FORMS: per field its JSON type, its inner predicate and the words of the refusal; the one table seeded.py's load_arms and
# read_spec both check through shape_why
def strings(v):
    return all(type(x) is str for x in v)


def path_of(v):
    # an empty path makes at_path return the whole raw document (t-9141 review r2 N1); an empty step names no key
    return isinstance(v, list) and bool(v) and all(type(x) is str and x for x in v)


def shown(v, form=repr):
    """A harness value inside an `unmeasured:` text (AR-27, review r2 "similar:"): a dict or a list by its type only, never
    its body (money keys, the agent's result text); a scalar cut at 60 characters."""
    if isinstance(v, (dict, list)):
        return "<%s>" % type(v).__name__
    s = form(v)
    return s if len(s) <= 60 else s[:57] + "..."


def token_map(v):
    import price
    return strings(v.values()) and sorted(v.values()) == sorted(price.KINDS)


def run_expect(v):
    return all(isinstance(x, list) and len(x) == 2 and path_of(x[0])
               and isinstance(x[1], (str, int, float, type(None))) for x in v)


SHAPE_FORMS = {
    "map": (dict, token_map, "a map onto the five token names, each once"), "cache_total": (str, lambda v: True, ""),
    "zero": (list, strings, "a list of strings"), "info": (list, strings, "a list of strings"),
    "money": (list, lambda v: len(v) == 2 and strings(v), "a list of two strings"),
    "expect": (dict, lambda v: all(x is None or type(x) is str for x in v.values()), "a map of strings or null"),
    "run_expect": (list, run_expect, "a list of [path (a non-empty list of non-empty strings), scalar or null]"),
    "cost_key": (str, lambda v: True, ""), "cost_currency": (str, lambda v: True, ""),
    "speed_path": (list, path_of, "a non-empty list of non-empty strings")}
# (bad(value, limit), text); the limit is price.MAX_TOKENS, one source (finding 5)
COUNT_CHECKS = ((lambda v, n: type(v) is not int, "is not a whole number"), (lambda v, n: v < 0, "is negative"),
                (lambda v, n: v > n, "is over {n}"))


class Refuse(Exception):
    """The spec cannot be launched: exit 2, no row."""


def now():
    return datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def sha(data):
    return hashlib.sha256(data).hexdigest()


def drop_money(value, keep=()):
    """C0-4 K2: a key matching cost|usd|price never reaches a written row, at any depth. `keep` exempts exact names of the
    TOP level only (a key wrongly kept is worse than one wrongly dropped, INV-3); the default is the launch behaviour."""
    if isinstance(value, dict):
        return {k: drop_money(v) for k, v in value.items() if k in keep or not MONEY.search(str(k))}
    if isinstance(value, list):  # a usage nested in a list leaked costUSD into runs.jsonl (t-9141 finding 2)
        return [drop_money(v) for v in value]
    return value


def strict_loads(text):
    """The ONE strict JSON form (L-62), ratchets' own: a duplicate key, NaN and Infinity are ValueError, as is a BOM (the bytes are decoded as plain UTF-8)."""
    import price
    return json.loads(text, object_pairs_hook=price.ratchets.one_object, parse_constant=price.ratchets.no_constant)


class Unreadable(Exception):
    """A document that cannot be read: `kind` (absent, unreadable, empty, broken), `why` (the short refusal text) and `detail`
    (the strict reader's own text, line and column kept) for the data files' message (t-9141 finding 4)."""

    def __init__(self, kind, why, detail=None):
        super().__init__(why)
        self.kind, self.why, self.detail = kind, why, detail or why


def parsed(data):
    try:
        doc = strict_loads(data.decode("utf-8"))
    except UnicodeDecodeError:
        raise Unreadable("broken", "not UTF-8")
    except (ValueError, RecursionError) as exc:
        raise Unreadable("broken", "not JSON (%s)" % type(exc).__name__, str(exc)[:120])
    if not isinstance(doc, dict):
        raise Unreadable("broken", "not one JSON object")
    return doc


def read_strict(path):
    """The ONE strict reader of launch.json, run.json, raw.txt and (through seeded.py) the data files: the dict, or Unreadable
    (INV-7: no input gives a traceback)."""
    if not os.path.isfile(path):
        raise Unreadable("absent", "absent")
    try:
        with open(path, "rb") as fh:
            data = fh.read(RAW_CAP + 1)
    except OSError as exc:
        raise Unreadable("unreadable", "unreadable (%s)" % type(exc).__name__)
    if not data.strip():
        raise Unreadable("empty", "empty")
    if len(data) > RAW_CAP:
        raise Unreadable("broken", "over %d bytes" % RAW_CAP)
    return parsed(data)


def read_doc(path):
    """(dict, None) or (None, why): read_strict for the callers that print the short why."""
    try:
        return read_strict(path), None
    except Unreadable as exc:
        return None, exc.why


def load_json(path, what):
    doc, why = read_doc(path)
    if why:
        raise Refuse("%s %s: %s" % (what, path, why))
    return doc


def read_spec(path):
    spec = load_json(path, "spec")
    missing = [f for f in SPEC_FIELDS if f not in spec]
    if missing:
        raise Refuse("spec %s: no %s" % (path, missing[0]))
    if "shape" in spec:  # a spec with none is an old launch.json or a hand call: collect says unmeasured, never refuses
        why = shape_why(spec["shape"])
        if why:
            raise Refuse("spec %s: shape %s" % (path, why))
    why = endpoint_spec_why(spec)
    if why:
        raise Refuse("spec %s: %s" % (path, why))
    return spec


def endpoint_spec_why(spec):
    found = [f for f in ("env", "unset", "endpoint") if f in spec]
    if not found:
        return None
    if len(found) != 3:
        return "env, unset and endpoint come together"
    if not (type(spec["endpoint"]) is str and re.fullmatch(r"[0-9a-f]{64}", spec["endpoint"])):
        return "endpoint is not 64 lowercase hex"
    return env_why(spec["env"], spec["unset"])


def resolve(template):
    """A template with `{env:NAME|default}` references resolved, or None: a name unset or empty with no default, or a brace
    left over (no closing brace, the old `{config_dir}`: it became the drive root, D-16 I). Today's projects_dir rules."""
    if any(not (os.environ.get(n) or d) for n, d in ENV_REF.findall(template)):
        return None
    done = ENV_REF.sub(lambda m: os.environ.get(m.group(1)) or os.path.expanduser(m.group(2)), template)
    return None if re.search(r"[{}]", done) else done


def env_why(env, unset):
    """None, or the tail of a refusal: env a non-empty NAME -> str map, no reference to a credential variable (the key goes to
    the gateway only), unset a list of NAMEs."""
    if not (isinstance(env, dict) and env and all(type(n) is str and ENV_NAME.fullmatch(n) and type(v) is str for n, v in env.items())):
        return "env must be a non-empty map of NAME to text"
    for name, value in env.items():
        why = credential_why("env %s" % name, value)
        if why:
            return why
    if not (isinstance(unset, list) and all(type(n) is str and ENV_NAME.fullmatch(n) for n in unset)):
        return "unset must be a list of NAMEs"
    return None


def credential_why(label, template):
    """The ONE credential-reference test, run over every template of a row (env values and hello, t-9265 F2)."""
    for ref, _ in ENV_REF.findall(template):
        if CREDENTIAL.search(ref):
            return "%s: {env:%s} names a credential; the key goes to the gateway only" % (label, ref)
    return None


SCHEME = re.compile(r"[A-Za-z][A-Za-z0-9+.-]+:")  # 2+ chars: `C:/path` is a drive, not a scheme
C0_SPACE = "".join(map(chr, range(0x21)))  # WHATWG URL: C0 controls and space, stripped at both ends


def local_why(label, value):
    """A value Node reads as a URL must be a plain http://127.0.0.1:<port>[/path]; the value is not printed (it may hold a
    secret). The scheme is read as Node's WHATWG parser reads it, after stripping C0/space and removing tab/CR/LF, so
    ` https://x` and `ht\\ttps://x` are URLs too (t-9268 N1); the host test is chat_gateway.is_local (W-357, no URL regex)."""
    cleaned = re.sub(r"[\t\n\r]", "", value.strip(C0_SPACE))
    if not SCHEME.match(cleaned):
        return None
    try:
        parts = urlsplit(value)
        plain = (cleaned == value and value.startswith("http://") and chat_gateway.is_local(value)
                 and parts.port is not None and 1 <= parts.port <= 65535 and "?" not in value and "#" not in value)
    except ValueError:  # a port out of range or a bad [host]
        plain = False
    if plain:
        return None
    return "%s is not an http URL on 127.0.0.1 (http://127.0.0.1:<port>[/path]; no `\\`, `@`, `?`, `#`, leading or trailing space or control, tab or newline)" % label


def endpoint_why(row):
    """The tail of a refusal for one launch.endpoints row, or None: exactly env, unset, key, hello."""
    if not isinstance(row, dict):
        return "is not an object"
    for field in ENDPOINT_FIELDS:
        if field not in row:
            return "missing field %s" % field
    unknown = sorted(set(row) - set(ENDPOINT_FIELDS))
    if unknown:
        return "unknown field %s" % unknown[0]
    if type(row["hello"]) is not str:
        return "field hello must be a str"
    why = env_why(row["env"], row["unset"]) or credential_why("hello", row["hello"])
    if why:
        return why
    key = row["key"]
    return None if type(key) is str and key in row["unset"] else "key %s is not in unset" % shown(key, str)


def child_env(spec):
    """(env, None) for the examinee's process, (None, None) without `env`, (None, why) when a value does not resolve or is not
    local. The parent's environment less GIT_* and the `unset` names (case-insensitive) plus the resolved values."""
    if "env" not in spec:
        return None, None
    values = {}
    for name, template in spec["env"].items():
        value = resolve(template)
        if value is None:
            return None, "env %s does not resolve" % name
        why = local_why("env %s" % name, value)
        if why:
            return None, why
        values[name] = value
    gone = {n.upper() for n in spec["unset"]}
    return {**{k: v for k, v in HIO.genv().items() if k.upper() not in gone}, **values}, None


def shape_why(shape):
    """The ONE check of a usage shape, for read_spec and seeded.py's load_arms: None, or the tail of the refusal ("has no X",
    "field X must be ..."). Outer type and inner form of every field, so no shape reaches collect that crashes it (INV-7)."""
    if not isinstance(shape, dict):
        return "is not an object"
    unknown = sorted(set(shape) - set(SHAPE_FORMS))
    if unknown:
        return "has unknown field %s" % unknown[0]
    for field, (kind, inner, form) in SHAPE_FORMS.items():
        if field not in shape:
            return "has no %s" % field
        if not isinstance(shape[field], kind):
            return "field %s must be a %s" % (field, kind.__name__)
        if not inner(shape[field]):
            return "field %s must be %s" % (field, form)
    return None


def task_text(folder):
    try:
        with open(os.path.join(folder, "task.md"), encoding="utf-8") as fh:
            return fh.read()
    except (OSError, ValueError):
        return ""


def fill(argv, spec, folder):
    """The placeholders of a command row; {task} carries task.md whole (the E0 row runs with no tools, so the prompt is
    the task; Windows refuses a command line over ~32 KB, which run_cmd reports as a harness that cannot start)."""
    if any("{effort}" in a for a in argv) and not (isinstance(spec.get("effort"), str) and spec["effort"].strip()):
        # W-363: compared models run at one effort; a missing key never falls back to the harness default (02.12 ran with none)
        raise Refuse("a command names {effort} but the spec has no non-empty string `effort` (arms.yaml launch)")
    values = {"{effort}": spec.get("effort"), "{model}": spec["model"], "{role}": spec["role"], "{task}": task_text(folder),
              "{role_file}": os.path.join(folder, ROLE_FILE % spec["role"])}
    return [re.sub(r"\{effort\}|\{model\}|\{role\}|\{task\}|\{role_file\}", lambda m: values[m.group(0)], a) for a in argv]


def session_env(env):
    """env less EFFORT_ENV (an override would change a run the fingerprint calls equal) and SECRETISH + SESSION_KEYS (the session's credentials:
    an examinee has the Read tool), in any case (Windows folds names). Every other name stays, a sign-in variable too."""
    return {k: v for k, v in env.items() if k.upper() not in EFFORT_ENV + SECRETISH + SESSION_KEYS}


def effort_why(launch):
    """None, or the tail of a refusal for the one effort of arms.yaml `launch`: a known level of a list of clean levels."""
    if not isinstance(launch, dict):
        return "launch is not a map"
    levels, effort = launch.get("effort_levels"), launch.get("effort")
    if not (isinstance(levels, list) and levels and all(isinstance(x, str) and x.strip() and x == x.strip() for x in levels)):
        return "effort_levels must be a non-empty list of non-empty strings"
    if not (isinstance(effort, str) and effort in levels):
        return "effort %r is not one of effort_levels %s" % (effort, levels)
    return None


def run_cmd(argv, cwd, env=None):
    """(exit code, stdout text), or (None, why) when the process cannot start. env None: the parent's less GIT_*, the effort names, SECRETISH and SESSION_KEYS (version, judge, an arm with no `env`)."""
    try:
        env = session_env(HIO.genv() if env is None else env)
        done = subprocess.run(argv, cwd=cwd, capture_output=True, stdin=subprocess.DEVNULL, env=env)
    except OSError as exc:
        return None, "cannot start (%s)" % (exc.strerror or type(exc).__name__)
    return done.returncode, done.stdout.decode("utf-8", "replace")


def version_line(argv, cwd):
    """The first line a version command prints; "" when it fails."""
    code, out = run_cmd(argv, cwd)
    return out.strip().splitlines()[0] if code == 0 and out.strip() else ""


def harness_version(spec, cwd):
    """The version line; "" when the command fails (an unknown harness never fingerprints as equal to another)."""
    return version_line(fill(spec["version_command"], spec, cwd), cwd)


def fingerprint(spec, harness):
    """C0-4's fingerprint as named fields, so compare names the one that differs; S11-1 adds rules_bundle (I1)."""
    launch = sha(json.dumps([spec["command"], spec["text_key"], spec["models_key"]], sort_keys=True).encode("utf-8"))
    found = {"mode": MODE, "model": spec["model"], "harness": harness, "launch": launch, "tree": spec["tree"],
             "task": spec["task"], "rules_bundle": spec["rules_bundle"],
             "effort": spec.get("effort")}  # W-363: a run at another effort (or an old row with none) never compares equal
    if "endpoint" in spec:  # the gateway digest: a changed gateway or provider ends reuse of earlier runs
        found["endpoint"] = spec["endpoint"]
    return found


def compare(a, b, allow=()):
    """None when the two fingerprints are equal in every field outside allow, else the first differing field (sorted)."""
    for field in sorted(set(a) | set(b)):
        # an old row has no `command` cell: it reads `none`, as arm free's does (entry command spec N5, section 4)
        miss = "none" if field == "command" else None
        if field not in allow and a.get(field, miss) != b.get(field, miss):
            return field
    return None


def doc_of(out):
    try:
        doc = json.loads(out)
    except (ValueError, RecursionError):  # a deeply nested line is unreadable, never a traceback after a paid run
        return None
    return doc if isinstance(doc, dict) else None


def model_status(spec, models):
    """S11-1 edge: the model the harness reports must be the row's one id, else `unmeasured: model` (none reported too)."""
    reported = sorted(models) if isinstance(models, dict) else []
    if reported != [spec["model"]]:
        # the joined ids are cut as one text: sub-agents can report many models (AR-27, review r3 R1)
        return "unmeasured: model (row %s, reported %s)" % (spec["model"], shown(", ".join(reported) or "none", str))
    return "measured"


def from_json(spec, out):
    doc = doc_of(out)
    text = None if doc is None else doc.get(spec["text_key"])
    if not isinstance(text, str):
        return "unmeasured: no `%s` text in the output" % spec["text_key"], "", {}
    models = doc.get(spec["models_key"])
    return model_status(spec, models), text, drop_money(models if isinstance(models, dict) else {})


def outcome(spec, code, out):
    """(status, agent text, tokens). Every launch failure is `unmeasured: <why>`: an unmeasured run never scores."""
    if code is None:
        return "unmeasured: harness %s" % out, "", {}
    if code != 0:
        return "unmeasured: harness exit %d" % code, "", {}
    if not out.strip():
        return "unmeasured: no output", "", {}
    return from_json(spec, out)


def write(out_dir, name, text):
    os.makedirs(out_dir, exist_ok=True)
    with open(os.path.join(out_dir, name), "w", encoding="utf-8", newline="\n") as fh:
        fh.write(text)


def session(spec, cwd, out_dir, env=None):
    start, t0 = now(), time.monotonic()
    code, out = run_cmd(fill(spec["command"], spec, cwd), cwd, env)
    wall = round(time.monotonic() - t0, 3)
    status, text, tokens = outcome(spec, code, out)
    write(out_dir, "raw.txt", out)
    write(out_dir, "out.txt", text)
    return {"start": start, "end": now(), "wall_s": wall, "tokens": tokens, "status": status}


def emit(row, out_dir=None):
    if out_dir:
        write(out_dir, "run.json", json.dumps(row, indent=1) + "\n")
    names = (row.get("money") or {}).get("not_priced")
    if names:  # before the row, which stays the last line
        print("usage keys not priced: %s" % ", ".join(names))
    print(json.dumps(row))
    return 0


def launch(a):
    spec = read_spec(a.spec)
    if not os.path.isdir(a.task):
        raise Refuse("task folder %s: absent" % a.task)
    harness = harness_version(spec, a.task)
    row = {"run": spec["run"], "arm": spec["arm"], "mode": MODE, "fingerprint": fingerprint(spec, harness)}
    if a.dry_run:
        return emit(row)
    env, why = child_env(spec)  # a refused env: no session, no `start` (collect says "no harness session")
    if not harness:
        row["status"] = "unmeasured: harness version unknown"
    elif why:
        row["status"] = "unmeasured: " + why
    else:
        row.update(session(spec, a.task, a.out, env))
    return emit(row, a.out)


def fingerprint_of(path):
    row = load_json(path, "run row")
    found = row.get("fingerprint")
    if not isinstance(found, dict):
        raise Refuse("run row %s: no fingerprint" % path)
    return found


def key_why(m, u, shape):
    """Rule 5, first checks: an unknown usage key (any money-looking key outside `money` too), then a missing mapped key."""
    known = {*shape["map"], shape["cache_total"], *shape["zero"], *shape["info"], *shape["money"], *shape["expect"]}
    bad = [k for k in u if k not in known]
    if bad:
        return "unknown usage key %s of %s" % (shown(bad[0], str), shown(m, str))
    gone = [k for k in shape["map"] if k not in u]
    return "no %s for %s" % (gone[0], m) if gone else None


def count_why(m, u, shape):
    """Rule 5, counts: whole number, then sign, then size, over every count in turn; then the cache total against 5m + 1h."""
    import price
    counts = {k: u[k] for k in (*shape["map"], shape["cache_total"]) if k in u}
    for bad, text in COUNT_CHECKS:
        for k, v in counts.items():
            if bad(v, price.MAX_TOKENS):
                return "%s of %s %s" % (k, m, text.format(n=price.MAX_TOKENS))
    named = {name: u[k] for k, name in shape["map"].items()}
    total = u.get(shape["cache_total"])
    if total is not None and total != named["cache_write"] + named["cache_write_1h"]:
        return "cache write total %s of %s is not 5m %s + 1h %s" % (total, m, named["cache_write"], named["cache_write_1h"])
    return None


def expect_why(m, u, shape):
    for k, want in shape["expect"].items():
        want = m if want is None else want
        if u.get(k) != want:
            return "%s of %s is %s, expected %s" % (k, m, shown(u.get(k), str), want)
    return None


def usage_tokens(m, u, shape):
    """One model's normalised tokens, or `unmeasured: <why>` for the FIRST failing check."""
    if not isinstance(u, dict):
        return "unmeasured: usage of %s is not an object" % m
    why = key_why(m, u, shape) or count_why(m, u, shape) or expect_why(m, u, shape)
    return "unmeasured: " + why if why else {name: u[k] for k, name in shape["map"].items()}


def token_field(doc, models_key, shape):
    models = doc.get(models_key)
    if not isinstance(models, dict):
        return "unmeasured: no %s object in raw.txt" % models_key
    if len(models) > MAX_MODELS:
        return "unmeasured: %d models over %d" % (len(models), MAX_MODELS)
    return {m: usage_tokens(m, u, shape) for m, u in models.items()}


def cost_field(doc, models_key, shape):
    """Rule 6: the harness figure, a check and never the price; read whatever the status, never 0 by default."""
    import price
    key, v = shape["cost_key"], doc.get(shape["cost_key"], ABSENT)
    if v is ABSENT:
        return "unmeasured: no %s in raw.txt" % key
    if not price.figure(v):
        return "unmeasured: %s %s is not a finite number" % (key, shown(v))
    if v < 0:
        return "unmeasured: %s is negative" % key
    models = doc.get(models_key)
    for m, u in models.items() if isinstance(models, dict) else ():
        if isinstance(u, dict) and u.get(shape["money"][1], "list") != "list":
            return "unmeasured: cost basis %s of %s, not list" % (shown(u[shape["money"][1]], str), m)
    return {"amount": v, "currency": shape["cost_currency"]}


def at_path(doc, path):
    for p in path:
        if not isinstance(doc, dict) or p not in doc:
            return ABSENT
        doc = doc[p]
    return doc


def run_why(spec, run, doc, tokens):
    """Rule 7 (a)-(d): the run's own state, the models, the tokens, the start date."""
    if run.get("status") != "measured":
        return "unmeasured: run unmeasured"
    status = model_status(spec, doc.get(spec["models_key"]))
    if status != "measured":
        return status
    money = [m for m in sorted(doc[spec["models_key"]]) if MONEY.search(m)]  # rule 9 would drop its tokens and rate row: a price nobody can recompute
    if money:
        return "unmeasured: model id %s matches cost|usd|price" % shown(money[0], str)
    bad = [tokens] if isinstance(tokens, str) else [t for t in tokens.values() if isinstance(t, str)]
    if bad:
        return "unmeasured: tokens: " + bad[0][len("unmeasured: "):]
    import price
    start = run["start"]
    if not (isinstance(start, str) and START.fullmatch(start) and price.day(start[:10])):  # 2026-02-30 is the run's own bad date, not the rates'
        return "unmeasured: no run start date (start %s)" % shown(start)
    return None


def run_expect_why(doc, rows):
    """Why the first [path, value] row of `run_expect` does not hold in doc, or None: the one reading of those rows."""
    for path, want in rows:
        v = at_path(doc, path)
        if v is ABSENT:
            return "%s absent" % ".".join(path)
        if type(v) is not type(want) or v != want:  # type-exact: 0.0, False and "0" are not 0
            return "%s %s has no rate row" % (".".join(path), shown(v))
    return None


def dimension_why(doc, shape):
    """Rule 7 (e)-(f): tier, geo, credit and fast mode are dimensions no rate row carries; only the measured values price."""
    why = run_expect_why(doc, shape["run_expect"])
    if why:
        return "unmeasured: " + why
    speed = at_path(doc, shape["speed_path"])
    return None if speed in SPEEDS else "unmeasured: speed %s not reported" % shown(None if speed is ABSENT else speed)


def rate_why(doc, models_key, speed, tokens, shape, rates):
    """Rule 7 (g)-(h): no per-call usage exists, so a tiered model is never priced at its base tier; web searches have no rate."""
    import price
    for m in tokens:
        if price.bucket(m, speed, price.MAX_TOKENS, rates) != price.bucket(m, speed, 0, rates):
            return "unmeasured: no per-call usage for tiered model %s" % m
    for m, k in ((m, k) for m in tokens for k in shape["zero"]):
        v = doc[models_key][m].get(k, ABSENT)
        if v is ABSENT:  # an absent count is not 0 (AR-27/AR-28)
            return "unmeasured: no %s for %s" % (k, m)
        if not (type(v) is int and v == 0):
            return "unmeasured: %s %s of %s have no rate row" % (shown(v, str), k, m)
    return None


def price_fields(spec, run, doc, shape, tokens, cost, rates):
    """Rule 7: the first matching line wins; the date is the run's own start, never today's (INV-2)."""
    import price
    mk, speed = spec["models_key"], at_path(doc, shape["speed_path"])
    try:
        why = run_why(spec, run, doc, tokens) or dimension_why(doc, shape) or rate_why(doc, mk, speed, tokens, shape, rates)
        if why:
            return {"price": why}
        at = run["start"][:10]
        res = price.compute({price.bucket(m, speed, 0, rates): t for m, t in tokens.items()}, cost if isinstance(cost, dict) else None, at, rates)
    except price.ratchets.Refuse as exc:
        return {"price": "unmeasured: rates refused (%s)" % exc}
    p = res.get("price")
    return {"price": p + " at " + at} if isinstance(p, str) and p.startswith("unmeasured: ") else res


def measured_fields(spec, run, doc, rates):
    """Rules 4-7: tokens, harness_cost, price from the ONE raw document."""
    mk, shape = spec["models_key"], spec.get("shape")
    if shape is None:
        return dict.fromkeys(("tokens", "harness_cost", "price"), "unmeasured: spec names no usage shape")
    tokens, cost = token_field(doc, mk, shape), cost_field(doc, mk, shape)
    return {"tokens": tokens, "harness_cost": cost, **price_fields(spec, run, doc, shape, tokens, cost, rates)}


def collect_row(spec, out_dir, rates=None):
    """Rules 1-8: the collected row of one launch out folder (before the allow-list of rule 9); Refuse on a run row not usable."""
    import price
    path = os.path.join(out_dir, "run.json")
    run = load_json(path, "run row")
    if run.get("run") != spec["run"]:
        raise Refuse("run row %s: run %s is not the spec's run %s" % (path, run.get("run"), spec["run"]))
    row = {k: run[k] for k in RUN_KEYS if k in run}
    doc, why = (None, "no harness session") if "start" not in run else read_doc(os.path.join(out_dir, "raw.txt"))
    if why:  # the same why in the three fields; raw.txt of an earlier launch is never read for a run with no session
        why = "unmeasured: " + (why if "start" not in run else "raw.txt " + why)
        row.update(dict.fromkeys(("tokens", "harness_cost", "price"), why))
    else:
        row.update(measured_fields(spec, run, doc, rates or price.RATES))
    return {**row, "trace": TRACE, **prepared_fields(spec)}


def collect(a):
    spec = read_spec(a.spec)
    path = os.path.join(a.out, "run.json")
    try:  # a document nested past the writer's recursion limit still parsed: the same why the reader gives
        row = drop_money(collect_row(spec, a.out), keep=MONEY_KEEP)
        text = json.dumps(row, indent=1) + "\n"
    except RecursionError:
        raise Refuse("run row %s: not JSON (RecursionError)" % path)
    final = os.path.join(a.out, "collected.json")
    try:
        with open(final + ".tmp", "w", encoding="utf-8", newline="\n") as fh:
            fh.write(text)
        os.replace(final + ".tmp", final)
    except OSError as exc:
        if os.path.isfile(final + ".tmp"):  # exit 2 = nothing written
            try:
                os.remove(final + ".tmp")
            except OSError:
                pass
        raise Refuse("collected.json %s: cannot write (%s)" % (final, type(exc).__name__))
    print(json.dumps(row))
    return 0


# --- prepare (C0-4, thin pass: arms `free` and `free+factory`) ---
def git(args, cwd, env=None):
    # an inherited GIT_DIR or GIT_INDEX_FILE aims the command at the caller's repository
    # no detached maintenance after a commit: it writes in .git while the copy is read, packed or deleted (t-11066XHI)
    done = subprocess.run(["git", "-c", "maintenance.auto=false", "-c", "gc.auto=0", "-c", "user.name=prepare", "-c", "user.email=prepare@local"] + args, cwd=cwd,
                          capture_output=True, stdin=subprocess.DEVNULL, env=HIO.genv() if env is None else env)
    return done.returncode, done.stdout.decode("utf-8", "replace")


def sh(argv, cwd, env=None):
    """(code, stdout) of a tool run; a tool that cannot start is a refusal naming it, never a traceback."""
    try:
        done = subprocess.run(argv, cwd=cwd, capture_output=True, stdin=subprocess.DEVNULL, env=HIO.genv() if env is None else env)
    except OSError as exc:
        raise Refuse("%s: cannot start (%s)" % (argv[0], exc.strerror or type(exc).__name__))
    return done.returncode, done.stdout.decode("utf-8", "replace")


def tree_sha(path):
    """sha256 of a folder or file by sorted relative names and bytes (a link by its target), the one tree hash."""
    if os.path.isfile(path):
        with open(path, "rb") as fh:
            return sha(fh.read())
    h = hashlib.sha256()
    for root, dirs, files in os.walk(path):
        dirs.sort()
        for f in sorted(files + [d for d in dirs if os.path.islink(os.path.join(root, d))]):
            full = os.path.join(root, f)
            if os.path.islink(full):
                data = os.readlink(full).encode()
            else:
                with open(full, "rb") as fh:
                    data = fh.read()
            # name, NUL, digest of the bytes: the form of seeded.py::digest; raw bytes after a name let two trees collide (review F6)
            h.update(os.path.relpath(full, path).encode() + b"\0" + hashlib.sha256(data).digest())
    return h.hexdigest()


def arm_env(environ):
    """(env, dropped names): exactly the names of SECRETISH (plan decision 4) and GIT_AIM are dropped, every other variable passes."""
    keep = {k: v for k, v in environ.items() if k not in SECRETISH + GIT_AIM}
    return keep, sorted(set(environ) - set(keep))


def card_fields_why(card):
    """None, or the tail of a refusal: a field code would ignore, then a value left `unknown`."""
    for f in card:
        if f not in CARD_FIELDS + CARD_DATA:
            return "field `%s` is not read; door: %s" % (f, FIELD_DOORS.get(f, "remove it, or add it to arm.py CARD_FIELDS or CARD_DATA"))
    return next(("field `%s` absent or unknown" % f for f, v in card.items() if v == "unknown"), None)


def card_env_why(env):
    """None, or the tail of a refusal for the card's `env`: env_why's form, no name arm.py owns, no name twice."""
    why = env_why(env, [])
    if why:
        return why
    seen = set()
    for name in env:
        if name.upper() in SECRETISH + ENV_KEEP + EFFORT_ENV + OWN_ENV:
            return "env %s: arm.py sets or drops this name; remove it" % name
        if name.upper() in seen:
            return "env %s: named twice (Windows folds case)" % name
        seen.add(name.upper())
    return None


def card_texts(card):
    """(name, value) of every card value code uses as text; an optional one left out is not listed."""
    optional = [("stand.%s" % f, card["stand"].get(f)) for f in ("script", "root")]
    optional += [(f, card.get(f)) for f in ("knowledge_store", "name", "truth_version", "profile", "command")]  # name, truth_version and profile go into prepare.json
    found = [(f, card[f]) for f in ("model", "copies_root", "prompt_template", "answers_dir")]
    found += [(name, v) for name, v in optional if v is not None]
    found += [("sources.%s" % k, s[k]) for s in card["sources"] for k in ("name", "path")]
    values = card.get("prompt_values") or {}
    if isinstance(values, dict):
        found += [("prompt_values key", k) for k in values] + [("prompt_values.%s" % shown(k, str), v) for k, v in values.items()]
    return found


def card_values_why(card, names):
    """None, or the tail of a refusal: an exact model id, a pin of 40 hex per source name, the env."""
    for name, v in card_texts(card):
        if not isinstance(v, str):
            return "`%s` must be text" % name
    if not isinstance(card.get("prompt_values") or {}, dict):
        return "`prompt_values` must be a map of text to text"
    families = load_json(ARMS_FILE, "arms")["launch"]["family_names"]
    if card["model"].lower() in [f.lower() for f in families]:
        return "model `%s` is a family name; write the exact id the harness reports" % card["model"]
    pins = card.get("commit", {})
    if not (isinstance(pins, dict) and all(n in names and isinstance(v, str) and re.fullmatch(r"[0-9a-f]{40}", v) for n, v in pins.items())):
        return "`commit` must map source names to 40 hex characters"
    return card_env_why(card["env"]) if "env" in card else None


def stand_why(stand):
    """None, or the tail of a refusal for a `stand` map: rooted, rootless with its two fields, or `script: none` alone."""
    extra = [k for k in stand if k not in STAND_FIELDS]
    if extra:
        return "`stand.%s` is not read; door: put it at the top level (mcp_config, forbidden_hosts, machine_notes) or in `stand.precheck_expect`" % extra[0]
    script = stand.get("script")
    if script is None:
        return "`stand.script` absent; door: name the script, or write `stand: none`"
    if script == "none":
        return next(("`stand.%s` stands beside `script: none`; door: remove it, or name the script" % k for k in stand if k != "script"), None)
    if "reset_action" in stand and stand["reset_action"] not in RESET_ACTIONS:
        return "`stand.reset_action` is not one of %s; door: add the script's word to arm.py RESET_ACTIONS" % ", ".join(RESET_ACTIONS)
    want = stand.get("precheck_expect")
    if "precheck_expect" in stand and not (isinstance(want, list) and want and strings(want) and all(want)):
        return "`stand.precheck_expect` must be a non-empty list of non-empty strings"
    if not stand.get("root") and not ("reset_action" in stand and "precheck_expect" in stand):
        return "a stand with no `root` needs `stand.reset_action` and `stand.precheck_expect`"
    return None


EXAMPLE_KEYS = ("files", "secret_keys", "host_keys")
PLACEHOLDER = "placeholder"
GONE_HOST = "host.invalid"
QUOTES = "\"'`"
KEY_TOKEN = re.compile(r"[\w.-]+")
SEPARATOR = re.compile(r"\\?[\"'`]?\s*[=:]")
HOST_ITEM = re.compile(r"(\[[^\]]*\]|[^:\[\]]+)(:(?:\d+|\$\w+|\$\{\w+\}))?")
AFTER_USERINFO = re.compile(r"(?://|\w+\()?([^/?#;&\s\"'`)]*)")
HOST_VALUE = re.compile(r"\s*\\?[\"'`]?\s*([^\s\"'`;&]*)")


def example_env(path):
    """The map of an example_env file: exactly the three lists, each non-empty and of non-empty strings; no error text, which can quote bytes."""
    import yaml
    try:
        with open(path, encoding="utf-8") as fh:
            doc = yaml.safe_load(fh)
    except (OSError, ValueError, yaml.YAMLError, RecursionError):
        raise Refuse("example_env file %s: absent or not YAML" % path)
    if not (isinstance(doc, dict) and set(doc) == set(EXAMPLE_KEYS)
            and all(isinstance(v, list) and v and strings(v) and all(v) for v in doc.values())):
        raise Refuse("example_env file %s: not exactly %s, each a non-empty list of non-empty strings" % (path, ", ".join(EXAMPLE_KEYS)))
    return doc


def card_example_env(card, path):
    """The card's example_env path replaced by the map it names, so two folders' cards of one file compare equal."""
    if "example_env" in card:
        rel = card["example_env"]
        if not (isinstance(rel, str) and rel):
            raise Refuse("project card %s: `example_env` must be a path" % path)
        card["example_env"] = example_env(os.path.join(os.path.dirname(path), rel))


def load_card(path):
    import yaml
    try:
        with open(path, encoding="utf-8") as fh:
            card = yaml.safe_load(fh)
    except (OSError, ValueError, yaml.YAMLError):
        raise Refuse("project card %s: absent or not YAML" % path)
    if not isinstance(card, dict):
        raise Refuse("project card %s: not a map" % path)
    why = card_fields_why(card)
    if why:
        raise Refuse("project card %s: %s" % (path, why))
    for f in ("sources", "work", "copies_root", "model", "prompt_template", "answers_dir", "stand"):
        if card.get(f) in (None, "unknown", "", []):
            raise Refuse("project card %s: field `%s` absent or unknown" % (path, f))
    launch_card(card, path)
    if card["stand"] == "none":  # the card's legal value for no stand
        card["stand"] = {"script": "none"}
    if not isinstance(card["stand"], dict):
        raise Refuse("project card %s: `stand` must be a map or `none`" % path)
    srcs = card["sources"]
    if not (isinstance(srcs, list) and all(isinstance(s, dict) and s.get("name") and s.get("path") for s in srcs)):
        raise Refuse("project card %s: `sources` must be a list of {name, path}" % path)
    names = [s["name"] for s in srcs]
    for f in ("work", "seed_target"):
        if card.get(f, card["work"]) not in names:
            raise Refuse("project card %s: `%s` names no source" % (path, f))
    why = card_values_why(card, names) or stand_why(card["stand"])
    if why:
        raise Refuse("project card %s: %s" % (path, why))
    card_example_env(card, path)
    return card


def launch_card(card, path):
    """F1, F8: the harness command, the MCP config and the leak data are card fields; an absent one is refused, no code default."""
    for f, kind in (("harness", list), ("leak_roots", list), ("leak_phrases", list), ("mcp_config", str)):
        v = card.get(f)
        if not (isinstance(v, kind) and v and (kind is str or all(type(x) is str and x for x in v))):
            raise Refuse("project card %s: field `%s` absent or not a non-empty %s of strings" % (path, f, kind.__name__))
    if any(x == "--effort" or x.startswith("--effort=") for x in card["harness"]):
        raise Refuse("project card %s: `harness` holds --effort; the one effort is launch.effort of measure/seeded/arms.yaml" % path)
    mcp = card["mcp_config"]
    if mcp.strip().lower() == "none" and mcp != "none":
        raise Refuse("project card %s: write `none` for no MCP config, not %r" % (path, mcp))
    if mcp == "none" and "--strict-mcp-config" not in card["harness"]:
        raise Refuse("project card %s: mcp_config is `none` but `harness` lacks --strict-mcp-config" % path)


def source_state(path):
    code, head = git(["rev-parse", "HEAD"], path)
    if code:
        raise Refuse("source %s: not a git repository" % path)
    return {"head": head.strip(), "status": git(["status", "--porcelain"], path)[1]}


def holds_entry(path):
    # either mark: a source holding the command block's end is as contaminated as one holding the entry line (entry command spec N5)
    return any(git(["grep", "-F", "-l", "--", m], path)[0] == 0 for m in (ENTRY_MARK, COMMAND_MARK))


def cut_block(text, rows):
    """The knowledge block of `knowledge list`: from the fence line up to, not including, the common line (spec F4)."""
    lines = text.splitlines()
    fences = [i for i, l in enumerate(lines) if l == FENCE]
    if not fences and not rows:
        return b""
    if len(fences) != 1:
        raise Refuse("knowledge list print has %d fence lines `%s`, one expected" % (len(fences), FENCE))
    ends = [i for i, l in enumerate(lines) if i > fences[0] and l.startswith(COMMON)]
    if not ends:
        raise Refuse("knowledge list print has no common knowledge line after the fence")
    return ("\n".join(lines[fences[0]:ends[0]]) + "\n").encode("utf-8")


def usable_place(p):
    return p not in ("", "unknown") and not os.path.isabs(p) and ".." not in p.split("/")


def split_block(text):
    """(lines outside the one command block, the block's lines); no block, two, or a close before the open -> (None, None)."""
    lines = text.splitlines()
    opens = [i for i, l in enumerate(lines) if l.rstrip() == BLOCK_OPEN]
    closes = [i for i, l in enumerate(lines) if l.rstrip() == BLOCK_CLOSE]
    if len(opens) != 1 or len(closes) != 1 or closes[0] < opens[0]:
        return None, None
    return lines[:opens[0]] + lines[closes[0] + 1:], lines[opens[0] + 1:closes[0]]


def parse_register(text):
    """(entry place, entry line, command place, command call, command block text) of `register --print`: each outside the one block
    exactly once (the block's own lines are never read as a field), the places relative with no `..`, the call holding `<request>`."""
    outside, block = split_block(text)
    if outside is None:
        raise Refuse("register --print gave no single command block (%s ... %s): name in the card's `profile` one that `factory host_adapter list` prints, then `prepare` again" % (BLOCK_OPEN, BLOCK_CLOSE))
    field = lambda key: [l.split(":", 1)[1].strip() for l in outside if l.startswith(key)]
    place, cplace, call = field("entry place:"), field("command place:"), field("command call:")
    marks = [l for l in text.splitlines() if l.rstrip().endswith(ENTRY_MARK)]
    if (len(place) != 1 or len(marks) != 1 or marks[0] not in outside or len(cplace) != 1 or len(call) != 1 or not usable_place(place[0])
            or not usable_place(cplace[0]) or cplace[0] == place[0] or "<request>" not in call[0] or not block or not block[-1].rstrip().endswith(COMMAND_MARK)):
        raise Refuse("register --print gave no usable entry line, command place, call or block: name in the card's `profile` one that `factory host_adapter list` prints, then `prepare` again")
    return place[0], marks[0].strip(), cplace[0], call[0], "\n".join(block) + "\n"


def place_command(work, place, block):
    """The command block into its place (folders made); a differing file there is the project's own and is refused."""
    target = os.path.join(work, place)
    if os.path.isfile(target) and Path(target).read_bytes() != block.encode("utf-8"):
        raise Refuse("the project holds another command at %s: rename it or choose another command name, then `prepare` again" % place)
    os.makedirs(os.path.dirname(target), exist_ok=True)
    with open(target, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(block)


def fold(clone):
    """The prepare's additions go into the clone's HEAD commit (no extra commit, clean status), as the seed does."""
    if git(["status", "--porcelain"], clone)[1].strip():
        git(["add", "-A"], clone)
        if git(["commit", "--amend", "--no-edit", "-q"], clone)[0]:
            raise Refuse("clone %s: cannot fold" % clone)


def squash(clone):
    """The clone becomes ONE root commit of its final tree on the branch the source had, with no other ref, reflog,
    ORIG_HEAD, stash or loose object left: git log -p / git show in the copy must not print the seeded change (L-472LOQ,
    runs r45 and r48 found U-D4 from that diff)."""
    if git(["rev-parse", "--verify", "-q", "HEAD"], clone)[0]:
        raise Refuse("clone %s has no commit" % clone)
    branch = git(["symbolic-ref", "-q", "HEAD"], clone)[1].strip()
    if git(["add", "-A"], clone)[0]:
        raise Refuse("clone %s: cannot stage the final tree" % clone)
    code, tree = git(["write-tree"], clone)
    code2, new = git(["commit-tree", tree.strip(), "-m", "prepared copy"], clone)
    if code or code2 or git(["update-ref", branch or "HEAD", new.strip()], clone)[0]:
        raise Refuse("clone %s: cannot make the single commit" % clone)
    for line in git(["for-each-ref", "--format=%(refname)"], clone)[1].split():
        if line != branch and git(["update-ref", "-d", line], clone)[0]:
            raise Refuse("clone %s: cannot drop ref %s" % (clone, line))
    for name in ("ORIG_HEAD", "FETCH_HEAD", "MERGE_HEAD"):
        try:
            os.remove(os.path.join(clone, ".git", name))
        except OSError:
            pass
    if git(["reflog", "expire", "--expire=now", "--all"], clone)[0] or git(["gc", "-q", "--prune=now"], clone)[0]:
        raise Refuse("clone %s: cannot expire the history" % clone)


def script_argv(script, root, action, arm=None):
    """The stand script by its form (t-10796IMT): stand.ps1 through powershell, stand.sh through bash as before."""
    if script.endswith(".ps1"):
        return (["powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script.replace("\\", "/"), "-Action", action]
                + (["-Arm", arm] if arm else []) + (["-StandRoot", root] if root else []))
    return ["bash", script, action] + ([arm] if arm else [])


def expected_lines(code, out, want, script):
    """The status lines holding an expected string; a missing string or a bad exit refuses before any clone."""
    lines = out.splitlines()
    missing = [w for w in want if not any(w in l for l in lines)]
    if missing or code:
        what = "`%s` is not in the status of %s (exit %s)" % (missing[0], script, code) if missing else "status of %s gave exit %s" % (script, code)
        raise Refuse("stand precheck: %s; door: start the stand, or reset it, then `prepare` again" % what)
    return "\n".join(l for l in lines if any(w in l for w in want))


def stand_row(card, base, stand_as):
    script = card["stand"].get("script")
    if script in (None, "none"):
        return "none"
    code, out = sh(script_argv(os.path.join(base, script), card["stand"].get("root"), "status"), base)
    if "precheck_expect" in card["stand"]:
        return expected_lines(code, out, card["stand"]["precheck_expect"], script)
    row = [l for l in out.splitlines() if l.startswith("arm %s " % stand_as) and '"status":"ok"' in l]
    if code or not row:
        raise Refuse("stand precheck: no healthy `arm %s` row from %s status" % (stand_as, script))
    return row[0]


def fill_prompt(card, base):
    try:
        with open(os.path.join(base, card["prompt_template"]), encoding="utf-8") as fh:
            text = fh.read()
    except (OSError, ValueError):
        raise Refuse("prompt template %s: unreadable or not UTF-8 text" % card["prompt_template"])
    marks = list(re.finditer(r"^===== *$", text, re.M))  # whole lines only: a head may quote the marker (L-641CWD)
    text = text[marks[0].end():marks[1].start()] if len(marks) >= 2 else text  # between the first two, verbatim
    for k, v in (card.get("prompt_values") or {}).items():
        if k not in text:  # a renamed placeholder would reach the agent unfilled
            raise Refuse("prompt value `%s` is not in the template" % k[:60])
        text = text.replace(k, v)
    return text


_LOADED = {}


def by_path(rel):
    """A repo file loaded once by file path, never through sys.path (C9: a like-named module); an unloadable one stops the run."""
    if rel not in _LOADED:
        path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", *rel.split("/"))
        try:
            import importlib.util
            spec = importlib.util.spec_from_file_location(Path(rel).stem + "_by_path", path)
            mod = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(mod)
        except Exception as e:  # any load failure is the same refusal (AR-27: an unknown never passes)
            raise Refuse("cannot load %s: %s; door: restore %s" % (rel, e, rel))
        _LOADED[rel] = mod
    return _LOADED[rel]


def factory_build():
    return by_path("forge/tools/factory_build.py")


def package_exe(exe):
    """The card's executable must lie in an assembled package, <pkg>/bin/<os>-<arch>/<name>; a source tree measures what no person gets (L-393JGZ).
    The path is resolved as the Go binary resolves its own (EvalSymlinks): a bin or a parent linked into a source tree is that tree (review F1)."""
    p = Path(os.path.realpath(exe))
    if p.parent.parent.name != "bin":
        raise Refuse("card factory: %s is not <package>/bin/<os>-<arch>/<name>; door: build a package with factory_build.py package and name its bin/<os>-<arch>/factory" % exe)
    fb = factory_build()
    try:
        parts = fb.package_parts(json.loads(fb.CONFIG.read_text(encoding="utf-8")))
    except fb.PackageRefused as e:
        raise Refuse(e.text)
    extra = sorted(set(os.listdir(p.parents[2])) - set(parts) - {"bin"})
    if extra:
        raise Refuse("card factory: %s is not an assembled package (holds %s); door: python -B forge/tools/factory_build.py package <copies_root>/packages/<label>, name its bin/<os>-<arch>/factory"
                     % (p.parents[2], ", ".join(extra[:3])))


def installed_exe(exe, work):
    """The card's target inside the installed package."""
    p = Path(os.path.realpath(exe))
    t = Path(work, PKG, "factory", "bin", p.parent.name, p.name)
    if not t.is_file():
        raise Refuse("installed package lacks bin/%s/%s; door: rebuild <copies_root>/packages/<label> with factory_build.py package" % (p.parent.name, p.name))
    return str(t)


def install_factory(card, work, arm_dir, rec, base):
    """free+factory: install, the entry line into the entry place, the card's knowledge store copied in; returns the cells.
    Every factory run here gets the filtered env (plan decision 4); `env_dropped` names what that env really lost."""
    exe = factory_path(card, base)  # one resolved path for every run below, as the gate saw it (review F1)
    base_env, rec["env_dropped"] = arm_env(os.environ)
    code, out = sh([exe, "install", "--digest"], work, base_env)
    fb = factory_build()
    try:
        if code:
            raise ValueError("exit %d" % code)
        digest = fb.parse_digest(out)
    except ValueError as e:
        raise Refuse("factory install --digest gave no digest: %s; door: rebuild <copies_root>/packages/<label> with factory_build.py package" % e)
    if sh([exe, "install", "--project", work, "--trust-sha256", digest], work, base_env)[0]:
        raise Refuse("factory install refused")
    cells = {"package": tree_sha(os.path.join(work, PKG))}
    inst = installed_exe(exe, work)
    env = dict(base_env)
    chosen = ["--command", card["command"]] if card.get("command") else []  # absent: the package's first command, the free request's
    code, out = sh([inst, "host_adapter", "register", "--print", "--profile", card["profile"], *chosen], work, env)
    place, line, cplace, call, block = parse_register(out if code == 0 else "")
    place_command(work, cplace, block)
    target = os.path.join(work, place)
    try:
        old = open(target, encoding="utf-8").read() if os.path.isfile(target) else ""
    except UnicodeDecodeError:
        raise Refuse("the project's %s is not UTF-8 text; door: save it as UTF-8 and commit it, then `prepare` again" % place)
    with open(target, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(old + ("" if not old or old.endswith("\n") else "\n") + line + "\n")
    cells["entry_line"] = sha(line.encode("utf-8"))
    cells["command"] = sha(block.encode("utf-8"))
    # the knowledge an onboarding run made, copied whole (spec project-knowledge part 2 N4 item 7): the factory takes no `add` source for rows
    with open(store_path(card, base), "rb") as fh:
        store = fh.read()
    os.makedirs(os.path.join(work, PKG), exist_ok=True)
    with open(os.path.join(work, PKG, "knowledge.yaml"), "wb") as fh:
        fh.write(store)
    code, out = sh([inst, "knowledge", "list"], work, env)  # prints knowledge.go::Context, the block the old `context` gave
    if code:  # a failed print must not pass as the empty block (review F3)
        raise Refuse("factory knowledge list failed")
    block = cut_block(out, bool(store) and has_events(store))  # no events: no fence expected, the block is empty
    with open(os.path.join(arm_dir, "knowledge.md"), "wb") as fh:  # kept beside prompt.md for the knowledge arms (card KNOWLEDGE WRITE)
        fh.write(block)
    cells["knowledge"] = sha(store)
    rec.update(entry_place=place, command_place=cplace, call=call, install_digest=digest)
    return cells


def has_events(store):
    """False only for a store that reads and says it holds none (the empty one an onboarding starts on); any other expects the fence."""
    try:
        return parsed(store).get("events") != []
    except Unreadable:
        return True


def factory_path(card, base):
    """The card's factory, relative to the card's folder like knowledge_store (re-review t-10631LOQ A), links resolved as Go does (review F1)."""
    return os.path.realpath(os.path.join(base, card["factory"]))


def store_path(card, base):
    """The card's knowledge_store, resolved like stand.script: relative to the card's folder, an absolute path as it is."""
    return os.path.join(base, card["knowledge_store"])


def check_knowledge(card, base):
    if card.get("knowledge"):  # absent or [] is fine; rows are no longer given
        raise Refuse("project card: give knowledge_store, not knowledge rows")
    if card.get("knowledge_store") is None:
        raise Refuse("project card: a free+factory card gives knowledge_store (a knowledge.yaml from an onboarding run)")
    if not os.path.isfile(store_path(card, base)):
        raise Refuse("project card: knowledge_store %s is not an existing file" % store_path(card, base))


def clone_sources(card, arm_dir, patch, rec):
    """The clone of every source, then the seed folded into the target's HEAD; returns {name: clone path}."""
    clones = {}
    for s in card["sources"]:
        dst = clones[s["name"]] = os.path.join(arm_dir, s["name"])
        if git(["clone", "-q", "--no-hardlinks", s["path"], dst], arm_dir)[0] or git(["remote", "remove", "origin"], dst)[0]:
            raise Refuse("git clone of %s failed" % s["name"])
        if os.path.exists(os.path.join(dst, PKG)) or holds_entry(dst):
            raise Refuse("clone %s holds the package folder or the entry line" % s["name"])
    if patch:
        tgt = clones[card.get("seed_target", card["work"])]
        if git(["apply", "--check", patch], tgt)[0] or git(["apply", patch], tgt)[0]:
            raise Refuse("seed patch does not apply to %s" % card.get("seed_target", card["work"]))
        fold(tgt)
    return clones


def listed(token, words, host):
    """A secret key ends with a word or has it before `_ - .` or a digit; a host key ends with a word or that word and digits."""
    tail = r"\d*$" if host else r"(?:$|[_.\-\d])"
    return any(re.search(re.escape(w) + tail, token, re.I) for w in words)


def key_places(line, words, host=False):
    """(token match, separator match) of every listed key that `=` or `:` follows."""
    for m in KEY_TOKEN.finditer(line):
        sep = SEPARATOR.match(line, m.end())
        if sep and listed(m.group(), words, host):
            yield m, sep


def local_name(host):
    host = host.lower()
    if host in ("localhost", "::1", "[::1]", "0.0.0.0") or host.endswith((".localhost", ".invalid")):
        return True
    return bool(re.fullmatch(r"127(\.\d{1,3}){3}", host)) or not ("." in host or ":" in host or host.isdigit())


def host_list(text):
    """(text, how many changed): each comma-separated host by the host rule, a port kept, a form not known replaced whole."""
    out, changed = [], 0
    for item in text.split(","):
        m = HOST_ITEM.fullmatch(item)
        if item and item != "::1" and not (m and local_name(m.group(1))):
            item, changed = GONE_HOST + ((m.group(2) or "") if m else ""), changed + 1
        out.append(item)
    return ",".join(out), changed


def eats_key(line, start, end, words):
    """A listed secret key begins inside line[start:end]: rewriting that span would destroy the key and leave its value real."""
    return any(start <= token.start() < end for token, _ in key_places(line, words))


def cut_userinfo(line, start, at, words):
    """line[start:at + 1], a userinfo, replaced: (line, where the hosts begin or None, secrets). Where the span holds a secret
    key (a password with `@` in a query) the rest of the line goes instead."""
    if at == start:
        return line, at + 1, 0
    if eats_key(line, start, at + 1, words):
        return line[:start] + PLACEHOLDER, None, 1
    new = "user:%s@" % PLACEHOLDER if ":" in line[start:at] else "user@"
    return line[:start] + new + line[at + 1:], start + len(new), int(line[start:at + 1] != new)


def mask_urls(line, words):
    """Every `://`: the userinfo to the line's LAST `@`, then the hosts; http and https with no userinfo are kept."""
    secrets = hosts = pos = 0
    while (found := line.find("://", pos)) >= 0:
        start, at = found + 3, line.rfind("@")
        userinfo = at >= start
        if userinfo:
            line, start, n = cut_userinfo(line, start, at, words)
            secrets += n
            if start is None:
                break
        pos = start + len(re.match(r"[^/?#;&\s\"'`]*", line[start:]).group())
        if userinfo or not re.search(r"(?<![\w+.-])https?$", line[:found], re.I):
            if eats_key(line, start, pos, words):
                return line[:start] + PLACEHOLDER, secrets + 1, hosts
            new, n = host_list(line[start:pos])
            line, hosts, pos = line[:start] + new + line[pos:], hosts + n, start + len(new)
    return line, secrets, hosts


def mask_schemeless(line, words):
    """`user:password@host` with no scheme, in the value after the line's first `=` or `:`; from the first `://` on is mask_urls' part."""
    head, mark, rest = line.partition("://")
    value = re.search(r"[=:][\s\"'`]*", head)
    if not value or not re.search(r"[:/]\S*@", head[value.end():]):
        return line, 0, 0
    head, start, secrets = cut_userinfo(head, value.end(), head.rfind("@"), words)
    if start is None:
        return head, secrets, 0
    found = AFTER_USERINFO.match(head, start)
    if eats_key(head, start, found.end(1), words):
        return head[:start] + PLACEHOLDER, secrets + 1, 0
    new, hosts = host_list(found.group(1))
    return head[:found.start(1)] + new + head[found.end(1):] + mark + rest, secrets, hosts


def open_quote(line, token, sep):
    """The quote still open where the key stands ("" for none); a pair round the key itself is not one."""
    found = ""
    for m in re.finditer(r"(?<!\\)[\"'`]", line[:token.start()]):
        if not found and (m.start() == 0 or line[m.start() - 1] in " \t=:[{(,\ufeff"):
            found = m.group()
        elif m.group() == found:
            found = ""
    around = line[:token.start()].endswith(found) and sep.group().startswith(found)
    return "" if around else found


def mask_secret(line, token, sep):
    """Everything after the separator becomes the placeholder, one closing quote kept; an empty value or a placeholder stays."""
    tail = line[sep.end():]
    body = tail.lstrip()
    quote = open_quote(line, token, sep)
    keep = quote if quote and quote in body else ""
    plain = body.rstrip().removesuffix(keep)
    if len(plain) > 1 and plain[0] in QUOTES and plain[-1] == plain[0]:
        plain = plain[1:-1]
    if plain in ("", PLACEHOLDER):
        return line, 0
    return line[:sep.end()] + tail[:len(tail) - len(body)] + PLACEHOLDER + keep, 1


def mask_host_keys(line, limit, rows):
    """Each host key before `limit`: its value by the host rule. `localhost:5432` is an address, not a key and its value."""
    changed = 0
    for token, sep in reversed(list(key_places(line, rows["host_keys"], host=True))):
        port = sep.group() == ":" and re.match(r"\d{1,5}(?![\w.])", line[sep.end():])
        value = HOST_VALUE.match(line, sep.end())
        if token.start() >= limit or (port and local_name(token.group())) or "://" in value.group(1):
            continue
        new, n = host_list(value.group(1))
        line, changed = line[:value.start(1)] + new + line[value.end(1):], changed + n
    return line, changed


def closing(lines, i, done):
    """How many lines after lines[i] go, through the first that `done` accepts, or all of them."""
    return next((j for j in range(i + 1, len(lines)) if done(lines[j])), len(lines) - 1) - i


def indent(line):
    line = line.lstrip("\ufeff")
    return len(line) - len(line.lstrip())


def run_on(lines, i, token, sep):
    """How many lines after lines[i] belong to the secret value that starts on it: an open quote, PEM, a YAML block, a `\\`."""
    line = lines[i].rstrip("\r\n")
    body = line[sep.end():].strip()
    quote = body[0] if body and body[0] in QUOTES else open_quote(line, token, sep)
    if quote:
        closed = re.compile(r"(?<![\\%s])(?:%s{3}|%s(?!%s))" % ((quote,) * 4))  # a doubled quote does not close; three do
        start = body[1:] if body.startswith(quote) else body
        if not closed.search(start):
            return closing(lines, i, closed.search)
    if "-----BEGIN" in body and "-----END" not in body:
        return closing(lines, i, lambda x: "-----END" in x)
    block = re.fullmatch(r"(?:[!&]\S*\s+)*[|>][-+\d]*(\s+#.*)?", body)
    empty = sep.group().endswith(":") and re.fullmatch(r"(?:[!&]\S*(?:\s+|$))*(#.*)?", body)  # nothing, or only tags, anchors, a comment
    if block or empty:
        deeper = next((j for j in range(i + 1, len(lines)) if lines[j].strip() and indent(lines[j]) <= indent(line)), len(lines)) - i - 1
        return deeper if block or "".join(lines[i + 1:i + 1 + deeper]).strip() else 0
    if body.endswith("\\"):
        return closing(lines, i, lambda x: not x.rstrip("\r\n").endswith("\\"))
    return 0


def mask_line(line, rows):
    """(line, secrets, hosts) of one line by rules 1 to 4."""
    words = rows["secret_keys"]
    line, secrets, hosts = mask_schemeless(line, words)
    line, s, h = mask_urls(line, words)
    secrets, hosts = secrets + s, hosts + h
    place = next(key_places(line, words), None)
    if place:
        line, n = mask_secret(line, *place)
        secrets += n
    line, n = mask_host_keys(line, place[0].start() if place else len(line), rows)
    return line, secrets, hosts + n


def masked(text, rows):
    """(text, secrets, hosts) with no listed secret and no remote host left (draft K section 3 item 4 as amended by E1); pure, a
    second pass changes nothing. A line ends at LF alone; its end and a BOM are kept. Losing the rest of a line is permitted."""
    lines, out = re.split(r"(?<=\n)", text), []
    secrets = hosts = skip = 0
    for i, full in enumerate(lines):
        if skip:
            skip -= 1
            continue
        line = full.rstrip("\r\n")
        skip = max((run_on(lines, i, *key) for key in key_places(line, rows["secret_keys"])), default=0)
        new, s, h = mask_line(line, rows)
        if skip and not s and PLACEHOLDER not in new:  # an empty `password:` whose value stood on the deeper lines below
            new, s = new + " " + PLACEHOLDER, 1
        out.append(new + full[len(line):])
        secrets, hosts = secrets + s, hosts + h
    return "".join(out), secrets, hosts


def mask_file(clone, path, shown_as, link, rows):
    """One example file rewritten in place; a link or bytes that are not UTF-8 text refuse, naming the file alone."""
    door = "; door: commit it to the source as a UTF-8 file, or take its name out of `files` of the card's example_env, then `prepare` again"
    if link:
        raise Refuse("example file %s: a link, a write would leave the clone%s" % (shown_as, door))
    try:
        with open(os.path.join(clone, path), "rb") as fh:
            text = fh.read().decode("utf-8")
    except (OSError, UnicodeDecodeError):
        text = None
    if text is None or "\0" in text:
        raise Refuse("example file %s: not readable as UTF-8 text%s" % (shown_as, door))
    new, secrets, hosts = masked(text, rows)
    if new != text:
        with open(os.path.join(clone, path), "wb") as fh:
            fh.write(new.encode("utf-8"))
    return {"file": shown_as, "secrets": secrets, "hosts": hosts}


def mask_examples(card, clones, rec):
    """The example environment files of every clone lose their real values before the one commit (D-124CWD)."""
    rows = card.get("example_env")
    if rows is None:
        rec["example_env"] = "none"
        print("example env: the card names no example_env, nothing rewritten")
        return
    done = rec["example_env"] = []
    for name, clone in clones.items():
        code, out = git(["ls-files", "-s", "-z"], clone)
        if code:
            raise Refuse("clone %s: cannot list its files" % name)
        for row in filter(None, out.split("\0")):
            meta, path = row.split("\t", 1)
            if any(fnmatch.fnmatchcase(posixpath.basename(path).lower(), p.lower()) for p in rows["files"]):
                # the index mode names a link on every OS; a checkout without symlink support writes a plain file
                done.append(mask_file(clone, path, "%s/%s" % (name, path), meta.startswith("120000"), rows))
                print("example env: %(file)s: secrets %(secrets)d, hosts %(hosts)d" % done[-1])
    if not done:
        print("example env: no file matched")


def record_tail(card, clones, before, rec):
    """Clean-clone check, the source re-read, the clones' heads into the record."""
    rec["clones"] = {}
    for n, clone in clones.items():
        if git(["status", "--porcelain"], clone)[1].strip():
            raise Refuse("clone %s is not clean after prepare" % n)
        rec["clones"][n] = {"path": clone, "head": git(["rev-parse", "HEAD"], clone)[1].strip()}
    if {s["name"]: source_state(s["path"]) for s in card["sources"]} != before:
        raise Refuse("source changed during prepare")


def stand_paths(card, base):
    """What launch's reset-stand.sh needs from the card: the stand script (absolute), root and reset word."""
    script = card["stand"].get("script")
    return {"stand_script": None if script in (None, "none") else os.path.abspath(os.path.join(base, script)), "stand_root": card["stand"].get("root"),
            "stand_reset": card["stand"].get("reset_action")}


def check_factory(card, base):
    """free+factory only: the knowledge store and the executable (and the profile `register --print` takes, F8: a card field, no default)."""
    check_knowledge(card, base)
    if not (isinstance(card.get("factory"), str) and card["factory"] and os.access(factory_path(card, base), os.X_OK)):  # "" would join to the card folder
        raise Refuse("project card: `factory` is not an executable; door: python -B forge/tools/factory_build.py package <copies_root>/packages/<label>")
    package_exe(factory_path(card, base))
    if not (isinstance(card.get("profile"), str) and card["profile"]):
        raise Refuse("project card: field `profile` absent (the host profile `register --print` takes)")


def seed_patch(a):
    """(patch path, patch bytes) of --seed, (None, None) with none."""
    if not a.seed:
        return None, None
    patch = os.path.abspath(os.path.join(a.seed, "patch.diff"))
    if not os.path.isfile(patch):
        raise Refuse("seed %s: no patch.diff" % a.seed)
    with open(patch, "rb") as fh:
        return patch, fh.read()


def sources_before(card):
    """The state of every source before any clone; a missing, dirty or entry-holding source is refused."""
    before = {}
    for s in card["sources"]:
        if not os.path.isdir(s["path"]):
            raise Refuse("source %s: absent" % s["path"])
        before[s["name"]] = source_state(s["path"])
        if before[s["name"]]["status"].strip():
            raise Refuse("source %s is dirty: commit or move the changes, then `prepare` again" % s["name"])
        pin, head = card.get("commit", {}).get(s["name"]), before[s["name"]]["head"]
        if pin and pin != head:  # the truth table is made for the pinned bytes
            raise Refuse("source %s is at %s, the card pins %s; door: git -C %s checkout %s; another pin needs a truth table made for it"
                         % (s["name"], head, pin, s["path"], pin))
        if holds_entry(s["path"]):
            raise Refuse("source %s holds the factory entry line: contamination toward the arm, remove it from the source" % s["name"])
    return before


def arm_places(card, a, base):
    """(arm dir, answers dir, the stand's .env source): a clone folder that exists, an absent answers_dir, an absent stand .env are refused."""
    arm_dir = os.path.join(card["copies_root"], a.run, a.arm)
    if os.path.exists(arm_dir):
        raise Refuse("clone folder %s exists: no reuse" % arm_dir)
    answers = os.path.join(base, card["answers_dir"])
    if not os.path.exists(answers):  # a typo would hash as an empty tree and two arms would compare equal (review F5)
        raise Refuse("answers_dir %s: absent" % answers)
    env_src = os.path.join(card["stand"].get("root") or "", "arm-%s" % ARMS[a.arm]["stand_as"], card["work"], ".env")
    if card["stand"].get("root") and not os.path.isfile(env_src):
        raise Refuse("stand .env %s: absent (the arm's .env is copied into the work clone)" % env_src)
    return arm_dir, answers, env_src


def draft_print(card, arm, prompt, answers, seed, before):
    """(cells, fingerprint) of the arm before any clone exists."""
    cells = {c: ARMS[arm][c] for c in CELLS}
    fp = {"mode": MODE, "model": card["model"], "prompt": sha(prompt), "answers": tree_sha(answers),
          "truth_version": card.get("truth_version"), "seed": sha(seed) if seed is not None else "none",
          "source_commits": {n: v["head"] for n, v in before.items()}, "skills": cells["skills"], "path": cells["path"],
          "package": "none", "entry_line": "none", "command": "none", "knowledge": "none", "effort": launch_effort()}
    if "env" in card:  # the templates; a card with none keeps the fingerprint of old rows
        fp["env"] = sha(json.dumps(card["env"], sort_keys=True).encode("utf-8"))
    if "example_env" in card:  # the map: a card with none keeps the fingerprint of old rows
        fp["example_env"] = sha(json.dumps(card["example_env"], sort_keys=True).encode("utf-8"))
    return cells, fp


def copy_env(card, work, env_src, rec):
    """The stand's .env into the work clone (untracked by design; listed, its bytes never recorded)."""
    if not card["stand"].get("root"):
        return
    if git(["check-ignore", "-q", ".env"], work)[0]:
        raise Refuse("clone %s does not ignore .env: copying it would dirty the clone" % card["work"])
    shutil.copyfile(env_src, os.path.join(work, ".env"))
    rec["env_file"] = {"from": env_src, "to": os.path.join(work, ".env")}


def launch_fields(card, base):
    """What launch needs of the card, recorded in prepare.json: the harness command, the MCP config (absolute), the leak data, the profile."""
    mcp = card["mcp_config"]
    exe = resolve_exe(card["harness"][0])
    return {"harness_exe": exe, "harness_exe_version": version_line([exe, "--version"], base),
            "harness": card["harness"], "mcp_config": mcp if mcp == "none" else os.path.abspath(os.path.join(base, mcp)),
            "card_env": card.get("env"),  # templates only: a resolved value is machine data
            "leak_roots": card["leak_roots"], "leak_phrases": card["leak_phrases"], "profile": card.get("profile")}


def factory_mode(card):
    """The factory's mode word in the arm's env: comparison by default; the onboarding card says live, since an operator
    answers its questions once per measured project (W-642LOQ) and a comparison run carries every question unasked."""
    mode = card.get("factory_mode", MODE)
    if mode not in (MODE, "live"):
        raise Refuse("project card: factory_mode %r is not %s or live" % (mode, MODE))
    return mode


def prepare(a):
    arm = a.arm
    if arm not in ARMS:
        raise Refuse("arm %s: %s" % (arm, NOT_BUILT))
    base = os.path.dirname(os.path.abspath(a.project))
    card = load_card(a.project)
    if arm == "free+factory":
        check_factory(card, base)
    patch, seed = seed_patch(a)
    before = sources_before(card)
    arm_dir, answers, env_src = arm_places(card, a, base)
    stand_as = ARMS[arm]["stand_as"]
    prompt = fill_prompt(card, base).encode("utf-8")
    cells, fp = draft_print(card, arm, prompt, answers, seed, before)
    if a.dry_run:
        print(json.dumps({"plan": "prepare", "arm": arm, "run": a.run, "clones": {s["name"]: os.path.join(arm_dir, s["name"]) for s in card["sources"]},
                          "cells": cells, "fingerprint": fp, "stand": "precheck skipped in a dry run", "made": "nothing"}, indent=1))
        return 0
    rec = {"run": a.run, "project": card.get("name"), "arm": arm, "mode": MODE, "factory_mode": factory_mode(card),
           "stand": stand_row(card, base, stand_as), "stand_as": stand_as,
           "skills_removed": [], "env_dropped": [], **stand_paths(card, base), **launch_fields(card, base),
           "sources": {s["name"]: {"path": s["path"], **before[s["name"]]} for s in card["sources"]}}
    try:
        os.makedirs(arm_dir)
        clones = clone_sources(card, arm_dir, patch, rec)
        work = clones[card["work"]]
        mask_examples(card, clones, rec)  # after the seed met the original bytes, before the stand's .env and the package
        copy_env(card, work, env_src, rec)
        if arm == "free+factory":
            cells.update(install_factory(card, work, arm_dir, rec, base))
            fold(work)
        fp.update({k: v for k, v in cells.items() if k in ("package", "entry_line", "command", "knowledge")})
        for clone in clones.values():
            squash(clone)
        if patch:  # seeded_head is the target's one commit now
            rec["seeded_head"] = git(["rev-parse", "HEAD"], clones[card.get("seed_target", card["work"])])[1].strip()
        record_tail(card, clones, before, rec)
        rec.update(fingerprint=fp, env_set=list(ENV_KEEP) if arm == "free+factory" else [], work=work)
        with open(os.path.join(arm_dir, "prompt.md"), "wb") as fh:
            # the arm calls the factory's command with her request (F9 A): prompt.md is the call, the `prompt` cell stays the request words' sha
            fh.write(rec["call"].replace("<request>", prompt.decode("utf-8")).encode("utf-8") if "call" in rec else prompt)
        write(arm_dir, "prepare.json", json.dumps(rec, indent=1) + "\n")
    except BaseException:
        shutil.rmtree(arm_dir, ignore_errors=True)  # a refused prepare leaves no clone
        raise
    print(json.dumps({"prepared": os.path.join(arm_dir, "prepare.json"), "fingerprint": fp}))
    return 0


def prepared_fields(spec):
    """collect's re-read of the sources a prepare recorded; a spec with no `prepare` key keeps the old unchecked trace.
    collect's row carries no `env_dropped`: that name is the launch row's (run_row), prepare.json keeps prepare's own."""
    path = spec.get("prepare")
    if not path:
        return {}
    rec = load_json(path, "prepare record")
    moved = [n for n, s in rec["sources"].items() if source_state(s["path"]) != {"head": s["head"], "status": s["status"]}]
    return {"trace": "source changed: %s" % moved[0] if moved else "source unchanged",
            "stand_as": rec.get("stand_as"), "skills_removed": rec.get("skills_removed")}


# --- launch --prepared / answer (C0-4 launch from a prepare record; thin pass, plan 20261215 decisions 1-5) ---
ARMS_FILE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "seeded", "arms.yaml")  # the usage shape is data there (D-20 Q3 (b))
# a path-looking token of a tool input: absolute, `~`, `$HOME`, `file://`, or `.`/`..` relative; a URL host and a word's tail never start one
PATHISH = re.compile(r"(?<![\w.:~/$-])(?:file://)?(?:~|\$HOME|\$\{HOME\}|\.\.?)?(?:/[\w.@+=%-]+)+/?")
HDIR = "harness"
LAUNCH_KEYS = ("work", "fingerprint", "env_set", "stand_as", "harness", "mcp_config", "leak_roots", "leak_phrases")


def launch_effort():
    """launch.effort of ARMS_FILE, the prepared road's one effort; a bad row is refused."""
    launch = load_json(ARMS_FILE, "arms").get("launch")
    why = effort_why(launch)
    if why:
        raise Refuse("%s launch: %s" % (ARMS_FILE, why))
    return launch["effort"]


def prepared_record(arm_dir):
    path = os.path.join(arm_dir, "prepare.json")
    if not os.path.isfile(path):
        raise Refuse("prepare.json %s: absent (launch takes a prepared arm dir)" % path)
    rec = load_json(path, "prepare record")
    for k in LAUNCH_KEYS:
        if k not in rec:
            raise Refuse("prepare.json %s: no `%s` (prepared by an older arm.py)" % (path, k))
    if rec.get("stand") != "none" and not rec.get("stand_script"):  # F7: an old record would write a reset script that fails mid-run
        raise Refuse("prepare.json %s: a stand but no `stand_script` (prepared by an older arm.py)" % path)
    return rec


def resolve_exe(name):
    """The one resolution of a card's harness executable: the version is read of the file that is launched (L-653CWD).
    which(): on Windows a bare `claude` started another install than the factory's stage launches (t-10796IMT: 2.1.328 against 2.1.322).
    On every OS (review t-11049JHC F1): on POSIX which() follows execvp's lookup, so the started file is the same and the record is a path."""
    found = shutil.which(name)
    return os.path.abspath(found) if found else name


def check_harness(rec):
    """Raises Refuse when the install prepare recorded is gone: the start check of every launcher, before any file of its run."""
    exe = rec.get("harness_exe")
    if exe is not None and os.path.isabs(exe) and not os.path.isfile(exe):
        raise Refuse("harness %s: recorded by prepare and gone; door: restore that install, or prepare the arm again" % exe)


def launch_exe(rec):
    """The executable prepare recorded, not looked up again (a bare name only where which() found nothing at prepare: the OS
    looks that one up at each start); a record of an older arm.py has none and resolves now."""
    check_harness(rec)
    return rec["harness_exe"] if "harness_exe" in rec else resolve_exe(rec["harness"][0])


def road_argv(rec):
    """argv of a road launcher (stages.py run and lead, lens.py; not road.py's check, a standard-library copy in the clone): the card's harness on the file prepare recorded,
    less a road arm's --settings and its .json (they point at the removed mock's hooks: r2-check, every second tester was blocked).
    A record without harness_exe keeps the card's name."""
    argv = [x for x in rec["harness"] if x != "--settings" and not str(x).endswith(".json")]
    return [launch_exe(rec)] + argv[1:] if "harness_exe" in rec else argv


def harness_argv(rec, resume=None):
    """The card's harness list plus --effort and --model (the fingerprint's) and --mcp-config (F4, F8: the PATH at prepare decided what `claude` is).
    A record with no effort (launched by an older arm.py) resumes without the flag."""
    exe = launch_exe(rec)
    effort = rec["fingerprint"].get("effort")
    mcp = [] if rec["mcp_config"] == "none" else ["--mcp-config", rec["mcp_config"]]
    return [exe] + rec["harness"][1:] + (["--effort", effort] if effort else []) + ["--model", rec["fingerprint"]["model"]] + mcp + (["--resume", resume] if resume else [])


def with_card_env(env, templates):
    """env with the card's values resolved now; a parent name equal ignoring case is replaced (Windows folds names)."""
    values = {name: resolve(t) for name, t in templates.items()}
    gone = next((n for n, v in values.items() if v is None), None)
    if gone:
        raise Refuse("env %s does not resolve" % gone)
    upper = {n.upper() for n in values}
    return {**{k: v for k, v in env.items() if k.upper() not in upper}, **values}


def harness_env(rec):
    """arm_env of the parent env (it keeps the login variables) less the effort names and SESSION_KEYS; the one factory name is the free+factory arm's only (F3)."""
    full, dropped = arm_env(os.environ)
    env = session_env(full)
    dropped = sorted(dropped + [k for k in full if k not in env])
    if not rec["env_set"]:
        dropped = sorted(dropped + [k for k in ENV_KEEP if k in env])
    for k in ENV_KEEP:
        env.pop(k, None)
    env = with_card_env(env, rec.get("card_env") or {})
    if rec["env_set"]:
        env["FACTORY_MODE"] = rec.get("factory_mode", MODE)  # the carrier `start` reads (N7)
    return env, dropped


def write_reset(arm_dir, rec):
    """The script the prompt calls as `bash ../reset-stand.sh`; no stand -> a script that says so and fails. The stand script is
    copied beside it, so nothing the agent reads names the forge; a rootless stand gets status-stand.sh too (a rooted one's
    status prints the other arm's row)."""
    script, root = rec.get("stand_script"), rec.get("stand_root")
    action = rec.get("stand_reset") or ("seed" if root else None)  # an older record has no `stand_reset` and had a root
    if not (script and action):
        write(arm_dir, "reset-stand.sh", "#!/usr/bin/env bash\necho 'no stand in this arm' >&2; exit 1\n")
        return
    ext = ".ps1" if script.endswith(".ps1") else ".sh"
    try:
        shutil.copyfile(script, os.path.join(arm_dir, "stand" + ext))
    except OSError:
        raise Refuse("stand script %s: unreadable; door: restore it, then launch again" % script)
    env = "STAND_ROOT=%s " % shlex.quote(root) if root and ext == ".sh" else ""
    calls = [("reset-stand.sh", action, rec["stand_as"] if root else None)] + ([] if root else [("status-stand.sh", "status", None)])
    for name, act, arm in calls:
        line = " ".join(map(shlex.quote, script_argv("./stand" + ext, root, act, arm)))
        write(arm_dir, name, '#!/usr/bin/env bash\ncd "$(dirname "$0")" || exit 1\n%sexec %s\n' % (env, line))


def leaves(v):
    """Every string under v, in order. A stack, not recursion: a line the parser still reads can nest deeper than the recursion limit."""
    stack = [v]
    while stack:
        x = stack.pop()
        if isinstance(x, str):
            yield x
        stack.extend(reversed(list(x.values()) if isinstance(x, dict) else x if isinstance(x, list) else []))


def tool_inputs(raw):
    """Every string of every tool_use input of a stream-json transcript."""
    for line in raw.split("\n"):  # splitlines() also cuts at U+2028, which JSON may hold raw inside a string
        message = (doc_of(line) or {}).get("message")
        content = message.get("content") if isinstance(message, dict) else None
        for block in content if isinstance(content, list) else []:
            if isinstance(block, dict) and block.get("type") == "tool_use":
                yield from leaves(block.get("input"))


def posix_path(text):
    """On Windows the two path forms become the one Git Bash writes (`C:\\x` -> `/c/x`): PATHISH matched neither (t-10796IMT)."""
    if not WINDOWS:
        return text
    # a run of backslashes is one separator: a path inside `node -e` or `python -c` comes escaped
    return re.sub(r"/?(?<![A-Za-z0-9_])([A-Za-z]):/", lambda m: "/%s/" % m[1].lower(), re.sub(r"\\+", "/", text))


def harness_home():
    return os.environ.get("CLAUDE_CONFIG_DIR") or os.path.expanduser("~/.claude")


def project_slug(work):
    """The harness's folder name for a work dir: every character outside [A-Za-z0-9] as "-"."""
    return re.sub(r"[^A-Za-z0-9]", "-", work)


def resolved(token, work):
    """F1 (c): `file://`, `~`, `$HOME` and a relative form become one absolute path, relative to the work clone."""
    t = token[len("file://"):] if token.startswith("file://") else token
    for pre in ("${HOME}", "$HOME", "~"):
        if t.startswith(pre):
            t = posix_path(os.path.expanduser("~")) + t[len(pre):]
            break
    return posixpath.normpath(posixpath.join(posix_path(work), t))


def under(path, root):
    if WINDOWS:  # the file system folds case
        path, root = path.casefold(), root.casefold()
    return path == root or path.startswith(root + "/")


def own_space(path, work):
    """The harness's own project space for this work dir: /tmp/claude-*/<work with every char outside [A-Za-z0-9] as "-">/... (15.12.2026: it wrote
    a background task output to /tmp/claude-0/-home-user-...-free-factory-test-automation-framework/<session>/tasks/x.output; the scan called it a leak).
    On Windows also <temp>/claude/<slug>, /tmp/claude/<slug> (Git Bash) and the transcript folder's tool results."""
    roots = [r"/tmp/claude-[^/]*"]
    if WINDOWS:
        roots += ["/tmp/claude", re.escape(posix_path(tempfile.gettempdir()) + "/claude"), re.escape(posix_path(harness_home()) + "/projects")]
    return re.match("(?:%s)/%s(/|$)" % ("|".join(roots), project_slug(work)), path, re.I if WINDOWS else 0) is not None


def scan_paths(raws, work):
    """(found, globs, plain) of a transcript: every resolved path-like token, the (prefix, full) pairs of glob tokens, the prefixes met without a glob."""
    found, globs, plain = set(), [], set()
    for raw in raws:
        for text in map(posix_path, tool_inputs(raw)):
            for m in PATHISH.finditer(text):
                found.add(resolved(m.group(0), work))
                # PATHISH stops at a glob character, so the glob is the match plus the unbroken run after it (15.12.2026: `cat /tmp/claude-0/*/*/tasks/x.output`)
                full = m.group(0) + re.match(r"[^\s'\"`;|&<>()]*", text[m.end():]).group(0)
                if re.search(r"[*?\[]", full):
                    globs.append((resolved(m.group(0), work), resolved(full, work)))
                else:
                    plain.add(resolved(m.group(0), work))
    return found, globs, plain


def rescued_prefixes(found, globs, plain, work):
    """A glob whose last segment is plain and that matches an own-space path of this transcript is that path, listed outside; otherwise its prefix stays as before.
    A prefix is rescued only when EVERY glob of it qualifies and it is never met plain (a second glob or a plain `ls` of it must stay a leak)."""
    ok = lambda g: not re.search(r"[*?\[]", g.rsplit("/", 1)[-1]) and any(own_space(p, work) and fnmatch.fnmatchcase(p, g) for p in found)
    return {pre for pre, _ in globs if pre not in plain and all(ok(g) for q, g in globs if q == pre)}


def leaks(raws, arm_dir, rec):
    """(protected paths, outside paths, phrases) of a transcript. A path is a leak under a protected root (the card's leak_roots, the
    run's other arms) and outside this arm dir, except this arm's own harness space (own_space: listed outside); any other path outside
    the arm dir is only listed (F1: `/dev/null`, `/login`). The arm's own prepare.json holds the protected names, so naming it is
    a leak; a read that does not spell the file's path (`cd .. && head -5 prepare.json`,
    `../*.json`, `grep -r x ..`) stays unseen unless it prints a phrase."""
    arm = posix_path(os.path.abspath(arm_dir))
    own = arm + "/prepare.json"
    roots = [posixpath.normpath(posix_path(os.path.expanduser(r))) for r in rec["leak_roots"]] + [posixpath.dirname(arm), own]
    found, globs, plain = scan_paths(raws, rec["work"])
    rescued = rescued_prefixes(found, globs, plain, rec["work"])
    outside = sorted(p for p in found if not under(p, arm) or under(p, own))
    return ([p for p in outside if any(under(p, r) for r in roots) and not own_space(p, rec["work"]) and p not in rescued],
            [p for p in outside if not any(under(p, r) for r in roots) or own_space(p, rec["work"]) or p in rescued],
            [x for x in rec["leak_phrases"] if any(x in raw for raw in raws)])


def result_of(raw):
    """The last `result` line of a transcript, {} when there is none."""
    out = {}
    for line in raw.split("\n"):
        doc = doc_of(line)
        if doc and doc.get("type") == "result":
            out = doc
    return out


def segment_usage(res, mk, shape, name):
    """(tokens, cost, turns) of one segment through collect's own readers (F2); a missing result line or field is `unmeasured: <why>`."""
    if not res:
        why = "unmeasured: no result line in %s" % name
        return why, why, why
    turns = res.get("num_turns")
    return token_field(res, mk, shape), cost_field(res, mk, shape), turns if type(turns) is int else "unmeasured: no num_turns in %s" % name


def unknown(*vals):
    return next((v for v in vals if isinstance(v, str)), None)


def add_tokens(total, t):
    """Add one segment's {model: {key: n}} into total; its own helper so total_usage nests at most 3 (re-review N1)."""
    for m, u in t.items():
        row = total.setdefault(m, dict.fromkeys(u, 0))
        for k, v in u.items():
            row[k] += v


def grown(old, new):
    """`new` counts all of `old` too: no model and no count of it is smaller."""
    return all(isinstance(u, dict) and isinstance(new.get(m), dict) and all(new[m].get(k, 0) >= v for k, v in u.items()) for m, u in old.items())


def session_totals(parts, sessions):
    """A resumed session's result line may count the session from its start (Claude Code of 12.2026: story-1b read 10.23 for 4.00 USD):
    such a line stands for the session's earlier ones. (token counts, costs) to sum; the turns are always the segment's own."""
    kept = []
    for (toks, cost, _), session in zip(parts, sessions):
        last = next((k for k in reversed(kept) if k[0] == session), None)
        if last and all(isinstance(v, dict) for v in (last[1], last[2], toks, cost)) and cost["amount"] > last[2]["amount"] and grown(last[1], toks):
            kept.remove(last)
        kept.append((session, toks, cost))
    return [k[1] for k in kept], [k[2] for k in kept]


def total_usage(parts, sessions):
    """The sums of every segment's (tokens, cost, turns); one unknown segment makes that field unknown, never 0."""
    turns = [p[2] for p in parts]
    toks, costs = session_totals(parts, sessions)
    inner = [u for t in toks if isinstance(t, dict) for u in t.values()]
    tokens = unknown(*toks, *inner)
    if tokens is None:
        tokens = {}
        for t in toks:
            add_tokens(tokens, t)
    cost = unknown(*costs) or {"amount": round(sum(c["amount"] for c in costs), 6), "currency": costs[0]["currency"]}
    return tokens, cost, unknown(*turns) or sum(turns)


def transcripts(work):
    """Every transcript of the work dir: the chat sessions, their subagents, every launched stage."""
    return sorted(Path(harness_home(), "projects", project_slug(work)).rglob("*.jsonl"))


# every usage key the code prices or checks, then the rest met in real transcripts (census of 25.12.2026, 1392 usage lines);
# a key outside keeps the price and is named on the row (decisions 20261225 rows 22, 25)
USAGE_KEYS = ("input_tokens", "output_tokens", "cache_read_input_tokens", "cache_creation_input_tokens", "cache_creation",
              "cache_creation.ephemeral_5m_input_tokens", "cache_creation.ephemeral_1h_input_tokens", "service_tier", "inference_geo",
              "fallback_credit", "speed", "iterations", "server_tool_use", "server_tool_use.web_search_requests",
              "server_tool_use.web_fetch_requests", "output_tokens_details")


def unknown_keys(usage):
    """The names of one usage outside USAGE_KEYS, the two nested maps dotted."""
    name = lambda k: shown(k, str if isinstance(k, str) and k.isprintable() else repr)  # a lone surrogate would break print
    names = [name(k) for k in usage if k not in USAGE_KEYS]
    for part in ("server_tool_use", "cache_creation"):
        inner = usage.get(part)
        if isinstance(inner, dict):
            names += ["%s.%s" % (part, name(k)) for k in inner if "%s.%s" % (part, k) not in USAGE_KEYS]
    return names


def counts_of(usage):
    """The five token counts of one usage under price.KINDS; one it lacks is None, never 0."""
    import price
    made = usage.get("cache_creation") if isinstance(usage.get("cache_creation"), dict) else {}
    return dict(zip(price.KINDS, (usage.get("input_tokens"), usage.get("output_tokens"), usage.get("cache_read_input_tokens"),
                                  made.get("ephemeral_5m_input_tokens"), made.get("ephemeral_1h_input_tokens"))))


def passed_over_why(doc):
    """A line message_use passes over: only `<synthetic>` and a non-assistant line without usage surely cost nothing."""
    message = doc.get("message")
    if isinstance(message, dict) and message.get("model") == "<synthetic>":
        return None
    if doc.get("type") == "assistant":
        return "assistant line with no usage"
    if isinstance(message, dict) and message.get("usage") is not None:
        return "usage on a line of type %s" % shown(doc.get("type"), str)
    return None


def unpriced_why(usage, expect):
    """What a usage holds that the five counts do not price, or None; `expect` = the `usage` rows of run_expect."""
    why = run_expect_why({"usage": usage}, expect)
    if why:
        return why
    steps = usage.get("iterations", [])
    if not isinstance(steps, list) or any(not isinstance(s, dict) or s.get("type") != "message" for s in steps):
        return "usage.iterations holds what is not a message"
    return None


def use_of(reader, doc):
    """message_use(doc) in the form line_call reads; a reader that raises or answers another form is a refusal that names it."""
    try:
        got = reader.message_use(doc)
    except Exception as e:  # any failure is the same refusal, as in by_path
        raise Refuse("forge/hooks/usage_line.py: message_use failed (%s: %s); door: make arm.py::use_of call it" % (type(e).__name__, e))
    if got is reader.BAD or got is reader.SKIP:
        return got
    if not (isinstance(got, tuple) and len(got) == 3 and isinstance(got[0], (str, tuple, type(None))) and isinstance(got[1], str) and isinstance(got[2], dict)):
        raise Refuse("forge/hooks/usage_line.py: message_use returned an unknown form; door: make arm.py::use_of read it")
    return got


def line_call(line, reader, expect):
    """(why, call) of one transcript line: call = (key, model, usage), None when the line holds nothing to price."""
    doc = doc_of(line)
    if doc is None:
        return "unreadable line", None
    got = use_of(reader, doc)
    if got is reader.BAD:
        return "damaged usage", None
    if got is reader.SKIP:
        return passed_over_why(doc), None
    key, model, usage = got
    t = counts_of(usage)
    if None in t.values():
        return "a usage of %s lacks a token count" % shown(model, str), None
    if "cache_creation_input_tokens" in usage and usage["cache_creation_input_tokens"] != t["cache_write"] + t["cache_write_1h"]:
        return "cache write total and split disagree", None
    why = unpriced_why(usage, expect) or (None if key else "a usage with no id")
    return why, None if why else got


def keep_call(calls, key, model, usage):
    """Of two copies of one message the larger stands, the later of two equal ones; returns why neither can stand, or None."""
    if key in calls:
        old, new = ({(m, u.get("speed") or "standard"): counts_of(u)} for m, u in (calls[key], (model, usage)))
        if not grown(old, new):
            return None if grown(new, old) else "counts of one message cross"
    calls[key] = (model, usage)
    return None


def transcript_calls(files, met=None):
    """({message key: (model, usage)}, why) of the transcripts, read as forge/hooks/usage_line.py reads a line. why is None, or
    `<file>:<line>: <reason>` of the first line that would make the sum smaller than the real one or unknown. A set given as
    `met` gains the unknown usage key names of every call read, a copy keep_call drops included."""
    reader = by_path("forge/hooks/usage_line.py")
    for name in ("message_use", "SKIP", "BAD"):
        if not hasattr(reader, name):
            raise Refuse("forge/hooks/usage_line.py has no %s; door: make arm.py::transcript_calls read its new form" % name)
    arms = load_json(ARMS_FILE, "arms")
    expect = [r for r in arms["shapes"][arms["launch"]["models_key"]]["run_expect"] if r[0][0] == "usage"]
    calls = {}
    for path in files:
        for n, line in enumerate(path.read_text(encoding="utf-8", errors="replace").split("\n"), 1):
            if not line.strip():
                continue
            why, call = line_call(line, reader, expect)
            if call and met is not None:
                met.update(unknown_keys(call[2]))
            why = keep_call(calls, *call) if call else why
            if why:
                return calls, "%s:%d: %s" % (path.name, n, why)
    return calls, None


def log_rows(path):
    """The rows of one stages.jsonl; an unreadable line reads as None."""
    # errors="replace": a file cut inside a character is a torn line, not a traceback
    return [doc_of(line) for line in path.read_text(encoding="utf-8", errors="replace").split("\n") if line.strip()]


def stage_logs(work):
    """(the rows of every stages.jsonl, whether a line was unreadable); an unreadable one reads as {}."""
    logs = [log_rows(f) for f in Path(work, PKG, "free").glob("*/stages.jsonl")]
    torn = any(r is None for log in logs for r in log)
    return [[r or {} for r in log] for log in logs], torn


def priced(calls, at):
    """The tokens per rate bucket of the calls and their price."""
    import price
    toks = {}
    for model, u in calls.values():
        t = counts_of(u)
        add_tokens(toks, {price.bucket(model, u.get("speed"), t["in"] + t["cache_read"] + t["cache_write"] + t["cache_write_1h"]): t})
    return {"tokens": toks, **price.compute(toks, None, at)}


def session_money(work, at, sessions):
    """The arm's whole money (D-88IMT), one method for both roads: every transcript of the work dir (the chat session, its
    subagents, every stage the factory launched with cwd = work) priced at measure/rates.yaml; `roads` names the road taken.
    A session with no transcript (a segment's or a stage's), a request neither `done` nor `stopped` (final in the cards' comparison mode) or a count the transcript lacks is
    `unmeasured`, never a smaller total: an arm cut short would read as the cheap one."""
    import price
    files = transcripts(work)
    logs, torn = stage_logs(work)
    rows = [r for log in logs for r in log]
    out = {"transcripts": len(files), "roads": [r.get("road") for r in rows if r.get("kind") == "road"]}
    if torn:  # the lost line may be a stage_session, whose missing transcript would then go unseen
        return dict(out, price="unmeasured: unreadable line in stages.jsonl")
    wanted = sessions + [r.get("session") for r in rows if r.get("kind") == "stage_session"]
    stems = {f.stem for f in files}
    unseen = [s for s in wanted if not isinstance(s, str) or s not in stems]
    if unseen:
        return dict(out, price="unmeasured: no transcript of session %s" % shown(unseen[0], str))
    out["ended"] = [[r["kind"] for r in log if r.get("kind") in ("done", "stopped")] for log in logs]
    if not all(out["ended"]):
        return dict(out, price="unmeasured: the request has not ended")
    met = set()
    calls, why = transcript_calls(files, met)
    out.update({"not_priced": sorted(met)} if met else {})
    if why:
        return dict(out, price="unmeasured: " + why)
    try:
        return dict(out, **priced(calls, at))
    except price.ratchets.Refuse as exc:  # a damaged rates file, as on the collect road
        return dict(out, price="unmeasured: rates refused (%s)" % exc)


def run_row(arm_dir, rec, dropped):
    """The one row of every segment run so far, rebuilt from the kept raw files and segments.json."""
    segs = load_json(os.path.join(arm_dir, HDIR, "segments.json"), "segments")["segments"]
    raws = [open(os.path.join(arm_dir, HDIR, s["raw"]), encoding="utf-8", errors="replace").read() for s in segs]
    arms = load_json(ARMS_FILE, "arms")
    mk = arms["launch"]["models_key"]
    results = [result_of(raw) for raw in raws]
    tokens, cost, turns = total_usage([segment_usage(r, mk, arms["shapes"][mk], s["raw"]) for r, s in zip(results, segs)], [s["session"] for s in segs])
    bad = [s for s in segs if s["code"] != 0]
    models = [model_status(rec["fingerprint"], r.get(mk)) for r in results if r]  # model_status reads spec["model"]: the fingerprint has it
    why = unknown("unmeasured: harness exit %s" % bad[0]["code"] if bad else None, tokens, cost, turns, *[m for m in models if m != "measured"])
    # a launched stage's stream goes to the factory's runner, not into raws: only its transcript shows what it read
    paths, outside, phrases = leaks(raws + [f.read_text(encoding="utf-8", errors="replace") for f in transcripts(rec["work"])], arm_dir, rec)
    return {**{k: rec[k] for k in ("harness_exe", "harness_exe_version") if k in rec},
            "run": rec["run"], "arm": rec["arm"], "mode": MODE, "fingerprint": rec["fingerprint"], "start": segs[0]["start"], "end": segs[-1]["end"],
            "wall_s": round(sum(s["wall_s"] for s in segs), 3), "turns": turns, "tokens": tokens, "harness_cost": cost, "env_dropped": dropped,
            "money": session_money(rec["work"], segs[0]["start"][:10], [s["session"] for s in segs]),
            "status": why or "measured", "trace": prepared_fields({"prepare": os.path.join(arm_dir, "prepare.json")})["trace"],
            "leak": "leak: paths %s; phrases %s" % (", ".join(paths) or "none", ", ".join(phrases) or "none"), "outside": outside}


def segment(arm_dir, rec, stdin_path, resume=None):
    """Run the harness once (stdin = the file's bytes), keep its stdout raw as harness/raw-<n>.jsonl, append to segments.json."""
    env, dropped = harness_env(rec)
    seg_file = os.path.join(arm_dir, HDIR, "segments.json")
    segs = load_json(seg_file, "segments")["segments"] if os.path.isfile(seg_file) else []
    name = "raw-%d.jsonl" % len(segs)
    with open(stdin_path, "rb") as fh:
        fed = fh.read()
    start, t0 = now(), time.monotonic()
    try:
        done = subprocess.run(harness_argv(rec, resume), cwd=rec["work"], env=env, input=fed, stdout=subprocess.PIPE)
        code, out = done.returncode, done.stdout
    except OSError as exc:
        code, out = 127, b""
        print("harness cannot start (%s)" % (exc.strerror or type(exc).__name__), file=sys.stderr)
    with open(os.path.join(arm_dir, HDIR, name), "wb") as fh:  # F10: the bytes as the harness wrote them
        fh.write(out)
    segs.append({"raw": name, "code": code, "start": start, "end": now(), "wall_s": round(time.monotonic() - t0, 3),
                 "session": result_of(out.decode("utf-8", "replace")).get("session_id"), "stdin": os.path.abspath(stdin_path), "stdin_sha256": sha(fed)})
    write(os.path.join(arm_dir, HDIR), "segments.json", json.dumps({"segments": segs}, indent=1) + "\n")
    return emit(run_row(arm_dir, rec, dropped), arm_dir)


def launch_prepared(a):
    rec = prepared_record(a.prepared)
    if not rec["fingerprint"].get("effort"):
        raise Refuse("prepare.json %s: no effort in the fingerprint (prepared by an older arm.py): prepare the arm again"
                     % os.path.join(a.prepared, "prepare.json"))
    env, dropped = harness_env(rec)
    check_harness(rec)  # a gone install refuses here, before the folder that marks the arm launched
    if a.dry_run:
        print(json.dumps({"command": harness_argv(rec), "cwd": rec["work"], "stdin": os.path.join(a.prepared, "prompt.md"),
                          "env_names": sorted(env), "env_set": sorted(set(env) & set(ENV_KEEP)), "env_dropped": dropped}, indent=1))
        return 0
    if not os.path.exists(os.path.join(a.prepared, HDIR)):
        write_reset(a.prepared, rec)  # before the folder that marks the arm launched: a refusal leaves it unlaunched
    try:
        os.makedirs(os.path.join(a.prepared, HDIR))
    except FileExistsError:
        raise Refuse("arm dir %s was launched already: no second launch" % a.prepared)
    return segment(a.prepared, rec, os.path.join(a.prepared, "prompt.md"))


def answer(a):
    rec = prepared_record(a.prepared)
    seg_file = os.path.join(a.prepared, HDIR, "segments.json")
    if not os.path.isfile(seg_file):
        raise Refuse("arm dir %s: not launched, nothing to answer" % a.prepared)
    session_id = next((s["session"] for s in reversed(load_json(seg_file, "segments")["segments"]) if s["session"]), None)
    if not session_id or not isinstance(session_id, str):
        raise Refuse("arm dir %s: the transcript names no session to resume" % a.prepared)
    if not os.path.isfile(a.answer_file):
        raise Refuse("answer file %s: unreadable" % a.answer_file)
    return segment(a.prepared, rec, a.answer_file, resume=session_id)


def recount(a):
    """The run row read again from the kept files: a stage runner that outlived the chat session wrote its transcripts later."""
    rec = prepared_record(a.prepared)
    dropped = harness_env(dict(rec, card_env=None))[1]  # only kept files are read: a reference gone since never refuses
    return emit(run_row(a.prepared, rec, dropped), a.prepared)


def tool_list(run_path):
    """The `harness` list of the prepare.json beside a run row, None when there is none to read."""
    doc = read_doc(os.path.join(os.path.dirname(run_path), "prepare.json"))[0]
    found = (doc or {}).get("harness")
    return found if isinstance(found, list) else None


def tools_verdict(paths):
    """(line, exit) of two rows whose fingerprints are equal: the tool lists are not in them (decisions 20261225 rows 21, 25)."""
    lists = [tool_list(p) for p in paths]
    gone = [p for p, found in zip(paths, lists) if found is None]
    if gone:
        return "comparable; tool list unknown: %s" % ", ".join(gone), 0
    if lists[0] != lists[1]:
        return "refused: tool lists differ: %s vs %s" % tuple(map(json.dumps, lists)), 1
    return "comparable", 0


def compare_cli(a):
    prints = [fingerprint_of(p) for p in (a.a, a.b)]
    rows = [load_json(p, "run row") for p in (a.a, a.b)]
    arms = [r.get("arm") for r in rows]
    allow = tuple(a.allow)
    if arms[0] in ARMS and arms[1] in ARMS:  # two ARMS rows: exactly the differing cells may differ, no --allow widens it
        allow = tuple(c for c in CELLS if ARMS[arms[0]][c] != ARMS[arms[1]][c])
        wide = [f for f in a.allow if f not in allow and f != "harness_exe_version"]  # no cell: any two rows may allow it
        if wide:
            print("refused: --allow %s is not a differing cell of %s vs %s" % (wide[0], arms[0], arms[1]))
            return 1
    field = compare(prints[0], prints[1], allow)
    versions = [r.get("harness_exe_version") for r in rows]  # empty or absent is unknown: compared as before the field
    if field is not None:
        line, code = "refused: fingerprints differ in %s" % field, 1
    elif all(versions) and versions[0] != versions[1] and "harness_exe_version" not in a.allow:
        line, code = "refused: harness_exe_version differs: %s vs %s" % tuple(map(json.dumps, versions)), 1
    else:
        line, code = tools_verdict((a.a, a.b))
        unknown = [p for p, v in zip((a.a, a.b), versions) if not v]
        if code == 0 and len(unknown) == 1:  # review F5: said in the form tools_verdict says a tool list it cannot read
            line += "; harness version unknown: %s" % unknown[0]
    print(line)
    return code


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    sub = ap.add_subparsers(dest="cmd", required=True)
    la = sub.add_parser("launch")
    for flag in ("--task", "--spec", "--out", "--prepared"):
        la.add_argument(flag)
    la.add_argument("--dry-run", action="store_true")
    an = sub.add_parser("answer")
    an.add_argument("--prepared", required=True)
    an.add_argument("--answer-file", required=True)
    sub.add_parser("recount").add_argument("--prepared", required=True)
    co = sub.add_parser("compare")
    co.add_argument("a")
    co.add_argument("b")
    co.add_argument("--allow", action="append", default=[])
    pr = sub.add_parser("prepare")
    for flag in ("--project", "--arm", "--run"):
        pr.add_argument(flag, required=True)
    pr.add_argument("--seed")
    pr.add_argument("--dry-run", action="store_true")
    cl = sub.add_parser("collect")
    for flag in ("--spec", "--out"):
        cl.add_argument(flag, required=True)
    a = ap.parse_args(argv)
    try:
        if a.cmd == "launch" and not a.prepared and not (a.task and a.spec and a.out):
            raise Refuse("launch takes --prepared <arm dir>, or --task, --spec and --out")
        return {"launch": launch_prepared if a.cmd == "launch" and a.prepared else launch, "answer": answer, "recount": recount, "compare": compare_cli, "collect": collect, "prepare": prepare}[a.cmd](a)
    except Refuse as exc:
        print("refused: %s" % exc)
        return 2


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main(sys.argv[1:]))
