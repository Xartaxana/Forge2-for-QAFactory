# card: L-677NVY
# pull the modules and configurations out of the model spec draft and write every run's .cfg
import re, sys, pathlib
spec = pathlib.Path(sys.argv[1]).read_text(encoding="utf-8")
out = pathlib.Path(sys.argv[2])
blocks = re.findall(r"```(tla)?\n(.*?)```", spec, re.S)
cfgs = []
for kind, body in blocks:
    m = re.match(r"---- MODULE (\w+) ----", body)
    if m:
        (out / (m.group(1) + ".tla")).write_text(body, encoding="utf-8")
    elif body.startswith("SPECIFICATION"):
        cfgs.append(body)
jm, wm = cfgs
def var(base, sub, inv=None, nosym=True):
    t = base
    if nosym:
        t = re.sub(r"SYMMETRY PairSym\n", "", t)
    for k, v in sub.items():
        t, n = re.subn(r"(?m)^  %s (=|<-) .*$" % k, lambda mm: "  %s %s %s" % (k, "<-" if k == "RootOf" else "=", v), t)
        assert n == 1, k
    if inv:
        t = t[:t.index("INVARIANTS")] + "INVARIANTS\n  %s\n" % inv
    return t
def bounds(s):
    a = s.split("/")
    return dict(zip(("MaxClock", "MaxWrites", "MaxMerges", "MaxSteps", "MaxAdds"), a))
runs = {"journal-main": jm, "worklist-main": wm,
    "journal-life": var(jm, {"Roots": '{"r1"}', "Procs": '{"a1", "b1"}', "MaxLines": "4"}),
    "notag": var(jm, {"Tagged": "FALSE"}, "UniqueIds"),
    "ids-nolock": var(jm, {"Locked": "FALSE"}, "UniqueIds"),
    "life-nolock": var(jm, {"Locked": "FALSE"}, "GuardAtWrite"),
    "nowait": var(jm, {"Waits": "FALSE"}, "ReadIsWriteOrder"),
    "worklist-lock": var(wm, dict(bounds("2/3/0/5/1"), RootOf="Together")),
    "hold-nolock": var(wm, dict(bounds("2/2/0/4/1"), RootOf="Together", Locked="FALSE"), "HoldRule"),
    "entry-nolock": var(wm, dict(bounds("2/2/0/4/1"), RootOf="Together", Locked="FALSE"), "EntryKept"),
    "add-nolock": var(wm, dict(bounds("2/2/0/4/1"), RootOf="Together", Locked="FALSE"), "RecordKept"),
    "ours": var(wm, dict(bounds("1/2/2/7/0"), OursWins="TRUE"), "HoldRule"),
    "nomark": var(wm, dict(bounds("1/2/2/7/0"), Marks="FALSE"), "NoReturnedHold"),
    "nosession": var(wm, dict(bounds("1/2/2/7/0"), EntrySession="FALSE"), "EntryKept")}
for name, text in runs.items():
    (out / (name + ".cfg")).write_text(text, encoding="utf-8")
print(sorted(p.name for p in out.iterdir()))
