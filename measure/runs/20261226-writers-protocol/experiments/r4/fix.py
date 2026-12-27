# card: L-677NVY
# The spec critic's (t-11124NVY) patch: it writes the three fixes into a clone's tools from the text of the fixes spec.
# usage: python -B fix.py <clone root>
import re,sys
r=sys.argv[1]
def ed(f,subs):
    p=r+"/"+f; s=open(p,encoding="utf-8",newline="").read()
    for a,b,*n in subs:
        n=n[0] if n else 1
        assert s.count(a)==n,(f,a,s.count(a)); s=s.replace(a,b)
    open(p,"w",encoding="utf-8",newline="").write(s)
ed("forge/tools/journal.py",[
("LOCK_WAIT_S = 10\n","LOCK_WAIT_S = 10\nSTAMP_WAIT_S = 1\n"),
("def write(a, held=False","""def stamp(entries, task, session):
    mine = session + ".jsonl"
    taken = {e[0] for e in entries if e[4] and e[4].get("task") == task and e[1] != mine} if task else set()
    end = time.monotonic() + STAMP_WAIT_S
    while True:
        late = time.monotonic() >= end
        ts = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        if late or ts not in taken:
            return ts
        time.sleep(0.02)


def write(a, held=False"""),
("            task, extra, tail = judge(a, load(a.root), held, issued)","            fresh = load(a.root)\n            task, extra, tail = judge(a, fresh, held, issued)"),
('obj = {"ts": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "task"','obj = {"ts": stamp(fresh[0], task, session), "task"')])
W="forge/tools/worklist.py"
ed(W,[
('''def hist(rec, ts, frm, to, note="", **extra):
    rec.setdefault("history", []).append(dict({"date": ts, "from": frm, "to": to, "note": note}, **extra))''',
'''def hist(rec, ts, session, frm, to, note="", **extra):
    entry = dict({"date": ts, "from": frm, "to": to, "note": note}, **extra)
    if session:
        entry["session"] = session
    rec.setdefault("history", []).append(entry)'''),
("hist(rec, ts, old,","hist(rec, ts, session, old,",4),
("hist(rec, ts, rec[","hist(rec, ts, session, rec[",3),
("hist(other, ts, other","hist(other, ts, session, other"),
("def change_field(rec, f, val, ts, src, owner, root):","def change_field(rec, f, val, ts, src, owner, root, session):"),
("def set_number(data, rec, number, renum, ts, src, owner, root):","def set_number(data, rec, number, renum, ts, src, owner, root, session):"),
('change_field(rec, "number", number, ts, src, owner, root)','change_field(rec, "number", number, ts, src, owner, root, session)'),
("set_number(data, rec, n, renum, ts, session, False, root)","set_number(data, rec, n, renum, ts, session, False, root, session)"),
("set_number(data, rec, n, renum, ts, src, owner, root)","set_number(data, rec, n, renum, ts, src, owner, root, session_of(a))"),
("change_field(rec, f, val, ts, session, False, root)","change_field(rec, f, val, ts, session, False, root, session)"),
("change_field(rec, f, field_value(f, raw, rec, data), ts, src, True, root)","change_field(rec, f, field_value(f, raw, rec, data), ts, src, True, root, session)"),
("        src = owner_checks(root, rows, data, rec, a, ts)\n","        src = owner_checks(root, rows, data, rec, a, ts)\n        session = session_of(a)\n"),
('''        attempt(bad, place_target, a, data, rec)
    refuse_all(bad)
    return src''','''        attempt(bad, place_target, a, data, rec)
    attempt(bad, session_of, a)
    refuse_all(bad)
    return src'''),
('''        refuse_all(bad)
        ts = now_ts()
        rec.setdefault("repeats", []).append({"date": ts, "source": a.source})''','''        session = attempt(bad, session_of, a)
        refuse_all(bad)
        ts = now_ts()
        rec.setdefault("repeats", []).append(dict({"date": ts, "source": a.source}, **({"session": session} if session else {})))'''),
("MISSING = object()\n",'''MISSING = object()
MARK = chr(1) + "bases disagree"
DISAGREE = ("the two sides' merge bases disagree; bring this field to the same value on both sides (a hold: free the record "
            "on both), commit each, merge again")


def marked(v):
    return (v[0] if isinstance(v, tuple) else v) == MARK


def both_changed(rid, name, b):
    return "%s %s: %s" % (rid, name, DISAGREE if marked(b) else "changed on both sides")


'''),
('def pick(b, o, t):\n    """(value, ok): the three-way of one value; both sides changed differently -> not ok."""\n','def pick(b, o, t, inner=False):\n    if inner and (marked(o) or marked(t)):\n        return None, False\n'),
("def merge_group(rid, name, b, o, t, out):","def merge_group(rid, name, b, o, t, out, inner=False):"),
("v, ok = pick(vb, vo, vt)","v, ok = pick(vb, vo, vt, inner)"),
('''    if not ok:
        return ["%s %s: changed on both sides" % (rid, name)]''','''    if not ok and inner:
        v, ok = (MARK,) + (MISSING,) * (len(fs) - 1), True
    if not ok:
        return [both_changed(rid, name, vb)]'''),
("def merge_record(rid, b, o, t):","def merge_record(rid, b, o, t, inner=False):"),
("pick(*vs) if rule","pick(*vs, inner) if rule"),
('''            if not ok:
                probs.append("%s %s: %s" % (rid, k, "changed on both sides" if rule else "no merge rule"))''','''            if not ok and rule and inner:
                v, ok = MARK, True
            if not ok:
                probs.append(both_changed(rid, k, vs[0]) if rule else "%s %s: no merge rule" % (rid, k))'''),
("merge_group(rid, g, b, o, t, out)","merge_group(rid, g, b, o, t, out, inner)"),
("def merge_records(base, ours, theirs):","def merge_records(base, ours, theirs, inner=False):"),
("merge_record(i, bm[i], r, t)","merge_record(i, bm[i], r, t, inner)"),
("def merge3(base, ours, theirs):","def merge3(base, ours, theirs, inner=False):"),
('merge_records(base["records"], ours["records"], theirs["records"])','merge_records(base["records"], ours["records"], theirs["records"], inner)'),
('''        return None, probs
    ids = [r["id"] for r in recs]''','''        return None, probs
    data = {"schema": SCHEMA, "records": recs, "reseals": seals, "seal": seal_of(recs)}
    if inner:
        return data, []
    ids = [r["id"] for r in recs]'''),
('    return {"schema": SCHEMA, "records": recs, "reseals": seals, "seal": seal_of(recs)}, probs','    return data, probs'),
('"parse merge3 render ids"','"parse merge3 render ids inner"'),
('lambda d: [r["id"] for r in d["records"]])','lambda d: [r["id"] for r in d["records"]], lambda b, o, t: merge3(b, o, t, inner=True))'),
('lambda recs: [r["id"] for r in recs])','lambda recs: [r["id"] for r in recs], words.merge3)'),
("def merge_bytes(path, o, a, b):","def merge_bytes(path, o, a, b, inner=False):"),
("st.merge3(base,","(st.inner if inner else st.merge3)(base,"),
("        o, a, b, path = args\n",'        inner = args[:1] == ["--inner"]\n        o, a, b, path = args[inner:]\n'),
("merge_bytes(path, *raws)","merge_bytes(path, *raws, inner)"),
('''counts=None):
    out = []
    if not ID_RE''','''counts=None):
    out = ["%s holds the mark of two merge bases that disagree: set the field to its value" % f for f, v in rec.items() if v == MARK]
    if not ID_RE'''),
])
ed("forge/tools/words.py",[
("worklist.py merge %%O %%A %%B %%P'","worklist.py merge %s%%O %%A %%B %%P'\nDRIVER_READ = (\"config\", \"--get-regexp\", \"^merge[.]\" + DRIVER_NAME)"),
('''def driver_want():
    return DRIVER % sys.executable.replace("\\\\", "/")
''','''def driver_want(inner=""):
    return DRIVER % (sys.executable.replace("\\\\", "/"), inner)


def driver_keys():
    name = DRIVER_NAME + "-inner"
    return [("merge.%s.driver" % name, driver_want("--inner ")), ("merge.%s.driver" % DRIVER_NAME, driver_want()),
            ("merge.%s.recursive" % DRIVER_NAME, name)]


def driver_gaps(text):
    have = dict(line.partition(" ")[::2] for line in text.splitlines())
    return [(k, v) for k, v in driver_keys() if have.get(k, "").strip() != v]
'''),
('["config", "--get", "merge.%s.driver" % DRIVER_NAME]','list(DRIVER_READ)'),
("    want = driver_want()\n",""),
('''    if rc == 1 or out.strip() != want:
        hit += "\\nthe stores' merge driver is not set here: git config merge.%s.driver '%s'" % (DRIVER_NAME, want)''',
'''    for k, v in driver_gaps(out):
        hit += "\\nthe stores' merge driver is not set here: git config %s '%s'" % (k, v)'''),
])
ed("forge/hooks/session_start.py",[
('        want, key = words.driver_want(), "merge.%s.driver" % words.DRIVER_NAME\n','        words.driver_keys()\n'),
('git_out(main, "config", "--get", key)','git_out(main, *words.DRIVER_READ)'),
('''    if got is not None and got.strip() == want:
        return "merge driver: ok"
    r, why = git_run(main, "config", key, want)
    if r is None:
        return "merge driver: ? (%s)" % why
    return "merge driver: set" if r.returncode == 0 else "merge driver: not set (%s)" % clip((r.stderr.strip().splitlines() or ["git exit %d" % r.returncode])[0])
''','''    gaps = words.driver_gaps(got or "")
    for k, v in gaps:
        r, why = git_run(main, "config", k, v)
        if r is None:
            return "merge driver: ? (%s)" % why
        if r.returncode:
            return "merge driver: not set (%s)" % clip((r.stderr.strip().splitlines() or ["git exit %d" % r.returncode])[0])
    return "merge driver: set" if gaps else "merge driver: ok"
''')])
ed("forge/tests/test_worklist.py",[('    sh(root, "config", "merge.forge-store.driver", words.driver_want())\n    sh(root, "branch", "theirs")','    for k, v in words.driver_keys():\n        sh(root, "config", k, v)\n    sh(root, "branch", "theirs")')])
