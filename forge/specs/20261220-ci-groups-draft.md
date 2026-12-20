# Draft: CI groups of short rows and push only on main, release and tags (t-10741LOQ, node L-443PGG, W-681LOQ)

designer: forge/specs/20261220-ci-groups-draft.md (revision r1 by t-10743LOQ; waits for Lead acceptance before any dispatch)
manifest-skip: carry -- the brief's carry line: forge CI layout card, no old-forge carry row
manifest-skip: factory invariants (factory/RULES.md) -- no node writes under factory/
status: r1 drafted; Q1-Q4 and F3 ruled by the Lead (section 13); no open fork; one unknown named (section 12)

## Revision r1
Full rewrite (section 1 and all cards change): review t-10742LOQ F1-F13, t-10743LOQ rulings, W-682LOQ: section 14.

## 1. Goal, scope, invariants

Goal (owner W-681LOQ, card L-443PGG): the 24 short matrix jobs run as 3 matrix entries of about one minute each, each row still
printing its own verdict line and the entry red when any row is red; setup-go and pip run only for an entry whose rows need
them; a push runs CI only on main, release and v* tags, a pull request always.

Non-goals (brief): no change to what any check judges (limits, baselines, analyzers); no release.yml change; no new check;
branch protection is outside the repo. Ruled exception (Lead, F3): a run with no usable base, head on main's history (a v*
tag, a release-branch birth, a dispatch on main), gives `{base}` rows `<head>^1`, where today they are exit 3 (red).

variety: none -- forge CI layout, no factory project, language or harness passes through it; Go and Python rows reach a matrix
entry by one road (the `group` key, a row with none is a group of one) and their setup by one capability key (`setup`), never by
a language or tool name in code.
project differs / free agent: not applicable -- no factory node; no harness reaches it.

Invariants touched (each with its change check in the DoD of the node named):
- I1 TESTING.md rule 6: the job list is forge/ci-jobs.json only; ci.yml and ci.py name no job id or command. Groups and setup
  live in the list; ci.yml names only the setup capabilities (`matrix.go`, `matrix.pip`). Check: N1 DoD Grep, T7.
- I2 TESTING.md rule 7 / ci.yml header / forge/remote.json `required_check`: `all-green` is the only required check (what those
  files say; live branch protection is 403 from the Lead's session, unknown). Check: all-green job byte-unchanged (N1 DoD).
- I3 every built row runs in exactly one matrix entry; an entry is red when any of its rows is red. Check: T1, T2.
- I4 ci.py stays standard-library only and runnable alone (test_hooks.py::_push68 copies ci.py with no sibling module).
- I5 pre-push and `ci.py --local` run per row, unchanged: a run with no `--only` ignores groups. Check (I4, I5): N1 DoD
  pre-push tests.
- I6 `ci.py check` (not_built only shrinks, no built row deleted): code unchanged; on the I8 events it judges against `<head>^1` where today it says no base (R3: readers matrix, check, run_all).
- I7 no row's command, limit, baseline or analyzer changes. Check: N1 DoD `git diff` of forge/ci-jobs.json adds only `group`
  and `setup` keys.
- I8 base resolution: every call that resolves a base today resolves the same base (a pull request: its base sha; a push with a
  commit `before`: that commit; a branch ahead of main: the merge-base). Only a call that today ends with no base, on Actions,
  with the merge-base with the fallback equal to the head, gains `<head>^1`; a root commit keeps no base. Check: T4 and the
  existing test_ci_matrix and test_ci_base rows green unedited.
AR touched: AR-9 (each new refusal names the row and the allowed set or name rule: its door); AR-20 (this change raises no
ratchet; the rules_worker ceiling 50000 is the owner's W-682LOQ, already in forge/budgets.json; N3 stays under it).

Owners and classes of the checks this spec adds or alters:
- `group`/`setup` refusals (check_fields, check_groups): data (code); shape (setup list, group spelling) and xref (a group
  named like a row id; a group on two runners).
- `--only` words naming no built row or group: data (code); xref. Altered: today one id, now ids and groups.
- T6 (real list setup) and T7 (SETUP items vs ci.yml steps): data (code); xref.
- the first-parent base (I8): data (code); presence (a base where today none).
- group membership (section 2): judgment (the designer, accepted by the Lead).
- the push filter: intent (owner W-681LOQ: "Если сделать её вместе с группами, расход машин упадёт почти вдвое. - давай сделаем
  сейчас", carrier forge/owner-words.yaml W-681LOQ; card L-443PGG item f).
- the tree-change line (Q4 a): no check, a printed detector read by the Lead (judgment).

## 2. The group table

Seconds: forge/specs/recon/20261220-ci-job-seconds.md (run 50680364172, main 1cfd1426); `work s` = the ci.py step. Entry
seconds are an ESTIMATE, not verified: work sum + checkout/python 4-6 s + setup-go 6-9 s + pip 3-7 s (each if needed) + 0-1 s.

| entry | rows (list order, job s/work s) | setup per row | job s today | work s | entry s (estimate) |
|---|---|---|---|---|---|
| quick-a | suppress 14/1, go-fmt 15/0, factory-build 16/0, go-mod 16/0, landing 16/0, rates 17/0, rule-cuts 17/0, universality 17/1, clone 18/1, vulture 18/1, words 18/2, worklist 18/1, carry 19/2, refs 19/3, size 19/0, secrets 20/1, lint 21/2, go-clone 26/8, go-dead 30/16, pages 32/17 | go: go-fmt, factory-build, go-mod, go-clone, go-dead, pages; pip: vulture, lint; none: the other 12 | 386 | 56 | 69-79 (about 72) |
| quick-b | go-vet 33/17, go-errcheck 54/35 | go | 87 | 52 | 62-67 (about 64) |
| quick-c | go-cognitive 34/18, go-fuzz 49/28 | go | 83 | 46 | 56-61 (about 58) |
| go-cover | go-test 97, go-crap 91 | go | 188 | -- | about 170 |

Alone (no `group`): tests 149 and crap 455 with no `setup` key (both, as today; Q2); go-staticcheck 74, install-smoke 87,
go-crap4go 113, go-race 142, install-smoke-windows 184, go-windows 264 with `["go"]`. pip saved on the 8 Go rows outside
quick-a..c: 3, 3, 7, 4, 4, 6, 11, 11 s measured = 49 s.
Sums (table rows; the critic re-derived them): 36 job totals 2218 s, the 24 grouped 556 s (the facts file's summary, 2316/627 s,
sums API started..completed). After (estimate): 2218 - (556 - 194) - 49 - 11 (go-cover) = about 1796 s per run
(-19%); per PR commit today two runs (push and pull_request, 4436 s), after one (about 1796 s, -60%). Entries: 34 -> 12.
On a release ref quick-a runs longer (factory-build builds every target). Balance: work 56, 52, 46 s (thirds: 51 s); a
py-only entry (about 25 s) was dropped: one more checkout for 6 s of setup.

## 3. Data keys in forge/ci-jobs.json

Two optional keys beside `local` and `runner`:
- `"group": "<name>"`: the matrix entry the row runs in, with the other built rows of that name, in list order. Absent: the
  row is its own entry, named by its id (today's behaviour). The name matches ID_RE `[a-z0-9_-]+` (it reaches $GITHUB_OUTPUT
  and the job name), is never the id of any row (built or not), and all rows of one group share one runner (absent =
  ubuntu-latest).
- `"setup": [...]`: what the row's command needs on a runner, distinct items of `SETUP = ("go", "pip")`. Absent: both (a
  missing key over-provisions, never under-provisions). `[]`: neither. An entry's setup is the union over its built rows.

Rows edited (only these two keys; I7): `group` and `setup` exactly as section 2 (its four entries, go-cover included; the 8 Go
rows outside quick-a..c `["go"]`); tests, crap, w1 nothing.

## 4. forge/tools/ci.py

- `OPTIONAL = {"local", "runner", "group", "setup"}`; `check_fields` tests `set(r) - OPTIONAL != FIELDS`, its text reads
  "(and optionally local, runner, group, setup)", and it refuses (exit 2, `row <id>` and the allowed set or ID_RE named: AR-9)
  a `group` that is no ID_RE string, and a `setup` that is no JSON list, holds an item outside SETUP or repeats one.
- `check_groups(rows, where)`, called by `parse_rows` after the per-row loop: refuses a group named like any row id (built or
  not) and a group with two values of `r.get("runner", "ubuntu-latest")` (never the raw key). Every `ci.load` reader
  (crap_ratchet, dispatch) refuses the same list the same way.
- `entry_of(r)`: `r.get("group", r["id"])` -- the ONE place a row meets its entry.
- `entries(rows)`: one dict per entry of BUILT rows, in the order of each entry's first built row: `id`, `runner` only when
  not ubuntu-latest, `go` and `pip` booleans (union of the rows' setup). An all-not_built group has no entry.
- `expand(rows, value)` -> `(ids, unknown)`: `value` split at `,`; each word a built row id or an entry id; ids = the built rows
  named, list order, each once; unknown = words naming neither (an empty word too). The ONE expander of run_all and
  dispatch.py::ci_named.
- `matrix`: `include = entries(rows)`, `count = len(include)`.
- `run_all(..., only)`: `ids, unknown = expand(rows, only)`; an unknown word, or no id, is `Refuse("--only %s: not a built row
  or group of the list" % <first unknown word, or the value>)` (exit 2, before any row runs; prefix `--only <word>` kept); then
  the rows in `ids` run as today, one verdict line each, `failed: ...` and exit 1 when any failed.
- Verdict lines gain the row's seconds (time.monotonic; the jobs API no longer gives them per row): `ok   <id>  <s.s> s`,
  `FAIL <id> (exit <n>)  <s.s> s`; on Actions a FAIL also prints `::error title=<id>::FAIL <id> (exit <n>)`.
- Q4 a: on Actions with more than one id, a helper `tree_changes()` (`git status --porcelain`) is read before the first row and
  after each; a change prints `tree changed after <id>: <first 3 paths>`; no verdict, no exit change; the helper keeps the
  loop at today's nesting (critic CODE QUALITY note).
- `resolve_base` (F3; I8): after `sha = merge-base(fallback, head or "HEAD")`, when `sha` is the head commit (today: no base)
  and `on_actions()`, the base is `commit_of((head or "HEAD") + "^1")`, note `base: <sha> (first parent of the head)`; ''
  (a root commit) keeps `(None, None, False)`; earlier returns untouched; docstring says so. One place: the list step reaches
  it via base_for, the matrix job reads the list's `base=`.
- Docstrings: `--only ID[,ID|GROUP...]`; matrix "only the id, runner and setup flags reach the workflow, never a command";
  "The job ids, group names and commands live in the list only; this file names none of them."
- Unchanged: `fill`, `job_env`, FORGE_BASE, `local`/FORGE_CI_LOCAL, `check`, `default_base`, exit codes, stdlib only.

## 5. .github/workflows/ci.yml

Header comment gains: "A push runs CI only on main, release and v* tags (L-443PGG, W-681LOQ); a pull request always. A branch
with no PR gets a draft PR; a PR with conflicts merges main in; by hand: gh workflow run ci.yml --ref <branch>. A matrix entry
is a group of rows of forge/ci-jobs.json (`group` key) or one ungrouped row; its go and pip flags pick the setup steps."

```yaml
on:
  push:
    branches: [main, release]
    tags: ['v*']
  pull_request:
  workflow_dispatch:
```
matrix job steps (the rest unchanged; the run step keeps `--only "$JOB_ID"`, which now names an entry):
```yaml
      - uses: actions/setup-go@v5
        if: matrix.go && hashFiles('factory/go.mod') != ''
        with:
          go-version-file: factory/go.mod
          cache: false
      - if: matrix.pip
        run: python -m pip install -r forge/ci-requirements.txt
```
`list` and `all-green` jobs: unchanged; a dispatch, a tag or a release-branch birth takes the list step's else-branch (empty
or zero `before`), resolved by section 4's resolve_base (I8).

## 6. Items b and e of the g5 review

Ruled Q1 b2, Q2 e2 (section 11; carriers go_checks.py::judge, crap_ratchet.py::default_road); item e is L-561LOQ (open).

## 7. Readers

The Lead's list (brief `siblings:`) quoted: "every reader of forge/ci-jobs.json ids and of the per-job check names (BOOT
where-to-look CI line, session_start, pre-push, landing, tests of ci.py)". Answered:
- BOOT where-to-look CI line: forge/BOOT.md holds none (Grep `\bCI\b|actions/runs` on BOOT.md: 0; control, same pattern on
  COORDINATOR.md: hits). The where-to-look block is forge/hooks/session_start.py::WHERE -> changes in N3.
- session_start: `hooks_text` warning "read CI after each push (gh api actions/runs)" and the WHERE CI line -> N3. Its tests
  ("do not run here" substring; WHERE <= 10 lines and 1000 B) keep passing: N3 keeps that substring and the cap.
- pre-push: runs the pushed tree's ci.py with no `--only` and FORGE_CI_LOCAL=1 -> unchanged (I5); run_ci passes `--base` only, never
  `--base-fallback`, so the base rule never fires there (I8, R4); test_hooks::_push68 copies ci.py alone -> I4.
- landing: landing.py imports ci for `commit_of` only -> unchanged; the `landing` row joins quick-a; its mechanism rows -> N3.
- tests of ci.py: test_ratchets.py (test_ci_matrix, _ignores_local, test_ci_native_runner pin the include JSON;
  test_ci_run_all pins `ok   a`/`FAIL a (exit 1)`, kept by the suffix; test_ci_matrix, test_ci_base pin the base, unedited) -> N1.

Further readers (Grep over READER_ROOTS less RECORDS, pattern `ci\.py|ci-jobs`, glob {forge/hooks/**, forge/tools/**,
forge/tests/**, .claude/**, .github/**, forge/*.md, forge/*.json, CLAUDE.md, factory/**, measure/tools/**}: 156 hits in 21
files; forge/archive/** holds frozen records):
- .github/workflows/ci.yml -> N1.
- dispatch.py::ci_named (reads the LAST `--only` word as one id), ci_lines, ci_only_lines (`ci.load`) -> N2: a group or `a,b`
  word would count as no job named (a false `ci jobs:` / `ci-only:` fact). dispatch.py CI_LINE ("CI runs every job on every
  change") -> N2; pinned by forge/tests/test_dispatch_paths.py::LINE (Grep `CI runs every job` over forge/tests: 1 hit), N2.
- ratchets.py::drift_line ("CI judges it on push") -> N2; no test pins it (Grep `judges it|on push` over forge/tests: 1 hit, a
  test_worklist comment; control: the same Grep over forge/tools hits drift_line).
- ratchets.py, refs.py (ci.default_base, commit_of, FORGE_BASE) -> unchanged (default_base untouched).
- resolve_base: one caller, ci.py::base_for (Grep `resolve_base|base_for\(` over forge/hooks, tools, tests, measure/tools,
  factory/tools: 4 hits, all ci.py; control: the def line) -> N1.
- crap_ratchet.py::tests_command (`ci.load`, the `tests` row, `ci.skipped_here`) -> unchanged: `tests` stays an ungrouped built
  row; a list refused by the new checks is its exit 2, as any malformed list today.
- size_ratchet.py::ids (`ci:<id>` owed per row id) -> unchanged: a group name owes no mechanism row.
- factory_build.py, forge/hooks/_io.py (comments) -> unchanged.
- forge/TESTING.md rule 6 -> N1 (one sentence on `group` and `setup`); rule 7 -> unchanged.
- forge/mechanisms.json (ci:* rows, trigger phrases, the ci-jobs.json and ci.py rows) -> N3 (section 10).
- .claude/agents/critic.md Mechanical layer ("their result is the branch's CI run") -> N3 (under 50000 B).
- .claude/agents/builder.md (a CI job adds its mechanism row; the builder never starts CI) -> unchanged: a group is no row.
- .claude/skills/boot-diet/SKILL.md ("CI job `size`") -> unchanged: `size` stays a row id; on Actions its log is under quick-a.
- forge/COORDINATOR.md (carry's "CI row is `carry`"; the CI canon on a converged batch) -> text unchanged; the canon's run is
  the batch's PR run.
- forge/calibration.md check 40 (CI full run on the merge) -> unchanged: a merge to main is a push on main.
- CLAUDE.md (`local` key, `gh run view`) -> unchanged. forge/remote.json `required_check: all-green` -> unchanged.
- .github/workflows/release.yml (own triggers; no reference to ci.yml) -> unchanged.
- forge/tests/test_dispatch_paths.py, test_dispatch_checks.py -> rows and LINE in N2. test_budgets.py (own fixture lists),
  test_refs.py -> unchanged.
- factory/** (`\bCI\b` hits are the tested project's CI, product prose; no `ci.py|ci-jobs` hit) -> unchanged.
- Branch protection (outside the repo, 403): R1.
Texts stating when CI runs (Grep -i `CI (runs|judges|run) (it |on|every)|(on|after) (each|every) push|branch's CI|CI on
push|push runs CI` over the roots above less factory/** and forge/*.json bar budgets, remote: 6 hits, each a line above; control: drift_line and CI_LINE hit;
mechanisms.json apart, section 10).

Blind spots of the readers search (critic.md, Review form):
- transitive: modules importing ci (Grep `import ci\b|ci\.(load|LIST_REL|parse_rows|runs_locally|skipped_here|default_base|...)`:
  pre-push 1, test_ratchets 3, crap_ratchet 3, dispatch 5, factory_build 1 comment, landing 1, ratchets 3); only the
  `load`/`parse_rows` readers meet the new refusals (crap_ratchet, dispatch).
- built path or name: ci.LIST_REL (ci.py, dispatch, crap_ratchet); size_ratchet writes "forge/ci-jobs.json" literally.
- pinned value changed: the include JSON (3 tests, N1); the verdict lines (suffix keeps every pinned substring; no other
  parser of `ok   `/`FAIL`, critic spot-check); CI_LINE (LINE, N2); the `on:` block (Grep `workflows/ci\.yml` over forge
  tests/tools/hooks: 1 comment; no test reads ci.yml today).
- short stem: `ci`, `size`, `refs` are common words -> owe nothing; a row id reads as `forge/ci-jobs.json::<id>` in mechanism
  rows.
- prose out of scope: forge/archive, forge/specs, logs, measure/seeded -> records, unchanged.
- stale base: `base: unknown -- no shell in this role`; the critic measured HEAD fea1c874, origin/main 36a49bab, owned files
  equal; the Lead states `base <sha8> is origin/main: yes|no` at dispatch.

## 8. Edges, direction of error, adversarial inputs, risks

Direction of error (`--only` takes a more consequential role: one call judges many rows; resolve_base gives a base where it
gave none):
- under-run, the worst: a built row in no entry or dropped by the expansion never runs and all-green is green by absence.
  Guard: `entries` and `expand` share `entry_of`; T1 asserts every built row of a synthetic list AND the real list is run by
  exactly one entry.
- wrong setup: a row needing pip without it fails loud (pyflakes/vulture/coverage absent is exit 3, red on Actions; pytest
  absent is exit 1); a row needing Go without setup-go runs the runner image's `go` if any (estimate, not verified), another
  version, possibly green. Guard: T6 on the real list; default = both.
- a red row hidden in a green entry: impossible, run_all exits 1 when any row failed (T2).
- over-run (a row in two entries): costs time only; T1 catches it.
- base, under-judgment the worse side: `<head>^1..<head>` judges only the last commit of a push with a zero `before` over
  several new commits (each commit on main was judged by its PR run). Over-strict: none (today those rows are red by
  construction). A wrong base off main's history: impossible, the rule needs merge-base == head.

Edges (brief) -> where held:
- a group with one red row names it (`FAIL <id>` line, `failed: <id>`, the annotation) and the entry is red -> section 4, T2.
- a group runs about 60 s; the long rows stay alone -> section 2 (estimates; measured on the first PR run, section 9).
- a row needing Go or pip gets that setup, others not -> sections 3, 5; T5, T6, T7.
- a push on a non-main branch runs no CI, a pull_request does -> section 5 (`on:`), N1 DoD Read.
- all-green stays the one required check -> all-green job unchanged; R1.
- ci.py --local and pre-push per row -> I5.
- a row added later lands in a group by data -> section 3; ci.yml never edited for it (I1).
- a v* tag, a release-branch birth, a dispatch on main are judged, not red by construction -> section 4, I8, T4.

Adversarial inputs: the rows of N1's T2 (`--only` words: empty, `a,,b`, `g,zz`, an all-not_built group; `--only nb` is today's
row), T3 (group named like a built or not_built id, `Quick A`, two runners, setup `"go"`/`["go","go"]`/`["node"]`; the
mixed absent/explicit ubuntu runner accepted), T4 (zero `before`, empty base, root commit, off Actions, a given base) and T5
(`[]` setup -> go false pip false). Beyond them, no test row: a `local: false` member under `--local --only <group>` -> `not
run here: <id>`, others run; a merge commit as head -> `^1` is main's previous tip, the range is the merged change; a
force-pushed `before` gone from the clone -> not a commit, the same fallback road.

Risks:
- R1 branch protection (403 from the Lead's session): if it requires any of the 26 grouped job names, a PR waits for a check
  that never reports. The files say all-green alone is required; the owner checks Settings > Branches before the merge.
- R2 rows sharing one checkout: a row that writes into the tree can change a later row's verdict in its entry; the Go rows
  never shared one. Held by the tree-change line (Q4 a), read by the Lead.
- R3 a branch with no PR, or a PR with conflicts (no `pull_request` run then: GitHub docs per the critic, not measured), has no
  CI run (the git-hooks-off cloud host, t-9637, loses its net). Road: a draft PR; conflicts: merge main in; by hand, `gh
  workflow run ci.yml --ref <branch>` (rights unmeasured). N3's texts and the ci.yml header say so.

## 9. Builder cards

### N1 -- ci.py groups and base, the list keys, the workflow (owns: forge/tools/ci.py, forge/ci-jobs.json, .github/workflows/ci.yml, forge/tests/test_ratchets.py, forge/TESTING.md)
Do: sections 3, 4, 5 exactly; TESTING.md rule 6 gains: "A row may carry `group` (the matrix entry it runs in, each row still
printing its own verdict line) and `setup` (what its command needs on a runner: go, pip; absent: both)."
Code estimate: about 65 nonblank lines in ci.py; new test lines stop at code lines (TESTING rule 5); T8 (pins) always done.
test: (strongest first; write top-down)
- T1 `test_ci_every_built_row_in_one_entry` -- a synthetic list (two groups, an ungrouped row, a not_built member, a windows
  row) and the real forge/ci-jobs.json: the multiset union of `expand(rows, e["id"])[0]` over `entries(rows)` equals the built
  ids, each once.
- T2 rows added to `test_ci_run_all`: `--only g` (a ok, b exit 1) -> exit 1, `ok   a`, `FAIL b (exit 1)`, `failed: b`;
  `--only a,c` -> both lines, exit 0; `--only g,zz` -> 2 `cannot judge: --only zz`, hasnt `["ok", "FAIL"]`; `--only a,,b`
  and `--only ""` -> 2; `--only` of an all-not_built group -> 2; actions true and b red -> `::error title=b::`.
- T3 `test_ci_group_refused` (parametrized) -- group = a built row id; = a not_built row id; failing ID_RE; one group on two
  runners; setup `"go"`, `["go","go"]`, `["node"]` -> exit 2, `cannot judge`, the row named; accepted: a group mixing an
  absent runner and `"runner": "ubuntu-latest"` -> exit 0.
- T4 `test_ci_matrix_first_parent` (parametrized `actions, args, base`; monkeypatch sets or deletes GITHUB_ACTIONS so a row
  reads the same on a dev clone and on Actions; the module `repo`, c0..c3): (True, zeros, head @c3, fallback @c3) -> c2;
  (True, `--base ""`, head @c2, fallback @c3) -> c1; (True, zeros, head @c0, fallback @c3) -> ""; (False, zeros, head @c3,
  fallback @c3) -> ""; (True, base @c1, head @c3, fallback @c3) -> c1; (True, zeros, head @c3, fallback @c1) -> c1 (R2).
- T5 `test_ci_matrix_groups` -- setup `[]`+`["pip"]` in group g and an ungrouped keyless row c give `[{"id": "g", "go":
  false, "pip": true}, {"id": "c", "go": true, "pip": true}]`; an all-not_built group gives no entry.
- T6 `test_ci_real_list_setup` -- real list: every built row whose command names `go_checks.py`, `go -C`, `factory_build.py`
  or `install_smoke.py` has go (key absent counts as both); every row naming `pytest`, `crap_ratchet`, `lint_ratchet` or
  `vulture_ratchet` has pip; every group's rows share one runner.
- T7 `test_ci_setup_steps_in_workflow` -- each item of `ci.SETUP` appears word-bounded (`matrix\.<item>\b`) on an `if:` line
  of .github/workflows/ci.yml (not the header), and the file names no id or group of the real list (word-bounded).
- T8 updated pins: test_ci_matrix, test_ci_matrix_ignores_local, test_ci_native_runner gain `"go": true, "pip": true`.
- T9 a two-row `--only` on Actions where row a writes `x.txt` -> `tree changed after a: x.txt`, exit unchanged; in its own repo
  (git init under tmp_path, ci.ROOT monkeypatched), never the module-scoped `ci_repo`.
DoD:
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_ratchets.py -k ci_` green, tail pasted.
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_hooks.py -k "pre_push_ci or pre_push_run_ci or dirty_main"`
  green, 5 tests (I4, I5), tail pasted.
- `python -B forge/tools/ci.py matrix` pasted: count 12, entries as section 2.
- `python -B forge/tools/ci.py --local --only quick-a --head HEAD` pasted: one line per quick-a row (local-false rows
  `not run here`), exit 0.
- `python -B forge/tools/ci.py --local --only lint,clone,crap,size,rule-cuts,words,refs --head HEAD` exit 0 (crap may say
  `not judged here`).
- I1: Grep each of `quick-a|quick-b|quick-c|go-cover` and each row id in .github/workflows/ci.yml -> 0 hits (control: Grep
  `matrix\.id` -> 2 hits). I7: `git diff origin/main -- forge/ci-jobs.json` adds only `group`/`setup` keys (pasted).
- Read of ci.yml: the `on:` block is section 5's text; the all-green job is byte-unchanged.
- I8: Read of resolve_base: the new branch sits only on the merge-base == head path; T4 and the old base rows green unedited.

### N2 -- dispatch reads --only through ci.expand; the tools' trigger texts (owns: forge/tools/dispatch.py, forge/tools/ratchets.py, forge/tests/test_dispatch_paths.py, forge/tests/test_dispatch_checks.py; after N1)
Do:
- `ci_named(spans, rows)` maps the LAST `--only` value of each run through `ci.expand(rows, value)` and returns `ids + unknown`
  (dispatch never refuses: an unknown word is kept, as today's raw word); `ci_lines` passes the full loaded list (not the
  filtered local rows); `ci_only_lines` passes `list(rows.values())` (its `rows` is a dict `{id: row}`).
- CI_LINE "CI runs every job on every change" -> "CI runs every job on every pull request"; test_dispatch_paths.py::LINE the
  same words.
- ratchets.py::drift_line "CI judges it on push" -> "CI judges it on the pull request". About 8 changed lines.
test:
- T1 test_dispatch_checks: a DoD naming `python -B forge/tools/ci.py --only <group holding go-crap, go-cognitive, go-errcheck,
  go-dead>` prints no `ci-only:` line.
- T2 test_dispatch_paths rows: "`python -B forge/tools/ci.py --only lint,worklist`" -> `1 of 3`, `: pages --`; a JOBS variant
  with lint and worklist in group g and "`ci.py --only g`" -> the same.
DoD:
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_dispatch_paths.py forge/tests/test_dispatch_checks.py -k "ci"`
  green, tail pasted.
- Grep `every change|on push` in dispatch.py and ratchets.py -> 0 (control: `pull request` -> the two new hits).

### N3 -- texts that state the trigger and the rows (owns: forge/mechanisms.json, forge/hooks/session_start.py, .claude/agents/critic.md; after N1)
Do:
- forge/mechanisms.json: section 10.
- session_start.py: the hooks warning becomes "; pre-commit and pre-push checks do not run here, read CI on the PR after each
  push (gh api actions/runs; no PR: open a draft one)"; the WHERE CI line becomes "CI: gh api
  repos/<owner>/<repo>/actions/runs -- on a PR and on main; no PR: a draft PR; conflict: merge main in; by hand: gh workflow
  run ci.yml --ref <b>". WHERE stays <= 10 lines and 1000 B (estimate about 890 B; the critic's 858 B had a 33 B shorter line).
- critic.md Mechanical layer (ceiling raised to 50000 B by W-682LOQ, forge/budgets.json; rules_worker stays under it): the
  span "their result is the branch's CI run (`.github/workflows/ci.yml` jobs list / matrix / all-green), which the critic
  reads and never re-runs." becomes "their result is the CI run of the branch's pull request (`.github/workflows/ci.yml` list
  / matrix / all-green); a push alone runs none. A branch with no PR gets a draft PR; a PR with conflicts gets main merged in
  so its run starts; second, by hand: `gh workflow run ci.yml --ref <branch>`. The critic reads that run and never re-runs
  it." (about +200 B, ASCII).
test: none new (text rows; the existing WHERE cap and `do not run here` rows stand).
DoD:
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_hooks.py -k "where or hooks_text or hookspath"` green (7 tests).
- `python -B forge/tools/size_ratchet.py` pasted: `rules_worker` under 50000 bytes (W-682LOQ), no ceiling edited by N3.
- `python -B forge/tools/ci.py --local --only size,rule-cuts,words,refs --head HEAD` exit 0 (rule-cuts: critic.md is a rule
  file -- the reworded line stays above the keep ratio or carries its commit line with W-681LOQ).
- Grep `every push and (pull request|PR)` in forge/mechanisms.json -> 0; Grep `every push(?! to main, release or a v)` -> only the three git-push rows
  (pre-push, remote.json, ci.py; section 10), each read; control Grep `every pull request and every push to main` -> one hit
  per edited value.

### Lead, after the build (not a builder step; the builder never starts CI)
- The PR's first run: entry seconds (`gh api .../actions/runs/<id>/jobs`) into the recon seconds file against section 2; any
  `tree changed after` line read; an entry over about 90 s rebalanced by a data edit in the same PR.
- R1: the owner confirms branch protection names all-green only, before the merge.
- After the merge: one `gh workflow run ci.yml --ref <branch>` (section 12 unknown), noted; nothing depends on it.
- N3's role text is verified when a critic next reads a PR run (critic seam note). L-443PGG closes; L-561LOQ holds item (e).

## 10. forge/mechanisms.json row changes (N3)

- `forge/ci-jobs.json`: cost "17 lines of data, one row per job" -> "one row per job (35 today: 34 built, 1 not_built),
  optional `group` and `setup` keys; read by ci.py on every local run and workflow list step"; protects adds "and which rows
  share a matrix entry and what setup each needs".
- `forge/tools/ci.py`: protects adds "; groups built rows into matrix entries by the list's `group` key, one verdict line per
  row; on Actions a run with no usable base on main's history judges the head's first parent"; cost: the builder's measured
  nonblank count (today's row says 215).
- The `ci:<id>` rows of the 26 grouped rows (section 2's four entries; all exist): cost "one matrix job per run" (or its form) ->
  "one row of the `<entry>` matrix entry per run (forge/ci-jobs.json::<id> group)"; ci:pages and ci:go-fmt quote "30 s / 29 s
  job time": keep the run, add the work seconds of run 50680364172 (17 s, 0 s).
- Trigger phrases (64 values hold "every push", the critic's count; 60 lines by Grep -c) become "every pull request and every
  push to main, release or a v* tag", the sentence around kept:
  - shape "every push and pull request" (43 values) and "every push and PR" (landing.py skip, ci:landing protects,
    install_smoke.py skip, ci:install-smoke protects);
  - other shapes, each read: ci:universality cost ("stays on every push"); the skip of budgets.json, secret_scan.py,
    owner-words.yaml, refs.json, rule-cuts.json, universality-names.json, worklist-rows.yaml, worklist.yaml, price.py,
    factory/tools/testpkg ("the go-test job" -> "the go-test row of the go-cover entry");
  - KEPT (git pushes, not CI): pre-push pays and skip; remote.json cost, pays and skip; ci.py's skip first clause.
- No row removed (Q1 is b2), no new row: a group is no item (size_ratchet.py::ids counts row ids), ci.yml has no row, no file
  is added.

## 11. Forks (each ruled by the Lead, section 13)

Q1 (item b) go-test and go-crap.
- b1 retire go-test; go-crap's `go test -coverprofile` and go-race carry a red test. Saves 97 runner-s per run (measured job).
  Cost: a check removed and a red test becomes go-crap's exit 2 "cannot judge" text, not a findings line: against the brief's
  non-goal, so the owner's word is needed.
- b2 one entry `go-cover` = go-test then go-crap. Saves one checkout+python+go setup (11 s measured parts) and, as an estimate
  not verified, part of the compile through the runner's shared Go build cache; both verdict lines stay; wall about 170 s.
- b3 leave both alone.
Recommendation: b2. Ruled: b2.

Q2 (item e) tests fed into crap.
- e1 now: one entry runs the suite once under `coverage run`, its exit is the `tests` verdict and its json feeds `crap
  --coverage-json --tests-exit`. Needs a road this draft does not have (one row's output and exit reaching another row, the
  `tests` verdict from an instrumented run, `--only crap` alone falling back to its own run). Saves about 149 runner-s.
- e2 a card of its own after this PR, with that road designed and its first run measured.
- e3 drop item e.
Recommendation: e2 (the -60% estimate holds without it; e1 changes how `tests` runs, a non-goal). Ruled: e2 (L-561LOQ).

Q3 a branch push no longer runs CI; critic.md and the Lead read a branch's run, the cloud host has no git hooks, and GitHub
runs no `pull_request` workflow on a conflicting PR.
- a add `workflow_dispatch:`; the texts name `gh workflow run ci.yml --ref <branch>` as the road (premises unmeasured: the
  token's Actions write right; the trigger works only once it is on the default branch).
- b every branch a critic reads gets a (draft) pull request, its run is the road; a PR with conflicts merges main in.
- c also push on `w/**`: against W-681LOQ's words.
Ruled (Lead, F5): b is the road; `workflow_dispatch:` stays in ci.yml as the owner's manual road, named second in the texts,
rights unmeasured (section 12).

Q4 rows sharing one checkout (R2).
- a ci.py prints `tree changed after <id>: <paths>` on Actions in a multi-row run; print only, no verdict (about 8 lines, T9).
- b nothing; the Lead reads the first grouped run and every later red by hand.
- c make a tree change red: a new check, against the non-goal.
Recommendation: a. Ruled: a.

Small choices closed by the designer (no design weight):
- `--only` takes a comma list (a repeated `--only` stays last-wins, as dispatch.py::ci_named reads it).
- Group names quick-a, quick-b, quick-c, go-cover (stable when members move; ID_RE); rows of an entry run in list order, one
  after another; an entry always carries both booleans; the setup-go cache stays off (not measured).
- N1's test order keeps the Lead's 1, 3, 6, 4, 2, 5 (now T1, T2, T3, T5, T6, T7) and puts the base rows fourth (T4): they
  alone witness the F3 rule.
- F3 keys on "no base resolved, merge-base == head": a force-pushed `before` gone from the clone takes it too (no usable base).
- F5 read as: a PR with conflicts gets its run by merging main into its branch ("conflict: merge main in").

## 12. Reading trail and facts

Read: forge/specs/recon/20261220-ci-job-seconds.md (whole); .github/workflows/ci.yml (whole); forge/ci-jobs.json (whole, r0);
forge/tools/ci.py (whole in r0; r1: check_fields..fill, run_all, matrix); forge/specs/reviews/20261214-pr101-g5-forge-ci.md
CI OPTIMIZATION and trail; forge/specs/reviews/20261220-t-10742LOQ-ci-groups-plan.md (whole); forge/tools/crap_ratchet.py
header and tests_command..coverage_part; forge/tools/go_checks.py header, GO, go_env, metrics, judge, tool_result..run;
forge/mechanisms.json rows 1-17, 24, 42, the id column and every `every push` value; forge/owner-words.yaml W-681LOQ;
forge/worklist.yaml L-443PGG, L-561LOQ (state open); forge/tools/dispatch.py READER_ROOTS, CI_* constants, ci_args,
ci_named, ci_lines, ci_only_lines; forge/tools/ratchets.py::drift_line; forge/hooks/session_start.py hooks_text and WHERE;
forge/tests/test_ratchets.py ci tests, test_ci_base, the `repo` fixture; forge/tests/test_hooks.py _push68 and the
pre_push/where test names; forge/tests/test_dispatch_paths.py JOBS and LINE; forge/TESTING.md rules 5-8;
.claude/agents/critic.md Mechanical layer and the readers-search line; forge/rule-cuts.json; forge/budgets.json;
forge/ci-requirements.txt; forge/tools/size_ratchet.py::ids; forge/hooks/_io.py::tool_module.
Greps (each with a positive control of the same shape): pip imports in forge/tools, forge/hooks, measure/tools, factory/tools
(`(import|from) (yaml|pytest|coverage|pyflakes|vulture)` -> crap, lint, vulture, measure arm.py only; control: crap_ratchet's
indented `import coverage`); Go use in forge/tests (no skip on a missing Go; test_go_checks fakes subprocess); readers and
trigger texts (section 7); `"id":` in forge/ci-jobs.json (35); `every push` in forge/mechanisms.json (60 lines; shapes read,
section 10); `resolve_base|base_for\(` (4, ci.py); `CI runs every job|judges it|on push` in forge/tests (LINE; one
test_worklist comment); `required_check` (remote.json only); `workflows/ci\.yml` in tests (1 comment); this draft's size
(`[\s\S]{1000}` multiline count; control `[\s\S]{100}` = 10x).
Facts added by the designer (read, not run): the job-seconds sums 2218 and 556 (table arithmetic; the critic re-derived
them); the entry estimates; forge/budgets.json rules_worker ceiling 50000 (Grep `"ceiling": \d+`, its line 4 entry).
Facts cited from the critic's run (review t-10742LOQ trail): `-k "pre_push_ci or pre_push_run_ci or dirty_main"` collects 5;
`-k "where or hooks_text or hookspath"` collects 7; `rules_worker: 45662 bytes` (before W-682LOQ); `ci.py matrix` count 34
today; WHERE 858 B with the r0 CI line.
Estimates for the Lead to measure: entry seconds (first PR run, `gh api repos/<owner>/<repo>/actions/runs/<id>/jobs`); Go
preinstalled on ubuntu-latest; the Go build cache inside go-cover; WHERE and rules_worker bytes after N3
(`python -B forge/tools/size_ratchet.py`); this draft's bytes (`wc -c forge/specs/20261220-ci-groups-draft.md`).
Unknown (brief): whether the session token may run workflow_dispatch | one `gh workflow run ci.yml --ref <branch>` by the Lead
after the merge (the trigger must be on main first); nothing is built on it, the draft PR is the road.
environment check is outside this role's tools -- a tier with Bash is needed: branch protection (403), the live trigger
behaviour, GitHub's skip of `pull_request` runs on a conflicting PR.

## 13. Lead rulings (20.12.2026, technical, decided by the Lead; the owner may undo any)

- Q1 b2; Q2 e2 (L-561LOQ); Q4 a.
- Q3 (t-10743LOQ, F5): a branch with no PR, or a PR with conflicts (main merged in), gets its run through a draft PR;
  `workflow_dispatch:` stays as the owner's manual road, named second in the texts, rights unmeasured.
- F3 (t-10743LOQ): folded, no node: on Actions, no usable base and merge-base with origin/main == head -> `<head>^1`; a root
  commit keeps no base; in ci.py::resolve_base; a PR and a push to main resolve as today (I8).
- Facts file: the table sums stand (section 2).

## 14. Fix round (review t-10742LOQ; r1 by t-10743LOQ)

- F1 -> N1 DoD `-k "pre_push_ci or pre_push_run_ci or dirty_main"` (5 tests) -> 9 N1.
- F2 -> lifted by W-682LOQ (ceiling 50000): clear critic.md wording, draft PR first, dispatch second; DoD under 50000 -> 1, 9 N3.
- F3 -> folded: resolve_base first parent, I8, T4 -> 1, 4, 5, 8, 9 N1, 10, 13.
- F4 -> a PR with conflicts (merge main in) in R3 and the texts -> 5, 8, 9 N3.
- F5 -> Q3 ruled (draft PR the road, dispatch second); unknown and the Lead's one dispatch -> 5, 9, 11, 12, 13.
- F6 -> N2 owns drift_line and CI_LINE; correction: CI_LINE is pinned by test_dispatch_paths.py::LINE, N2 updates it -> 7, 9 N2.
- F7 -> rulings folded: go-cover in 3, count 12, T9 and `workflow_dispatch:` unconditional, no brackets -> 1-5, 8, 9, 10.
- F8 -> both sets (rewritten, kept) and DoD Greps -> 9 N3, 10.
- F9 -> "35 today: 34 built, 1 not_built" (Grep `"id":`: 35) -> 10.
- F10 -> check_fields text names group, setup; check_groups compares `r.get("runner", "ubuntu-latest")`; T3 row -> 3, 4, 9.
- F11 -> (a) T1..T7 = old 1, 3, 6, base, 4, 2, 5; (b) `g,zz` hasnt ok/FAIL; (c) T3 not_built-id group, T2 all-not_built
  `--only`; (d) T7 word-bounded `if:` lines; (e) T9 own repo -> 8, 9 N1.
- F12 -> AR-9, AR-20 -> 1. F13 -> `list(rows.values())` -> 9 N2. Seam notes: section 2 (release ref), 9 Lead (role text).
- Re-review t-10744LOQ R1-R5: applied in place by the Lead.
