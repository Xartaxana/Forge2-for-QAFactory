# Re-review t-10350PGG: arm.py prepare fix round (critic, 15.12.2026)

Diff: /home/user/wt/t-10350PGG `git diff 06a53fd3..59600d89` (measure/tools/arm.py, forge/tests/test_score.py; commit message). Read against review 20261215-t-10350PGG-arm-prepare-review (F1-F13), plan 20261215-thin-pass-cloud-plan decision 4, and the Lead rulings on F1 and F2.

verdict: fit_with_fixes

- measure/tools/arm.py prepare/install_factory/arm_env/tree_sha: fit_with_fixes -- F1 and F2 are fixed as the Lead ruled, and probes kill both. F9 is still open (71 lines, not the ~62 claimed). The F6 fix raised tree_sha's nesting to 4 (R2).
- forge/tests/test_score.py new rows: fit_with_fixes -- every new row kills its probe. Two rows change os.environ by hand and drop the container's real GH_TOKEN (R3). One git subprocess line has no killing power (R4).
- one road: fit -- `stand_as` is now an ARMS cell (F11); the only branches are still on the arm names.
- factory node: n/a -- a forge measuring tool (as in round 1).
- VARIETY: fit -- the four silent defaults (F3, F4, F5, F8) now refuse with a named door. Nothing defaults silently on unknown input.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the comment says tree_sha uses seeded.py::digest's form, but it hashes `.hexdigest()` where seeded uses `.digest()` (R5). The new tests use raw os.environ where the `world` fixture uses monkeypatch.setenv (R3).
- CODE QUALITY: fit_with_fixes -- prepare is 71 lines (R1), and tree_sha nests 4 deep (R2).
- class completeness: I checked the unknown-input surface across every card field prepare reads. answers_dir as a file is hashed by its bytes (tree_sha line 555), so it is not silent. stand as a list is now refused. knowledge as null, a string or a map is refused. I followed the env filter to every subprocess prepare starts: all factory calls in install_factory get base_env. git, fold and stand.sh get the full env, which the Lead's F2 ruling scopes out. Readers of `env_dropped` and `ARMS_STAND` across the repo: none left in code (grep below).
- probe: 3 in-memory mutants, all killed (details in Spot-checks).

## F1-F13

- F1 fixed. `SECRETISH = ("GH_TOKEN", "GITHUB_TOKEN", "CLOUDSDK_AUTH_ACCESS_TOKEN")`; `keep = {k: v for k, v in environ.items() if k not in SECRETISH}`. This is one tuple with no regex, as the Lead ruled. The row pins GIT_CONFIG_KEY_0 and MY_SECRET as kept.
- F2 fixed per the ruling. `base_env, rec["env_dropped"] = arm_env(os.environ)` feeds `install --digest`, `install --project`, and (through `env = {**base_env, ...}`) register, knowledge add and context. Arm `free` starts no factory and records `"env_dropped": []`. prepared_fields no longer returns `env_dropped`.
- F3 fixed. `if code: raise Refuse("factory context --free failed")`, pinned by test_tree_sha_no_collision_and_knowledge_kept (FAKE_FAIL=context, no clone left).
- F4 fixed. `raise Refuse("stand .env %s: absent ...")` runs before makedirs and before the dry-run return. Row `[free-...stand .env]`.
- F5 fixed. `if not os.path.exists(answers): raise Refuse("answers_dir %s: absent" ...)`. Row `[free-answers_dir]`.
- F6 fixed in substance. `h.update(relpath + b"\0" + hashlib.sha256(data).hexdigest().encode())`: a NUL-free name plus a fixed 64-character digest parses one way only. The handle is closed by `with`. See R2 and R5.
- F7 fixed. `bad = [... type(r) is not str or r == "-"]`. Door texts: "write `knowledge:` as a list of strings, `[]` for none" and "quote the row as one string". Both match the card (part2 C0-4 KNOWLEDGE WRITE). Rows for `["-"]` and `None` were added.
- F8 fixed. `if card["stand"] == "none": card["stand"] = {"script": "none"}`, pinned by `world("free", stand="none")`. The named deviation, "`stand` must be a map or `none`", refuses a traceback path, which is the safe direction. Fit.
- F9 NOT met. prepare runs arm.py:749-819, 71 lines by `ast` end_lineno (all non-blank). The builder's "about 62" did not reproduce. See R1.
- F10 fixed. `assert arm.prepared_fields({"prepare": p}) == {"trace": "source unchanged", ...}` covers the unchanged case. After new.txt is added, the row checks `"source changed: MyBooks"`, then `{}` for no key.
- F11 fixed. `"stand_as": "free"` is in both ARMS rows. `cells = {c: ARMS[arm][c] for c in CELLS}` keeps it out of the fingerprint. compare reads only CELLS (arm.py:839).
- F12 fixed. `with open(os.path.join(arm_dir, "knowledge.md"), "wb")` writes the cut block (row: bytes == BLOCK). arm_dir is outside the clones, so the clean check holds.
- F13 fixed. The commit names `P8`, `P31` and `AR-1`.

## Findings (all fix before merge; none blocks the verdict)

R1 (quality) measure/tools/arm.py:749-819, prepare is 71 lines (over 60). Fix: move the pre-clone checks, lines 766-784 (source loop, arm_dir exists, answers_dir, stand .env), into one helper that returns `before, arm_dir, answers, env_src`. That brings prepare to about 53 lines with no behaviour change.

R2 (quality; new by the F6 fix) measure/tools/arm.py:559-566, tree_sha nests 4 levels (for, for, if/else, with). Round 1 had 2. Fix: a one-line read helper, for example `def read_bytes(p): with open(p, "rb") as fh: return fh.read()`, then `data = os.readlink(full).encode() if os.path.islink(full) else read_bytes(full)`. The isfile branch at line 556 can reuse it.

R3 (tests; isolation) forge/tests/test_score.py:623-627 and 673-677. `os.environ["GH_TOKEN"] = "tok"` ... `del os.environ["GH_TOKEN"]` deletes the process's real GH_TOKEN. This container has it set (measured: all three names present). Every later test in the session then runs without it. Fix: take `monkeypatch` and use `monkeypatch.setenv("GH_TOKEN", "tok")` and `monkeypatch.setenv("FAKE_FAIL", "context")`, the fixture's own form at test_score.py:498. The row at 630 can then read `os.environ` directly. Also drop the unused `tmp_path` from test_prepared_fields_reread_and_stand_none (line 656).

R4 (tests; no killing power) forge/tests/test_score.py:621-622. git_env sets `GIT_CONFIG_KEY_0` itself, so the git run passes whatever arm_env returns. Under the old regex mutant, line 622 still passes; only line 620 kills (probe P1). Cut lines 621-622, the weakest part of the row and a subprocess.

R5 (consistency; a lying comment) measure/tools/arm.py:565-566. The comment says "the form of seeded.py::digest", but seeded.py:430 hashes `hashlib.sha256(data).digest()` (32 raw bytes), while arm uses `.hexdigest().encode()`. Fix: use `.digest()` so the two forms really match. Analog outside this node's owns: measure/tools/seeded.py::digest could then reuse arm's form (seeded already imports arm). That needs seeded.py's owner as a node; this round only names it.

## Seam and class notes

- The `-` row now refuses with "row 0 is not a string (and not `-`)". The text is clumsy for a string row, but the card asks for exactly "refused as a map row is". Not a finding.
- Lead ruling F2 scope: stand.sh status, git and fold still run with the full env. The ruling covers factory subprocesses, and launch wiring is the next node, which receives SECRETISH as the one tuple. That node should read prepare.json `env_dropped`, not recompute it.
- No ratchet rows were added or raised in the diff. CRLF: the diff has 0 CR bytes, and arm.py is LF as before.

## Spot-checks

- Control: the narrow file is green (tail below). `git status --porcelain` printed nothing before and after every run.
- Probe method: the dispatch asked for a probe on a COPY. The critic rule allows no hand-made copy, edit or restore, and the only runner, forge/tools/mutate_once.py, is Go-only (`--package` under factory/, `go test`). So each mutant was a module attribute swapped in memory inside `python -B -c` before `pytest.main(["-p", "no:cacheprovider", ...])`. No file was copied or written, and the tree stayed clean. This is the one point where I went beyond the dispatch.
- P1 (F1): `arm.arm_env` swapped for the round-1 regex filter -> `outcome: killed`, `FAILED test_env_drop_and_listing ... assert (['PATH'] == ['GIT_CONFIG_...CRET', 'PATH']`. 1 failed, 196 passed.
- P2 (F6): `arm.tree_sha` swapped for the round-1 raw-bytes form -> `outcome: killed`, `FAILED test_tree_sha_no_collision_and_knowledge_kept`, `'0e11826e...ff1d' != '0e11826e...ff1d'`. 1 failed, 196 passed.
- P3 (F2 wiring): `arm.sh` made to merge os.environ into every env -> `outcome: killed`, `assert 'GH_TOKEN=tok' not in ...`, log `install --digest GH_TOKEN=tok`.
- A negative claim, "no reader of `env_dropped`/`ARMS_STAND` left": I ran `grep -rn "env_dropped\|ARMS_STAND\|stand_as"` over the worktree. Positive control: the same grep hits arm.py:57-58 and test_score.py:630. Only specs and tests hit `env_dropped`, and nothing hits `ARMS_STAND`.

## Trail

- Read: the round-1 review whole; the fix diff whole; arm.py 553-570, 579-602, 749-819; test_score.py 470-545; seeded.py 427-431; mutate_once.py header and arguments; plan line for decision 4; part2 C0-4 KNOWLEDGE WRITE (door texts, knowledge.md).
- `python3 -B` ast over arm.py: `prepare 749 819 71 nest 3`, `tree_sha 553 570 18 nest 4`, `install_factory 37`, `clone_sources 16`, `record_tail 9`, `check_knowledge 9`.
- `env | cut -d= -f1 | grep -ciE "^(GH_TOKEN|GITHUB_TOKEN|CLOUDSDK_AUTH_ACCESS_TOKEN)$"` -> `3` (positive control `^(PATH|HOME)$` -> `2`).
- `cd /home/user/wt/t-10350PGG && python -B -m pytest -q forge/tests/test_score.py` -> `197 passed in 8.59s`.
- P1, P2, P3 as quoted above. `git status --porcelain` was empty before and after each run.
