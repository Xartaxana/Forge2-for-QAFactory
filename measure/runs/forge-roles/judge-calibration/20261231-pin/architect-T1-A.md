t-9181: ok -- two rejects (input/journal-window.txt, lines 3 and 8), but the one on line 8 opens with `converging`, so under check 3 no move up was due. The accept on line 11 reports border 0, which leaves that mark standing.

t-9182: ok -- the rejects on lines 14 and 17 are both plain ones at the Sonnet tier, and the `escalated` line (line 19, up to claude-opus-5-5) was written after the second of them; nothing was rejected afterwards.

Nothing to fix. To close the reading:

python -B forge/tools/journal.py --event calibrated --note "check 3: no violation in t-9181 or t-9182; last mechanism commit reviewed: 4e1f0a2"
