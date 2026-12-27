# card: L-698CWD
"""The price of one story by the real sizes of its briefs: a model, not a measurement. Usage: python -B <this file>

A worker's context starts at START tokens (harness), takes its briefs, then grows by what the work reads and writes. Price of a
step = writes * 2.50 + reads * 0.10 + out * 10 USD a million (claude-sonnet-5-6, measure/rates.yaml), reads = turns * mean context.
Growth, turns and output come from turns.txt (the third pass), briefs from brief-bytes.txt (the walk of node A6)."""
START, CACHED = 20250, 11350  # turns.txt: the first call; what of it every worker finds in the cache


def tokens(*briefs):  # turns.txt and the jump after the first call: 24,695 B -> 10,555 tokens, 65,825 B -> 21,615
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
        ("1b sources", 27023, 12, 123922, 16585, 0.53, 0.566), ("1b plan", 41710, 15, 162563, 29644, 0.49, 0.809),
        ("1b tests", 43321, 48, 308855, 109483, 0.64, 3.243), ("1b tests critic", 32522, 26, 220436, 38885, 0.55, 1.249),
        ("1b report", 38681, 19, 201163, 28567, 0.43, 0.948)):
    got, _ = step([brief], turns, end - START - tokens(brief), out, shape)
    print("model %-16s %.2f, measured %.2f" % (name, got, was))

TEST = [58395, 89854, 42433, 41515]
low, high = {}, {}
low["sources"], _ = step([50708], 14, 106000, 19500, 0.53)
high["sources"], _ = step([50708], 20, 120000, 22400, 0.53)
low["plan"], _ = step([71541], 15, 63000, 19300, 0.49)
high["plan"], _ = step([71541], 25, 126000, 29600, 0.49)
# product, then tests and reds by the share of the third pass's rows: a third, a half
low["testing"], a = step(TEST, 60, 155000 + 273000 / 3 + 190000 / 3, 102000, 0.6)
high["testing"], b = step(TEST, 120, 155000 + 273000 / 2 + 190000 / 2, 129000, 0.6)
low["second tester"], _ = step([23696, 27681], 26, 100000, 33000, 0.55)
high["second tester"], _ = step([23696, 27681], 32, 120000, 38000, 0.55)
low["critic"], _ = step([51718], 26, 180000, 35000, 0.55)
high["critic"], _ = step([51718], 30, 200000, 39000, 0.55)
low["return, same worker"], _ = step([20424], 8, 30000, 8000, 0.5, resumed=a)
high["return, same worker"], _ = step([20424], 15, 60000, 15000, 0.5, resumed=b)
low["report"], _ = step([38331], 17, 120000, 26000, 0.45)
high["report"], _ = step([38331], 22, 180000, 34000, 0.5)
low["leading agent"], high["leading agent"] = 0.70, 0.80
print("the tester's context at its end: %d to %d tokens" % (a, b))
for name in low:
    print("%-20s %.2f .. %.2f" % (name, low[name], high[name]))
print("%-20s %.2f .. %.2f" % ("together", sum(low.values()), sum(high.values())))
fresh = step([20424], 16, 60000, 14800, 0.5)[0], step([20424], 31, 112000, 30600, 0.55)[0]
print("the return by a fresh worker: %.2f .. %.2f; measured first fixes of tests 0.44, 0.96" % fresh)
print("together with it: %.2f .. %.2f" % tuple(sum(x.values()) - x["return, same worker"] + f for x, f in zip((low, high), fresh)))
