# card: L-76
"""Archive of agent session transcripts (Claude Code, Codex, the desktop app) for the project memory
(forge/specs/20261223-memory-archive-spec.md).

Every source file is compressed with xz to <memory>/<store>/<relative path>.xz. Files are kept byte for byte,
with one exception chosen by the owner (W-272): from the Claude Code transcripts (`claude-projects`, `*.jsonl`)
whole service lines of the host are dropped -- the request copies (`api-request`, `api-request-blob`,
`api-request-shape`) and two attachment kinds (`prompt_snapshot`, `instructions`). Every other line, a line that
is not JSON included, is kept byte for byte; no line is ever rewritten. The manifest counts what was dropped.

A run is incremental: a source whose size, mtime and filter match the manifest is skipped. Nothing is ever
deleted from the archive: a source that disappeared (the host cleans old transcripts) keeps its archive file.
Only a pure append (the archived source bytes are a prefix of the present source, same filter) replaces the
archive file. Any other change -- a shrink, a rewrite, a filter change -- keeps the old file beside the new one
as <name>.<first 8 hex of the old source sha256>.xz (longer if that name is taken by other bytes; after a
filter change <name>.<old filter or raw>.<hex>.xz). Each written file is read back, decompressed and compared
by sha256 and size with the bytes that were meant to be kept.

archive.py [--root D] [--memory D] [--workers N]     archive what is new or changed
archive.py --check                  re-verify, write nothing: the last row of every key, every kept-old file, the
                                    orphan .xz files, the walk errors; one coverage line
archive.py --check --coverage       also fail while any source is not archived, a store the archive holds has no
                                    folder, or a key stands in two app folders (only the newer file is archived)
archive.py --auto                   what the session start runs detached: quiet, and nothing when a run (by hand too)
                                    finished less than 20 hours ago
Every finished archiving run writes <memory>/last-run.json (last-run-2.json while the first is held), a run that raised too (with the reason).
Exit: run: 0 done (also: another run holds the lock), 1 a file failed or could not be read (named), 2 refused (folder).
      --check: 0 all verified, 1 a bad or unreadable file, an orphan, an unreadable manifest line, a walk
      error (or, with --coverage, an unarchived source), 2 the manifest is missing or holds no readable row.

The archive holds everything the transcripts hold (e-mail addresses, possibly tokens): it is not for git (W-265).
"""
import argparse
import collections
import contextlib
import datetime
import filecmp
import glob
import hashlib
import io
import json
import lzma
import os
import re
import subprocess
import sys
import time

TOOLS = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(TOOLS))
sys.path[:0] = [TOOLS, os.path.join(os.path.dirname(TOOLS), "hooks")]
import band  # config_base: the one place of the host's folder (AR-13)
import journal  # take_lock: the one OS lock
import memory  # the one rule for the archive folder, lp and the atomic write
from hio import io as HIO  # the one rule for the main checkout

lp = memory.lp
CHUNK = 1 << 20
PRESET = 6
RECORDS = ("last-run.json", "last-run-2.json")
FILTER = "A1"  # the name of the line filter below; a change of the lists gets a new name
DROP_TYPES = ("api-request", "api-request-blob", "api-request-shape")
DROP_ATTACHMENTS = ("prompt_snapshot", "instructions")
KEPT_HEX = re.compile(r"[0-9a-f]{8}|[0-9a-f]{16}|[0-9a-f]{64}")
ROW_KEYS = ("store", "rel", "size", "sha256", "stat_size", "mtime")  # a manifest line without one is unreadable
AUTO_EVERY_S = 20 * 3600
STALE_S = 3 * 86400
AUTO_WORKERS = 2  # the computer stays usable while the owner works on it
STAMP = "%Y-%m-%dT%H:%M:%SZ"
COMMAND = "python -B forge/tools/archive.py"


def store_roots():
    """store -> its source roots. The desktop app's folder name holds an app id that differs by machine and install, so
    every match of the pattern is read; keys stay relative to each root, as the old manifest has them."""
    home = os.path.expanduser("~")
    app = os.path.join(glob.escape(home), "AppData", "Local", "Claude-Data", "*", "claude-code-sessions")
    return {
        "claude-projects": [os.path.join(band.config_base(), "projects")],
        "codex-sessions": [os.path.join(home, ".codex", "sessions")],
        "codex-archived-sessions": [os.path.join(home, ".codex", "archived_sessions")],
        "claude-app-sessions": sorted(glob.glob(app)),
    }


def manifest_path(folder):
    return os.path.join(folder, "manifest.jsonl")


def xz_path(folder, store, rel):
    return os.path.join(folder, store, rel.replace("/", os.sep) + ".xz")


def read_manifest(folder):
    """(every readable row in file order, the number of unreadable lines). A killed write leaves such a line."""
    rows, unreadable = [], 0
    path = manifest_path(folder)
    if not os.path.exists(path):
        return rows, unreadable
    with open(path, encoding="utf-8", errors="replace") as handle:
        for line in handle:
            if not line.strip():
                continue
            try:
                row = json.loads(line)
                ok = isinstance(row, dict) and all(key in row for key in ROW_KEYS)
            except ValueError:
                ok = False
            if ok:
                rows.append(row)
            else:
                unreadable += 1
    return rows, unreadable


def last_of(rows):
    return {row["store"] + "/" + row["rel"]: row for row in rows}


def wanted_filter(store, rel):
    return FILTER if store == "claude-projects" and rel.endswith(".jsonl") else ""


def drop_kind(line):
    """The kind of a service line to drop, or None: keep. In doubt the line is kept."""
    if b'"api-request' not in line and b'"attachment"' not in line:
        return None
    try:
        row = json.loads(line)
    except Exception:
        return None
    if not isinstance(row, dict):
        return None
    kind = row.get("type")
    if kind in DROP_TYPES:
        return kind
    if kind == "attachment":
        att = row.get("attachment")
        if isinstance(att, dict) and att.get("type") in DROP_ATTACHMENTS:
            return "attachment:" + att["type"]
    return None


class Tally:
    """sha256 and size of the bytes fed in, and the sha256 of the first `prefix_len` of them."""

    def __init__(self, prefix_len=0):
        self.size, self.prefix_len = 0, prefix_len
        self.sha, self.prefix = hashlib.sha256(), hashlib.sha256()

    def update(self, data):
        room = self.prefix_len - self.size
        if room > 0:
            self.prefix.update(data[:room])
        self.size += len(data)
        self.sha.update(data)


def tally_of(handle, prefix_len=0):
    tally = Tally(prefix_len)
    for block in iter(lambda: handle.read(CHUNK), b""):
        tally.update(block)
    return tally


def unxz_sha(path):
    with lzma.open(lp(path), "rb") as handle:
        tally = tally_of(handle)
    return tally.sha.hexdigest(), tally.size


def is_rewrite(old, flt, tally):
    """The one keep-old rule: the bytes archived for `old` are not a prefix of what was read now (a shorter
    source included), or the filter name changed. Only a pure append is not a rewrite."""
    if old.get("filter", "") != flt or tally.size < old["size"]:
        return True
    return tally.prefix.hexdigest() != old["sha256"]


def prefix_scan(src, n):
    """A Tally of the present source, for a dry run (plan); pack tallies while it reads."""
    with open(lp(src), "rb") as handle:
        return tally_of(handle, n)


def kept_of(row):
    """(sha256, size) of the bytes archived for a manifest row; old rows have no filter, so the source's."""
    return row.get("kept_sha256", row["sha256"]), row.get("kept_size", row["size"])


def write_tmp(src, tmp, flt, prefix_len, kept_prefix_len):
    """Compress the kept bytes of src into tmp. Returns (source tally, kept tally, lines, dropped);
    the kept tally hashes the first `kept_prefix_len` kept bytes (the size of the file now in the archive)."""
    seen, kept = Tally(prefix_len), Tally(kept_prefix_len)
    dropped, lines = {}, 0
    comp = lzma.LZMACompressor(preset=PRESET)
    with open(lp(src), "rb") as fin, open(lp(tmp), "wb") as fout:
        pieces = fin if flt else iter(lambda: fin.read(CHUNK), b"")
        for piece in pieces:
            seen.update(piece)
            lines += 1 if flt else 0
            kind = drop_kind(piece) if flt else None
            if kind:
                stats = dropped.setdefault(kind, [0, 0])
                stats[0] += 1
                stats[1] += len(piece)
                continue
            kept.update(piece)
            fout.write(comp.compress(piece))
        fout.write(comp.flush())
    return seen, kept, lines, dropped


def park_file(dst, tag, hexid):
    """Rename dst to <name>.<tag><hex>.xz; a taken name is never overwritten: equal bytes -> nothing to keep
    (dst is replaced as usual), other bytes -> a longer hex. tag is '' or 'A1.' / 'raw.' / 'unrecorded.'."""
    for n in (8, 16, 64):
        name = dst[:-3] + "." + tag + hexid[:n] + ".xz"
        if not os.path.exists(lp(name)):
            os.replace(lp(dst), lp(name))
            return
        if filecmp.cmp(lp(dst), lp(name), shallow=False):
            return
    raise RuntimeError("kept-old name taken by other bytes at every length")


def keep_label(dst, old, flt, seen, kept, have):
    """(tag, hex) under which the file at dst is kept before it is replaced, or None. `have` is (sha256, size)
    of the bytes archived at dst now, None when dst is damaged. The file is replaced only when its bytes are a
    prefix of the new kept bytes (`superset`): a source prefix match alone does not say so for a filtered
    store (a cut service line kept in doubt is dropped once the host completes it)."""
    if have is None:  # a damaged file is kept too, named by its own bytes
        with open(lp(dst), "rb") as handle:
            return "unrecorded.", tally_of(handle).sha.hexdigest()
    superset = kept.size >= have[1] and kept.prefix.hexdigest() == have[0]
    if old and have == kept_of(old):
        if not is_rewrite(old, flt, seen) and superset:
            return None
        tag = (old.get("filter", "") or "raw") + "." if old.get("filter", "") != flt else ""
        return tag, old["sha256"]
    if superset:
        return None  # the leftover of a killed run: its bytes are the start of the new ones, nothing is lost
    return "unrecorded.", have[0]


def settle(dst, tmp, old, flt, seen, kept, have):
    """Order: tmp is written and read back first; then the old file is kept (renamed); then tmp replaces dst.
    A kill after the rename leaves dst missing (the next run packs it again), after the replace an .xz with no
    manifest row (the next run re-packs it, the equal bytes replace it, others are kept as 'unrecorded')."""
    if os.path.exists(lp(dst)):
        label = keep_label(dst, old, flt, seen, kept, have)
        if label:
            park_file(dst, *label)
    os.replace(lp(tmp), lp(dst))


def remove_quietly(path):
    with contextlib.suppress(OSError):
        os.remove(lp(path))


def archived_now(dst):
    """(sha256, size) of the bytes in the archive file at dst; None when it is missing or damaged."""
    try:
        return unxz_sha(dst)
    except Exception:
        return None


def pack(job):
    """Compress one source file; returns a manifest row, an error row or a vanished row."""
    store, rel, src, dst, old = job
    flt = wanted_filter(store, rel)
    tmp = dst + ".tmp"
    try:
        stat = os.stat(lp(src))
        os.makedirs(lp(os.path.dirname(dst)), exist_ok=True)
        have = archived_now(dst)
        seen, kept, lines, dropped = write_tmp(src, tmp, flt, old["size"] if old else 0, have[1] if have else 0)
        if unxz_sha(tmp) != (kept.sha.hexdigest(), kept.size):
            remove_quietly(tmp)
            return {"store": store, "rel": rel, "error": "read-back differs from the kept bytes"}
        settle(dst, tmp, old, flt, seen, kept, have)
        return {
            "store": store, "rel": rel, "size": seen.size, "stat_size": stat.st_size, "mtime": stat.st_mtime,
            "sha256": seen.sha.hexdigest(), "filter": flt, "kept_size": kept.size,
            "kept_sha256": kept.sha.hexdigest(), "lines": lines, "dropped": dropped,
            "xz_size": os.path.getsize(lp(dst)), "ts": time.strftime(STAMP, time.gmtime()),
        }
    except Exception as exc:  # one bad file must not stop the run
        remove_quietly(tmp)
        if isinstance(exc, FileNotFoundError) and not os.path.exists(lp(src)):
            return {"store": store, "rel": rel, "vanished": True}
        return {"store": store, "rel": rel, "error": type(exc).__name__ + ": " + str(exc)[:200]}


class Plan:
    def __init__(self):
        self.jobs, self.skipped, self.errors, self.missing, self.lost, self.losers = [], 0, [], [], [], []
        self.counts = {"new": 0, "changed": 0, "rewritten": 0}

    def fail(self, exc):
        """A source or folder the host removed meanwhile is no failure; one another program holds is."""
        if not isinstance(exc, FileNotFoundError):
            self.errors.append(exc)


def walk_sources(root, onerror):
    base = lp(root)
    for folder, _, files in os.walk(base, onerror=onerror):
        for name in files:
            src = os.path.join(folder, name)
            yield src, os.path.relpath(src, base).replace("\\", "/")


def sources_of(result, roots):
    """{rel: source path} of one store; a rel found under two app folders is one key, so the newer file wins and the
    other is named: its bytes are not archived."""
    found = {}
    for root in roots:
        for src, rel in walk_sources(root, result.fail):
            other = found.get(rel)
            if other:
                try:
                    newer = os.path.getmtime(src) > os.path.getmtime(other)
                    same = filecmp.cmp(lp(src), lp(other), shallow=False)
                except OSError as exc:
                    result.fail(exc)
                    continue
                if not same:
                    result.losers.append(other if newer else src)
                if not newer:
                    continue
            found[rel] = src
    return found


def classify(store, rel, src, dst, last):
    """('skip' | 'new' | 'changed' | 'rewritten', the last manifest row or None)."""
    stat = os.stat(lp(src))
    row = last.get(store + "/" + rel)
    flt = wanted_filter(store, rel)
    if not row or not os.path.exists(lp(dst)):
        return "new", row
    if row["stat_size"] == stat.st_size and row["mtime"] == stat.st_mtime and row.get("filter", "") == flt:
        return "skip", row
    return ("rewritten" if is_rewrite(row, flt, prefix_scan(src, row["size"])) else "changed"), row


def plan_store(result, store, roots, folder, last):
    for rel, src in sources_of(result, roots).items():
        dst = xz_path(folder, store, rel)
        try:
            kind, row = classify(store, rel, src, dst, last)
        except OSError as exc:  # a source that cannot be read is counted, not skipped silently
            result.fail(exc)
            continue
        if kind == "skip":
            result.skipped += 1
            continue
        result.counts[kind] += 1
        result.jobs.append((store, rel, src, dst, row))


def plan(last, folder, stores):
    """A dry run: what has to be archived. Writes nothing. stores: store -> list of source roots."""
    result = Plan()
    for store, roots in stores.items():
        present = [root for root in roots if os.path.isdir(root)]
        if not present:
            result.missing.append(store)
            if any(key.startswith(store + "/") for key in last):  # the archive holds it: the folder moved or is gone
                result.lost.append(store)
        plan_store(result, store, present, folder, last)
    return result


def drop_kept_losers(result, rows):
    """A loser whose bytes the archive holds already (it was archived before the newer file came) is no loss (review r3, D1)."""
    kept = {row["sha256"] for row in rows} if result.losers else ()
    still = []
    for path in result.losers:
        try:
            if prefix_scan(path, 0).sha.hexdigest() not in kept:
                still.append(path)
        except OSError as exc:
            result.fail(exc)
    result.losers = still


def print_notes(result):
    for store in result.missing:
        print(f"store {store}: root missing" + (" (the archive holds it)" if store in result.lost else ""))
    for path in result.losers[:10]:
        print("same key in two app folders, not archived:", path)
    if len(result.losers) > 10:
        print(f"same key in two app folders, not archived: {len(result.losers) - 10} more")
    if result.errors:
        print(f"walk errors: {len(result.errors)}")
        for exc in result.errors[:10]:
            print("not read:", getattr(exc, "filename", None) or "?", type(exc).__name__)


def verify_row(path, row):
    """True when the archive file holds the kept bytes the row names; prints why not."""
    try:
        sha, size = unxz_sha(path)
    except Exception as exc:
        print("unreadable:", path, type(exc).__name__)
        return False
    return (sha, size) == kept_of(row)


def verify_last(folder, last):
    bad = 0
    for key, row in sorted(last.items()):
        if not verify_row(xz_path(folder, row["store"], row["rel"]), row):
            bad += 1
            print("differs:", key)
    return bad


def kept_readings(store, rel, by_key):
    """The manifest rows a kept-old file store/rel may belong to; [] when its name matches no row."""
    stem, _, hexid = rel.rpartition(".")
    if not stem or not KEPT_HEX.fullmatch(hexid):
        return []
    base, _, tag = stem.rpartition(".")
    readings = [(stem, None)] + ([(base, tag)] if base else [])
    return [
        row
        for name, tag in readings
        for row in by_key.get(store + "/" + name, [])
        if row["sha256"].startswith(hexid) and (tag is None or row.get("filter", "") == ("" if tag == "raw" else tag))
    ]


def xz_files(folder, store, errors):
    base = os.path.join(folder, store)
    if not os.path.isdir(lp(base)):  # a store with nothing archived yet is not an error
        return
    for path, rel in walk_sources(base, errors.append):
        if rel.endswith(".xz"):
            yield path, rel[:-3]


def verify_store_files(folder, store_names, last, rows, errors):
    """Every .xz no last row names: a kept-old file is verified against its row, any other is an orphan.
    Returns (bad, orphans list, kept-old files verified)."""
    by_key = collections.defaultdict(list)
    for row in rows:
        by_key[row["store"] + "/" + row["rel"]].append(row)
    bad, orphans, good = 0, [], 0
    for store in sorted(store_names):
        for path, rel in xz_files(folder, store, errors):
            if store + "/" + rel in last:
                continue
            candidates = kept_readings(store, rel, by_key)
            if not candidates:
                orphans.append(path)
            elif any(verify_row(path, row) for row in candidates):
                good += 1
            else:
                bad += 1
                print("differs kept-old:", path)
    return bad, orphans, good


def note_unreadable(count):
    if count:
        print(f"manifest: {count} unreadable lines")


def check(folder, stores, coverage=False):
    rows, unreadable = read_manifest(folder)
    note_unreadable(unreadable)
    if not rows:
        print("manifest is missing or holds no readable row")
        return 2
    last = last_of(rows)
    bad = verify_last(folder, last)
    print("checked", len(last), "archive files; bad", bad)
    errors = []
    names = set(stores) | {row["store"] for row in rows}
    kept_bad, orphans, kept_good = verify_store_files(folder, names, last, rows, errors)
    print(f"kept-old files verified {kept_good}; bad {kept_bad}")
    print(f"orphans: {len(orphans)}", *orphans[:10], sep="\n" if orphans else " ")
    result = plan(last, folder, stores)
    drop_kept_losers(result, rows)
    result.errors.extend(errors)
    print_notes(result)
    counts = result.counts
    print(f"unarchived: new {counts['new']}, changed {counts['changed']}, rewritten {counts['rewritten']}")
    uncovered = sum(counts.values()) or result.lost or result.losers
    failed = bad or kept_bad or orphans or unreadable or result.errors or (coverage and uncovered)
    return 1 if failed else 0


def open_manifest(folder):
    """The manifest opened for append; a file whose last line was cut (no newline) gets one first."""
    path = manifest_path(folder)
    cut = False
    if os.path.exists(path) and os.path.getsize(path) > 0:
        with open(path, "rb") as handle:
            handle.seek(-1, os.SEEK_END)
            cut = handle.read(1) != b"\n"
    handle = open(path, "a", encoding="utf-8")
    if cut:
        handle.write("\n")
        handle.flush()
    return handle


def job_size(job):
    try:
        return os.path.getsize(lp(job[2]))
    except OSError:  # vanished since plan: pack reports it
        return 0


def die_with_parent():
    """A pool worker's start. The lock is the parent's: a worker that outlived a killed parent went on writing the
    archive beside the next run and then stayed idle for good (review t-10866VHO F1)."""
    import multiprocessing
    import threading

    parent = multiprocessing.parent_process()
    threading.Thread(target=lambda: (parent.join(), os._exit(1)), daemon=True).start()


def pmap(func, jobs, workers):
    if workers <= 1 or not jobs:
        yield from map(func, jobs)
        return
    import concurrent.futures  # here: the session start imports this module and never packs

    with concurrent.futures.ProcessPoolExecutor(max_workers=workers, initializer=die_with_parent) as pool:
        yield from pool.map(func, jobs, chunksize=8)


class Totals:
    def __init__(self):
        self.done = self.failed = self.vanished = self.unread = 0
        self.lost, self.losers = [], 0
        self.size_in = self.size_kept = self.size_out = 0
        self.per_store, self.dropped = {}, {}

    def add(self, row, handle):
        if row.get("vanished"):
            self.vanished += 1
            return
        if "error" in row:
            self.failed += 1
            print("FAILED", row["store"] + "/" + row["rel"], "--", row["error"])
            return
        handle.write(json.dumps(row, ensure_ascii=False) + "\n")
        handle.flush()
        self.done += 1
        self.size_in += row["size"]
        self.size_kept += row["kept_size"]
        self.size_out += row["xz_size"]
        stats = self.per_store.setdefault(row["store"], [0, 0, 0])
        stats[0] += 1
        stats[1] += row["size"]
        stats[2] += row["xz_size"]
        for kind, (count, nbytes) in row["dropped"].items():
            total = self.dropped.setdefault(kind, [0, 0])
            total[0] += count
            total[1] += nbytes

    def report(self, skipped, started):
        for store, (count, bytes_in, bytes_out) in sorted(self.per_store.items()):
            print(f"{store}: {count} files, {bytes_in/1e6:.1f} MB -> {bytes_out/1e6:.1f} MB")
        for kind, (count, nbytes) in sorted(self.dropped.items()):
            print(f"dropped {kind}: {count} lines, {nbytes/1e6:.1f} MB")
        print(f"vanished: {self.vanished}")
        ratio = self.size_in / self.size_out if self.size_out else 0
        print(
            f"archived {self.done}, skipped unchanged {skipped}, failed {self.failed}; source {self.size_in/1e6:.1f} MB, "
            f"kept {self.size_kept/1e6:.1f} MB -> {self.size_out/1e6:.1f} MB (x{ratio:.1f} of the source); "
            f"{time.time()-started:.0f} s"
        )


def run_archive(folder, stores, workers=4):
    """The counts of one run; unread = sources or folders that could not be read."""
    started = time.time()
    rows, unreadable = read_manifest(folder)
    note_unreadable(unreadable)
    result = plan(last_of(rows), folder, stores)
    drop_kept_losers(result, rows)
    print_notes(result)
    jobs = sorted(result.jobs, key=lambda job: -job_size(job))
    totals = Totals()
    totals.unread, totals.lost, totals.losers = len(result.errors), result.lost, len(result.losers)
    with open_manifest(folder) as handle:
        for row in pmap(pack, jobs, workers):
            totals.add(row, handle)
    totals.report(result.skipped, started)
    return totals


@contextlib.contextmanager
def one_run(folder):
    """True while this process is the one archiver of the folder; the OS frees the lock of a killed run."""
    fd = journal.take_lock(os.path.join(folder, "archive.lock"), 0)
    try:
        yield fd is not None
    finally:
        if fd is not None:
            journal.release_lock(fd)


def last_run(folder):
    """The newer (record, its epoch time) of the two files a run may have written, or (None, None)."""
    return max((read_record(os.path.join(folder, name)) for name in RECORDS), key=lambda got: got[1] or 0)


def read_record(path):
    """(the record, its epoch time), or (None, None): absent, broken or of another shape."""
    try:
        with open(path, encoding="utf-8") as handle:
            record = json.load(handle)
        at = datetime.datetime.strptime(record["time"], STAMP).replace(tzinfo=datetime.timezone.utc)
        return record, at.timestamp()
    except (OSError, ValueError, KeyError, TypeError):
        return None, None


def record_run(folder, **counts):
    """True when written; the second name serves when another program holds the first (review r2, N1)."""
    record = dict({"archived": 0, "failed": 0, "unreadable": 0, "missing": [], "losers": 0}, time=time.strftime(STAMP, time.gmtime()), **counts)
    return any(memory.write_atomic(os.path.join(folder, name), json.dumps(record) + "\n") for name in RECORDS)


def recorded_run(folder, stores, workers):
    """A run by hand or by --auto, under the lock: its end is written to last-run.json, a raise too (and raised on)."""
    try:
        got = run_archive(folder, stores, workers)
    except Exception as exc:
        record_run(folder, reason="%s: %s" % (type(exc).__name__, str(exc)[:200]))
        raise
    if not record_run(folder, archived=got.done, failed=got.failed, unreadable=got.unread, missing=got.lost, losers=got.losers):
        got.failed += 1  # an unrecorded run by hand exits 1; write_atomic has said why
    return got


def auto_run(folder, stores, workers=AUTO_WORKERS):
    """R4: quiet; freshness is read under the lock, so of two sessions starting together one archives."""
    with one_run(folder) as mine:
        _, at = last_run(folder)
        if not mine or (at is not None and 0 <= time.time() - at < AUTO_EVERY_S):
            return 0
        try:
            with contextlib.redirect_stdout(io.StringIO()):
                recorded_run(folder, stores, workers)
        except Exception:  # nobody reads a console: the reason is in the record
            return 1
    return 0


def problem(record):
    """What the last finished run could not do, or ""."""
    if record.get("reason"):
        return "the last run failed (%s)" % HIO.clip(str(record["reason"]))
    said = []
    if record.get("failed") or record.get("unreadable"):
        said.append("the last run failed on %s file(s), could not read %s" % (record.get("failed", 0), record.get("unreadable", 0)))
    if record.get("missing"):
        said.append("no folder for %s, which the archive holds" % HIO.clip(", ".join(map(str, record["missing"]))))
    if record.get("losers"):
        said.append("%s file(s) not archived: another app folder has a newer one of that name" % record["losers"])
    return "; ".join(said)


def status_line(folder, now):
    """R6: one line when the last run could not do something or none has finished for 3 days. With no record, only when
    the lock file shows that a run was started and the lock is free: a first run at work is no trouble."""
    record, at = last_run(folder)
    if record is None:
        if not os.path.exists(os.path.join(folder, "archive.lock")):
            return ""
        with one_run(folder) as free:
            return "archive: no finished run is recorded -- %s" % COMMAND if free else ""
    if problem(record):
        return "archive: %s -- %s" % (problem(record), COMMAND)
    if now - at >= STALE_S:
        return ("archive: no run has finished for %d days; one was just started -- if this line is there at the next "
                "start: %s" % ((now - at) // 86400, COMMAND))
    return ""


def spawn_auto(root, script=os.path.abspath(__file__)):
    """R5, E6: detached, no window, below normal priority (the pool's children inherit it), no handle of the caller's:
    with the three std streams named and close_fds only those three are inherited, so a pipe of the hook's is not held."""
    if os.name == "nt":
        flags = subprocess.CREATE_NO_WINDOW | subprocess.CREATE_NEW_PROCESS_GROUP | subprocess.BELOW_NORMAL_PRIORITY_CLASS
        detach = {"creationflags": flags}
    else:
        detach = {"start_new_session": True}
    return subprocess.Popen([sys.executable, "-B", script, "--root", root, "--auto"], stdin=subprocess.DEVNULL,
                            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, close_fds=True, **detach)


def at_session_start(root):
    """The session start's one call: starts --auto and returns the line to print ("" when all is well). A machine with no
    archive folder (a cloud session, CI) starts nothing and prints nothing."""
    try:
        folder = memory.memory_dir(None, root)
    except memory.Refuse:
        return ""
    line = status_line(folder, time.time())
    spawn_auto(root)
    return line


def arguments(argv):
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--root", default=ROOT)
    parser.add_argument("--memory")
    parser.add_argument("--check", action="store_true")
    parser.add_argument("--coverage", action="store_true", help="with --check: an unarchived source fails")
    parser.add_argument("--auto", action="store_true")
    parser.add_argument("--workers", type=int)
    args = parser.parse_args(argv)
    if args.coverage and not args.check:
        parser.error("--coverage goes with --check")
    if args.auto and args.check:
        parser.error("--auto goes without --check")
    return args


def folder_of(args):
    main_root, why = HIO.main_checkout(args.root)
    if main_root is None:
        raise memory.Refuse("main checkout of %s not found: %s" % (args.root, why))
    return memory.memory_dir(args.memory, main_root)


def main(argv=None):
    args = arguments(argv)
    try:
        folder = folder_of(args)
    except memory.Refuse as exc:
        if args.auto:
            return 0
        print("refused: %s" % exc)
        return 2
    if args.check:
        return check(folder, store_roots(), args.coverage)
    if args.auto:
        if hasattr(os, "nice"):
            os.nice(10)  # POSIX; Windows got the priority class at the start
        return auto_run(folder, store_roots(), args.workers or AUTO_WORKERS)
    with one_run(folder) as mine:
        if not mine:
            print("another archive run holds the lock: nothing done")
            return 0
        got = recorded_run(folder, store_roots(), args.workers or 4)
    return 1 if got.failed or got.unread else 0


if __name__ == "__main__":
    sys.stdout.reconfigure(errors="backslashreplace")
    sys.exit(main())
