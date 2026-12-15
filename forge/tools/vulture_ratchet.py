# card: C1-9
"""Dead-code ratchet: vulture over the Python tools, against a recorded baseline."""
from collections import Counter
import importlib
import sys

import ratchets
import suppress_ratchet

ROOTS = ("forge/tools", "forge/hooks", "forge/board", "measure/tools")
CONFIDENCE = 60
SPEC = ratchets.Spec("forge/baselines/vulture.json", scope=ratchets.globs(ROOTS))


def check_args(args):
    try:
        importlib.import_module("vulture")
    except ImportError:
        raise ratchets.Refuse("vulture not importable (%s)" % ratchets.INSTALL)


def basis():
    tool = importlib.import_module("vulture")
    return {"tool": "vulture " + tool.__version__, "python": ratchets.python_minor(),
            "roots": list(ROOTS), "constants": {"min_confidence": CONFIDENCE}}


def scan(root, args, data):
    tool = importlib.import_module("vulture").Vulture()
    files = ratchets.scope(root, ROOTS)
    def read(rel, source):
        tool.scan(source, filename=rel)
        if tool.exit_code:
            raise ValueError("vulture could not parse source")
    _, broken, count = ratchets.parse_all(root, files, read)
    counts = Counter(ratchets.encode("%s::%s::%s" % (item.filename.as_posix(), item.typ, item.name))
                     for item in tool.get_unused_code(min_confidence=CONFIDENCE))
    sites = [(identity + ("::x%d" % n if n > 1 else ""), "delete the code, or --update --record <id>") for identity, n in sorted(counts.items())]
    return ratchets.Scan(sites, broken, len(files), count)


def main(argv):
    mod = sys.modules[__name__]
    try:
        done = suppress_ratchet.update_with_record(mod, argv)
        return ratchets.entry(mod, argv) if done is None else done
    except Exception as exc:
        print("cannot judge: %s" % ratchets.describe(exc))
        return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
