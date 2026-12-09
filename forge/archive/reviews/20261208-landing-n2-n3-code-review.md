# Landing N2, N3 code review -- critic t-9762JGZ

spec: forge/specs/20261208-parallel-sessions-landing-draft.md (cards N2, N3; I1-I9; C6 (b), C7 (a)). heads: N2 dee6ae3 (w/t-9761JGZ), N3 2662842 (w/t-9760JGZ), both cut at e185a5a (5 commits behind e61315e, none touching these files).

N2 worklist.py merge3, driver, gate, merge_losses, .gitattributes: blocker -- the release group's owner tie-break reads `marked_after_tag` instead of `owner_source.release`, so a landing silently drops the owner's release source (I4, F1); with counts and three owed rows unguarded (F2, F3). failure_class: capability.
N3 session_start.py driver_text, WHERE line: fit_with_fixes -- code matches card items 1-4; item 5 (mechanisms.json row) not done and handed to the Lead with no id (F6); compose wiring has no row (F7); docstring output list lacks the new field (F8).
tests: blocker -- probe M1 (counts dropped from `contained`) survived; owed rows missing: clash, cannot-judge, base seal failing, row 4 driver line (F2, F3); expected values sourced to the card per row; no duplicate row; existing file, one module world, 12 rows in 6.25 s.
class completeness: walked -- group members addressed by position (priority idx 1 right, release idx 1 wrong; `merge_sources` names the two group keys by literal), `contained` at both readers (merge_appended, base_problems), the seal predicate's sites (3), error direction at each new door (driver, gate, merge_losses), the words twin (`words.merge3` has a clash row, worklist's has none).
one road: fit -- one `STORES` row per store by path, one driver CLI, one gate and one config value in words.py read by N2 and N3; no language, project or case reaches a shared mechanism.
factory node: n/a -- forge mechanism, no factory file touched (spec section 1: factory axes none).
DUPLICATION AND CONSISTENCY: fix before merge -- the seal predicate now stands three times in worklist.py (F4); grepped `seal_of(data\["records"\])|seal mismatch` over forge/tools (3 hits, all worklist.py); `git_list` reused as the one blob reader; no second tokenizer, path resolver or refusal builder (DOOR from words).
CODE QUALITY: fix before merge -- test helper `stopped` has a lying docstring (F5); no new function over 60 lines or 3 nesting levels (merge_record, merge_losses read).
VARIETY: fit -- unknown store path -> driver fault exit 2 (a git stop, the door); unknown field -> `no merge rule` stop (I2, by card); gate git failure -> told, write goes on (N1); merge_losses unknown -> `cannot judge` exit 2, the existing `check --base` form the card prescribes.
architecture: I1, I2, I3, I4, I8, I9 (AR-13, AR-14) touched by N2; AR-27, AR-28 by N3; neither commit names an AR-n (F10, not blocking: no reader starved).
ratchet rows: none raised (no budgets or ratchet file in either diff). exclusions that stay: none.
probe: M1 survived, M2 killed, M3 killed (runner on a scratch export, details in Trail); cap 3 reached, so the dispatch's "one mutant per merge rule" was cut to the two containment rules plus order; scalar, group and source rules judged by reading and the witness P0.

## Findings

1. N2 blocking -- forge/tools/worklist.py `merge_group` (the tie line `v, ok = (vt if vo[1] is MISSING and vt[1] is not MISSING else vo), True`). `GROUPS["release"]` is `("release", "marked_after_tag", "owner_source.release", ...)`: index 1 is `marked_after_tag`, which `change_field` writes on every `release yes` and pops on `no`, from owner and agent alike. So the owner side is never found and ours always wins. Witness P0: base without release; ours agent `release yes` (agent_source sa), theirs `owner-set release yes` (owner_source W-1) -> `[]` problems, merged `owner_source None, agent_source {'release': 'sa'}`; same with `no`. Priority control: owner kept. `base_problems(merged, base)` cannot see it (the base has no owner_source) and CI's `--base` is ours' old tip, so the merge lands green; afterwards an agent `set --release` passes `agent_fields` (no owner key) -- the owner's value changes without her (I4, B11). Fix: take the member index by name (`fs.index("owner_source." + name)`), plus the release twin of the priority row in `test_merge3_both_sides_and_rules`. Class guard proposed (the Lead's word; the card says base only): also run `base_problems(merged, side)` for ours and theirs in `merge3` -- it catches any owner key dropped by any group rule.
2. N2 blocking -- unordered containment WITH COUNTS (D-48HOU) has no row: M1 replaced `not counts(base) - counts(side)` by a set test and all 13 rows stayed green. Not equivalent: base history `[h, h]` (two `set --note` in one second carry equal entries), side `[h]` -> counts refuse, sets pass; repeats the same. Fix: one table row in `test_merge3_both_sides_and_rules` with a duplicated entry gone on a side (refused) and a duplicate added on theirs (kept by count).
3. N2 blocking -- rows the card lists, judged one by one:
   - (a) states row 6 clash: owed in pure form. The `clash, two different records` branch in `merge_records` has no row (grep `clash` in test_worklist.py: 0; control: test_words.py has the words twin's clash row). Dropping the branch keeps ours' body silently (I2). The git form adds only DOOR's clash clause, which `stop` prints whole and the own-fault row already asserts: not owed.
   - (b) check --base cannot-judge: owed. `merge_losses` errs to `cannot judge` exit 2 (G8); no row guards it, so a mutant returning `(red, None)` on a git failure passes CI on an unknown. One row: monkeypatch `wl.git` failing on `rev-list` -> exit 2.
   - (c) base seal failing -> merged (card row of `test_merge3_both_sides`): dropped with no `tests not written` line. `merge_bytes` parses the base with `strict=False`; flipping it to True is unguarded (row 5's re-merge has a sealed base). One `merge_bytes` call with a zeroed base seal.
   - (d) states row 4 "driver line names X and `state`": not asserted; the driver's `conflict:` lines have no row at all. Assert on row 4's `git merge` stdout.
   - dirty store: not owed -- git's own refusal, measured by the probe (spec section 1), no forge code on its path.
4. N2 fix before merge -- the seal predicate `data.get("seal") != seal_of(data["records"])` stands in `sealed_store` (new), `writable` and `cmd_check`. Card (3) said `writable` calls `sealed_store`. Keeping writable's texts is right (its door names reseal); the fix is one predicate: `writable` calls `sealed_store(raw, LIST, True)` and maps its error to its own refusal text, or a `sealed(data)` helper serves all three.
5. N2 fix before merge -- forge/tests/test_worklist.py `stopped`: the docstring says it returns "the three write refusals' output with the store bytes before and after"; it returns None (the caller reads bytes itself).
6. N3 not blocking, owed this round -- card N3 (5) (mechanisms.json row `forge/hooks/session_start.py`: protects, cost) not in the diff; the commit says "queued (mechanisms.json row by the Lead after N2)" with no node id. No wait is needed: the row is line 32, N2 edits lines 53-54; `git merge-file` of base, N2 and a line-32 edit exits 0 (Trail). Fix in w/t-9760JGZ.
7. N3 not blocking -- `compose` calling `driver_text` (card (2), the "set at every start") has no row: grep `merge driver` in forge/tests hits only the driver_text rows, so dropping the call leaves every N3 row green. One assertion `"; merge driver: " in` an existing compose row of test_start_tools.py.
8. N3 not blocking -- forge/hooks/session_start.py docstring item (3) (`hooks: harness ...; git: ...`) does not gain `; merge driver: <state>` as card (3) asks.
9. snag (check --base walks every merge in the range): no fix owed. Measured: 1 + parents x stores x (3 + 3) git calls = 25 per two-parent merge; the whole history (222 merges) runs in 17.3 s; CI's range is the PR base or push-before, a handful of merges. Cheap later gain: read the commit's store once per path, not once per parent.
10. Both, not blocking -- the commits name D-46HOU, D-48HOU but no AR-n; name AR-13, AR-14 (N2, spec I9) and AR-27, AR-28 (N3) in the fix-round commit.

## Deviations (N2, judged against the card)

- writable keeps its own texts: the texts may stay; the duplicated predicate is F4.
- merge3 returns None data on a problem: fit. `merge_bytes`, the one caller, ignores data whenever problems exist (words' partial records likewise); skipping the post-checks once a record is refused hides no outcome.
- host row reads `parse_bytes` (canonical) plus `registry_findings` instead of `words.py check`: fit. `words.check` also reads citations and boot files, absent from the two-file world (PlanAbsent -> exit 2); the registry half is what a merge can break.

## Rows the builder left unmeasured (N3)

- venv python and a path with a space: measured, not owed as rows. A venv created with `--system-site-packages` in `.../t-9762JGZ-1/venv x/` ran the N2 host, landing and states rows green (the driver config holds the quoted space path); `driver_text` from that venv then from python3: `set`, `set`, `ok` -- the latest start wins, as the edge says.

## Seam and class notes

- .gitattributes: absent at e61315e (control: forge/specs/.gitattributes found by the same ls-tree); N2 creates it, Go card C1-8 adds lines.
- WHERE now 10 lines, 844 B: at the line cap of `test_where_to_look_block_never_cut`; the next pointer needs a cut.
- N3 before N2 is harmless (no .gitattributes, no driver call); N2's `check --base` message change (`history lost an entry of the base's`) has no other reader (grep of the old text: 0 outside specs).
- Analog outside owns, forge/tools/words.py `merge_block` (N1, landed): mid-merge it prints "driver is not set here" whenever the config differs from the writer's own `sys.executable` (e.g. hook `python`, worker `python3`), though a working driver is set; only on a write already refused. Lead to judge.
- History fact for the Lead: `check --base <root commit>` reports 90 lost owner-words ids at four past merges (d76b6e32, 1ffd0709, 3bf683b9, ed84ecd8) -- the detector's positive control on real data; unreachable from CI ranges.

## Spot-checks

- Five writes pass `locked` (grep `locked(root`: 5 call sites; `save(`: 5, each inside `run`); the gate sits after the linked refusal, before the lock.
- schema equality (card (1)): `parse_store` refuses any schema but `worklist/1`, so equal by construction.
- Driver after `os.replace` re-parses its own output to count records: a parse failure there would exit 2 with %A already written; unreachable (render's own output), noted, not a finding.
- Real config untouched by the DoD runs: `git config --get-all merge.forge-store.driver` in the main checkout and N3 tree: rc 1 after the runs.

## Trail

- Read: spec sections 0-7; `git diff e185a5a..dee6ae3` (4 files), `git diff e185a5a..2662842` (2 files); worklist.py `parse_store`, `render`, `writable`, `change_field`, `agent_fields`, `cmd_check`; words.py `merge_block`, `merge3`, `check`; _io.py `main_checkout`, `clip`; session_start.py `git_run`, `git_out`; ci.py `fill`; ci-jobs.json worklist row; journal line 1015 (builder return).
- N2 DoD in w/t-9761JGZ, FORGE_SESSION set, `-p no:cacheprovider`: `12 passed, 99 deselected in 6.25s`; worklist check rc 0; words check rc 0; refs `refs: green`; `check --base e185a5a` -> `green`, rc 0.
- N3 DoD in w/t-9760JGZ: `3 passed, 19 deselected in 0.28s`; test_hooks `55 passed, 274 deselected in 9.88s`; size_ratchet `tests: 7941 lines, product: 11976 lines (ratio 0.66)`; refs `refs: green`. Both trees `git status --porcelain` empty before and after.
- Mechanical layer: no builder tails attached verbatim; the dispatch's test line had me run each DoD (above).
- Probe tree: `git archive dee6ae3` into scratchpad/t-9762JGZ-1/n2; control `12 passed`; runner scratchpad/t-9762JGZ-1/mut.py (byte copy, apply, pytest, restore, sha256), test `test_worklist.py -k "merge or git_list or history"`:
  - M1 `contained` -> `set(counts(base)) <= set(counts(side))`: `13 passed`, `outcome: survived sha256 ok`.
  - M2 base_problems -> the old prefix test: `FAILED test_merge_landing_three - AssertionError`, `outcome: killed sha256 ok`.
  - M3 merge_appended containment -> prefix: `FAILED test_merge_landing_three - AssertionError`, `outcome: killed sha256 ok`.
- P0 witness (pure merge3, scratch): `release ours-agent/theirs-owner: [] {'release': 'yes', 'owner_source': None, 'agent_source': {'release': 'sa'}}`; `priority control: [] {'priority': 'P2', 'owner_source': {'priority': 'W-1'}, 'agent_source': None}`.
- Snag: `time worklist.py check --base <root commit>` -> 90 red, `real 0m17.329s`; `git rev-list --merges --count HEAD` -> 222.
- Seam: `git merge-file -p m.n2 m.base m.n3` -> rc 0.
- venv: `"venv x/bin/python" -m pytest ... -k "host or landing_three or driver_states"` -> `7 passed`.
