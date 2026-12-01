# Scout digest t-9116: cards B18 and B19, built or owed at d2982d8

Saved verbatim by the Lead (session 0e4776ae, 01.12.2026) from the scout's final message; accepted by its trail (journal, accept of t-9116).

DIGEST t-9116 (main checkout HEAD d2982d8, read only). Prose summary: B18 and B19 are almost wholly OWED. Built so far are only B14 pieces: `dispatch.py new` writes a `prepare` line (event in journal.EVENTS) and the budget measure line. Both amenders are B14 (part5 `amends:` line, 1 hit) and B19 (part9, 1 hit). B14's amends line names B18 only as "the owns overlap of open dispatches, rule 3". B14 also says B18's "check of `owns:` against open dispatches" refuses at dispatch; before B18 it was a named residual. D-4 and D-10 are in forge/owner-words.yaml (ids D-4 and D-10).

B18 text conflicts with the built code in these places:
1. B18 (e) ORDER says `journal.py --event dispatch --owns --dod` first, then `check`. D-4 splits it: `prepare` (task, role, owns, DoD, `issued:true`) is written ONLY by `dispatch.py new` under the journal lock, and only on success. `dispatch` is then one line per confirmed launch (the W-210 hook, or the Lead via journal.py), and `dispatch --task` needs a prepared id. So owns and `dod` live on the `prepare` line, in journal.py::write; `prepare` takes owns/dod only from `new`; `--owns` and `--dod` are not CLI flags of journal.py (main: set_defaults(role=None, owns=None, dod=None)).
2. B18 says a refused check leaves the dispatch line written and the Lead closes it. D-4 says a refused `new` writes nothing.
3. B18 says "`check` reads journal.load and flags held". Built, the held test runs inside `new` (dispatch.py::prepared -> held_by), not in `check`. `check` is text-only and takes no journal.
4. D-10: owns are stored repo-relative (rel_owns); the id seed (TID) counts only `t-<digits>` with no letter, digit or hyphen before it; a re-prepare is refused after an accept and allowed after a reject (journal.py::vet_launch).
5. B14 rule 3 + D-4: the held scan is `related()`, a string-prefix test on normcase(normpath) with os.sep, not os.path.commonpath. It reads `prepare` lines since the last close and holds owns until a close.

TABLE B18 (tests are in forge/tests/test_token_tools.py)
| item | status | symbol | tests | missing |
|---|---|---|---|---|
| (a) WITNESS | absent | would be journal.py::vet_fields/write/main | none | `--run`, field `witness`, worktree lookup, `--dod` match; journal.py has no `witness` or `--run` text. The `dod` field exists on `prepare` only. test_journal_write has no run rows |
| (b) CAUSE | absent | journal.py::vet_fields | none | `--cause`; reject accepts no cause (the `failure_class:` text is note convention only) |
| (c) REJECTS | absent | journal.py::open_lines/show_open | test_journal_open_and_read (no counts) | `rejects:<n>` in `open`, `rejects <task>` subcommand (main registers only `read` and `open`) |
| (d) PATHS | partly | dispatch.py::problems/rel_owns/parse | test_dispatch_new, test_dispatch_check, test_dispatch_other | built: backtick, fence and quote handling, owns inside root or worktree (message `owns path not inside the root or a linked worktree of it`). Absent: `given missing`, `owns missing`, `(new)` mark, first-word rule, URL, 200 cap, `not a path, not checked` |
| (e) HELD OWNS | partly | dispatch.py::held_by, prepared; journal.py::vet_launch | test_prepare_then_dispatch_flow, test_prepare_never_demotes..., test_owns_of_a_worktree_builder (all `owns held: t-9@s1`) | built: refusal at `new` against prepare owns, exit 1, nothing written. Absent: component-wise commonpath, a closed task whose `w/<task>` is not in main, `held:` wording and the door, `held owns not judged: ...` lines (only `judged on an incomplete journal: ...` is printed, no exit 1), the `no journal` line |
| (f) DUTIES | absent | dispatch.py::header/problems; NAMES has no `duties` | none | no `duties:` line printed or required (0 hits, pattern `duties`) |
| trim.py | absent | trim.py::main only | test_trim (CLI) | `trim_lines`, `read_lines(width)`; the file has `main` only, no width cut |
| budget.py measure line | built | hooks/budget.py::scan, line_use, TOKENS docstring (cites B18) | test_hooks.py::test_budget_newest_line_without_usage_keeps_last_value | none |

TABLE B19
| item | status | symbol | tests | missing |
|---|---|---|---|---|
| pre-push step (name rule, local-only, old roots, shallow, stdin battery) | absent | would be hooks/git/pre-push::STEP (a `local-slot` comment sits at "Slot, B19", file header and the STEP comment); `parse` already refuses malformed lines | test_pre_push_range, test_pre_push_steps, test_pre_push_lines, test_pre_push_dirty_main... | the step is not written. Absent: the `local/` refs rule, LOCAL-ONLY/PUBLISHED, old-roots check, shallow check, `remote.json old_roots` reader. Stdin form `lines` exists: hooks/_io.py::read_input; pre-push reads via hio |
| remote.json old_roots | absent | forge/remote.json | none | keys now: origin, visibility, default_branch, required_check, created, measure_cleared, releases; no `old_roots` |
| foreign_write wrapper clause | absent | hooks/foreign_write.py::parse (strips only `NAME=` words, head = first word) | none | no `env`/`nohup`/`timeout`/... looking-through, no 8-head limit; 0 hits for wrapper words in foreign_write.py and test_hooks.py wrapper rows |
| session_start refused-here words | partly | hooks/session_start.py::REFUSED | test_hooks.py (checks the line) | no "push of a `local/` ref or of local-only history, or of a history holding an old forge root" |

Branch status: no file names a branch with any of this.

Not done: no run of tests; HEAD d2982d8 only (git status shows modified owner-words.yaml, worklist.yaml; reviews/20261201-architect-queue.md was not read); only the B14 amend text and D-4/D-10 were read; the worklist rows were not read.

Trail
Read: forge/specs/20261126-forge2-light-factory-spec-part9.md lines 95-124 (B18 and B19); spec-part5 line 71 (the B14 amends) and its B18/B19 lines; owner-words.yaml lines 230 and 261 (D-4, D-10); forge/tools/dispatch.py (whole), trim.py (whole), journal.py lines 1-60 and 280-448; hooks/budget.py lines 6-12 and 116-175; hooks/git/pre-push lines 1-40 and 205-274; hooks/_io.py lines 140-179; hooks/session_start.py lines 605-613; hooks/foreign_write.py lines 355-374; forge/remote.json (whole); test_token_tools.py lines 195-226.
Greps: `^### B1[89]\b` in part9, 2 hits (positive control for the heading form). `amends:.*B1[89]` in forge/specs, 1 hit per file in part5 and part9, so the amenders are B14 and B19 and no other card. `D-(4|10)\b` in owner-words.yaml, 2 hit lines (230, 261). `witness|cause|rejects|--run|trim_lines|read_lines|duties|given missing|owns missing|paths not checked|held:|not in main|merge-base`, case-insensitive, in tools {journal,dispatch,trim}.py: 5 hits, none relevant (control: the `cause` hit at dispatch.py:51 shows the pattern works). `old_roots|is-shallow|local/|refs/original|nohup|stdbuf|xargs|rev-list|merge-base|refused here|read_input` in forge/hooks: hits only in _io.py::read_input, secret_scan.py, session_start.py, foreign_write.py:52 GIT_READ, pre-push comments (control: the same pattern hit rev-list and merge-base). `nohup|timeout|xargs|stdbuf|WRAPPER|wrapper` in foreign_write.py: 0 hits (control: the `timeout` pattern hit test_hooks.py lines 70, 561, etc.). Counts: test files with journal.py or dispatch.py: 3 files (test_dispatch_line, test_hooks, test_token_tools); test_hooks.py has 95 `def test_`/pre-push hits.
