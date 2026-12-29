# card: L-705ZSB
"""Three texts of a page (the project's, the delivered base, the release's) joined, phase 3 spec section 4: the rule pages
by lines, the two hook files by key and hook.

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
JSON_PAGES = (".claude/settings.json", ".codex/hooks.json")  # joined by merge_json, never by lines
HOOKS, RIGHTS = ("hooks",), {("permissions", name) for name in ("allow", "deny", "ask")}  # joined by hook; by item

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
    often than either page holds it (each at its own place).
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


def _canon(value):
    """The one text of a value: what two sides are compared by. 1, 1.0 and true stay apart."""
    return json.dumps(value, sort_keys=True, ensure_ascii=False)


def place_name(place):
    return place[0] if place[1] == "{}" else "%s %s" % place


def _groups(doc):
    """(place, group, its hooks) of each group of a judged document, in file order. A place: the event, and what the group says
    beside `hooks`."""
    for event, groups in (doc.get("hooks") or {}).items():
        for group in groups:
            yield (event, _canon({key: value for key, value in group.items() if key != "hooks"})), group, group.get("hooks") or []


def hooks(raw):
    """(document, {hook's text: Counter of its places}) of a JSON page; None, an absent page, holds nothing."""
    try:
        doc = json.loads((b"{}" if raw is None else raw).decode("utf-8-sig"), object_pairs_hook=ratchets.one_object,
                         parse_constant=ratchets.no_constant)
        ratchets.hook_entries(doc)  # the one judge of the shape
        json.dumps(doc, ensure_ascii=False).encode("utf-8")  # a lone surrogate parses, and then no write takes it
    except (ValueError, TypeError, AttributeError, RecursionError) as exc:  # AttributeError: the document is no object
        raise Cannot(str(exc))
    places = collections.defaultdict(collections.Counter)
    for place, _, held in _groups(doc):
        for hook in held:
            places[_canon(hook)][place] += 1
    return doc, places


def stated(doc, path=()):
    """One line for each key of a document and for each right and ban, `hooks` aside."""
    lines = []
    for key, value in doc.items():
        at = (*path, key)
        if at == HOOKS:
            continue
        if isinstance(value, dict) and value:
            lines += stated(value, at)
        else:
            items = value if at in RIGHTS and isinstance(value, list) and value else [value]
            lines += ["%s: %s" % (".".join(at), _canon(item)) for item in items]
    return lines


def _items(mine, base, theirs):
    """A list of rights joined by item; None where the release's change of it must wait."""
    m, b, t = ([_canon(x) for x in side] for side in (mine, base, theirs))
    gone, come = set(b) - set(t), set(t) - set(b) - set(m)
    if gone - set(m) and come:  # both took one out, and the release put in one the project lacks
        return None
    return [x for x, text in zip(mine, m) if text not in gone] + [x for x, text in zip(theirs, t) if text in come]


def _whole(x, y, z):
    """The side that alone changed a value; None where both did, each otherwise."""
    m, b, t = map(_canon, (x, y, z))
    if m != t and b not in (m, t):
        return None
    return z if m == b else x


def _keys(m, b, t, path, clashes):
    """Two objects joined key by key, the project's order kept and new keys last: objects key by key, the lists of rights by
    item, anything else whole; `hooks` stays as it is."""
    out = {}
    for key in [*m, *(k for k in t if k not in m)]:
        at = (*path, key)
        x, y, z = sides = [{key: side[key]} if key in side else {} for side in (m, b, t)]
        mine, base, theirs = (side.get(key) for side in sides)
        if at == HOOKS:
            got = x
        elif isinstance(mine, dict) and isinstance(theirs, dict):
            got = {key: _keys(mine, base if isinstance(base, dict) else {}, theirs, at, clashes)}
        elif at in RIGHTS and isinstance(mine, list) and isinstance(theirs, list):
            items = _items(mine, base if isinstance(base, list) else [], theirs)
            got = None if items is None else {key: items}
        else:
            got = _whole(x, y, z)
        if got is None:  # a clash: what the three sides do not all say, and the project's stands
            got, lines = x, [stated(side, path) for side in sides]
            clashes.append(Clash(0, *(tuple(line for line in side if not all(line in s for s in lines)) for side in lines)))
        out.update(got)
    return out


def _seeds(m, b, t):
    """(hooks, does it wait) of each change to weigh: a hook both sides changed, each otherwise, and the release's change at one
    place, which waits where the project took out a hook of it and lacks its new one, or put one of its own there."""
    every = {*m, *b, *t}
    fewer, more = ({h for h in every if sign * (sum(t[h].values()) - sum(b[h].values())) > 0} for sign in (-1, 1))  # no moved one
    seeds = [({h}, True) for h in every if m[h] != b[h] and t[h] != b[h] and m[h] != t[h]]
    for place in {place for side in (b, t) for at in side.values() for place in at}:  # the release's change at one place
        out, new = {h for h in fewer if t[h][place] < b[h][place]}, {h for h in more if t[h][place] > b[h][place]}
        lacks = any(m[h][place] < t[h][place] for h in new) if new else any(m[h][place] > b[h][place] for h in every)
        seeds.append((out | new, lacks and any(m[h][place] < b[h][place] for h in out)))
    return seeds


def _waiting(m, b, t):
    """The groups of hooks whose change waits, each sorted."""
    groups = []  # changes that share a hook are one: an old hook never goes while its new wording waits
    for held, stops in _seeds(m, b, t):
        for group in [g for g in groups if g[0] & held]:
            groups.remove(group)
            held, stops = held | group[0], stops or group[1]
        groups.append((held, stops))
    return sorted(sorted(held) for held, stops in groups if stops)


def _settle(doc, theirs, left):
    """The project's document changed in place to hold the hooks of left, {(place, hook): how many}: its own that are in it stay
    and the others go; what is left then comes in the release's order, into the first group of its place, else a new one. A
    group or an event this empties goes, one the project had empty stays."""
    def taken(place, held):
        kept = []
        for hook in held:
            if left[place, _canon(hook)] > 0:
                left[place, _canon(hook)] -= 1
                kept.append(hook)
        return kept
    first, emptied = {}, []
    for place, group, held in _groups(doc):
        first.setdefault(place, group)
        kept = taken(place, held)
        if kept != held:
            group["hooks"] = kept
            emptied += [] if kept else [id(group)]
    for place, group, held in _groups(theirs):
        come = taken(place, held)
        if come and place not in first:
            doc["hooks"] = doc.get("hooks") or {}
            first[place] = dict(group, hooks=[])
            doc["hooks"].setdefault(place[0], []).append(first[place])
        if come:
            first[place]["hooks"] = (first[place].get("hooks") or []) + come
    for event, groups in list((doc.get("hooks") or {}).items()):
        doc["hooks"][event] = [group for group in groups if group.get("hooks") or id(group) not in emptied]
        if groups and not doc["hooks"][event]:
            del doc["hooks"][event]


def _written(mine, joined, want, page):
    """The joined document as bytes in the project's indent. git's part has `lost`; here the text is read back, and must hold
    each hook at its place and each key and item."""
    indent = re.search(rb"(?m)^([ \t]+)\S", mine)
    text = (json.dumps(joined, indent=indent[1].decode() if indent else "  ", ensure_ascii=False) + "\n").encode("utf-8")
    try:
        doc, places = hooks(text)
    except Cannot:
        doc, places = None, None
    if places != want or _canon(doc) != _canon(joined):
        raise Cannot("cannot join %s: the written text does not read back as joined; door: put your text into the release's "
                     "file, commit, run again" % page)
    return text


# the door of a broken page, by the side that holds it
DOORS = ("mend it, commit, run again",
         "put the release's file in whole, commit, run again, then put your changes back",
         "take another release")


def merge_json(mine, base, theirs, keep_mine, page="the page"):
    """The Merged of a hook file, joined by key and hook. A Clash has line 0; its sides are lines of keys and hooks."""
    read = []
    for name, raw, door in zip(NAMES, (mine, base, theirs), DOORS):
        try:
            read.append(hooks(raw))
        except Cannot as exc:
            raise Cannot("%s, %s is no hook file: %s; door: %s" % (page, name, exc, door))
    (m, have), (b, was), (t, new) = read
    clashes, before = [], _canon(m)
    joined = _keys(m, b, t, (), clashes)
    held = set()
    for group in _waiting(have, was, new):
        held.update(group)
        clashes.append(Clash(0, *(tuple("%s: %s" % (place_name(p), h) for h in group for p in sorted(side[h].elements()))
                                  for side in (have, was, new))))
    if clashes and not keep_mine:
        return Merged(None, tuple(clashes))
    want = {h: have[h] if h in held or new[h] == was[h] else new[h] for h in {*have, *was, *new}}
    want = {h: at for h, at in want.items() if at}
    _settle(joined, t, collections.Counter((p, h) for h, at in want.items() for p in at.elements()))
    text = mine if _canon(joined) == before else _written(mine, joined, want, page)
    return Merged(text, tuple(clashes))
