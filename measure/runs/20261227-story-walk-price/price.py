# card: L-698CWD
"""The price of one story by the real sizes of its briefs: a model, not a measurement. Usage: python -B <this file>

A worker's context starts at START tokens (harness), takes its briefs, then grows by what the work reads and writes. Price of a
step = writes, reads and out at the list prices of claude-sonnet-5-6 (measure/rates.yaml), reads = turns * mean context.
Growth, turns and output come from turns.txt (the third pass), briefs from brief-bytes.txt (the walk of node A6)."""
PRIVATE = None  # a reading of a real run, cut (W-996EIN, W-997EIN); the script is a record, not run again
START, CACHED = PRIVATE, PRIVATE  # turns.txt: the first call; what of it every worker finds in the cache


def tokens(*briefs):  # turns.txt and the jump after the first call: 24,695 B and 65,825 B -> [private] tokens
    return sum(3900 + 0.27 * b for b in briefs)


def step(briefs, turns, growth, out, shape, resumed=0):
    """shape: where the mean context lies between the start and the end; resumed: a context written again after a pause."""
    first = resumed or START
    end = first + tokens(*briefs) + growth
    reads = turns * (first + shape * (end - first))
    writes = end - (0 if resumed else CACHED)
    return (writes * 2.5 + reads * 0.1 + out * 10) / 1e6, end


# the check of the model on five measured hand-outs: brief, turns, growth, out, shape, the measured price
for name, brief, turns, end, out, shape, was in (
        ("1b sources", 27023, 12, PRIVATE, PRIVATE, 0.53, PRIVATE), ("1b plan", 41710, 15, PRIVATE, PRIVATE, 0.49, PRIVATE),
        ("1b tests", 43321, 48, PRIVATE, PRIVATE, 0.64, PRIVATE), ("1b tests critic", 32522, 26, PRIVATE, PRIVATE, 0.55, PRIVATE),
        ("1b report", 38681, 19, PRIVATE, PRIVATE, 0.43, PRIVATE)):
    got, _ = step([brief], turns, end - START - tokens(brief), out, shape)
    print("model %-16s %.2f, measured %.2f" % (name, got, was))

TEST = [58395, 89854, 42433, 41515]
low, high = {}, {}
low["sources"], _ = step([50708], 14, PRIVATE, PRIVATE, 0.53)
high["sources"], _ = step([50708], 20, PRIVATE, PRIVATE, 0.53)
low["plan"], _ = step([71541], 15, PRIVATE, PRIVATE, 0.49)
high["plan"], _ = step([71541], 25, PRIVATE, PRIVATE, 0.49)
# product, then tests and reds by the share of the third pass's rows: a third, a half
low["testing"], a = step(TEST, 60, PRIVATE, PRIVATE, 0.6)
high["testing"], b = step(TEST, 120, PRIVATE, PRIVATE, 0.6)
low["second tester"], _ = step([23696, 27681], 26, PRIVATE, PRIVATE, 0.55)
high["second tester"], _ = step([23696, 27681], 32, PRIVATE, PRIVATE, 0.55)
low["critic"], _ = step([51718], 26, PRIVATE, PRIVATE, 0.55)
high["critic"], _ = step([51718], 30, PRIVATE, PRIVATE, 0.55)
low["return, same worker"], _ = step([20424], 8, PRIVATE, PRIVATE, 0.5, resumed=a)
high["return, same worker"], _ = step([20424], 15, PRIVATE, PRIVATE, 0.5, resumed=b)
low["report"], _ = step([38331], 17, PRIVATE, PRIVATE, 0.45)
high["report"], _ = step([38331], 22, PRIVATE, PRIVATE, 0.5)
low["leading agent"], high["leading agent"] = PRIVATE, PRIVATE
print("the tester's context at its end: %d to %d tokens" % (a, b))
for name in low:
    print("%-20s %.2f .. %.2f" % (name, low[name], high[name]))
print("%-20s %.2f .. %.2f" % ("together", sum(low.values()), sum(high.values())))
fresh = step([20424], 16, PRIVATE, PRIVATE, 0.5)[0], step([20424], 31, PRIVATE, PRIVATE, 0.55)[0]
print("the return by a fresh worker: %.2f .. %.2f; measured first fixes of tests [private], [private]" % fresh)
print("together with it: %.2f .. %.2f" % tuple(sum(x.values()) - x["return, same worker"] + f for x, f in zip((low, high), fresh)))
