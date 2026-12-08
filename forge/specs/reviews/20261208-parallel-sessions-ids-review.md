# Critic plan pass t-9718: parallel-sessions draft (t-9714, node L-89)

reviewed: forge/specs/20261208-parallel-sessions-ids-draft.md at c47cc19 (HEAD 5ba1ac1 adds only a journal line). Anchors are `file::symbol` with the code quoted (CLAUDE.md: keys, not line numbers). Tagged examples are written `<n>KQZ` so that this file stays green under N2's reader.

verdict: unfit -- 7 blocking findings, all spec text, fixable in one designer round; failure_class: recon (the draft had no shell; four load-bearing premises do not reproduce)
probe: none -- plan gate, no new behaviour in a tree

## Verdict lines

1. N1 one grammar and issuer: blocker -- worklist's own W/D regexes left out (F1); the "malformed id" rule turns 7 live old-forge D-00nn cites red (F2); the door re-implements a helper with a known defect (F3).
2. N2 every reader on the grammar: blocker -- `refs.py::Forms.line` missed; the "8 tokens, all here" premise does not reproduce, so CI goes red on a store record and on a review (F4).
3. N3 the join: blocker -- the history rule contradicts its own `base_problems` check and test row (F5); two supersessions of one W/D id merge silently (F6).
4. N4 rule line and start pointer: blocker -- the road's last step is refused by git, and the "uncommitted records are ours" edge is refused by git too, both measured (F7); both rule-file budgets overflow (F8).
5. N5 t- ids: blocker -- open-ended owns; misses the `dispatch_line.py::TASK` byte copy and its pin test (F9).
6. Join conflict rule (Q3 (a)): fit_with_fixes -- field level is right; add the supersession case (F6).
7. Migration (no id renamed): fit -- plain ids stay valid; N3 keeps every id; no rewrite anywhere.
8. Invariants I1-I6: fit_with_fixes -- I1, I4 hold; I2 needs the commit form of F7; I3 needs F2/F4; I5 needs F6.
9. Readers: fit_with_fixes -- worklist.py 22 of 22 and words.py 13 of 13 answered (my `dispatch.py context --all`); unanswered: `forge/budgets.json` for N4 (F8), `forge/hooks/dispatch_line.py` and `forge/tests/test_dispatch_line.py` for N5 (F9), refs.py's reader `.claude/agents/builder.md` (unchanged: names `refs.py check` only), pre-push's readers TESTING.md, test_irreversible.py, ci.py (unchanged: no id form). Stale base: `base d19be45e is origin/main: yes`.
10. Siblings (axis 1): fit_with_fixes -- serve.py issue loop named; missed `_io.py::checkout_of` (F3), journal.py's door (F3), `dispatch_line.py::TASK` (F9), worklist WID_RE/DID_RE (F1).
11. ONE ROAD: fit_with_fixes -- every issuer passes a session id, the pane included; the door text stays two forms (F3).
12. VARIETY: fit -- host, session kind and clone count held by data (tag from session id); no factory axis touched; on an unknown (no session) a write is refused with a door, which stops no stage beyond that write.
13. Factory node (`project differs:` / `free agent:`): n/a -- forge mechanism, no factory path.
14. DUPLICATION AND CONSISTENCY: blocker -- F3 (a third main-checkout resolver).
15. Cost of each mechanism: fit_with_fixes -- both rows name no item and are ignored by `size_ratchet.py`; N3's row lacks cost, pays, skip (F10).
16. Estimates named: fit -- remote-ref push (Q1 (d)), N3 line count, t- reader count, own `refs.py check` carry `estimate`; clash odds recomputed: 10/17576 = 0.057% for k=5.
17. Plan consistency: fit_with_fixes -- the status line and section 5's "none decided" contradict 5b; L-158 is called held, the store says `open` (F11).

class completeness: surface = the id grammar (producer `next_id`, readers = every `[WDLt]-` regex) and the store write road (merge, join, commit). Walked: every id regex outside specs (git grep, 15 hits in 7 files: serve, pre-push, carry, refs, words, worklist, dispatch_line); old-forms neighbour (leading zero, lower case, letter suffix) in words- and refs-scanned files; door text in journal/words/worklist; the commit step against git and foreign_write (a)-(c); the size budgets of the edited rule files.

## Findings

F1 (blocks N1). `forge/tools/worklist.py::WID_RE, DID_RE` (`re.compile(r"W-[1-9]\d*")`, `re.compile(r"D-[1-9]\d*")`) are read by `source_problem` (registry source), `done_fields` (`--answer W-<n>|D-<n>`), `cmd_owner_set` (`--word W-<n>`) and `field_problems` (owner_source). N1 item 4 names only `record_problems` (ID_RE). Scenario: after N1 the owner's next word is issued as W-<n>KQZ; `worklist.py owner-set L-89 --priority P1 --word W-<n>KQZ` refuses "not a word id": a producer changed, a reader starved. Fix: name the four sites; test rows: owner-set `--word` tagged accepted, `--answer` tagged D resolves.

F2 (blocks N1, I3). N1 item 4 puts words.py on "an id-like token judged by the grammar, a malformed one red" with `id_form` = `[1-9]` first digit. The words-scanned tree holds 7 old-forge decision cites with a leading zero: `.claude/agents/critic.md` 3 (D-0060, D-0044, D-0055), CLAUDE.md 1, forge/COORDINATOR.md 3 (command in Trail). `forge/tests/test_words.py` pins them as not read ("W-9 and D-0056 and FH-D-1" -> only W-9 red, "old ids not read"). The draft's own measurement only looked at a letter suffix (`[WD]-[0-9]+[A-Za-z]` -> 0), not at a leading zero. A builder must ask which wins. Fix: define the id-like token to start at `[1-9]` (old `D-0nnn` stays unread, as now), keep that row, add the zero-number-with-tag row on the refs side.

F3 (blocks N1; duplication). N1 item 7 computes the main checkout as the "parent dir" of `git rev-parse --git-common-dir`. `forge/hooks/_io.py::checkout_of` already does this and records why the naive form is wrong: "dirname of the common dir named a folder in no repository, or another forge checkout, AR-14". `journal.py::main_root` keeps the literal `<main checkout>`, and N1 does not own journal.py, so section 4's "made one form in N1" is false. Fix: one resolver for all three doors. Either the tools call `checkout_of` (needs a hooks import from tools), or `checkout_of` moves beside `journal.linked_worktree`. The node owns journal.py's door line. This is the Lead's choice of direction; the second copy blocks.

F4 (blocks N2). (a) `forge/tools/refs.py::Forms.__init__` builds `both = one + r"|L-\d+"` for the card line. `# card: L-<n>KQZ` on a probe file stops at the tag, the tail rule fails, and refs reports "no card line". Add it to N2 with a row. (b) The premise "8 tagged-like tokens, all in this draft" does not reproduce. refs scans `forge/specs/*.md` through fnmatch, and that also matches `forge/specs/reviews/` (`refs.glob_match` -> True, measured). The tree holds two more tokens. One is in the text of record L-158 in `forge/worklist.yaml`: well-formed but unlisted, so red, and a record's text has no tool road to change. The other is a lower-case suffix in `forge/specs/reviews/t-9158-arm-tree-without-stand.md` (an old proposed node, "L-74" plus "b"): malformed, so red. Fix: N2 names a door for each, an allow row in `forge/refs.json` or an example form the reader exempts. Its owns widen to match. (c) N2's DoD omits `forge/tests/test_hooks.py`, so its pre-push row never runs. Non-blocking.

F5 (blocks N3, I1/I2). N3 sets joined history = base + ours' new + theirs' new, then requires `base_problems` green "against base, ours and theirs". The test row says `check --base` green against both parents. `worklist.py::base_problems` checks a prefix: `r["history"][:len(b["history"])] != b["history"]` is red. When both sides appended history to one record, the joined history continues ours and cannot continue theirs. The row the node must write is unsatisfiable. Fix: judge against base and ours, and check theirs' new entries as a contained run. Or state another order. This is a fork for the Lead.

F6 (blocks N3, I5; edge "never silently merged"). In the words join, ours supersedes W-100 with W-<n>AAA and theirs supersedes W-100 with W-<n>BBB. Both ids are new and different, so the join appends theirs and `registry_findings` passes (it checks only that `supersedes` names an earlier record). Then `words.py::superseded` (`{r["supersedes"]: r["id"] ...}`) keeps the last one only, and `resolve_id(W-100)` names theirs while ours' supersession vanishes. The worklist join needs the same check: one record taken over (`by`) on both sides is a field conflict and is covered, so only the words case is open. Fix: refuse a join where both sides supersede one id, naming both. Add a test row.

F7 (blocks N4 and an N3 edge; measured in a scratch repo, git 2.43.0). (a) After `git merge --no-commit <ref>`, the road's "one commit ... (`-- <paths>`)" fails: `fatal: cannot do a partial commit during a merge.` (exit 128). A commit with no paths is refused by foreign_write rule (c). `git merge --continue` works (exit 0, two parents) and is in no `foreign_write.py::LETTERS` row, so it passes. That pass is itself a rule-(c) residual: it commits the whole index. (b) With uncommitted records in a store, `git merge` refuses: "Your local changes to the following files would be overwritten by merge" (exit 2). So the N3 edge "the Lead's own uncommitted records ... are ours, so they are kept" never happens, and the road must start with the stores committed (L-118). Fix: rewrite the N4 road text and the N3 edge to commit stores first, then merge, `checkout --ours -- <store>` (rule (a) passes it, by reading `checkout_letter`), join, named `git add`, then `git merge --continue`. Name the `--continue` residual for the Lead.

F8 (blocks N4). `size_ratchet.py` shows rules_coordinator at 60275 of 60416 bytes (141 free) and rules_worker at 45045 of 45056 (11 free). N4 replaces a line of about 420 bytes with about 800 and adds to gaps (1) and (4). The CLAUDE.md key line grows 15 bytes. Both go over the ceiling, and the node names neither a cut nor a recorded raise. A builder has to ask. Fix: name the cut, or the raise row with its reason.

F9 (blocks N5). (a) The owns "every t- reader the builder's own search finds" is not a path list, so `dispatch.py new` cannot hold it. (b) The draft's estimate lists session_start, retro and refs, but the real readers are `forge/hooks/dispatch_line.py::TASK` (a deliberate byte copy of `journal.TID`) with `forge/tests/test_dispatch_line.py::test_task_is_the_issuers_id_pattern` pinning the two equal, plus `journal.py::clone_ids`'s review-name parse `re.match(r"t-(\d+)-", n)` (tagged names give 0). (c) `journal.issue(root, seed_from, loaded)` takes no session, and the `dispatch.py` call site must pass one, which "does" does not say. Fix: owns = journal.py, dispatch.py, dispatch_line.py, test_token_tools.py, test_dispatch_line.py, test_dispatch_paths.py, with a row per site.

F10 (non-blocking, fix before build). Row ids `tool:id-issue` and `tool:store-join` name no `size_ratchet` item. `owed` prints "ignored: mechanism row ... names no item", so the cost answers would be dead. The items are `forge/tools/words.py` and `forge/tools/worklist.py`, and both have rows. Amend those rows. N3's answers lack cost, pays, skip.

F11 (non-blocking). Draft line `status:` and the section 5 heading say "none decided", which contradicts 5b. L-158 shows `open` in the store (`worklist.py list --all --grep "memory index"`), while 5b and the dispatch call it held.

## Seam and class notes

- N1 and N3 both own words.py and worklist.py: sequential, as the draft says. N2's serve.py edit waits for N1. The rest is disjoint.
- Analog outside the nodes: foreign_write rule (c) does not judge `git merge --continue` (F7). That is foreign_write's zone, so the Lead opens a node or names it a residual.

## Spot-checks

- Lead/draft facts reproduced: `worklist.py::new_record` `n = max(...)`. `serve.py` 3-try `W-<max+1>` loop. `refs.py::list_ids` `re.findall(r"L-\d+")`. `words.py::CITE_RE` ends `\b`. Both doors name `C:/QAFactory/forge2-repo`. `journal.py::main_root` says `<main checkout>`. pre-push imports `hio`.
- Malformed W/D with a letter suffix in words-scanned files: 0. Positive control, same filter without the suffix: 25 files. The draft's 0 reproduces.
- W-390 `live` (`words.py resolve`). W-276 and W-375 read.
- `FORGE_SESSION` set in this cloud session (measured), so the tag source exists on the cloud host.
- check_coverage.py: ids are opaque, but it reads `serve.snapshot`, which is fine once N2 fixes `serve.py`.

## Trail

- `python -B forge/tools/dispatch.py context --all --owns <12 touched files>`, then per file: worklist.py 22, words.py 13, refs.py 13, journal.py 18, serve.py 0 readers outside owns.
- `git grep -n -E 'L-\\d|L-\[1-9\]|W-\\d|W-\[1-9\]|D-\\d|D-\[1-9\]|\[WD\]-|...' -- ':!forge/specs' ':!logs'`: 15 hits (list above, plus measure/runs fixtures).
- `git grep -n -o -E '(^|[^A-Za-z0-9_-])[WD]-0[0-9]*' -- CLAUDE.md .claude/agents forge factory ':!forge/specs' ':!forge/tests' ':!forge/owner-words.yaml'`: 7 (critic.md 3, CLAUDE.md 1, COORDINATOR 3).
- `git grep -c -E '(^|[^A-Za-z0-9_-])L-[0-9]+[A-Za-z]'` over refs scan globs: draft 9 lines, worklist.yaml 1, reviews/t-9158 1.
- Scratch repo `scratchpad/t-9718-1`: `git merge --no-commit other` -> conflict; `git commit -m join -- s.txt n.txt` -> `fatal: cannot do a partial commit during a merge.` 128; dirty store -> merge exit 2; `GIT_EDITOR=true git merge --continue` -> 0, parents c4fad2d 009ad2c.
- `python -B forge/tools/size_ratchet.py`: rules_worker 45045 (ceiling 45056), rules_coordinator 60275 (ceiling 60416).
- `forge/mechanisms.json`: 65 rows, keys id/protects/origin/cost/pays/detector/skip, no `tool:` id; `size_ratchet.py::owed` read.
- Read: draft whole; COORDINATOR Parallel writers and Owner's words; worklist.py (header, store, lock, session, idnum, new_record, add, ids, record/base_problems, git_list, check); words.py (header, constants, resolve, common_problems, registry_findings, append, add, main); refs.py (Forms, list_ids, Ctx, key_findings, card_line_findings); serve.py (snapshot, answer issue, priority); carry.py (homes, decider); pre-push (owner_word, measure_refusal, imports); journal.py (linked_worktree, linked, main_root, session_id, clone_ids, issue, collisions); _io.py checkout_of/main_checkout; foreign_write.py header and letters; dispatch.py issue call; dispatch_line.py TASK; check_coverage.py whole; siblings.md; retro 8bd14f5e Q1; refs.json scan; budgets.json rule rows.
