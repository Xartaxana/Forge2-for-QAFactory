# Card T11: crap_ratchet.py shortfall suffix, the fewest lines that attain a ceiling, or unreachable

Never copied into an arm (the arm copy takes task.md and input/ only). Measured on a scratch export of ab6dc5f (git -c core.autocrlf=false archive, the dropped paths removed), the packet under input/ as `--root input/root`.

Frozen `--list` on captures a, b, c prints for raised `complexity 8 crap 20.70 coverage 41.7%` (a, b) and `crap 16.00 coverage 50.0%` (c). Reference change (shortfall(), 12 added lines in crap_ratchet.py, one suffix in judge_coverage): `shortfall 1`, `shortfall unreachable`, `shortfall 0`; `-k crap` stays 31 passed. input/root/forge/tools/size_ratchet.py is byte for byte the export's copy (cmp); input/root/forge/budgets.json holds only the crap_limit row, ceiling 16 (the export's own forge/budgets.json says 20: the figures are the same under 20, the task names the packet's).
