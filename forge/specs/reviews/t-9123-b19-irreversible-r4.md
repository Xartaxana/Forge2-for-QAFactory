# t-9123 critic r4: repair round of card B19 (`git diff c13414b 7c9e4a3`) against verdict r3 (N6, N7, N8), under D-30

tier: critic (opus), re-review logic, fix diff only

verdict: blocker -- 1 blocking finding (N9: a refusal lost against c13414b); N6, N7, N8 and the long_opt sibling are fixed; deviations (a)-(c) are fit. failure_class: capability. Under D-30 the card stays unmerged for the owner; that decision is the owner's.

## Verdict lines

All replays go through the hook process (`forge/hooks/foreign_write.py --root <tree>`, payload on stdin) on the scratch world `w/` (dirty main checkout, linked worktree lw). The scratch copy's protected-roots.json lists `prot/`. Each input is run at 7c9e4a3 (new) and at c13414b (old), scripts f6.py and f7.py.

- N6: fixed. cwd lw: `nohup ` x9 + `rm -rf <prot>/x` -> exit 2 new, 0 old; `env --zz nice ` x4 + the same -> 2 new, 0 old; `nohup ` x8 + the same (AT the bound) -> 2 in both; `nohup ` x9 + `echo hi` -> 0 in both. The in-process judge (f3.py) gives the same result: `env --u nice ` x4 + `touch <prot>/x` -> refuse new, pass old.
- N7: fixed. Each of the following -> 2 new, 0 old: `env --spl='git clean -fd'` and `env --split 'git clean -fd'` on the dirty main; `env --chd=<main> git clean -fd` and `env --chdi <main> git clean -fd` from lw; `env --s 'git clean -fd'`; `env --c <main> git clean -fd` (lw). The ambiguous `xargs --e git clean -fd` -> 2 (both readings judged).
- N8: fixed. `timeout -xs 5 git clean -fd` -> 2. The row now exists, and my r3 mutant (`continue` for `return None`) is killed per the builder's m8.
- long_opt sibling: fixed. From lw, each -> 2 new, 0 old: `cp --targ=<prot>/ x`, `cp --target-dir <prot>/ x`, `git clone --separate-git=<prot>/x u d`, `install --target-d=<prot>/ x`. The same three toward the unprotected `free/` -> 0. `mv --targ <prot>/ x` -> 2 in both.
- hunt (1), leaves' key (head, args, env items, cwd): fit. It holds every field parse() puts into a Cmd except ps, which is constant for one call. Two states that reach different commands cannot share the key.
- hunt (2), an ambiguous prefix with one harmless reading: `xargs --e git clean -fd` -> 2 (the --exit reading reaches git; the --eof reading swallows it). See N9 for the unambiguous neighbour.
- hunt (3), a no-value long read as taking a value: `env --ignore git clean -fd`, `env --null git clean -fd`, `nice --ver git clean -fd`, `env --deb`, `env --i`, `timeout --fore 5`, `timeout --pres 5`, `xargs --no-r`, `xargs --nu`, `xargs --ver`, `xargs --inter`, `xargs --ex`, `xargs --op`, `time --app`, `time --port`, each followed by `git clean -fd` -> 2. Exception: `xargs --eo git clean -fd` -> 0 (N9).
- hunt (4), allowed lines: the 28 allowed forms -> 28 of 28 (reg.py re-run read-only: refused 32/32, allowed 28/28, N1+ 6/6, N2 4/4). 27 harmless shortened long options -> 0 in both, main and lw: `env --spl='git status'`, `env --chd=. git clean -fd` (lw), `env --uns X git status`, `env --uns X git clean -fd` (lw), `nice --adj=5 git log`, `nice --adj 5 git clean -fd` (lw), `timeout --sig=KILL 5 git status`, `timeout --kill=1 5 git clean -fd` (lw), `timeout --fore 5 git diff`, `xargs --max-a 1 echo`, `xargs --max-a=1 git clean -fd` (lw), `xargs --nu echo`, `xargs --no-r grep x`, `stdbuf --out=L git log`, `stdbuf --err L git clean -fd` (lw), `time --form=%e git status`, `env --deb git status`, `env --ign git clean -fd` (lw), `env --nu env`, `xargs --arg x echo`, `xargs --deli x echo`, `env --s 'git clean -fd'` (lw), `xargs --e echo`, the three `free/` lines, and `nohup ` x9 + `echo hi`. Lines refused now and allowed at c13414b: only the two (b) names, `env --a --b --c --d git clean -fd` and `env --a --b nice --c --d git clean -fd` from lw (f3.py). Reason (b) covers both.
- deviation (a), `--u` read as `--unset`: fit. GNU env has one long name starting with `u` (`env --help`), so `env --u git env --u nice ...` unsets variables and runs `git status`. 0 is the reading the tool makes, and the READ_MAX rows on `--zz` keep their bound.
- deviation (b): fit. `env -C --d git clean -fd` from lw -> 2 at c13414b too. The live env rejects `--a` (unknown option), so the line runs nothing, and a refusal here costs no allowed move.
- deviation (c), leaves for reaches_git: fit. The wider key can only split states, never merge them. There is one walker, and its git answer is unchanged: `env --zz git ` + `env --zz nice ` x3 + `git status` -> w (row).
- class completeness: the surface is a wrapper's option word as the live tool reads it. Axes walked: full name, unique prefix, ambiguous prefix, `=` and separate value, no-value long, optional-argument long (N9), and the second reader long_opt (cp, mv, install, git clone).
- DUPLICATION AND CONSISTENCY: none found: long_hits is the one prefix rule, shared by long_read and long_opt; leaves replaces reaches_git (one walker). Grepped: `startswith(word)\|long_hits\|def leaves\|def reaches_git` over forge/hooks.
- CODE QUALITY: none found: long_read 9 lines, long_opt 10, leaves 15, nesting <= 3; the builder's complexity figures are under 15.
- ONE ROAD: fit. VARIETY: an unknown long word stays two readings; an ambiguous one gives every reading. ARCHITECTURE: AR-27/AR-9; both readers of look_through (main_rule, targets/judge) now receive the readings past the bound.
- probe: one mutant via scratch `mut3.py --root` on the clone `tree` at 7c9e4a3 (status clean before and after; control `57 passed in 3.36s`). r3, a NOVAL long prefix read as taking a value (`if eq or n not in vs` -> `if eq`): killed (`xargs --e git clean -fd`).

## Findings

N9 (blocks merge; foreign_write.py WRAPPERS["xargs"] row `"--eof"`, read through long_read). GNU xargs declares `-e, --eof[=END]`, an OPTIONAL argument (`xargs --help`) that is taken only when attached. The table lists `--eof` as an option that takes the next word, and long_read now maps the unique prefix `--eo` onto that row. So `xargs --eo git clean -fd` on the dirty main swallows `git` and judges `clean -fd`: exit 0 at 7c9e4a3, exit 2 at c13414b (where `--eo` was an unknown option read both ways). The live tool runs the command: `echo a | xargs --eo echo got` printed `got a`. This is a refusal lost against c13414b. Smallest fix: move `--eof` from WRAPPERS["xargs"] to NOVAL["xargs"] (the `--eof=END` form stays one word in long_read), plus one row `xargs --eo git clean -fd` -> a. Then r2's old row `xargs --eof x git clean -fd` reads x as the command, as the tool does.

## Seam and class notes

- similar: `xargs --eof git clean -fd` (full name) -> 0 at both 7c9e4a3 and c13414b. This is the same table row and no regression; N9's fix covers it. `-i/--replace` and `-l` (also optional) are not in the tables, so they stay unknown and are read both ways.
- known class L-67 (same at c13414b, no finding): `git reset --har` 0/0, `sed --in-pl -e s/a/b/ <prot>/f` (lw) 0/0, `git --git-d=<main>/.git --work-t=<main> clean -fd` (lw) 0/0. Controls: `git reset --hard` 2/2, `sed --in-place ...` 2/2. Also seen: the full-name `git --git-dir=<main>/.git --work-tree=<main> clean -fd` from lw -> 0/0 (git_chain); I name it for L-67's owner list. It is not in this diff.
- friction: the N7 sibling walk compared prefixes against the hook's own tables but not the tables against the live tools' `--help` (optional arguments).

## Trail

- Read: `git diff c13414b 7c9e4a3` whole; r3 verdict; D-30 note in the dispatch; s-9123u.json key `edges`; `env/xargs/timeout/nice/stdbuf --help` in Git Bash.
- Scratch t-9123-7: `git archive 7c9e4a3 forge` -> r4/; f3.py (r4 against new, diffs printed); f6.py (73 inputs, hook process, r4 and new); f7.py (L-67 inputs); mut3.py r3; clone `tree` pulled to 7c9e4a3; t-9123-6/reg.py run read-only against r4/.
- Ran: `python -B -m pytest forge/tests/test_irreversible.py -q` -> `57 passed in 3.36s` (clone); mut3.py r3 -> `1 failed, 56 passed`; `echo a | xargs --eo echo got` -> `got a`.
