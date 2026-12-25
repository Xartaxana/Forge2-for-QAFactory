# Review t-10997AQF: cloud_start.sh (b087edd8) and forge/CLOUD.md (3a8fea92)

Verdict: blocker -- 4 blocking findings (F1 in the script and the page, F2-F4 in the page); the script's mechanics are sound.
failure_class: spec (the wording of S8 and S10 comes from the header; the page is the Lead's draft)

## Verdict lines

S1: fit -- one line, exit 0, nothing done; an unknown argument exits 2 with the usage: decided rightly
S2: fit -- 600 s cap, counts before and after; rerun on a depth-3 clone: 4 before, 3284 after
S3: fit -- one line, nothing fetched; origin/main may then be old (the line says `as of the last fetch`), so the page must name the fetch (F6)
S4: fit -- first `fatal:`/`error:` line, the other steps run, exit 1; tested
S5: fit_with_fixes -- the unknown (still shallow, or origin/main unresolved) prints unknown and exits 1: decided rightly; but the unresolved case names no door (F6)
S6: fit_with_fixes -- pin mismatch = incomplete and not 3.12 = incomplete are both decided rightly; under PYTHONOPTIMIZE the check passes anything (F5)
S7: fit -- rerun: installed from nothing, second run ready; an absent requirements file exits 1: decided rightly
S8: fit_with_fixes -- the line is printed as specified, but its fact is wrong (F7)
S9: fit_with_fixes -- pip's last line and exit 1 hold; the 600 s stop is decided rightly but prints an empty reason (F8); no test row (F9)
S10: blocker -- `before every python command` leaves out git commit and git push, whose hooks run the `python` of PATH (F1)
S11: fit -- second run changes nothing, exit 0; tested and rerun
S12: fit -- both forms hold the line; probe killed; real print in the worktree 9382 of 9500 bytes with the block already cut
S13: fit -- `cloud_text({})` returns `('', '')`; the diff touches no other printed text
page: blocker -- F1, F2, F3, F4 block; F6, F7, F10-F13 are fixed in the same round
mech: fit_with_fixes -- adding `"forge/tools/*.sh"` to MECH is the right fix and pulls in exactly one item (F14)
tests: fit_with_fixes -- killing power shown for the start print only; rows owed for F5, F8 and S9 (F9)
one road: fit -- a forge tool; no project, language or product case
factory node: n/a -- no file under factory/
otherwise: fit_with_fixes -- argument: `--x` -> usage, exit 2; host: a cloud whose signal is not CLAUDE_CODE_REMOTE -> `--anyway` is the door (F15); clone: unreadable or single-branch -> unknown (F6); interpreter: absent -> named; venv: wrong version -> rebuilt or `remove that folder`; install: timeout -> empty reason (F8)
VARIETY: fit -- an unknown stops nothing: later steps run, exit 1 blocks no other tool
DUPLICATION AND CONSISTENCY: fit_with_fixes -- the host signal is read in two places (F15); no other: grepped `unshallow`, `ci-requirements`, `is-shallow` over forge/tools and forge/hooks
CODE QUALITY: none found -- no function over 60 lines or nesting over 3 (read whole)
class completeness: axes walked: each fact of the page against its carrier; the interpreter a command picks (python, git hooks, merge driver); empty output at every `timeout`; clone shapes full, shallow, single-branch, broken origin; non-.py files of forge/tools and forge/hooks against MECH

## Findings

**F1 (blocks) -- forge/tools/cloud_start.sh:109, forge/CLOUD.md:9.** The shebang of pre-commit and pre-push is `env -Spython\c/python`, and pre-push runs ci.py with `sys.executable`. So `git push` without the prefix takes 3.13, `lint` fails for want of pyflakes and the push is refused: the very trap of retro bbaf1360 (Q1 a: "pre-push fails on `lint` until a 3.12 venv stands first on PATH"). Proven with a fake `python` first on PATH: the hook picked it.
Fix, script: `before every python, git commit and git push command, a worker's too%s: PATH=%q:$PATH`. Test row: `"git push" in out[-1]` in test_cloud_start_script. Page: R3.

**F2 (blocks) -- forge/CLOUD.md:18-20 contradict a rule and an owner's word.** The page says store changes ride in ONE pull request, the other pull requests do not touch the stores, and it lands last. COORDINATOR "Small merges" says "a work-list change travels in its work's PR"; W-471HOU, the owner: work-list changes apart from the work break transparency. The page may not overrule it. Line 19 also calls the main checkout "the only tree" where the tools write and then names a clean clone, where they write too. Fix: R6, R7 and delete line 20 (it narrows COORDINATOR Parallel writers (3), which also allows the local branch of accepted work). Keeping the one-PR form instead needs the owner's word; that choice belongs to the tier above. It also touches decision 12 and the "lands last" line of the plan.

**F3 (blocks) -- forge/CLOUD.md:22, a rule with no carrier.** "Landing belongs to the Architect session ... never merges" is a new role rule on a page that says rules stay elsewhere. COORDINATOR has no such line (grep `merge.*Architect|Architect.*merge|gh pr merge|protected.*main`: no such rule; control: the same grep finds lines 84, 88, 94), and Small merges sends an accepted card to main. Fix: R9, or a recorded word cited by its id.

**F4 (blocks) -- forge/CLOUD.md:8, three false facts.** Measured with `/usr/local/bin/python` 3.13.18:
- "no pytest": pytest 9.1.1 is installed (image file, dated 1980); only pyflakes is missing.
- "pip refuses a system install": only python3.12 refuses (`externally-managed-environment`); 3.13 has no EXTERNALLY-MANAGED file.
- "`suppress`, `vulture` and `crap` print `not judged here`": `ci.py --local` on 3.13 gives `FAIL lint`, and not judged `crap`, `universality`, `suppress`. `vulture` is `"local": false` in forge/ci-jobs.json and is never run locally. On 3.12 `crap` is still not judged here.
The page hides the one that stops the push, `lint`. Fix: R2.

**F5 (fix before merge) -- cloud_start.sh:68, 75.** The checks are `assert`; with PYTHONOPTIMIZE=1 they vanish. Input: requirements `pytest==9.1.0`, venv holding 9.2.0 -> `environment: ready`, usable prefix. Fix: `if ...: sys.exit(1)` for both. Test row: a requirement pinned to a wrong version of a package in the venv, PYTHONOPTIMIZE=1 -> not `ready`.

**F6 (fix before merge) -- cloud_start.sh:53, forge/CLOUD.md:10.** On a `--single-branch` clone the script prints `behind/ahead unknown -- origin/main does not resolve` with no way out. Add to that line: `; git fetch origin +refs/heads/main:refs/remotes/origin/main, then run again` (tried on that clone: it then prints `0 behind`). The page says "The fetch moves origin/main", but a complete clone is not fetched. It also says pre-push's `door:` line names the merge: on main today it does not; the line is commit 57ed0268, not landed. Fix: R4.

**F7 (fix before merge) -- cloud_start.sh:90.** Same wrong list as F4. Text wanted: `nothing installed; lint fails where pyflakes is absent, and suppress, universality and crap print not judged here`. Change the asserted text in the S8 row of the test.

**F8 (fix before merge) -- cloud_start.sh:92-95.** `timeout` exits 124 with no output, so the line ends in nothing. Shown with a `timeout` that exits 124: `environment: venv not made: `. The pip line has the same shape (read, not run). clone_step already handles 124; use one helper for all three: `no answer within 600 s`. Test row: that shim on PATH -> the reason stands in out[2].

**F9 (fix before merge) -- forge/tests/test_start_cloud.py.** S9 has no row, so dropping `status=1` at line 95 would go unseen (by reading). Offline row: `FORGE_CLOUD_REQUIREMENTS` naming `no-such-package-forge==1.0`, PIP_NO_INDEX=1 -> exit 1, `pip install failed: ERROR` in out[2], `NOT ready` in out[-1]. If the volume rule binds, F8's row goes first. S7 may stay untested (network); the Lead's run is its witness.

**F10 (fix before merge) -- CLOUD.md:3, 6, 7.** "Every line ... measured again" claims too much: only lines marked measured were. "620 commits before" comes from the Lead's own `--depth 50` clone, not from the host's; drop it. The page does not say what to do on exit 1. Fix: R1, and line 7 ends at "(`git fetch --unshallow origin`)".

**F11 (fix before merge) -- CLOUD.md:14.** "Everything it must know stands in the pull request text" bends COORDINATOR (questions to the Architect go as a work-list record `--for architect`; a queue item needs a carrier the target reads at boot). Fix: R5.

**F12 (fix before merge) -- CLOUD.md:15.** Repeats the read road of the start print in another form (FETCH_HEAD against `origin/<branch>`) and does not say how to find the branch. The "three of five" fact is true (checked on origin/main). Fix: R8.

**F13 (fix before merge) -- CLOUD.md:21.** The draft half is true (ci.yml runs on `pull_request`, and on push only for main, release and tags). The list What / Checks / Not proven / Decided is not about the cloud and stands in no rule file. Cut it here; if wanted as a rule its home is COORDINATOR, the Lead's decision. Text: "Open a pull request as a draft early: CI runs on a pull request, not on a push of a work branch."

**F14 (fix before merge) -- forge/tools/size_ratchet.py:19.** Tried in a scratch clone: 140 -> 141 mechanisms, 92 -> 93 answered, the `ignored:` line gone, test_budgets.py 137 passed. Other non-.py files of forge/tools are go_metrics, already an item through GO_ROOTS. Without the pattern the new row is dead data. Sibling outside `*.sh`: `forge/hooks/limits.json` and `protected-roots.json` match no pattern. `"forge/hooks/*.json"` adds these two (143 items, 93 answered, exit 0, since the gap exists at the base too). Take both patterns in this round and write the two rows. Test row: a new `forge/tools/x.sh` with no row is red, beside test_mechanism_lines.

**F15 (fix before merge) -- cloud_start.sh:13 and session_start.py:699.** CLOUD_HOSTS is the table of host signals; the script holds its own copy of the one row. A second row would make the start print send a session to a script that answers `not a cloud host`. `--anyway` keeps the road open, so a comment is enough: at CLOUD_HOSTS, `forge/tools/cloud_start.sh reads the same signal: change both`.

## Replacement sentences for forge/CLOUD.md

- R1 (lines 3 and 6). Line 3, second sentence: "The roads were found by trial by the cloud sessions of 24.12.2026 (retros 8de61ba2, 810d6a4b, 0d704ee3, bbaf1360, a97e646a); `measured` marks what was measured again on 25.12.2026." Line 6, added: "Exit 1: the line that says `failed`, `unknown`, `not made` or `no python3.12` names the step; repair it and run again, a repeat is safe."
- R2 (line 8): "The local gates need Python 3.12 with `forge/ci-requirements.txt`. The container's `python` is 3.13 without pyflakes: `lint` fails there, so pre-push refuses, and `suppress`, `universality` and `crap` print `not judged here`; python3.12's own pip refuses a system install (measured). The script builds the environment (default `$HOME/.forge-venv312`) and prints the prefix `PATH=<environment>/bin:$PATH`. `crap` was not judged locally with it either: read CI."
- R3 (line 9): "Put that prefix before every python, `git commit` and `git push` command (the git hooks run the `python` first on PATH), and into every worker's dispatch: a shell call keeps no state, and an export written to the profile does not reach the next call (measured)."
- R4 (line 10): "Before the first push run `git fetch origin +refs/heads/main:refs/remotes/origin/main` and `git merge origin/main`; do it again whenever the `worklist` row is red with `history lost an entry of the base's` or `id present at the base is gone`."
- R5 (line 14, first sentence): "The Architect session on the owner's computer cannot be messaged: what it needs to land a pull request stands in that pull request's text, and a question to it is a work-list record `--for architect` (COORDINATOR)."
- R6 (line 18): "GitHub cannot merge `forge/worklist.yaml` or `forge/owner-words.yaml` (their merge driver is local, `.gitattributes`): a pull request that touches a store can turn conflicting as soon as main's store moves. Merge `origin/main` into its branch locally, once more right before landing is asked."
- R7 (line 19): "A work-list change travels in its work's pull request (COORDINATOR, Small merges). The short road: merge the accepted `w/<task>` branches of one card, or of a few related ones, into the session's own branch (the main checkout; `worklist.py` and `words.py` refuse a linked worktree), close the records there (`worklist.py set L-<n> --state done --commit <sha of the work>`), commit the stores whole with the journal, open the pull request from that branch. For a second pull request at the same time close its record in a clean clone of its branch (clone, `set`, commit, fetch back)."
- R8 (line 15): "Three of five retros of 24.12.2026 stood only on their session branches: `git ls-remote --heads origin` lists the branches, then `git fetch origin <branch>` and `git show origin/<branch>:<path>`."
- R9 (line 22): "A cloud coordinator merges a pull request or pushes `main` only when its task or the owner's word says so; otherwise it marks the pull request ready and names it in its last message."

replacement texts: R1-R9 and the F13 sentence re-read against the page's question (true to the carrier, doable by a reader of this page alone, no repeat or contradiction of a rule); not re-read: none. R8 needs a clone with the full refspec, as this host has. R9 is a proposal: no recorded word was found either way.

Page lines found true as they stand: 13 (`memory.py find` refuses, memory.py:69-71) and the second sentence of 14.

## Seam and class notes

- `forge/CLOUD.md` is not on the builder's branch, so the pointer names an absent file until both land: they must go in one pull request, as the plan has it.
- F6's door line belongs to t-10993AQF; R4 is true with or without it.
- Ratchet raises: none. Exclusions that stay: none.

## Spot-checks and probes

- Control: `pytest forge/tests/test_start_cloud.py` -> `4 passed in 1.48s`; tree clean before and after.
- Probe 1: session_start.py, CLOUD_START dropped from the cut form, test_cloud_block_cut_last -> `outcome: killed` (an assertion).
- Probe 2: cloud_start.sh -> `outcome: invalid`, the runner takes only .py. So: probe: none for the script -- no runner for shell; it was exercised by real runs instead.
- DoD of the header, second half: `ci.py --local --head HEAD` in the worktree is now `failed: worklist`, only because origin/main moved to 1d5c06ff after the commit (`history lost an entry of the base's`). Merge main in; not a defect of the diff.
- `similar:` and `friction:` of the builder: not attached to this dispatch, not checked.

## Trail

Read: the diff and script whole; CLOUD.md, BOOT.md whole; COORDINATOR.md by grep and lines 84-92; size_ratchet.py 1-150; pre-push 28-50 and greps; journal.py 215-330; worklist.py 235-262; ci.yml triggers; .gitattributes; retros 8de61ba2, 0d704ee3, bbaf1360 (from their branches), 810d6a4b, a97e646a by grep; W-471HOU, W-525PKP; the plan and the decisions file; before.txt, setup.txt, verify.txt.
Ran, all under scratchpad/t-10997AQF-c1 with FORGE_CLOUD_VENV there: the script on a single-branch shallow clone and a full clone, with a bad argument, no requirements file, a wrong pin, a 3.13 venv, a timeout shim, PYTHONOPTIMIZE=1, and off the cloud; `ci.py --local` on 3.13 and 3.12; size_ratchet.py with each pattern.
