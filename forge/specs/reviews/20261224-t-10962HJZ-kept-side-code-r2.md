# Code re-review t-10962HJZ, round 2: landing.py kept-side judgment (L-513LOQ), fix commit dde5bf0c against b166222c

fix diff as a whole: fit_with_fixes -- F1-F5 are all fixed as asked and each was re-run; one fix has no test row (N1) and one spec sentence claims too much (N2); blocking findings: 0
F1: fit -- fixed as asked: both `git log` calls carry `--no-show-signature`, and the `brought_back` guard gives exit 2 with no traceback
F2: fit -- fixed as asked: `merge.renormalize=false` and `--encoding=UTF-8`; both settings now leave the verdict alone, and the comment claims only the five it names
F3: fit -- fixed as asked: the message names 2.43.0 and the running git; seen on real git 2.40.0, 2.41.0 and 2.42.0
F4: fit -- fixed as asked: `merges_of` is the only `rev-list` in the file; under a clock skew the two reds now name the same merge
F5: fit -- fixed as asked: the commit body names AR-9, AR-27 and AR-28 with what each means here
nothing beyond the findings: fit -- the only other change of behaviour is `--topo-order` in the lost-path reader, which F4 asked for
tests: fit_with_fixes -- both new rows are red on b166222c by assertion and green now; the sibling half of F1 has no row (N1)
spec text of the fix round: fit_with_fixes -- N2, "every `git log` call carries ... `--encoding=UTF-8`" is not true of the code
DUPLICATION AND CONSISTENCY: fit -- none found: grepped `"(log|show)"|rev-list` in landing.py, two `log` calls with different jobs and one `rev-list`
CODE QUALITY: fit -- no function over 60 lines or 3 levels, no dead branch; `merges_of` does what its docstring says
one road: fit -- no language, project or runner name enters a branch
factory node answers: fit -- not a factory node; nothing under factory/ is touched
architecture and VARIETY: fit -- an unexpected answer of git is "cannot judge" with its reason (AR-27/AR-28); no new block or silent default
otherwise: fit -- tried: text before the first tree pair (exit 2), a failing merge-tree (exit 2, named), an old git (named, or a right verdict where it does not crash)

## Findings

**N1. Fix before merge, does not block. forge/tools/landing.py:60, row missing in forge/tests/test_landing.py:225.**
With `--no-show-signature` removed from `deleted_by_commits`, the new test still passes (`outcome: survived`). That half of F1 can be lost unseen: a signed commit that deletes a path would again be a false red under `log.showSignature=true`. My first review asked for no row here, so the gap is the review's, not the builder's.

Fix: in `kw`, add a second hand-written signed commit, `gone`: parent `base`, tree of `base` without `k.txt`. Move the commit text into a small helper shared with `signed`. Add the row `("gone", "log.showSignature", "true", 0, ["no path lost silently"])`. The same shape in a scratch repository gives exit 1 on b166222c and 0 now.

`merge.renormalize`, `--encoding` and the guard also have no row. I ask for none: each was run by hand below, and N1's row is the strongest of the four.

**N2. Fix before merge, does not block; the coordinator's text. forge/specs/20261224-landing-kept-side-spec.md, Awkward inputs, "Local git config".**
The spec says every `git log` call carries `--no-show-signature` and `--encoding=UTF-8`. `deleted_by_commits` (landing.py:60) has only the first, and that is right: its format is empty, so no message text is read. Replacement: "every `git log` call carries `--no-show-signature`, and the one that reads messages also `--encoding=UTF-8`".

## Seam and class notes

class completeness: axes walked = the two `log` calls, the one `rev-list`, the merge settings F2 named, text before git's first answer, three old gits; neighbours outside the file (ci.py, ratchets.py, rule_cuts.py and calibration.py read `git log` without `--no-show-signature`) are the coordinator's record, named only.

- mechanisms.json is unchanged, and that is right: its row states calls and timings, which the fix does not move.
- No ratchet ceiling or baseline row is in the diff. The branch is not on origin, so there is no CI run to read.
- Git 2.41.0 and 2.42.0 crash only on some merges: both judged two small repositories correctly and crashed on this one. The docstring's floor stands; no wrong verdict was seen.

## Spot-checks

Old = b166222c, new = dde5bf0c, git 2.43.0 unless named:

| input | old | new |
|---|---|---|
| `merge.renormalize=true`, CRLF blob with attribute `text` | exit 1 (plain 0) | 0, as plain |
| `i18n.logOutputEncoding=koi8-r`, `kept:` with a non-ASCII path | exit 1 (plain 0) | 0, as plain |
| `log.showSignature=true`, signed commit deleting `z` | exit 1 (plain 0) | 0, as plain |
| a git shim that prints a line before the `diff-tree --stdin` answer | `IndexError`, exit 1 | exit 2, `git diff-tree: an answer before the first tree pair` |
| clock skew, a merge dated before its own ancestor merge 32c4af38 | lost row names 1b345cef, kept row 32c4af38 | both name 32c4af38 |

Real history, base origin/main c0dca12f:

| head | lost | kept | full rows, old against new | output with `log.showSignature=true` |
|---|---|---|---|---|
| origin/w/dash-int 4176a249 | 0 | 18 | identical | equal to plain |
| origin/ccr-31bbe3ed-ng613n 5d516cc2 | 54 | 27 | identical | equal to plain |
| HEAD | 0 | 0 | output equal | equal to plain |

The full rows were compared from `judge()`, since the printed list stops at 50.

Probe, `mutate_once.py --root`, test `test_local_config_cannot_break_the_kept_side_judgment`, control 2 passed each time:
- `--no-show-signature` removed in `uncleared`: `outcome: killed` (row `signed`, `0 of 1 tree pairs answered`).
- `--no-show-signature` removed in `deleted_by_commits`: `outcome: survived` (N1).
- the merge-tree refusal switched off: `outcome: killed` (row `b`). This is the first review's surviving M3.

## Trail

- Read: the first verdict, landing.py and test_landing.py whole; the fix diff; the spec's diff; the commit body; the landing rows of mechanisms.json.
- `pytest forge/tests/test_landing.py` at dde5bf0c: `23 passed in 5.96s`. The new test file over b166222c's tool: `2 failed, 21 passed in 5.68s`, with the two assertion lines the builder quoted.
- `landing.py --base origin/main --head <ref>` on the three heads: plain, with the setting, and by the old tool.
- Old gits: the upstream builds in `scratchpad/t-10962HJZ-1/gitsrc`, put first on PATH.
- Scratch: `/tmp/claude-0/s/693822275173/scratchpad/t-10962HJZ-4` (`probe.py`: settings and the signed deletion; `probe2.py`: skew, guard, full rows). `probe.py` stopped at its guard part on an error of its own; `probe2.py` replaced that part, and its first skew shape, which did not separate the two orders.
- `git status --porcelain` was empty before and after the probes; landing.py sha256 4bbe6369... before and after.
