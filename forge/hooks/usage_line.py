# card: L-30
"""The one reading of a transcript's usage line, for band.py (the cost band) and budget.py (the caps hook). It lives beside the
hook and imports the standard library only: the hook runs on every tool call, and importing band costs 42 ms (price 21 ms)."""

KINDS = ("in", "out", "cache_read", "cache_write_5m", "cache_write_1h")
# the one list of token counts usage carries, read by counts_ok and usage_tokens alike: two copies drifted apart (review 5 N15)
TOP = ("input_tokens", "output_tokens", "cache_read_input_tokens", "cache_creation_input_tokens")
TTL = ("ephemeral_5m_input_tokens", "ephemeral_1h_input_tokens")
SKIP, BAD = object(), object()  # message_use: a line that holds no usage to count; a damaged one (band counts it, the hook is silent)


def natural(v):
    return isinstance(v, int) and not isinstance(v, bool) and v >= 0


def count(v):
    return v if natural(v) else 0


def split(u):
    """The TTL split: absent is {}, present and no dict is None: read as "no split", a 1h write was folded as 5m (review 5 N13)."""
    cc = u.get("cache_creation", {})
    return cc if isinstance(cc, dict) else None


def usage_tokens(u):
    i, o, r, w = (u.get(k) for k in TOP)
    c5, c1 = ((split(u) or {}).get(k) for k in TTL)
    # older lines have no TTL split: the whole write counts as 5m
    w5 = count(c5) if c5 is not None else (count(w) if c1 is None else 0)
    return dict(zip(KINDS, (count(i), count(o), count(r), w5, count(c1))))


def counts_ok(u):
    """Every token count usage holds is a natural number; an absent one is 0. A str "1500" was folded as a known 0 (review 4 N11)."""
    cc = split(u)
    return cc is not None and all(natural(d[k]) for d, keys in ((u, TOP), (cc, TTL)) for k in keys if k in d)


def untrusted(u, model):
    """No usage object, model id, speed or counts to name a bucket and its tokens: counted, never folded (review 3 N7, review 4 N11)."""
    speed = u.get("speed") if isinstance(u, dict) else None
    return not isinstance(u, dict) or not isinstance(model, str) or not model or (speed is not None and not isinstance(speed, str)) or not counts_ok(u)


def dedup_key(m, j):
    # its own function so fold stays under complexity 15 (dispatch d-2122i limits)
    return next((i for i in (m.get("id"), j.get("requestId"), j.get("uuid")) if isinstance(i, str) and i), None)


def message_use(j):
    """(dedup key or None, model, usage) of one parsed transcript object, else SKIP or BAD; `<synthetic>` and lines without usage
    are skipped (carried rules)."""
    m = j.get("message", {})
    if j.get("type") != "assistant":
        return SKIP
    if not isinstance(m, dict):
        return BAD  # a message present and no object is damaged; an absent one stays the silent skip (review 4 N11)
    u, model = m.get("usage"), m.get("model")
    if u is None or model == "<synthetic>":
        return SKIP
    if untrusted(u, model):
        return BAD
    return dedup_key(m, j), model, u
