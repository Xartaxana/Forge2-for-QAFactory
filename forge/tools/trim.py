# card: C1-4
"""Trim run output before it enters a context: keep the last N lines, plus dropped lines a --keep pattern matches.

trim.py [--root D] [--last N] [--keep REGEX]... [file]     file defaults to stdin; N defaults to 30

At or under N lines the text is printed whole. Over N: a first line [trimmed K of M lines] (K = lines not printed),
the kept lines in their order, then the last N lines. Bytes read as UTF-8 with replacement; if any were replaced the
marker is printed even when K is 0. Exit: 0, 2 for N below 1, a pattern that does not compile or a file
that cannot be read.
"""
import argparse
import collections
import contextlib
import re
import sys


BLOCK = 65536


class read_lines:
    """Lines of a binary stream, read in 64 KiB blocks (B18). With width, a line longer than width characters is cut there and
    ends in `...`; the rest of it is discarded while reading (at most 4*width bytes of a line are held), so one 10 MB line and
    10^6 short ones stay bounded. After the loop `.replaced` tells that non-UTF-8 bytes were replaced."""

    def __init__(self, stream, width=None):
        self.stream, self.width, self.replaced = stream, width, False

    def text(self, buf, over):
        try:
            ln = buf.decode("utf-8")
        except UnicodeDecodeError as exc:
            ln = buf.decode("utf-8", "replace")
            # the 4*width cut may end inside a character: that partial tail is no replaced byte
            self.replaced |= not (over and exc.start >= len(buf) - 3)
        return ln[:self.width] + "..." if over else cut(ln, self.width)

    def __iter__(self):
        buf, over, cap = b"", False, self.width and self.width * 4
        while True:
            block = self.stream.read(BLOCK)
            pieces = block.split(b"\n") if block else [b""]
            for i, piece in enumerate(pieces):
                if cap:
                    over |= len(buf) + len(piece) > cap
                    piece = piece[:max(cap - len(buf), 0)]
                buf += piece
                if i < len(pieces) - 1:
                    yield self.text(buf, over)
                    buf, over = b"", False
            if not block:
                if buf or over:
                    yield self.text(buf, over)
                return


def cut(ln, width):
    return ln[:width] + "..." if width and (len(ln) > width) else ln


def trim_lines(lines, last=30, keep=(), width=None):
    """The one trimmer (B18): the output lines for an iterable of str lines -- a marker first when lines were dropped or
    `lines.replaced`, the dropped lines a keep pattern matches, then the last `last`. Memory: `last` plus the kept lines."""
    pats = [re.compile(k) for k in keep]
    tail, kept, m = collections.deque(maxlen=last), [], 0
    for ln in lines:
        ln = cut(ln, width)  # lines come without their line end
        m += 1
        if len(tail) == last:
            old = tail[0]  # about to leave the tail; a CR is dropped for the match only, the line prints as it was
            if any(q.search(old[:-1] if old.endswith("\r") else old) for q in pats):
                kept.append(old)
        tail.append(ln)
    out, replaced = kept + list(tail), getattr(lines, "replaced", False)
    if m > last or replaced:
        out.insert(0, "[trimmed %d of %d lines%s]" % (m - len(kept) - len(tail) if m > last else 0, m,
                                                     "; non-UTF-8 bytes replaced" if replaced else ""))
    return out


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--root")  # accepted for the common door of the tools; trim reads no repository data
    p.add_argument("--last", type=int, default=30)
    p.add_argument("--keep", action="append", default=[])
    p.add_argument("file", nargs="?")
    a = p.parse_args(argv)
    if a.last < 1:
        print("--last must be at least 1, got %d" % a.last)
        return 2
    pats = []
    for k in a.keep:
        try:
            pats.append(re.compile(k))
        except re.error as exc:
            print("--keep pattern %r does not compile: %s" % (k, exc))
            return 2
    try:
        opened = open(a.file, "rb") if a.file else contextlib.nullcontext(sys.stdin.buffer)
    except OSError:
        print("cannot read %s" % a.file)
        return 2
    with opened as src:
        out = trim_lines(read_lines(src), a.last, pats)
    sys.stdout.buffer.write(("\n".join(out) + "\n").encode("utf-8") if out else b"")
    return 0


if __name__ == "__main__":
    sys.exit(main())
