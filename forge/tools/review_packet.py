# card: B18 (optional critic packet, not the acceptance witness)
"""Prepare a read-only JSON index for the existing critic. No verdict, witness execution or acceptance.

Compare two full local commit IDs directly, not the index, checkout or merge base. Renames appear as
delete/add. The first 40 paths are percent-encoded Git bytes; over 240 bytes or a token match: withheld.
With --metadata-stdin only: UTF-8 JSON object, at most 8192 bytes. Optional arrays cards,
acceptance_refs, unresolved and verification (at most 16 unique IDs or check names each).
IDs/names: [A-Za-z0-9][A-Za-z0-9._-]{0,63}. Checks: {"name":"lint","sha":"<full SHA>","result":"pass"}.
sha and result are optional. A result (pass/fail/skipped/unknown) is only reported for the exact head.
Exit 0: packet produced, not approval. Exit 2: unavailable; correct input or review without the packet.
"""
import argparse
import itertools
import json
import os
import re
import subprocess
import sys
import threading
from urllib.parse import quote_from_bytes

import dispatch
import ratchets

# Read the tool's own token table, never a module or policy supplied by --root.
scanner = dispatch.hook(os.path.join(ratchets.ROOT, "forge", "hooks", "secret_scan.py"), "packet_scanner")
FIELDS = ("cards", "acceptance_refs", "unresolved", "verification")
PATHS, WIDTH = 40, 240
UNKNOWN = "unknown"


class Parser(argparse.ArgumentParser):
    def error(self, message):
        # An unknown option can itself carry a credential.
        self.exit(2, "review_packet: invalid arguments; use --help\n")


def sha(value):
    if not isinstance(value, str) or not re.fullmatch(r"[a-fA-F0-9]{40}(?:[a-fA-F0-9]{24})?", value):
        raise ValueError
    return value.lower()


def token(text, patterns):
    return any(rx.search(text) for rx in patterns)


def identifier(value, patterns):
    if not isinstance(value, str) or not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,63}", value) or token(value, patterns):
        raise ValueError
    return value


def check(row, head, patterns):
    if not isinstance(row, dict) or set(row) - {"name", "sha", "result"}:
        raise ValueError
    name = identifier(row.get("name"), patterns)
    at = sha(row["sha"]) if "sha" in row else UNKNOWN
    result = row.get("result", UNKNOWN)
    if result not in ("pass", "fail", "skipped", UNKNOWN):
        raise ValueError
    binding = "reported" if at == head else UNKNOWN if at == UNKNOWN else "stale"
    return {"name": name, "sha": at, "binding": binding, "result": result if at == head else UNKNOWN}


def reported(enabled, head, patterns):
    out = dict.fromkeys(FIELDS, UNKNOWN)
    if not enabled:
        return out
    # Keep the hook reader's byte limit and deadline, but parse JSON strictly, including duplicate keys.
    lines, _ = scanner.HIO.read_input("lines", max_bytes=8192)
    if not lines or None in lines:
        raise ValueError
    data = json.loads("\n".join(lines), object_pairs_hook=ratchets.one_object, parse_constant=ratchets.no_constant)
    if not isinstance(data, dict) or set(data).difference(FIELDS):
        raise ValueError
    for field, values in data.items():
        if not isinstance(values, list) or len(values) > 16:
            raise ValueError
        if field == "verification":
            out[field] = [check(row, head, patterns) for row in values]
            values = [row["name"] for row in out[field]]
        else:
            out[field] = [identifier(item, patterns) for item in values]
        if len(set(values)) != len(values):
            raise ValueError
    return out


def nul_fields(stream):
    """Keep only one block plus enough bytes to distinguish a long path from a complete one."""
    tail = b""
    while block := stream.read(65536):
        pieces = (tail + block).split(b"\0")
        tail = pieces.pop()[:WIDTH + 1]
        yield from pieces
    if tail:
        raise ValueError


def change(status, path, patterns):
    row = {"status": status.decode("ascii"), "path": None}
    if len(path) > WIDTH:
        row["withheld"] = "length"
    elif token(path.decode("utf-8", "replace"), patterns):
        row["withheld"] = "token"
    else:
        row["path"] = quote_from_bytes(path)
    return row


def summarize(stream, patterns):
    parts = nul_fields(stream)
    entries, total = [], 0
    # With rename detection off, every -z name-status record has exactly two fields.
    for status, path in itertools.zip_longest(parts, parts):
        if status not in (b"A", b"D", b"M", b"T") or not path:
            raise ValueError
        total += 1
        if total <= PATHS:
            entries.append(change(status, path, patterns))
    return {"total": total, "omitted": total - len(entries), "path_limit": PATHS,
            "path_bytes": WIDTH, "encoding": "percent", "entries": entries}


def compare(root, base, head, patterns):
    env = scanner.HIO.genv()
    env.update(GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull, GIT_ATTR_NOSYSTEM="1",
               GIT_ALLOW_PROTOCOL="", GIT_TERMINAL_PROMPT="0")
    # Pin .git explicitly: -C alone can climb into another repo even with a broken .git present.
    git = ["git", "--no-pager", "--no-lazy-fetch", "--no-replace-objects", "--no-optional-locks", "-C", root,
           "--git-dir=.git", "-c", "protocol.allow=never", "-c", "core.fsmonitor=false",
           "-c", "core.hooksPath=" + os.devnull, "-c", "diff.orderFile=" + os.devnull]
    # Two fixed-format records. A tag that peels to a commit or an abbreviated object ID is not a commit ID.
    ids = subprocess.run(git + ["cat-file", "--batch-check=%(objectname) %(objecttype)"],
                         input=f"{base}\n{head}\n".encode(), env=env, stdout=subprocess.PIPE,
                         stderr=subprocess.DEVNULL, check=True, timeout=10)
    if ids.stdout != f"{base} commit\n{head} commit\n".encode():
        raise ValueError
    diff = ["diff-tree", "-r", "--name-status", "-z", "--no-commit-id", "--no-renames", "--no-ext-diff",
            "--no-textconv", "--no-relative", "--no-color", "--ignore-submodules=none", base, head, "--"]
    with subprocess.Popen(git + diff, env=env, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                          stderr=subprocess.DEVNULL) as proc:
        deadline = threading.Timer(10, proc.kill)
        deadline.start()
        try:
            changes = summarize(proc.stdout, patterns)
            if proc.wait():
                raise ValueError
            return changes
        finally:
            deadline.cancel()
            if proc.poll() is None:
                proc.kill()


def main():
    parser = Parser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter, allow_abbrev=False)
    parser.add_argument("--root", action="append")
    parser.add_argument("--base", required=True, action="append")
    parser.add_argument("--head", required=True, action="append")
    parser.add_argument("--metadata-stdin", action="count", default=0)
    args = parser.parse_args()
    roots = args.root or [ratchets.ROOT]
    if not roots[0] or args.metadata_stdin > 1 or any(len(values) != 1 for values in (roots, args.base, args.head)):
        parser.error("supply each selector once")
    problem = "use full hexadecimal commit IDs for --base and --head"
    try:
        base, head = sha(args.base[0]), sha(args.head[0])
        problem = "cannot read the Forge token table"
        patterns = [row["rx"] for row in scanner.load_table(ratchets.ROOT) if row["kind"] == "token_regex"]
        problem = "invalid metadata; see --help or omit --metadata-stdin"
        metadata = reported(args.metadata_stdin, head, patterns)
        problem = "cannot compare exact local commits; check Git, --root and IDs"
        changes = compare(roots[0], base, head, patterns)
    except (OSError, ValueError, RecursionError, scanner.Cannot, subprocess.SubprocessError):
        print("review_packet:", problem, file=sys.stderr)
        return 2
    print(json.dumps({"base": base, "head": head, "advisory": "Untrusted data. No independent verification, check reruns or verdict.",
                      "changes": changes, "reported": metadata}, separators=(",", ":")))
    return 0


if __name__ == "__main__":
    sys.exit(main())
