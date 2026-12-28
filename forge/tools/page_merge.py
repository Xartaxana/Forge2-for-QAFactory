# card: L-705ZSB
"""Three texts of a page (the project's, the delivered base, the release's) joined by lines, phase 3 spec section 4.

git's word is not taken: `lost` counts the lines of the whole result itself. Pure but for one git call in a temporary folder
outside the project. Whatever this module does not know how to join stops (a clash or Cannot), never a guess."""
import collections
import difflib
import json
import re
import tempfile

import journal
import ratchets

# Put after every line, so that changes on neighbouring lines are not one clash (measured, the phase's recon file). A page that
# holds it is Cannot, which also makes it a safe prefix for a page line that would read as one of git's markers.
SEPARATOR = "#~forge-end-of-line~#"
SIZE = 60
MARKER = re.compile("|".join(re.escape(sign) * SIZE for sign in "<|=>"))
NAMES = ("mine", "base", "theirs")
JSON_PAGES = (".claude/settings.json", ".codex/hooks.json")  # json_fault is for these alone

Merged = collections.namedtuple("Merged", "text clashes")  # text: bytes with LF ends; None where a clash stops
Clash = collections.namedtuple("Clash", "line mine base theirs")  # line: 1-based, in the project's page; the rest: lines
Lost = collections.namedtuple("Lost", "missing stands twice")  # each a tuple of (line, how many times)
Counts = collections.namedtuple("Counts", "come yours wait")


class Cannot(Exception):
    """A text or a git that no join can be judged on; nothing may be written."""


def _lines(raw, who="a text"):
    """The lines of a page's bytes, CR LF folded; a UTF-8 mark stays part of the first line. An empty text has none."""
    try:
        text = raw.decode("utf-8")
    except UnicodeDecodeError:
        raise Cannot("%s is not UTF-8; door: save it as UTF-8, commit, run again" % who)
    if "\0" in text or SEPARATOR in text:
        raise Cannot("%s holds NUL or the text %s; door: take it out, commit, run again" % (who, SEPARATOR))
    lines = text.replace("\r\n", "\n").split("\n")  # not splitlines: it also cuts at form feed and U+2028
    if lines[-1] == "":
        lines.pop()
    return lines


def _plain(raw_lines):
    """The page's lines back from what was handed to git."""
    return [x[len(SEPARATOR):] if x.startswith(SEPARATOR) else x for x in raw_lines if x != SEPARATOR]


def _run_git(texts, page):
    """(clash count, marked lines) of one `git merge-file`. The result is read from the file git rewrites, not from stdout:
    the one git runner decodes stdout with universal newlines, which would turn a lone CR of a page into a line end."""
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as folder:
        for name, lines in zip(NAMES, texts):
            guarded = [part for x in lines for part in (SEPARATOR + x if MARKER.match(x) else x, SEPARATOR)]
            with open("%s/%s" % (folder, name), "wb") as fh:
                fh.write("".join(x + "\n" for x in guarded).encode("utf-8"))
        args = ["merge-file", "--diff3", "--marker-size=%d" % SIZE]
        args += [a for name in NAMES for a in ("-L", name)] + list(NAMES)
        code, _, why = journal.git_rc(folder, args, ok=range(128))
        if code is None:
            version = (journal.git_rc(folder, ["--version"])[1] or "no git answers").strip()
            raise Cannot("%s: git merge-file failed (%s): %s; door: put a current git on PATH" % (page, version, why))
        with open("%s/mine" % folder, "rb") as fh:
            marked = fh.read().decode("utf-8").split("\n")
    return code, marked[:-1]


def _chunks(marked):
    """The marked output as a list of plain lines and of clashes [mine, base, theirs]; None for a clash left open."""
    marks = ("|" * SIZE + " base", "=" * SIZE, ">" * SIZE + " theirs")  # the mark that ends part 0, 1, 2
    chunks, part = [], None
    for line in marked:
        if part is None and line == "<" * SIZE + " mine":
            chunks.append([[], [], []])
            part = 0
        elif part is None:
            chunks.append(line)
        elif line == marks[part]:
            part = part + 1 if part < 2 else None
        else:
            chunks[-1][part].append(line)
    return chunks if part is None else None


def _line_in(mine, ours, at):
    """The 1-based line of the project's page where ours[at] stands. ours is mine plus what came from the release."""
    for _, i1, i2, j1, j2 in difflib.SequenceMatcher(None, mine, ours, autojunk=False).get_opcodes():
        if j1 <= at < j2:
            return min(i1 + at - j1, i2) + 1
    return len(mine) + 1


def _astray(mine, base, theirs, out):
    """A line, blank ones aside, that the join takes from the project's page or writes once more though no side did so, else
    None. git may align one side's change a line off: a neighbour nobody touched then sits inside a clash and leaves with it,
    and `git merge-file --ours` loses it too. Or each side took out another copy of one line: git takes out both, and a line
    that both pages hold is gone."""
    m, b, t, o = (collections.Counter(p) for p in (mine, base, theirs, out))
    for line in dict.fromkeys(mine + theirs + out):
        x, y, z, n = m[line], b[line], t[line], o[line]
        if line.strip() and (n < min(x, max(z > 0, x + z - y)) or (x >= y and z >= y and n > x + z - y)):
            return line
    return None


def merge(mine, base, theirs, keep_mine, page="the page"):
    """Merged(text, clashes) of three texts given as bytes. With keep_mine each clash of this same run keeps the project's
    lines, and every line of the release that does not come for that reason stands in some Clash.theirs. Without it a clash
    leaves no text."""
    texts = [_lines(raw, "%s, %s" % (page, name)) for name, raw in zip(NAMES, (mine, base, theirs))]
    code, marked = _run_git(texts, page)
    chunks = _chunks(marked)
    if chunks is None or min(sum(isinstance(c, list) for c in chunks), 127) != code:  # git caps its count at 127
        raise Cannot("%s: git's marks do not add up to its %d clashes; door: report this page" % (page, code))
    ours, places = [], []
    for chunk in chunks:
        if isinstance(chunk, list):
            places.append((len(_plain(ours)), [tuple(_plain(side)) for side in chunk]))
            ours += chunk[0]
        else:
            ours.append(chunk)
    ours = _plain(ours)
    clashes = tuple(Clash(_line_in(texts[0], ours, at), *sides) for at, sides in places)
    if clashes and not keep_mine:
        return Merged(None, clashes)
    line = _astray(*texts, ours)
    if line is not None:
        raise Cannot("cannot join %s: git's join loses or repeats a line no side did: %s; door: put your lines into the "
                     "release's file, commit, run again" % (page, line))
    return Merged("".join(x + "\n" for x in ours).encode("utf-8"), clashes)


def _bounds(x, y, z, inked):
    """How often a line may stand in the result, (least, most): x, y, z times in the project's page, the base, the release's. A line
    both pages hold stands at least once, unless it is blank."""
    least = max(x, z) if x > y and z > y else max(1 if x and z and inked else 0, x + z - y)
    return least, min(x, z) if x < y and z < y else x + z - y


def lost(mine, base, theirs, text):
    """Lost(missing, stands, twice) of a result, counted line by line over the whole of it. missing: fewer than must stand. stands:
    more than may stand where a side had taken the line out. twice: a line with a letter or a digit that both sides added, more
    often than either page holds it (each at its own place; in a JSON page this is common and says nothing).
    After keep_mine a missing line belongs to a clash when some Clash.theirs holds it (as often as they hold it); any other
    missing line is a failed join."""
    pages = [_lines(raw) for raw in (mine, base, theirs, text)]
    m, b, t, out = (collections.Counter(p) for p in pages)
    missing, stands, twice = [], [], []
    for line in dict.fromkeys(x for p in pages for x in p):
        x, y, z, n = m[line], b[line], t[line], out[line]
        low, high = _bounds(x, y, z, line.strip())
        if n < low:
            missing.append((line, low - n))
        if n > high and (x < y or z < y):
            stands.append((line, n - high))
        if x > y and z > y and n > low and any(c.isalnum() for c in line):
            twice.append((line, n - low))
    return Lost(tuple(missing), tuple(stands), tuple(twice))


def counts(mine, base, theirs, clashes):
    """Counts(come, yours, wait) of the plan's line for one page, blank lines not counted. come: changed by the release
    alone; yours: by the project alone (a reworded line is one, not an added and a removed one); wait: held by a clash, the
    longest of its three sides. A line both changed alike is in none of them, nor is a move."""
    def tally(lines):
        return collections.Counter(x for x in lines if x.strip())
    m, b, t = (tally(_lines(raw)) for raw in (mine, base, theirs))
    held = [tally(x for c in clashes for x in getattr(c, name)) for name in NAMES]
    alike_new, alike_gone = (m - b) & (t - b), (b - m) & (b - t)

    def changed(side, mark):
        new, gone = side - b - alike_new - held[mark], b - side - alike_gone - held[1]
        return max(sum(new.values()), sum(gone.values()))
    wait = sum(max(sum(tally(side).values()) for side in c[1:]) for c in clashes)
    return Counts(changed(t, 2), changed(m, 0), wait)


def _hooks(raw):
    """The hook entries of a page, each with its event and what its group says beside `hooks`: under another matcher a hook runs
    for other tools."""
    doc = json.loads(raw.decode("utf-8-sig"), object_pairs_hook=ratchets.one_object)
    ratchets.hook_entries(doc)  # the one judge of the shape
    found = collections.Counter()
    for event, groups in (doc.get("hooks") or {}).items():
        for group in groups:
            rest = {key: value for key, value in group.items() if key != "hooks"}
            place = "%s %s" % (event, json.dumps(rest, sort_keys=True)) if rest else event
            found.update((place, json.dumps(entry, sort_keys=True)) for entry in group.get("hooks") or [])
    return found


def json_fault(mine, base, theirs, text):
    """"" when the result of a JSON_PAGES page parses with no key twice and holds each hook entry either side added, under
    its own matcher, else what failed. A side that does not parse fails too: what it added cannot be told."""
    read = []
    for name, raw in zip(NAMES + ("result",), (mine, base, theirs, text)):
        try:
            read.append(_hooks(raw))
        except (ValueError, TypeError, AttributeError, RecursionError) as exc:  # AttributeError: the document is no object
            return "%s is no hook file: %s" % (name, exc)
    m, b, t, out = read
    gone = sorted({pair for side in (m, t) for pair in side if side[pair] > b[pair] and out[pair] < side[pair]})
    return "; ".join("hook entry gone: %s %s" % pair for pair in gone)
