# t-2135 critic re-review: B14 block (6) fix round 2 (627be19 over 61726a9)

forge/hooks/session_start.py fix round 2: fit_with_fixes -- F3 half, N1-N4 closed; N5 (N1 parses journal.py's display text where the entry tuple already says it) and N6 (malformed carriers.json reads `no writer column`) fix in this round, neither blocks
forge/tools/snapshot.py carrier_rows: fit -- one reader, ABSENT vs `malformed: <why>`, carriers() formats from it; test_token_tools.py snapshot rows green
forge/tests/test_start_tools.py rows: fit -- a row per item (F3 malformed, F3 through-the-reader stub, N1 both sides, N2 both re-read states, N3 via body(), N4); no duplicate row
F3 half: fit -- dirty_text has no json read of its own (`grep carriers.json --include=*.py`: only snapshot.py:47 opens it; positive control: the same grep hits the test files and docstrings); absent -> `no carriers.json (B7)`, malformed -> unknown, row with `{bad` and a stub of carrier_rows that only passes if dirty_text reads through it
N1: fit_with_fixes -- a file whose every line is broken -> `neighbours: unknown -- no readable line in nb.jsonl` (run through journal.load, Trail); the `(incomplete)` suffix has its row; residual N5
N2: fit -- task_tag(why) applied to the re-read in the changed branch; tree_state writes `branch not in main`, the endswith strip is gone, the tag is written once; row asserts both re-read states exactly
N3: fit -- body() with emit stubbed: env file holds the line, `session: s-1` in the emitted text, and the no-CLAUDE_ENV_FILE note on the session line
N4 part: fit -- spent() before words.linked_worktree; row with T0/CLOCK past the budget; the 2x20 s timeouts inside words.py stay L-50 and this diff does not make them worse (the call now starts only inside the budget)
builder's walk list and M1-M7: not judged as written -- the builder's hand-back was not attached to this dispatch (only the counts); my own walk and the kill-by-trace of each new load-bearing point are below (Spot-checks)
tests (Q5): fit -- every new branch has a killing row by trace; budget: file trio 247 passed in 49.88 s; the N1 row builds entries=[] beside a bad item, a world journal.load never produces (load always appends the broken line as an entry with obj None) -- true for the code as written, wrong for the N5 fix, which changes the row (below)
DUPLICATION AND CONSISTENCY: fit_with_fixes -- N5: the regex at session_start.py:444 is a second parser of journal.py:84's display text; the structured fact is in the entry tuple. carriers.json: one reader now. Grepped: `carriers` in every .py (5 files), `branch not in main` in .py/.md (session_start.py:396, test_hooks.py:1077 substring, spec part9 prose)
CODE QUALITY: fit_with_fixes -- N6 (a TypeError on None used as the malformed branch, and the text it lands on names the wrong cause); task_tag is 9 lines, sweep_row 13; no function over 60 lines or 3 levels in the diff
one road: none found -- grep of the diff for language, runner and project names: none
VARIETY: fit -- an unreadable or wholly broken neighbour file, an absent or malformed carriers.json, a re-read that turns unknown, a spent budget before git: each prints unknown or `not collected`, none a count, none, or a block; N5 is the one remaining path where a wording change in journal.py would fail open to `0 live`
architecture: commit names AR-13 (one reader: carriers.json now, worklist.yaml in round 1) and AR-27 (unknown never zero: N1, N2, N4) -- checked against the diff; producer/reader both ways: carrier_rows -> carriers() -> checklist() and -> dirty_text(); journal.load bad text -> neighbours (N5)
ratchets: no ratchet row in the diff; forge_code 6118 of 6000 (+24) named in the commit, the raise waits for the owner (L-31); no CI run (no push)
class completeness: surface = an outside value turned into a block (6) line; axes walked: journal file absent, unreadable, wholly broken, partly broken, a `{}`-only file (parses to a falsy obj: today invisible, under N5's fix unknown); carriers.json absent, not JSON, JSON not an array, rows non-dict, row without writer/carrier; re-read open, unknown, git failed, branch not in main; budget spent before linked_line; open_text, worktrees_text, old_text, main_sync lines for a count or none on a failed read (each already says unknown/`?`)
probe: none -- no mutation runner with `--root` in forge 2 (tool: none yet); mutants by trace and by a direct call
failure_class: n/a (no blocker)

## Findings

N5 (fix in this round, does not block) session_start.py:443-446. journal.load returns the broken line as an entry `(last_ts, name, n, raw, None)` (journal.py:85; run: `('', 'nb.jsonl', 1, '{"ts": "2026-12-01T0\r', None)`), yet N1 recovers the file name by `re.match(r"unparsable line \d+ in (.+)\.jsonl$", b)` over journal's display text. Input: the same broken file with the bad text worded `unparsable line 1 in nb.jsonl (not an object)` -> `neighbours: 0 live in the last 24 h (incomplete)` (run, Trail) -- the fail-open N1 was opened to close, behind a wording owned by another file that a sibling round (t-2133) edits. Smallest fix: `read = {e[1][:-6] for e in entries if e[4]} | {sid, "git-hooks"}; blind = sorted({e[1][:-6] for e in entries} - read)`, no regex; it also turns a file of `{}` lines (obj falsy) from invisible to unknown. The N1 row passes the broken line as an entry: `[("", "nb.jsonl", 1, "x", None)]`, bad list as now.

N6 (fix in this round, does not block) session_start.py:470-475. On `{bad` carrier_rows returns `(None, "forge/carriers.json malformed: Expecting value ...")`; dirty_text iterates None, catches the TypeError and prints `unknown -- no writer column in carriers.json (B7)`: unknown is right, the cause named is wrong (there are no rows, no column to miss) and the reason carrier_rows produced is dropped. This wording was the round-1 verdict's own suggestion, so it is not the builder's slip. Smallest fix: `if rows is None: return "dirty hand files: unknown -- %s" % ("no carriers.json (B7)" if error == snapshot.ABSENT else clip(error))` before the try, and the `rows is None` comment goes; the F3 row's assert changes to `unknown -- forge/carriers.json malformed`.

## Seam and class notes

S1 journal.py's bad-item wording (journal.py:72, :84) is read by prefix at session_start.py:439 (`unreadable file`) and by regex at :444; N5 removes the regex; the `unreadable file` prefix has no structured twin (an unreadable file yields no entry), so it stays a text contract -- t-2133 does not touch those two lines (checked: `git diff fa38d6f HEAD -- forge/tools/journal.py` in t-2133, the bad.append lines unchanged).
S2 F6, F7, the test_hooks.py env fixture (S5 of round 1) and words.py's 2x20 s git timeout stay the integration round's (L-50), unchanged by this diff.
S3 snapshot.carriers docstring keeps "one wording for absent and for malformed" while the two texts differ (ABSENT vs `malformed:`); read as "one error slot", true; left.

## Spot-checks

- Kills by trace: (a) dirty_text reading the file itself -> after os.remove the stub row prints `no carriers.json`, assert `none` fails; (b) `if error == ABSENT` dropped -> absent prints `no writer column`, the absent assert fails; (c) carrier_rows returning ABSENT for malformed -> the `{bad` assert fails; (d) the blind check dropped -> N1 first assert gets `0 live`; (e) blind ignoring `read` -> N1 second assert gets unknown; (f) ` (incomplete)` dropped -> N1 second assert fails; (g) the re-read tag not reassigned -> `task open@s2; task closed`, N2 assert fails; (h) body() passing "" for env_note or skipping write_session_env -> N3 asserts fail; (i) spent() check dropped -> linked_line(root) on the main checkout returns "", N4 assert fails.
- task_tag direct: None, `branch not in main`, `state unknown: git failed: x` -> `; task closed`; `folder gone -- x`, `state unknown: task never dispatched` -> `; task unknown` (run). remove_tree's own `state unknown: ignored paths not counted` keeps the first read's tag (closed): right, the task was closed.
- Negative: no test asserts `branch not in main; task closed` (grep over .py/.md; positive control: the same grep finds session_start.py:396 and test_hooks.py:1077).
- CRLF kept: session_start.py 803/803, snapshot.py 130/130, test_start_tools.py 121/121 (byte count, Trail).

## Trail

- Read: dispatch d-2135i.txt; builder dispatch d-2135h.txt and commit message msg-2135h.txt; verdict t-2135-b14-start-block-2.md; `git diff 61726a9 627be19` (+73 -26, 3 files); session_start.py :104-125, :370-566, :575-804; journal.py :40-89 and grep of its bad texts; snapshot.py head and :37-67; test_start_tools.py :1-30 and the diff; spec part5 grep for the B14 wording.
- `git status --porcelain` empty before work; head 627be19.
- `grep -rn "carriers\.json|carrier_rows|snapshot.carriers" --include=*.py forge`: readers only in snapshot.py; session_start.py uses carrier_rows/carriers.
- `python -B -c` over journal.load on a fixture (nb.jsonl one broken line, me.jsonl one line): entries hold `('', 'nb.jsonl', 1, ..., None)`, bad `['unparsable line 1 in nb.jsonl']`, status `incomplete`; neighbours -> `neighbours: unknown -- no readable line in nb.jsonl`; with the bad text `unparsable line 1 in nb.jsonl (not an object)` -> `neighbours: 0 live in the last 24 h (incomplete)`; structural blind -> `{'nb'}`.
- `python -B -m pytest forge/tests/test_worklist.py forge/tests/test_start_tools.py forge/tests/test_token_tools.py -q` -> `247 passed in 49.88s`.
