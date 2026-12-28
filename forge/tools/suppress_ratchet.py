# card: C1-9
"""Find suppression comments in Python and markers in Go (C1-9)."""
from collections import Counter
import io
import json
import os
import re
import sys
import tokenize

import project
import ratchets

PYTHON_MARKERS = {"noqa": r"\bnoqa\b", "type: ignore": r"\btype:\s*ignore\b", "pragma: no cover": r"\bpragma:\s*no\s+cover\b"}
GO_MARKERS = ("//nolint", "//lint:ignore", "//lint:file-ignore", "//gocognit:ignore", "#nosec")


def patterns(code):
    python = project.paths(code, "suppress")
    return ratchets.suffixed(python, ".py") + ratchets.git_hooks(python) + ratchets.suffixed(project.paths(code, "suppress-go"), ".go")


SPEC = ratchets.Spec("forge/baselines/suppress.json", uses=("suppress", "suppress-go"), keys=("product_root",), shape=patterns)


def of_product(mod, identity):
    """Whether a finding stands under the product's folder; never, for a tool that does not read product_root or a null one."""
    product = mod.SPEC.values.get("product_root")
    return bool(product) and identity.startswith(ratchets.encode(product) + "/")


def basis():
    return {"tool": "suppress/1", "python": ratchets.python_minor(), "roots": list(SPEC.scope),
            "constants": {"python": PYTHON_MARKERS, "go": list(GO_MARKERS)}}


def markers(rel, source):
    found = Counter()
    if rel.endswith(".go"):
        for marker in GO_MARKERS:
            found[marker] += source.count(marker)
    else:
        try:
            comments = (t.string for t in tokenize.generate_tokens(io.StringIO(source).readline) if t.type == tokenize.COMMENT)
            for comment in comments:
                for kind, pattern in PYTHON_MARKERS.items():
                    found[kind] += len(re.findall(pattern, comment, re.IGNORECASE))
        except (tokenize.TokenError, IndentationError) as exc:
            raise ValueError(str(exc)) from exc
    return [(ratchets.encode(rel + "::" + kind + ("::x%d" % count if count > 1 else "")), "found")
            for kind, count in found.items() if count]


def scan(root, args, data):
    files = ratchets.files_of(root, SPEC.scope)
    files = [p for p in files if p.endswith((".py", ".go")) or ratchets.is_python(root, p)]
    def read(root, rel):
        return ratchets.utf8_of(root, rel) if rel.endswith(".go") else ratchets.read_source(root, rel)
    found, broken, count = ratchets.parse_all(root, files, markers, read)
    sites = [site for group in found for site in group]
    rows = {r["id"]: r for r in data.get("rows", [])}
    red = []
    for identity, _ in sites:
        if of_product(sys.modules[__name__], identity):
            record = rows.get(identity, {}).get("record", "")
            if not record or ratchets.resolve(root, record, ("word",)):
                red.append((identity, "product suppression needs a person's word: --update --record W-<n>"))
    return ratchets.Scan(sites, broken, len(files), count, red=red)


def update_with_record(mod, argv):
    """Record initial sites or explicitly authorized additions, then use the shared driver."""
    ap = ratchets.parser(mod.__doc__.split("\n")[0])
    for flag in ("--update", "--basis", "--list"):
        ap.add_argument(flag, action="store_true")
    ap.add_argument("--record")
    args = ap.parse_args(argv)
    if not (args.update and args.record):
        return None
    args.root = ratchets.root_of(args)
    mod.SPEC.load(args.root)
    path = os.path.join(args.root, mod.SPEC.rel)
    data, rows = ratchets.load_list(path, mod.SPEC.rel, mod.SPEC.key, mod.SPEC.field)
    err = ratchets.resolve(args.root, args.record, ratchets.RECORD)
    if err:
        print(err)
        return 1
    if data["basis"] is not None:
        drift = ratchets.check_basis(data["basis"], mod.basis(), ratchets.door(mod.SPEC.rel))
        if drift:
            print(ratchets.drift_line(drift, mod.__file__))
            return 3
    if (args.base or os.environ.get("FORGE_BASE") or "").strip("0"):  # R7: validate a given base only; --update judges nothing against one
        ratchets.base_of(args.root, args.base)
    result = mod.scan(args.root, args, data)
    if result.broken:
        print("refused: --update while a file cannot be parsed")
        return 1
    ratchets.judge_list(result.sites, rows, mod.SPEC.key, result.read, result.files, str,  # a dead scanner empties no list
                        *ratchets.emptying(mod.SPEC, args.root, result.read, True))
    if any(of_product(mod, identity) for identity, _ in result.sites):
        err = ratchets.resolve(args.root, args.record, ("word",))
        if err:
            print(err)
            return 1
    old = {mod.SPEC.key(row): row for row in rows}
    new = []
    for identity, _ in result.sites:
        row = dict(old.get(identity, {"id": identity, "reason": "recorded by " + args.record}))
        if of_product(mod, identity):
            row["record"] = args.record
        new.append(row)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8", errors="backslashreplace", newline="\n") as fh:  # half of a surrogate pair stays an escape
        json.dump({"basis": mod.basis(), "rows": new}, fh, ensure_ascii=False, indent=2)
        fh.write("\n")
    print("updated: %d rows recorded" % len(new))
    return 0


def main(argv):
    mod = sys.modules[__name__]
    try:
        done = update_with_record(mod, argv)
        return ratchets.entry(mod, argv) if done is None else done
    except Exception as exc:
        print("cannot judge: %s" % ratchets.describe(exc))
        return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
